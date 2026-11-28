package passwords

import "fmt"

const (
	// Lower bounds per RFC 9106 Section 3.1 and golang.org/x/crypto/argon2 preconditions
	// (argon2.IDKey panics when iterations < 1 or parallelism < 1).
	minMemoryPerLaneKiB uint32 = 8
	minIterations       uint32 = 1
	minParallelism      uint8  = 1
	minSaltLength       int    = 8
	minKeyLength        uint32 = 16

	// Upper bounds for defense-in-depth against corrupted or tampered stored credentials exhausting memory or CPU.
	// Keep these ceilings at or above defaultParams() when upgrading production Argon2id parameters.
	maxMemory      uint32 = 512 * 1024 // 512 MiB
	maxIterations  uint32 = 16
	maxParallelism uint8  = 16
	maxSaltLength  int    = 64
	maxKeyLength   uint32 = 128
)

// hashParams defines the parameters used by the Argon2id algorithm.
type hashParams struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLength  int
	keyLength   uint32
}

// DefaultParams provides recommended parameters for Argon2id. These values should be adjusted based on the specific
// security requirements.
func defaultParams() *hashParams {
	return &hashParams{
		memory:      64 * 1024, // 64MB
		iterations:  3,
		parallelism: 2,
		saltLength:  16,
		keyLength:   32,
	}
}

func (p *hashParams) validate() error {
	if p.parallelism < minParallelism || p.parallelism > maxParallelism {
		return fmt.Errorf("%w: parallelism %d outside [%d, %d]", ErrInvalidHashParameters, p.parallelism, minParallelism, maxParallelism)
	}
	minMemory := minMemoryPerLaneKiB * uint32(p.parallelism)
	if p.memory < minMemory || p.memory > maxMemory {
		return fmt.Errorf("%w: memory %d KiB outside [%d, %d]", ErrInvalidHashParameters, p.memory, minMemory, maxMemory)
	}
	if p.iterations < minIterations || p.iterations > maxIterations {
		return fmt.Errorf("%w: iterations %d outside [%d, %d]", ErrInvalidHashParameters, p.iterations, minIterations, maxIterations)
	}
	if p.saltLength < minSaltLength || p.saltLength > maxSaltLength {
		return fmt.Errorf("%w: salt length %d outside [%d, %d]", ErrInvalidHashParameters, p.saltLength, minSaltLength, maxSaltLength)
	}
	if p.keyLength < minKeyLength || p.keyLength > maxKeyLength {
		return fmt.Errorf("%w: key length %d outside [%d, %d]", ErrInvalidHashParameters, p.keyLength, minKeyLength, maxKeyLength)
	}
	return nil
}
