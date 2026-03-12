// Package lru implements a generic, fixed-capacity Least Recently Used (LRU)
// cache.
//
// # Overview
//
// An LRU cache retains up to a fixed number of entries and evicts the least
// recently used entry whenever it reaches capacity. Every access that touches
// an entry ([Cache.Get], [Cache.Put]) marks it as the most recently used, so
// frequently accessed keys stay in the cache while idle keys are naturally
// aged out. [Cache.Peek] and [Cache.Contains] inspect the cache without
// changing recency order.
//
// # Data structure
//
// The implementation combines a hash map with a doubly-linked list:
//
//   - The map provides O(1) key lookup and stores direct pointers to list
//     nodes, enabling O(1) node promotion and removal with no linear scan.
//   - The doubly-linked list records recency order between two sentinel nodes:
//     head.next is the most recently used entry; tail.prev is the least.
//
// All primary operations (Get, Put, Delete) therefore run in O(1) time.
// Only [Cache.Keys], which enumerates every entry, is O(n).
//
// # Thread safety
//
// [Cache] is not safe for concurrent use by multiple goroutines. Use
// [SyncCache] (constructed with [NewSync]) when multiple goroutines share a
// cache instance.
//
// # Generics
//
// Both [Cache] and [SyncCache] are fully generic. The key type K must satisfy
// [comparable]; the value type V is unconstrained.
//
//	c, err := lru.New[string, []byte](128)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	c.Put("hello", []byte("world"))
//
//	val, err := c.Get("hello")
//	if errors.Is(err, lru.ErrNotFound) {
//	    // cache miss
//	}
package lru
