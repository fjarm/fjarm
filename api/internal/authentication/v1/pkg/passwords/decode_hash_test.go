package passwords

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
)

func TestDefaultParams_validate(t *testing.T) {
	tests := map[string]struct {
		givenParams *hashParams
		wantErr     bool
	}{
		"valid_default_params": {
			givenParams: defaultParams(),
			wantErr:     false,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Given
			params := tc.givenParams

			// When
			err := params.validate()

			// Then
			if tc.wantErr && err == nil {
				t.Fatal("validate expected an error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("validate got unexpected error: %v", err)
			}
		})
	}
}

func TestDecodeHash(t *testing.T) {
	hasher := NewHasher()
	validGenerated, err := hasher.HashPassword(t.Context(), "password")
	if err != nil {
		t.Fatalf("setup HashPassword got unexpected error: %v", err)
	}

	b64Zeros := func(n int) string {
		return base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, n))
	}

	salt8 := b64Zeros(8)
	salt16 := b64Zeros(16)
	salt64 := b64Zeros(64)
	saltShort := b64Zeros(7)
	saltLong := b64Zeros(65)

	hash16 := b64Zeros(16)
	hash32 := b64Zeros(32)
	hash128 := b64Zeros(128)
	hashShort := b64Zeros(15)
	hashLong := b64Zeros(129)

	tests := map[string]struct {
		givenEncoded string
		err          bool
		kind         error
	}{
		"valid_generated_hash": {
			givenEncoded: validGenerated,
			err:          false,
		},
		"valid_minimum_boundary_parameters": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=8,t=1,p=1$%s$%s", salt8, hash16),
			err:          false,
		},
		"valid_maximum_boundary_parameters": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=524288,t=16,p=16$%s$%s", salt64, hash128),
			err:          false,
		},
		"invalid_segment_count": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s", salt16),
			err:          true,
			kind:         ErrInvalidHashFormat,
		},
		"invalid_non_empty_leading_prefix": {
			givenEncoded: fmt.Sprintf("prefix$argon2id$v=19$m=65536,t=3,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashFormat,
		},
		"invalid_unsupported_algorithm": {
			givenEncoded: fmt.Sprintf("$argon2i$v=19$m=65536,t=3,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrUnsupportedHashAlgorithm,
		},
		"invalid_version_format": {
			givenEncoded: fmt.Sprintf("$argon2id$v=abc$m=65536,t=3,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashAlgorithmVersionFormat,
		},
		"invalid_version_trailing_characters": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19extra$m=65536,t=3,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashAlgorithmVersionFormat,
		},
		"invalid_incompatible_version": {
			givenEncoded: fmt.Sprintf("$argon2id$v=18$m=65536,t=3,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrIncompatibleHashAlgorithmVersion,
		},
		"invalid_params_format": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashFormat,
		},
		"invalid_params_trailing_characters": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2extra$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashFormat,
		},
		"invalid_salt_base64": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$!!!$%s", hash32),
			err:          true,
			kind:         ErrInvalidHashFormat,
		},
		"invalid_hash_base64": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$!!!", salt16),
			err:          true,
			kind:         ErrInvalidHashFormat,
		},
		"invalid_zero_parallelism": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=0$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_excessive_parallelism": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=17$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_memory_below_lane_minimum": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=8,t=1,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_excessive_memory": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=1048576,t=3,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_zero_iterations": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=0,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_excessive_iterations": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=17,p=2$%s$%s", salt16, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_short_salt": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", saltShort, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_oversized_salt": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", saltLong, hash32),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_empty_hash": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$", salt16),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_short_hash": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", salt16, hashShort),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
		"invalid_oversized_hash": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", salt16, hashLong),
			err:          true,
			kind:         ErrInvalidHashParameters,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Given
			encoded := tc.givenEncoded

			// When
			creds, err := decodeHash(encoded)

			// Then
			if tc.err {
				if err == nil {
					t.Fatal("decodeHash expected an error, got nil")
				}
				if !errors.Is(err, tc.kind) {
					t.Errorf("decodeHash error = %v, want %v", err, tc.kind)
				}
				if creds != nil {
					t.Errorf("decodeHash expected nil decodedHash on error, got %v", creds)
				}
				return
			}

			if err != nil {
				t.Fatalf("decodeHash got unexpected error: %v", err)
			}
			if creds == nil {
				t.Fatal("decodeHash returned nil decodedHash without error")
			}
		})
	}
}

func TestVerifyPassword_InvalidStoredHashes(t *testing.T) {
	hasher := NewHasher()
	b64Salt := base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 16))
	b64Hash := base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{0xcd}, 32))

	tests := map[string]struct {
		givenEncoded string
		wantErrKind  error
	}{
		"zero_iterations_rejected_without_panic": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=0,p=2$%s$%s", b64Salt, b64Hash),
			wantErrKind:  ErrInvalidHashParameters,
		},
		"zero_parallelism_rejected_without_panic": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=0$%s$%s", b64Salt, b64Hash),
			wantErrKind:  ErrInvalidHashParameters,
		},
		"excessive_memory_rejected_before_allocation": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=1048576,t=3,p=2$%s$%s", b64Salt, b64Hash),
			wantErrKind:  ErrInvalidHashParameters,
		},
		"empty_hash_segment_rejected_instead_of_matching": {
			givenEncoded: fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$", b64Salt),
			wantErrKind:  ErrInvalidHashParameters,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Given
			encoded := tc.givenEncoded

			// When
			matched, err := hasher.VerifyPassword(t.Context(), "password", encoded)

			// Then
			if matched {
				t.Error("VerifyPassword expected false for invalid stored hash, got true")
			}
			if !errors.Is(err, tc.wantErrKind) {
				t.Errorf("VerifyPassword error = %v, want %v", err, tc.wantErrKind)
			}
		})
	}
}
