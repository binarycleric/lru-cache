# lru

A generic, fixed-capacity **Least Recently Used (LRU)** cache for Go.

All primary operations run in **O(1)** time. A thread-safe variant is included.

---

## Data structure

The cache pairs a **hash map** with a **doubly-linked list**:

- The map provides O(1) key lookup and stores a direct pointer to each entry's
  list node, so any node can be unlinked or promoted without scanning.
- The linked list records recency order between two sentinel nodes —
  `head.next` is the most recently used entry; `tail.prev` is the least.

```
head ↔ [most recent] ↔ … ↔ [least recent] ↔ tail
```

When the cache is full a `Put` unlinks the tail's predecessor in O(1) and
inserts the new node immediately after the head — also O(1).

### Complexity

| Operation            | Time  | Notes                              |
|----------------------|-------|------------------------------------|
| `Get(key)`           | O(1)  | Map lookup + list splice           |
| `Put(key, value)`    | O(1)  | Map insert + list prepend (+ O(1) eviction if at capacity) |
| `Delete(key)`        | O(1)  | Map delete + list unlink           |
| `Peek(key)`          | O(1)  | Map lookup only — no list change   |
| `Contains(key)`      | O(1)  | Map lookup only                    |
| `Len()` / `Cap()`    | O(1)  |                                    |
| `Keys()`             | O(n)  | Traverses the full list            |

---

## Installation

```bash
go get github.com/binarycleric/lru-cache
```

---

## Usage

### Single-goroutine cache

```go
import lru "github.com/binarycleric/lru-cache"

c, err := lru.New[string, []byte](128)
if err != nil {
    log.Fatal(err)
}

c.Put("hello", []byte("world"))

val, err := c.Get("hello")
if errors.Is(err, lru.ErrNotFound) {
    // cache miss
}
```

### Thread-safe cache

```go
sc, err := lru.NewSync[string, []byte](128)
if err != nil {
    log.Fatal(err)
}

// Safe to call from multiple goroutines concurrently.
sc.Put("hello", []byte("world"))
val, err := sc.Get("hello")
```

### Peek without changing recency

```go
// Peek returns a value without marking the entry as recently used,
// so it remains eligible for eviction.
val, err := c.Peek("key")
```

---

## API

### Constructors

| Function | Description |
|----------|-------------|
| `New[K, V](capacity int) (*Cache[K, V], error)` | Non-thread-safe cache |
| `NewSync[K, V](capacity int) (*SyncCache[K, V], error)` | Thread-safe cache |

Both return `ErrInvalidCapacity` when `capacity < 1`.

### `Cache[K, V]` methods

| Method | Description |
|--------|-------------|
| `Get(key K) (V, error)` | Return value; promote to MRU. Returns `ErrNotFound` on miss. |
| `Peek(key K) (V, error)` | Return value without changing recency. Returns `ErrNotFound` on miss. |
| `Put(key K, value V)` | Insert or update; promote to MRU. Evicts LRU when at capacity. |
| `Delete(key K)` | Remove entry. No-op if absent. |
| `Contains(key K) bool` | Report presence without changing recency. |
| `Keys() []K` | Snapshot of all keys, MRU → LRU. |
| `Len() int` | Current number of entries. |
| `Cap() int` | Maximum capacity. |

`SyncCache[K, V]` exposes the same methods behind a mutex.

### Sentinel errors

| Error | Returned by |
|-------|-------------|
| `ErrNotFound` | `Get`, `Peek` on a missing key |
| `ErrInvalidCapacity` | `New`, `NewSync` with `capacity < 1` |

---

## Running tests

```bash
# Unit tests + race detector
go test -race ./...

# With verbose output
go test -race -v ./...

# Fuzz tests (runs until interrupted)
go test -fuzz=FuzzCache_Invariants ./...
```

---

## Benchmarks

Run all benchmarks:

```bash
go test -bench=. -benchtime=5s -benchmem ./...
```

Example results on Apple M4 Pro (arm64):

```
BenchmarkCache_Put_NoEviction-14         16874056     132.5 ns/op    32 B/op   1 allocs/op
BenchmarkCache_Put_WithEviction-14       29963481      37.4 ns/op    32 B/op   1 allocs/op
BenchmarkCache_Put_Update-14             90597661      13.3 ns/op     0 B/op   0 allocs/op
BenchmarkCache_Get_Hit-14               132702883       8.9 ns/op     0 B/op   0 allocs/op
BenchmarkCache_Get_Miss-14              734619477       1.6 ns/op     0 B/op   0 allocs/op
BenchmarkCache_Peek_Hit-14              349659603       3.5 ns/op     0 B/op   0 allocs/op
BenchmarkCache_Contains_Hit-14          347402826       3.4 ns/op     0 B/op   0 allocs/op
BenchmarkCache_Delete-14                 31692476      37.4 ns/op    32 B/op   1 allocs/op
BenchmarkSyncCache_Put_Parallel-14        8977720     134.2 ns/op     0 B/op   0 allocs/op
BenchmarkSyncCache_Get_Parallel-14        9288212     129.9 ns/op     0 B/op   0 allocs/op
BenchmarkSyncCache_Peek_Parallel-14      10112344     113.5 ns/op     0 B/op   0 allocs/op
BenchmarkSyncCache_Mixed_Parallel-14      9322378     128.4 ns/op     0 B/op   0 allocs/op
```

Key observations:

- **Get hit** and **Peek** allocate nothing — pure pointer chasing.
- **Put (update)** allocates nothing — the existing node is updated in place.
- **Put (insert)** allocates exactly one node (32 bytes) regardless of whether
  an eviction occurs.
- `SyncCache` parallel throughput is dominated by mutex contention, not the
  cache operations themselves.

---

## File layout

```
lru-cache/
├── doc.go          # Package-level documentation
├── lru.go          # Cache[K, V] — non-thread-safe implementation
├── sync.go         # SyncCache[K, V] — mutex-wrapped thread-safe variant
├── lru_test.go     # Unit tests (table-driven)
├── example_test.go # Runnable godoc examples
├── bench_test.go   # Performance benchmarks
└── fuzz_test.go    # Fuzz tests
```
