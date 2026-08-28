// Package migrations embeds the SQL schema migrations and applies them.
//
// The runner is deliberately small and explicit rather than a dependency: a
// payment platform's schema changes are rare, reviewed, and must be auditable.
package migrations

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed *.sql
var files embed.FS

// advisoryLockID guards migrations across replicas: only one process may
// migrate at a time, and the others wait rather than racing.
const advisoryLockID int64 = 8_675_309

// Migration is one versioned schema change.
type Migration struct {
	Version int
	Name    string
	Up      string
	Down    string
}

// Load reads the embedded migrations in version order.
func Load() ([]Migration, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("migrations: read directory: %w", err)
	}

	byVersion := map[int]*Migration{}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		version, label, direction, err := parseName(name)
		if err != nil {
			return nil, err
		}

		body, err := files.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("migrations: read %s: %w", name, err)
		}

		m, ok := byVersion[version]
		if !ok {
			m = &Migration{Version: version, Name: label}
			byVersion[version] = m
		}
		if direction == "up" {
			m.Up = string(body)
		} else {
			m.Down = string(body)
		}
	}

	out := make([]Migration, 0, len(byVersion))
	for _, m := range byVersion {
		if m.Up == "" {
			return nil, fmt.Errorf("migrations: version %d has no up migration", m.Version)
		}
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

// parseName splits "0001_init.up.sql" into 1, "init", "up".
func parseName(name string) (version int, label, direction string, err error) {
	base := strings.TrimSuffix(name, ".sql")

	base, direction, ok := strings.Cut(base, ".")
	if !ok || (direction != "up" && direction != "down") {
		return 0, "", "", fmt.Errorf("migrations: %s must be named <version>_<name>.(up|down).sql", name)
	}

	versionStr, label, ok := strings.Cut(base, "_")
	if !ok {
		return 0, "", "", fmt.Errorf("migrations: %s must be named <version>_<name>.(up|down).sql", name)
	}

	version, err = strconv.Atoi(versionStr)
	if err != nil {
		return 0, "", "", fmt.Errorf("migrations: %s has a non-numeric version: %w", name, err)
	}
	return version, label, direction, nil
}

// Applied is a migration recorded in the database.
type Applied struct {
	Version   int
	Name      string
	AppliedAt time.Time
}

// Status reports which migrations have been applied.
func Status(ctx context.Context, pool *pgxpool.Pool) ([]Applied, error) {
	if err := ensureTable(ctx, pool); err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx,
		`SELECT version, name, applied_at FROM schema_migrations ORDER BY version`)
	if err != nil {
		return nil, fmt.Errorf("migrations: read status: %w", err)
	}
	defer rows.Close()

	var out []Applied
	for rows.Next() {
		var a Applied
		if err := rows.Scan(&a.Version, &a.Name, &a.AppliedAt); err != nil {
			return nil, fmt.Errorf("migrations: scan status: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Up applies every pending migration and returns those it applied.
//
// Each migration runs in its own transaction, so a failure leaves the database
// at the last complete version rather than half-migrated.
func Up(ctx context.Context, pool *pgxpool.Pool) ([]Migration, error) {
	all, err := Load()
	if err != nil {
		return nil, err
	}
	if err := ensureTable(ctx, pool); err != nil {
		return nil, err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("migrations: acquire connection: %w", err)
	}
	defer conn.Release()

	// Serialise migrations across replicas.
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, advisoryLockID); err != nil {
		return nil, fmt.Errorf("migrations: acquire advisory lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, advisoryLockID)
	}()

	applied, err := appliedVersions(ctx, conn.Conn())
	if err != nil {
		return nil, err
	}

	var ran []Migration
	for _, m := range all {
		if _, done := applied[m.Version]; done {
			continue
		}
		if err := apply(ctx, conn.Conn(), m); err != nil {
			return ran, err
		}
		ran = append(ran, m)
	}
	return ran, nil
}

// Down reverses the most recently applied migration.
func Down(ctx context.Context, pool *pgxpool.Pool) (*Migration, error) {
	all, err := Load()
	if err != nil {
		return nil, err
	}
	if err := ensureTable(ctx, pool); err != nil {
		return nil, err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("migrations: acquire connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, advisoryLockID); err != nil {
		return nil, fmt.Errorf("migrations: acquire advisory lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, advisoryLockID)
	}()

	var latest int
	err = conn.QueryRow(ctx, `SELECT COALESCE(max(version), 0) FROM schema_migrations`).Scan(&latest)
	if err != nil {
		return nil, fmt.Errorf("migrations: read latest version: %w", err)
	}
	if latest == 0 {
		return nil, nil
	}

	for _, m := range all {
		if m.Version != latest {
			continue
		}
		if m.Down == "" {
			return nil, fmt.Errorf("migrations: version %d has no down migration", m.Version)
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			return nil, fmt.Errorf("migrations: begin: %w", err)
		}
		if _, err := tx.Exec(ctx, m.Down); err != nil {
			_ = tx.Rollback(ctx)
			return nil, fmt.Errorf("migrations: apply down %d_%s: %w", m.Version, m.Name, err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version = $1`, m.Version); err != nil {
			_ = tx.Rollback(ctx)
			return nil, fmt.Errorf("migrations: record down %d: %w", m.Version, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("migrations: commit down %d: %w", m.Version, err)
		}
		return &m, nil
	}

	return nil, fmt.Errorf("migrations: applied version %d is not in this build", latest)
}

func ensureTable(ctx context.Context, pool *pgxpool.Pool) error {
	const query = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INTEGER PRIMARY KEY,
			name       TEXT        NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`

	if _, err := pool.Exec(ctx, query); err != nil {
		return fmt.Errorf("migrations: create schema_migrations: %w", err)
	}
	return nil
}

func appliedVersions(ctx context.Context, conn *pgx.Conn) (map[int]struct{}, error) {
	rows, err := conn.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("migrations: read applied versions: %w", err)
	}
	defer rows.Close()

	out := map[int]struct{}{}
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("migrations: scan version: %w", err)
		}
		out[version] = struct{}{}
	}
	return out, rows.Err()
}

func apply(ctx context.Context, conn *pgx.Conn, m Migration) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("migrations: begin %d: %w", m.Version, err)
	}

	if _, err := tx.Exec(ctx, m.Up); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("migrations: apply %d_%s: %w", m.Version, m.Name, err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version, name) VALUES ($1, $2)`, m.Version, m.Name); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("migrations: record %d: %w", m.Version, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("migrations: commit %d: %w", m.Version, err)
	}
	return nil
}
