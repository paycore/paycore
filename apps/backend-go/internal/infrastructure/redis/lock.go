package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
)

// ErrNotAcquired means another worker holds the lock.
var ErrNotAcquired = errors.New("redis: lock not acquired")

// releaseScript deletes the key only if this holder still owns it, so a worker
// whose lease already expired cannot delete a lock a different worker took
// over in the meantime.
var releaseScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0
`)

// extendScript renews the lease only for the current holder.
var extendScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("PEXPIRE", KEYS[1], ARGV[2])
end
return 0
`)

// Locker mints distributed locks.
//
// Locks always carry a lease so a crashed worker cannot block a subscription
// forever (DOCUMENTATION section 18). A lock is a duplicate-work optimisation,
// never the only defence: idempotency in the database is what actually
// prevents double charges.
type Locker struct {
	client *redis.Client
	prefix string
}

// NewLocker returns a Locker writing keys under "lock:".
func NewLocker(client *redis.Client) *Locker {
	return &Locker{client: client, prefix: "lock:"}
}

// Lock is an acquired lease.
type Lock struct {
	key    string
	token  string
	client *redis.Client
}

// Acquire takes the named lock for at most ttl.
//
// Example name: "subscription-renewal:sub_123".
func (l *Locker) Acquire(ctx context.Context, name string, ttl time.Duration) (*Lock, error) {
	key := l.prefix + name
	token := ids.New(ids.Job)

	ok, err := l.client.SetNX(ctx, key, token, ttl).Result()
	if err != nil {
		return nil, fmt.Errorf("redis: acquire %s: %w", key, err)
	}
	if !ok {
		return nil, ErrNotAcquired
	}
	return &Lock{key: key, token: token, client: l.client}, nil
}

// WithLock runs fn while holding the named lock, releasing it afterwards.
// If the lock is held elsewhere, fn is not run and ErrNotAcquired is returned.
func (l *Locker) WithLock(ctx context.Context, name string, ttl time.Duration, fn func(context.Context) error) error {
	lock, err := l.Acquire(ctx, name, ttl)
	if err != nil {
		return err
	}
	defer func() {
		// Release with a context that survives cancellation, otherwise a
		// cancelled job leaves its lock held until the lease expires.
		_ = lock.Release(context.WithoutCancel(ctx))
	}()
	return fn(ctx)
}

// Extend renews the lease. Long-running work should extend well before expiry.
func (lk *Lock) Extend(ctx context.Context, ttl time.Duration) error {
	res, err := extendScript.Run(ctx, lk.client, []string{lk.key}, lk.token, ttl.Milliseconds()).Int64()
	if err != nil {
		return fmt.Errorf("redis: extend %s: %w", lk.key, err)
	}
	if res == 0 {
		return ErrNotAcquired
	}
	return nil
}

// Release drops the lock if this holder still owns it.
func (lk *Lock) Release(ctx context.Context) error {
	if _, err := releaseScript.Run(ctx, lk.client, []string{lk.key}, lk.token).Result(); err != nil {
		return fmt.Errorf("redis: release %s: %w", lk.key, err)
	}
	return nil
}
