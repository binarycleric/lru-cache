package lru

import "sync"

// SyncCache is a thread-safe LRU cache. It wraps a [Cache] with a mutex so
// that multiple goroutines may call Get, Put, Delete, and related methods
// concurrently without additional synchronisation.
//
// The zero value is not usable; construct a SyncCache with [NewSync].
type SyncCache[K comparable, V any] struct {
	mu sync.Mutex
	c  *Cache[K, V]
}

// NewSync returns a thread-safe [SyncCache] with the given capacity.
// It returns [ErrInvalidCapacity] if capacity is less than 1.
func NewSync[K comparable, V any](capacity int) (*SyncCache[K, V], error) {
	c, err := New[K, V](capacity)
	if err != nil {
		return nil, err
	}
	return &SyncCache[K, V]{c: c}, nil
}

// Len returns the number of entries currently stored in the cache.
func (s *SyncCache[K, V]) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Len()
}

// Cap returns the maximum number of entries the cache can hold.
// This value is constant after construction and does not require a lock.
func (s *SyncCache[K, V]) Cap() int { return s.c.Cap() }

// Get returns the value for key and marks it as the most recently used.
// It returns [ErrNotFound] if the key is not present.
//
// Complexity: O(1)
func (s *SyncCache[K, V]) Get(key K) (V, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Get(key)
}

// Peek returns the value for key without updating its recency order.
// It returns [ErrNotFound] if the key is not present.
//
// Complexity: O(1)
func (s *SyncCache[K, V]) Peek(key K) (V, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Peek(key)
}

// Contains reports whether key is present in the cache without changing its
// recency order.
//
// Complexity: O(1)
func (s *SyncCache[K, V]) Contains(key K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Contains(key)
}

// Put inserts or updates key with value and marks it as the most recently used.
// If the cache is at capacity the least recently used entry is evicted first.
//
// Complexity: O(1)
func (s *SyncCache[K, V]) Put(key K, value V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.c.Put(key, value)
}

// Delete removes key from the cache. It is a no-op if key is not present.
//
// Complexity: O(1)
func (s *SyncCache[K, V]) Delete(key K) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.c.Delete(key)
}

// Keys returns a snapshot of all keys ordered from most to least recently used.
//
// Complexity: O(n)
func (s *SyncCache[K, V]) Keys() []K {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Keys()
}
