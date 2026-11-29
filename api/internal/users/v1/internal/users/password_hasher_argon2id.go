package users

import (
	"context"
	"fmt"

	"github.com/fjarm/fjarm/api/internal/authentication/v1/pkg/passwords"
)

// Compile-time check ensuring Argon2idPasswordHasher satisfies PasswordHasher.
var _ PasswordHasher = (*Argon2idPasswordHasher)(nil)

// Argon2idPasswordHasher implements PasswordHasher by delegating to a concurrency-limited passwords.Hasher.
type Argon2idPasswordHasher struct {
	hasher *passwords.Hasher
}

// NewArgon2idPasswordHasher creates a new Argon2idPasswordHasher backed by the supplied passwords.Hasher.
// Returns ErrInvalidArgument if hasher is nil so callers explicitly share a concurrency-limited Hasher.
func NewArgon2idPasswordHasher(hasher *passwords.Hasher) (*Argon2idPasswordHasher, error) {
	if hasher == nil {
		return nil, fmt.Errorf("%w: password hasher is required", ErrInvalidArgument)
	}
	return &Argon2idPasswordHasher{
		hasher: hasher,
	}, nil
}

func (h *Argon2idPasswordHasher) hash(ctx context.Context, password string) (string, error) {
	return h.hasher.HashPassword(ctx, password)
}
