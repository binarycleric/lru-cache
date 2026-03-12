package lru_test

import (
	"testing"

	lru "github.com/binarycleric/lru-cache"
)

// benchCap is the cache capacity used in all benchmarks.
const benchCap = 1024

// ---- Cache benchmarks ---------------------------------------------------

// BenchmarkCache_Put_NoEviction measures Put when the cache has spare capacity.
func BenchmarkCache_Put_NoEviction(b *testing.B) {
	c, _ := lru.New[int, int](b.N + 1)
	b.ResetTimer()
	for i := range b.N {
		c.Put(i, i)
	}
}

// BenchmarkCache_Put_WithEviction measures Put when every insert triggers an
// eviction (keys cycle through 2× capacity).
func BenchmarkCache_Put_WithEviction(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	b.ResetTimer()
	for i := range b.N {
		c.Put(i%(benchCap*2), i)
	}
}

// BenchmarkCache_Put_Update measures Put when every call updates an existing
// key (no insertions, no evictions).
func BenchmarkCache_Put_Update(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := range b.N {
		c.Put(i%benchCap, i)
	}
}

// BenchmarkCache_Get_Hit measures Get when the key is always present.
func BenchmarkCache_Get_Hit(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := range b.N {
		c.Get(i % benchCap) //nolint:errcheck
	}
}

// BenchmarkCache_Get_Miss measures Get when the key is never present.
func BenchmarkCache_Get_Miss(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	b.ResetTimer()
	for i := range b.N {
		c.Get(i % benchCap) //nolint:errcheck
	}
}

// BenchmarkCache_Peek_Hit measures Peek when the key is always present.
func BenchmarkCache_Peek_Hit(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := range b.N {
		c.Peek(i % benchCap) //nolint:errcheck
	}
}

// BenchmarkCache_Contains_Hit measures Contains when the key is always present.
func BenchmarkCache_Contains_Hit(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := range b.N {
		c.Contains(i % benchCap)
	}
}

// BenchmarkCache_Delete measures alternating Put/Delete on the same key.
func BenchmarkCache_Delete(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	b.ResetTimer()
	for i := range b.N {
		key := i % benchCap
		c.Put(key, i)
		c.Delete(key)
	}
}

// BenchmarkCache_Keys measures the cost of enumerating all keys.
func BenchmarkCache_Keys(b *testing.B) {
	c, _ := lru.New[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	for range b.N {
		_ = c.Keys()
	}
}

// ---- SyncCache parallel benchmarks -------------------------------------

// BenchmarkSyncCache_Put_Parallel measures concurrent Put throughput.
func BenchmarkSyncCache_Put_Parallel(b *testing.B) {
	c, _ := lru.NewSync[int, int](benchCap)
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Put(i%benchCap, i)
			i++
		}
	})
}

// BenchmarkSyncCache_Get_Parallel measures concurrent Get throughput on a
// fully-populated cache (all hits).
func BenchmarkSyncCache_Get_Parallel(b *testing.B) {
	c, _ := lru.NewSync[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Get(i % benchCap) //nolint:errcheck
			i++
		}
	})
}

// BenchmarkSyncCache_Peek_Parallel measures concurrent Peek throughput.
// Because Peek does not mutate recency order it is expected to contend less
// on the mutex than Get under some future read-write lock implementation.
func BenchmarkSyncCache_Peek_Parallel(b *testing.B) {
	c, _ := lru.NewSync[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Peek(i % benchCap) //nolint:errcheck
			i++
		}
	})
}

// BenchmarkSyncCache_Mixed_Parallel simulates a realistic workload of
// concurrent reads (80 %) and writes (20 %).
func BenchmarkSyncCache_Mixed_Parallel(b *testing.B) {
	c, _ := lru.NewSync[int, int](benchCap)
	for i := range benchCap {
		c.Put(i, i)
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := i % benchCap
			if i%5 == 0 {
				c.Put(key, i)
			} else {
				c.Get(key) //nolint:errcheck
			}
			i++
		}
	})
}
