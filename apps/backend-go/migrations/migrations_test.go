package migrations_test

import (
	"strings"
	"testing"

	"github.com/paycore/paycore/apps/backend-go/migrations"
)

func TestEveryMigrationLoadsAndIsReversible(t *testing.T) {
	loaded, err := migrations.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded) == 0 {
		t.Fatal("no migrations were embedded")
	}

	seen := map[int]bool{}
	for _, m := range loaded {
		if seen[m.Version] {
			t.Fatalf("version %d appears twice", m.Version)
		}
		seen[m.Version] = true

		if strings.TrimSpace(m.Up) == "" {
			t.Fatalf("migration %d_%s has an empty up migration", m.Version, m.Name)
		}
		if strings.TrimSpace(m.Down) == "" {
			t.Errorf("migration %d_%s has no down migration", m.Version, m.Name)
		}
	}
}

func TestVersionsAreContiguousFromOne(t *testing.T) {
	loaded, err := migrations.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	for i, m := range loaded {
		if want := i + 1; m.Version != want {
			t.Fatalf("migration %d is version %d; versions must run 1..n with no gaps", i, m.Version)
		}
	}
}
