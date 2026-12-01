package users

import (
	"context"
	"errors"
	"time"

	"github.com/fjarm/fjarm/api/internal/cache"
	"github.com/fjarm/fjarm/api/internal/cache/v1/pkg/remote"
)

const idempotencyLockTTL = 30 * time.Second // Short-lived to coordinate concurrent requests

// Compile-time check ensuring FakeRedisDistributedLocker satisfies DistributedLocker.
var _ DistributedLocker = (*FakeRedisDistributedLocker)(nil)

// FakeRedisDistributedLocker implements DistributedLocker backed by a FakeRedisCache.
type FakeRedisDistributedLocker struct {
	locker *remote.FakeRedisCache
}

// NewFakeRedisDistributedLocker creates a FakeRedisDistributedLocker backed by the supplied FakeRedisCache.
func NewFakeRedisDistributedLocker(locker *remote.FakeRedisCache) *FakeRedisDistributedLocker {
	return &FakeRedisDistributedLocker{
		locker: locker,
	}
}

func (l *FakeRedisDistributedLocker) lock(ctx context.Context, key string) (string, error) {
	val, err := l.locker.AcquireLock(ctx, key, idempotencyLockTTL)
	if errors.Is(err, cache.ErrKeyExists) {
		return "", ErrLockAlreadyHeld
	}
	return val, err
}

func (l *FakeRedisDistributedLocker) unlock(ctx context.Context, key string, value string) error {
	return l.locker.SafeReleaseLock(ctx, key, value)
}

func (l *FakeRedisDistributedLocker) verifyLockAcquired(ctx context.Context, lockKey string, lockVal string) (bool, error) {
	return l.locker.VerifyLock(ctx, lockKey, lockVal)
}
