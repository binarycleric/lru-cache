package lru_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	lru "github.com/binarycleric/lru-cache"
)

// ---- Construction -------------------------------------------------------

func TestNew(t *testing.T) {
	t.Run("rejects non-positive capacity", func(t *testing.T) {
		for _, cap := range []int{0, -1, -100, -(1 << 30)} {
			_, err := lru.New[string, int](cap)
			if !errors.Is(err, lru.ErrInvalidCapacity) {
				t.Errorf("New(cap=%d): want ErrInvalidCapacity, got %v", cap, err)
			}
		}
	})

	t.Run("accepts positive capacity", func(t *testing.T) {
		for _, cap := range []int{1, 2, 100, 1 << 16} {
			c, err := lru.New[string, int](cap)
			if err != nil {
				t.Fatalf("New(cap=%d): unexpected error: %v", cap, err)
			}
			if c.Cap() != cap {
				t.Errorf("Cap(): want %d, got %d", cap, c.Cap())
			}
			if c.Len() != 0 {
				t.Errorf("Len() on new cache: want 0, got %d", c.Len())
			}
		}
	})
}

// ---- Get ----------------------------------------------------------------

func TestCache_Get(t *testing.T) {
	t.Run("missing key returns ErrNotFound", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		_, err := c.Get("absent")
		if !errors.Is(err, lru.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})

	t.Run("empty cache returns ErrNotFound", func(t *testing.T) {
		c := mustNew[string, int](t, 1)
		_, err := c.Get("x")
		if !errors.Is(err, lru.ErrNotFound) {
			t.Fatalf("want ErrNotFound on empty cache, got %v", err)
		}
	})

	t.Run("returns inserted value", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		c.Put("a", 42)
		v, err := c.Get("a")
		if err != nil {
			t.Fatal(err)
		}
		if v != 42 {
			t.Fatalf("want 42, got %d", v)
		}
	})

	t.Run("returns updated value", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		c.Put("a", 1)
		c.Put("a", 99)
		v, err := c.Get("a")
		if err != nil || v != 99 {
			t.Fatalf("want 99/nil, got %d/%v", v, err)
		}
	})

	t.Run("deleted key returns ErrNotFound", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		c.Put("a", 1)
		c.Delete("a")
		_, err := c.Get("a")
		if !errors.Is(err, lru.ErrNotFound) {
			t.Fatalf("want ErrNotFound after Delete, got %v", err)
		}
	})

	t.Run("promotes entry to MRU", func(t *testing.T) {
		// Insert a b c (a is LRU). Get(a) promotes a; b becomes LRU.
		// Adding d should then evict b.
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Get("a") //nolint:errcheck
		c.Put("d", 4)

		if c.Contains("b") {
			t.Fatal("'b' should have been evicted after 'a' was promoted")
		}
		if !c.Contains("a") {
			t.Fatal("'a' should still be present")
		}
	})
}

// ---- Put ----------------------------------------------------------------

func TestCache_Put(t *testing.T) {
	t.Run("each new key increments Len", func(t *testing.T) {
		c := mustNew[string, int](t, 5)
		for i, k := range []string{"a", "b", "c"} {
			c.Put(k, i)
			if c.Len() != i+1 {
				t.Fatalf("after %d inserts: want Len %d, got %d", i+1, i+1, c.Len())
			}
		}
	})

	t.Run("updating an existing key does not grow cache", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("a", 99)
		if c.Len() != 1 {
			t.Fatalf("want Len 1 after update, got %d", c.Len())
		}
		v, _ := c.Get("a")
		if v != 99 {
			t.Fatalf("want updated value 99, got %d", v)
		}
	})

	t.Run("inserting at capacity evicts LRU", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Put("d", 4) // evicts "a"

		if c.Len() != 3 {
			t.Fatalf("want Len 3, got %d", c.Len())
		}
		if c.Contains("a") {
			t.Fatal("'a' should have been evicted")
		}
	})

	t.Run("updating existing key promotes to MRU", func(t *testing.T) {
		// Insert a b c (a is LRU). Re-put a, making it MRU; b becomes LRU.
		// Adding d evicts b.
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Put("a", 10)
		c.Put("d", 4)

		if c.Contains("b") {
			t.Fatal("'b' should have been evicted")
		}
		if !c.Contains("a") {
			t.Fatal("'a' should still be present with updated value")
		}
	})

	t.Run("capacity-1 cache always replaces on insert", func(t *testing.T) {
		c := mustNew[string, int](t, 1)
		for i, k := range []string{"a", "b", "c", "d"} {
			c.Put(k, i)
			if c.Len() != 1 {
				t.Fatalf("Len should always be 1, got %d", c.Len())
			}
		}
		if !c.Contains("d") {
			t.Fatal("'d' should be the sole entry")
		}
	})

	t.Run("Len never exceeds Cap", func(t *testing.T) {
		const cap = 5
		c := mustNew[int, int](t, cap)
		for i := range 50 {
			c.Put(i, i)
			if c.Len() > cap {
				t.Fatalf("Len %d exceeded Cap %d after Put(%d)", c.Len(), cap, i)
			}
		}
	})
}

// ---- Delete -------------------------------------------------------------

func TestCache_Delete(t *testing.T) {
	t.Run("deleting present key removes it", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Delete("a")
		if c.Len() != 0 {
			t.Fatalf("want Len 0, got %d", c.Len())
		}
		if c.Contains("a") {
			t.Fatal("key should be absent after Delete")
		}
	})

	t.Run("deleting absent key is a no-op", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Delete("nonexistent")
		if c.Len() != 1 {
			t.Fatalf("Len should remain 1, got %d", c.Len())
		}
	})

	t.Run("deleting MRU node preserves remaining order", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3) // c is MRU
		c.Delete("c")

		want := []string{"b", "a"}
		if !slices.Equal(c.Keys(), want) {
			t.Fatalf("want keys %v, got %v", want, c.Keys())
		}
	})

	t.Run("deleting LRU node preserves remaining order", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3) // a is LRU
		c.Delete("a")

		want := []string{"c", "b"}
		if !slices.Equal(c.Keys(), want) {
			t.Fatalf("want keys %v, got %v", want, c.Keys())
		}
	})

	t.Run("deleting middle node preserves remaining order", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Delete("b")

		want := []string{"c", "a"}
		if !slices.Equal(c.Keys(), want) {
			t.Fatalf("want keys %v, got %v", want, c.Keys())
		}
	})

	t.Run("deleting sole entry empties cache", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("x", 7)
		c.Delete("x")
		if c.Len() != 0 {
			t.Fatalf("want empty cache, got Len %d", c.Len())
		}
		if len(c.Keys()) != 0 {
			t.Fatalf("Keys() should be empty, got %v", c.Keys())
		}
	})

	t.Run("delete frees a slot before capacity", func(t *testing.T) {
		// Cap=2, insert a and b, delete a, insert c. b must not be evicted.
		c := mustNew[string, int](t, 2)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Delete("a")
		c.Put("c", 3)

		if !c.Contains("b") {
			t.Fatal("'b' should still be present")
		}
		if c.Len() != 2 {
			t.Fatalf("want Len 2, got %d", c.Len())
		}
	})
}

// ---- Peek ---------------------------------------------------------------

func TestCache_Peek(t *testing.T) {
	t.Run("missing key returns ErrNotFound", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		_, err := c.Peek("absent")
		if !errors.Is(err, lru.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})

	t.Run("returns correct value", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		c.Put("a", 55)
		v, err := c.Peek("a")
		if err != nil || v != 55 {
			t.Fatalf("want 55/nil, got %d/%v", v, err)
		}
	})

	t.Run("does not promote entry", func(t *testing.T) {
		// Insert a b c (a is LRU). Peek(a) must not promote it.
		// Adding d should still evict a.
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Peek("a") //nolint:errcheck
		c.Put("d", 4)

		if c.Contains("a") {
			t.Fatal("'a' should have been evicted; Peek must not change recency")
		}
	})

	t.Run("Get promotes but Peek does not", func(t *testing.T) {
		// Two identical caches: one uses Get, the other Peek.
		// Only the Get cache protects 'a' from eviction.
		setup := func() *lru.Cache[string, int] {
			c := mustNew[string, int](t, 3)
			c.Put("a", 1)
			c.Put("b", 2)
			c.Put("c", 3)
			return c
		}

		cGet := setup()
		cGet.Get("a") //nolint:errcheck
		cGet.Put("d", 4) // evicts b
		if cGet.Contains("b") {
			t.Fatal("Get cache: 'b' should be evicted")
		}
		if !cGet.Contains("a") {
			t.Fatal("Get cache: 'a' should be retained")
		}

		cPeek := setup()
		cPeek.Peek("a") //nolint:errcheck
		cPeek.Put("d", 4) // evicts a
		if cPeek.Contains("a") {
			t.Fatal("Peek cache: 'a' should be evicted")
		}
	})
}

// ---- Contains -----------------------------------------------------------

func TestCache_Contains(t *testing.T) {
	c := mustNew[string, int](t, 3)

	if c.Contains("missing") {
		t.Fatal("Contains should return false on empty cache")
	}

	c.Put("a", 1)
	if !c.Contains("a") {
		t.Fatal("Contains should return true after Put")
	}

	c.Delete("a")
	if c.Contains("a") {
		t.Fatal("Contains should return false after Delete")
	}
}

func TestCache_Contains_NoRecencyChange(t *testing.T) {
	// Contains must not change recency order (same as Peek).
	c := mustNew[string, int](t, 3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3) // a is LRU
	c.Contains("a")
	c.Put("d", 4) // a should still be evicted

	if c.Contains("a") {
		t.Fatal("Contains must not promote; 'a' should have been evicted")
	}
}

// ---- Keys ---------------------------------------------------------------

func TestCache_Keys(t *testing.T) {
	t.Run("empty cache returns empty slice", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		if keys := c.Keys(); len(keys) != 0 {
			t.Fatalf("want empty slice, got %v", keys)
		}
	})

	t.Run("insertion order: most recent first", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		want := []string{"c", "b", "a"}
		if !slices.Equal(c.Keys(), want) {
			t.Fatalf("want %v, got %v", want, c.Keys())
		}
	})

	t.Run("Get reorders keys", func(t *testing.T) {
		c := mustNew[string, int](t, 4)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Get("a") //nolint:errcheck
		want := []string{"a", "c", "b"}
		if !slices.Equal(c.Keys(), want) {
			t.Fatalf("want %v, got %v", want, c.Keys())
		}
	})

	t.Run("length equals Len()", func(t *testing.T) {
		c := mustNew[string, int](t, 5)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		if len(c.Keys()) != c.Len() {
			t.Fatalf("len(Keys()) %d != Len() %d", len(c.Keys()), c.Len())
		}
	})

	t.Run("returns snapshot independent of later mutations", func(t *testing.T) {
		c := mustNew[string, int](t, 3)
		c.Put("a", 1)
		c.Put("b", 2)
		snapshot := c.Keys()
		c.Put("c", 3)
		c.Delete("a")
		if len(snapshot) != 2 {
			t.Fatalf("snapshot should not be affected by later mutations, got len %d", len(snapshot))
		}
	})
}

// ---- Eviction sequences -------------------------------------------------

func TestCache_Eviction(t *testing.T) {
	type step struct {
		op  string // "put", "get", "del"
		key string
		val int
	}
	type check struct {
		key    string
		exists bool
	}
	cases := []struct {
		name     string
		cap      int
		steps    []step
		wantKeys []string
		checks   []check
	}{
		{
			name: "FIFO when no gets",
			cap:  3,
			steps: []step{
				{"put", "a", 1},
				{"put", "b", 2},
				{"put", "c", 3},
				{"put", "d", 4},
				{"put", "e", 5},
			},
			wantKeys: []string{"e", "d", "c"},
			checks: []check{
				{"a", false},
				{"b", false},
				{"c", true},
				{"d", true},
				{"e", true},
			},
		},
		{
			name: "Get shields entry from eviction",
			cap:  3,
			steps: []step{
				{"put", "a", 1},
				{"put", "b", 2},
				{"put", "c", 3},
				{"get", "a", 0}, // promotes a; b becomes LRU
				{"put", "d", 4}, // evicts b
			},
			wantKeys: []string{"d", "a", "c"},
			checks: []check{
				{"b", false},
				{"a", true},
			},
		},
		{
			// cap=2: after deleting "a", the slot is freed so "c" can be
			// inserted without eviction. The next insert ("d") then evicts
			// "b" (LRU), not "c".
			name: "delete frees a slot and defers eviction",
			cap:  2,
			steps: []step{
				{"put", "a", 1},
				{"put", "b", 2},
				{"del", "a", 0},
				{"put", "c", 3}, // fills freed slot; no eviction
				{"put", "d", 4}, // now at cap; evicts b (LRU)
			},
			wantKeys: []string{"d", "c"},
			checks: []check{
				{"a", false},
				{"b", false},
				{"c", true},
				{"d", true},
			},
		},
		{
			name: "repeated access keeps entry alive",
			cap:  2,
			steps: []step{
				{"put", "a", 1},
				{"put", "b", 2},
				{"get", "a", 0},
				{"put", "c", 3}, // evicts b
				{"get", "a", 0},
				{"put", "d", 4}, // evicts c
			},
			wantKeys: []string{"d", "a"},
			checks: []check{
				{"a", true},
				{"b", false},
				{"c", false},
				{"d", true},
			},
		},
		{
			name: "put-update keeps entry alive",
			cap:  2,
			steps: []step{
				{"put", "a", 1},
				{"put", "b", 2},
				{"put", "a", 10}, // re-insert a → MRU; b becomes LRU
				{"put", "c", 3},  // evicts b
			},
			wantKeys: []string{"c", "a"},
			checks: []check{
				{"a", true},
				{"b", false},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mustNew[string, int](t, tc.cap)
			for _, s := range tc.steps {
				switch s.op {
				case "put":
					c.Put(s.key, s.val)
				case "get":
					c.Get(s.key) //nolint:errcheck
				case "del":
					c.Delete(s.key)
				}
			}
			if !slices.Equal(c.Keys(), tc.wantKeys) {
				t.Fatalf("keys: want %v, got %v", tc.wantKeys, c.Keys())
			}
			for _, ch := range tc.checks {
				if got := c.Contains(ch.key); got != ch.exists {
					t.Fatalf("Contains(%q): want %v, got %v", ch.key, ch.exists, got)
				}
			}
		})
	}
}

// ---- Large sequential eviction ------------------------------------------

func TestCache_LargeEviction(t *testing.T) {
	const (
		cap   = 10
		total = 100
	)
	c := mustNew[int, int](t, cap)
	for i := range total {
		c.Put(i, i*2)
	}

	if c.Len() != cap {
		t.Fatalf("want Len %d, got %d", cap, c.Len())
	}
	for i := range total - cap {
		if c.Contains(i) {
			t.Fatalf("key %d should have been evicted", i)
		}
	}
	for i := total - cap; i < total; i++ {
		v, err := c.Peek(i)
		if err != nil {
			t.Fatalf("key %d should be present: %v", i, err)
		}
		if v != i*2 {
			t.Fatalf("key %d: want value %d, got %d", i, i*2, v)
		}
	}
}

// ---- SyncCache ----------------------------------------------------------

func TestSyncCache_New(t *testing.T) {
	t.Run("rejects non-positive capacity", func(t *testing.T) {
		_, err := lru.NewSync[string, int](0)
		if !errors.Is(err, lru.ErrInvalidCapacity) {
			t.Fatalf("want ErrInvalidCapacity, got %v", err)
		}
	})

	t.Run("accepts positive capacity", func(t *testing.T) {
		sc, err := lru.NewSync[string, int](4)
		if err != nil {
			t.Fatal(err)
		}
		if sc.Cap() != 4 {
			t.Fatalf("want Cap 4, got %d", sc.Cap())
		}
		if sc.Len() != 0 {
			t.Fatalf("want Len 0, got %d", sc.Len())
		}
	})
}

func TestSyncCache_API(t *testing.T) {
	sc, _ := lru.NewSync[string, int](3)
	sc.Put("a", 1)
	sc.Put("b", 2)
	sc.Put("c", 3)

	if v, err := sc.Get("a"); err != nil || v != 1 {
		t.Fatalf("Get: want 1/nil, got %d/%v", v, err)
	}
	if v, err := sc.Peek("b"); err != nil || v != 2 {
		t.Fatalf("Peek: want 2/nil, got %d/%v", v, err)
	}
	if !sc.Contains("c") {
		t.Fatal("Contains('c') should be true")
	}

	sc.Delete("c")
	if sc.Contains("c") {
		t.Fatal("Contains('c') should be false after Delete")
	}
	if sc.Len() != 2 {
		t.Fatalf("want Len 2, got %d", sc.Len())
	}

	keys := sc.Keys()
	// Get("a") promoted "a"; "b" is LRU.
	want := []string{"a", "b"}
	if !slices.Equal(keys, want) {
		t.Fatalf("Keys: want %v, got %v", want, keys)
	}
}

func TestSyncCache_Concurrent(t *testing.T) {
	const (
		goroutines = 50
		ops        = 200
		capacity   = 64
	)
	sc, err := lru.NewSync[int, int](capacity)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := range goroutines {
		go func() {
			defer wg.Done()
			for i := range ops {
				key := (g*ops + i) % (capacity * 2)
				sc.Put(key, key*2)
				sc.Get(key)      //nolint:errcheck
				sc.Peek(key)     //nolint:errcheck
				sc.Contains(key) //nolint:errcheck
				if i%10 == 0 {
					sc.Delete(key)
				}
			}
		}()
	}
	wg.Wait()

	if sc.Len() > capacity {
		t.Fatalf("Len %d exceeds Cap %d", sc.Len(), capacity)
	}
}

// ---- helpers ------------------------------------------------------------

func mustNew[K comparable, V any](t *testing.T, cap int) *lru.Cache[K, V] {
	t.Helper()
	c, err := lru.New[K, V](cap)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
