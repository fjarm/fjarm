package users

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/fjarm/fjarm/api/internal/cache/v1/pkg/remote"
)

func TestUserUseCase_createUser(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	type createUserStep struct {
		idemKey  string
		email    string
		password string
		wantErr  bool
		wantKind error
	}

	tests := map[string]struct {
		steps   []createUserStep
		hashErr error
	}{
		"validation_one_valid_user": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "foo1@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
			},
		},
		"validation_one_nil_user": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "",
					password: "",
					wantErr:  true,
					wantKind: ErrInvalidArgument,
				},
			},
		},
		"validation_one_no_password_user": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "foo1@bar.com",
					password: "",
					wantErr:  true,
					wantKind: ErrInvalidArgument,
				},
			},
		},
		"validation_one_no_idempotency_key_request": {
			steps: []createUserStep{
				{
					idemKey:  "",
					email:    "foo1@bar.com",
					password: "password",
					wantErr:  true,
					wantKind: ErrInvalidArgument,
				},
			},
		},
		"validation_one_invalid_idempotency_key_request": {
			steps: []createUserStep{
				{
					idemKey:  "not-a-uuid",
					email:    "foo1@bar.com",
					password: "password",
					wantErr:  true,
					wantKind: ErrInvalidArgument,
				},
			},
		},
		"validation_one_no_email_user": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "",
					password: "password",
					wantErr:  true,
					wantKind: ErrInvalidArgument,
				},
			},
		},
		"validation_one_invalid_email_user": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "not-an-email",
					password: "password",
					wantErr:  true,
					wantKind: ErrInvalidArgument,
				},
			},
		},
		"idempotency_two_distinct_valid_users": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "foo1@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174888",
					email:    "foo@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
			},
		},
		"idempotency_two_identical_email_users": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "foo@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174888",
					email:    "foo@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
			},
		},
		"idempotency_retry_identical_email_user_with_same_idempotency_key": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "foo@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174888",
					email:    "foo@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174888",
					email:    "foo@bar.com",
					password: "password",
					wantErr:  false,
					wantKind: nil,
				},
			},
		},
		"hashing_failure_returns_operation_failed": {
			steps: []createUserStep{
				{
					idemKey:  "123e4567-e89b-12d3-a456-426614174999",
					email:    "foo1@bar.com",
					password: "password",
					wantErr:  true,
					wantKind: ErrOperationFailed,
				},
			},
			hashErr: ErrAuthenticationIssue,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Given
			cache := remote.NewFakeRedisCache()
			repo := NewInMemoryUserStore()
			idemStore := NewFakeRedisIdempotencyKeyStore(cache)
			distLocker := NewFakeRedisDistributedLocker(cache)
			pwdHasher := &fakePasswordHasher{err: tc.hashErr}
			uc := NewUserUseCase(logger, idemStore, distLocker, repo, pwdHasher)

			for _, step := range tc.steps {
				// When
				err := uc.createUser(context.Background(), step.idemKey, step.email, step.password)

				// Then
				if err != nil && !step.wantErr {
					t.Errorf("createUser got an unexpected error: %v", err)
				}
				if err == nil && step.wantErr {
					t.Errorf("createUser expected an error but got nil")
				}
				if !errors.Is(err, step.wantKind) {
					t.Errorf("createUser got an unexpected error type: %v", err)
				}
				if !step.wantErr {
					idempotencyKey := fmt.Sprintf("%s:%s", createUserCacheKey, step.idemKey)
					dup, dupErr := idemStore.isDuplicate(context.Background(), idempotencyKey)
					if dupErr != nil {
						t.Errorf("isDuplicate got an unexpected error: %v", dupErr)
					}
					if !dup {
						t.Errorf("createUser expected idempotency key %q to be cached, but it was not", idempotencyKey)
					}

					repo.mu.RLock()
					userCount := len(repo.users)
					for _, storedUser := range repo.users {
						if storedUser.Password == step.password {
							t.Errorf("createUser stored plaintext password %q; expected hashed output", storedUser.Password)
						}
						wantHash := fmt.Sprintf("fake_hashed:%s", step.password)
						if storedUser.Password != wantHash {
							t.Errorf("createUser stored password = %q, want %q", storedUser.Password, wantHash)
						}
					}
					repo.mu.RUnlock()
					if userCount == 0 {
						t.Error("createUser expected user to be persisted in repository, got 0 users")
					}
				} else {
					repo.mu.RLock()
					userCount := len(repo.users)
					repo.mu.RUnlock()
					if userCount != 0 {
						t.Errorf("createUser persisted %d users on error, want 0", userCount)
					}

					if strings.TrimSpace(step.idemKey) != "" && !strings.Contains(step.idemKey, " ") {
						idempotencyKey := fmt.Sprintf("%s:%s", createUserCacheKey, step.idemKey)
						dup, dupErr := idemStore.isDuplicate(context.Background(), idempotencyKey)
						if dupErr != nil {
							t.Errorf("isDuplicate got an unexpected error: %v", dupErr)
						}
						if dup {
							t.Errorf("createUser cached idempotency key %q despite error", idempotencyKey)
						}

						lockKey := fmt.Sprintf("%s:%s", createUserLockKey, step.idemKey)
						lockVal, lockErr := distLocker.lock(context.Background(), lockKey)
						if lockErr != nil {
							t.Errorf("distLocker.lock failed after createUser error (lock was not released): %v", lockErr)
						}
						if lockVal == "" {
							t.Error("distLocker.lock returned empty lockVal after createUser error")
						}
						_ = distLocker.unlock(context.Background(), lockKey, lockVal)
					}
				}
			}
		})
	}
}
