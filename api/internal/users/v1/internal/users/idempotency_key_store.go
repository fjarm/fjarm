package users

import (
	"context"
	"errors"
	"time"

	"github.com/fjarm/fjarm/api/internal/cache"
	"github.com/fjarm/fjarm/api/internal/cache/v1/pkg/remote"
)

const idempotencyKeyTTL = 24 * time.Hour // Long-lived to ensure business idempotency

// Compile-time check ensuring FakeRedisIdempotencyKeyStore satisfies IdempotencyKeyStore.
var _ IdempotencyKeyStore = (*FakeRedisIdempotencyKeyStore)(nil)

// FakeRedisIdempotencyKeyStore implements IdempotencyKeyStore backed by a FakeRedisCache.
type FakeRedisIdempotencyKeyStore struct {
	cache *remote.FakeRedisCache
}

// NewFakeRedisIdempotencyKeyStore creates a FakeRedisIdempotencyKeyStore backed by the supplied FakeRedisCache.
func NewFakeRedisIdempotencyKeyStore(cache *remote.FakeRedisCache) *FakeRedisIdempotencyKeyStore {
	return &FakeRedisIdempotencyKeyStore{
		cache: cache,
	}
}

func (s *FakeRedisIdempotencyKeyStore) isDuplicate(ctx context.Context, key string) (bool, error) {
	_, err := s.cache.Get(ctx, key)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, cache.ErrCacheMiss) {
		return false, nil
	}
	return false, err
}

func (s *FakeRedisIdempotencyKeyStore) saveResult(ctx context.Context, key string) error {
	return s.cache.Set(ctx, key, []byte{}, idempotencyKeyTTL)
}
