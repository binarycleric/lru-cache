package lru_test

import (
	"errors"
	"fmt"

	lru "github.com/binarycleric/lru-cache"
)

// Demonstrate basic cache usage: insertion, retrieval, and eviction.
func Example() {
	c, _ := lru.New[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)

	if v, err := c.Get("a"); err == nil {
		fmt.Println("a:", v)
	}

	// Get("a") promoted "a" to MRU. Order is now: a c b (b is LRU).
	// Adding "d" evicts "b".
	c.Put("d", 4)

	fmt.Println("contains b:", c.Contains("b"))
	fmt.Println("keys:", c.Keys())
	// Output:
	// a: 1
	// contains b: false
	// keys: [d a c]
}

func ExampleCache_Get() {
	c, _ := lru.New[string, int](2)
	c.Put("x", 10)

	v, err := c.Get("x")
	fmt.Println(v, err)

	_, err = c.Get("missing")
	fmt.Println(errors.Is(err, lru.ErrNotFound))
	// Output:
	// 10 <nil>
	// true
}

func ExampleCache_Peek() {
	c, _ := lru.New[string, int](2)
	c.Put("x", 10)
	c.Put("y", 20)

	// Peek does not promote "x", so it remains the LRU entry.
	v, _ := c.Peek("x")
	fmt.Println("peek x:", v)

	// Adding "z" evicts "x" (still LRU after Peek).
	c.Put("z", 30)
	fmt.Println("contains x:", c.Contains("x"))
	// Output:
	// peek x: 10
	// contains x: false
}

func ExampleCache_Put() {
	c, _ := lru.New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)

	// Updating an existing key does not grow the cache.
	c.Put("a", 99)
	fmt.Println("len:", c.Len())

	v, _ := c.Get("a")
	fmt.Println("a:", v)
	// Output:
	// len: 2
	// a: 99
}

func ExampleCache_Delete() {
	c, _ := lru.New[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Delete("a")

	fmt.Println("len:", c.Len())
	_, err := c.Get("a")
	fmt.Println("get a err:", errors.Is(err, lru.ErrNotFound))
	// Output:
	// len: 1
	// get a err: true
}

func ExampleCache_Contains() {
	c, _ := lru.New[string, int](2)
	c.Put("a", 1)

	fmt.Println(c.Contains("a"))
	fmt.Println(c.Contains("b"))
	// Output:
	// true
	// false
}

func ExampleCache_Keys() {
	c, _ := lru.New[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	c.Get("a") //nolint:errcheck

	// "a" was most recently accessed, so it appears first.
	fmt.Println(c.Keys())
	// Output:
	// [a c b]
}

func ExampleNewSync() {
	sc, _ := lru.NewSync[int, string](2)
	sc.Put(1, "one")
	sc.Put(2, "two")

	v, _ := sc.Get(1)
	fmt.Println(v)
	// Output:
	// one
}
