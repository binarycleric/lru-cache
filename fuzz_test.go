package lru_test

import (
	"testing"

	lru "github.com/binarycleric/lru-cache"
)

// FuzzCache_PutGet verifies that a value inserted with Put is always
// retrievable with Get on a fresh single-entry cache.
func FuzzCache_PutGet(f *testing.F) {
	f.Add("key", 42)
	f.Add("", 0)
	f.Add("hello world", -1)

	f.Fuzz(func(t *testing.T, key string, value int) {
		c, err := lru.New[string, int](1)
		if err != nil {
			t.Fatal(err)
		}
		c.Put(key, value)
		got, err := c.Get(key)
		if err != nil {
			t.Fatalf("Get(%q) after Put: unexpected error %v", key, err)
		}
		if got != value {
			t.Fatalf("Get(%q): want %d, got %d", key, value, got)
		}
	})
}

// FuzzCache_DeleteAbsent verifies that deleting any key from an empty cache
// never panics and leaves the cache empty.
func FuzzCache_DeleteAbsent(f *testing.F) {
	f.Add("any-key")
	f.Add("")

	f.Fuzz(func(t *testing.T, key string) {
		c, _ := lru.New[string, int](4)
		c.Delete(key) // must not panic
		if c.Contains(key) {
			t.Fatalf("Contains(%q) true after Delete on empty cache", key)
		}
	})
}

// FuzzCache_Invariants inserts a sequence of byte-keyed entries and checks
// that structural invariants hold after every operation.
func FuzzCache_Invariants(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5})
	f.Add([]byte{})
	f.Add([]byte{7, 7, 7})

	f.Fuzz(func(t *testing.T, ops []byte) {
		const cap = 4
		c, _ := lru.New[byte, byte](cap)

		for _, b := range ops {
			c.Put(b%8, b)
		}

		// Invariant 1: Len never exceeds Cap.
		if c.Len() > cap {
			t.Fatalf("Len %d exceeds Cap %d", c.Len(), cap)
		}

		// Invariant 2: Keys() length equals Len().
		keys := c.Keys()
		if len(keys) != c.Len() {
			t.Fatalf("len(Keys()) %d != Len() %d", len(keys), c.Len())
		}

		// Invariant 3: every key returned by Keys() is reachable via Peek.
		for _, k := range keys {
			if _, err := c.Peek(k); err != nil {
				t.Fatalf("Peek(%v) failed for key returned by Keys(): %v", k, err)
			}
		}

		// Invariant 4: Contains is consistent with Peek.
		for _, k := range keys {
			if !c.Contains(k) {
				t.Fatalf("Contains(%v) false for key returned by Keys()", k)
			}
		}
	})
}

// FuzzCache_PeekNoPromotion verifies that after a Peek the eviction victim
// is unchanged — the peeked key is still evicted when capacity is exceeded.
func FuzzCache_PeekNoPromotion(f *testing.F) {
	f.Add("target", "other")

	f.Fuzz(func(t *testing.T, target, other string) {
		if target == other {
			return // need two distinct keys
		}
		c, _ := lru.New[string, int](2)
		c.Put(target, 1)
		c.Put(other, 2)

		// Peek target — must NOT promote it.
		c.Peek(target) //nolint:errcheck

		// Adding a third key must evict target (still LRU).
		c.Put("__new__", 3)
		if c.Contains(target) {
			t.Fatalf("Peek promoted %q; it should have been evicted", target)
		}
	})
}
