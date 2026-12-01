package users

import "sync"

// Compile-time check ensuring InMemoryUserStore satisfies UserRepository.
var _ UserRepository = (*InMemoryUserStore)(nil)

// InMemoryUserStore encapsulates thread-safe in-memory storage for user entities.
type InMemoryUserStore struct {
	mu    sync.RWMutex
	users map[string]*User
}

// NewInMemoryUserStore creates a new thread-safe InMemoryUserStore.
func NewInMemoryUserStore() *InMemoryUserStore {
	return &InMemoryUserStore{
		users: make(map[string]*User),
	}
}
