package lru

import "errors"

// ErrNotFound is returned by [Cache.Get] and [Cache.Peek] when the requested
// key is not present in the cache.
var ErrNotFound = errors.New("lru: key not found")

// ErrInvalidCapacity is returned by [New] and [NewSync] when the capacity
// argument is less than one.
var ErrInvalidCapacity = errors.New("lru: capacity must be at least 1")

// node is an element in the doubly-linked list maintained by [Cache].
type node[K comparable, V any] struct {
	key        K
	value      V
	prev, next *node[K, V]
}

// Cache is a fixed-capacity, non-thread-safe Least Recently Used cache.
//
// Entries are ordered by recency of access. When the cache is full, [Put]
// evicts the least recently used entry before inserting the new one.
//
// The zero value is not usable; construct a Cache with [New].
//
// For concurrent access from multiple goroutines, use [SyncCache].
type Cache[K comparable, V any] struct {
	cap   int
	items map[K]*node[K, V]

	// Sentinel nodes bracket the doubly-linked list and eliminate nil checks
	// on every list operation:
	//   head.next → most recently used entry
	//   tail.prev → least recently used entry
	head, tail *node[K, V]
}

// New returns a [Cache] with the given capacity.
// It returns [ErrInvalidCapacity] if capacity is less than 1.
func New[K comparable, V any](capacity int) (*Cache[K, V], error) {
	if capacity < 1 {
		return nil, ErrInvalidCapacity
	}
	head := &node[K, V]{}
	tail := &node[K, V]{}
	head.next = tail
	tail.prev = head
	return &Cache[K, V]{
		cap:   capacity,
		items: make(map[K]*node[K, V], capacity),
		head:  head,
		tail:  tail,
	}, nil
}

// Len returns the number of entries currently stored in the cache.
func (c *Cache[K, V]) Len() int { return len(c.items) }

// Cap returns the maximum number of entries the cache can hold before it
// begins evicting the least recently used entry.
func (c *Cache[K, V]) Cap() int { return c.cap }

// Get returns the value associated with key and marks the entry as the most
// recently used. It returns [ErrNotFound] if key is not in the cache.
//
// Complexity: O(1)
func (c *Cache[K, V]) Get(key K) (V, error) {
	n, ok := c.items[key]
	if !ok {
		var zero V
		return zero, ErrNotFound
	}
	c.moveToFront(n)
	return n.value, nil
}

// Peek returns the value associated with key without changing its position in
// the recency order. It returns [ErrNotFound] if key is not in the cache.
//
// Use Peek when you need to read a value without counting the access as a
// "use" for LRU eviction purposes — for example, background inspection or
// metrics collection.
//
// Complexity: O(1)
func (c *Cache[K, V]) Peek(key K) (V, error) {
	n, ok := c.items[key]
	if !ok {
		var zero V
		return zero, ErrNotFound
	}
	return n.value, nil
}

// Contains reports whether key is present in the cache without changing its
// recency order.
//
// Complexity: O(1)
func (c *Cache[K, V]) Contains(key K) bool {
	_, ok := c.items[key]
	return ok
}

// Put inserts key with value into the cache and marks the entry as the most
// recently used. If key already exists its value is updated in place. If the
// cache is at capacity, the least recently used entry is evicted before the
// new entry is inserted.
//
// Complexity: O(1)
func (c *Cache[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		c.moveToFront(n)
		return
	}
	if len(c.items) == c.cap {
		c.evict()
	}
	n := &node[K, V]{key: key, value: value}
	c.items[key] = n
	c.pushFront(n)
}

// Delete removes key from the cache. It is a no-op if key is not present.
//
// Complexity: O(1)
func (c *Cache[K, V]) Delete(key K) {
	n, ok := c.items[key]
	if !ok {
		return
	}
	c.removeNode(n)
	delete(c.items, key)
}

// Keys returns a snapshot of all keys in the cache ordered from most to least
// recently used. The length of the returned slice equals [Cache.Len].
//
// Complexity: O(n)
func (c *Cache[K, V]) Keys() []K {
	keys := make([]K, 0, len(c.items))
	for n := c.head.next; n != c.tail; n = n.next {
		keys = append(keys, n.key)
	}
	return keys
}

// pushFront inserts n immediately after the sentinel head (MRU position).
func (c *Cache[K, V]) pushFront(n *node[K, V]) {
	n.prev = c.head
	n.next = c.head.next
	c.head.next.prev = n
	c.head.next = n
}

// removeNode unlinks n from the doubly-linked list. It does not modify the map.
func (c *Cache[K, V]) removeNode(n *node[K, V]) {
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev = nil
	n.next = nil
}

// moveToFront relocates an already-linked node to the MRU position.
func (c *Cache[K, V]) moveToFront(n *node[K, V]) {
	if c.head.next == n {
		return // already the most recently used
	}
	c.removeNode(n)
	c.pushFront(n)
}

// evict removes the least recently used entry (the node immediately before the
// sentinel tail) from both the list and the map.
func (c *Cache[K, V]) evict() {
	lru := c.tail.prev
	if lru == c.head {
		return // list is empty; unreachable when cap ≥ 1 and len == cap
	}
	c.removeNode(lru)
	delete(c.items, lru.key)
}
