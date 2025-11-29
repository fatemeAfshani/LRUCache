package main

//
//📌 Requirements
//✔ 1. Capacity-based cache
//
//Fixed size: when full, evict least recently used.
//
//✔ 2. O(1) operations
//
//Get(key) → returns value + moves item to front
//
//Put(key, value) → inserts or updates + moves to front
//
//Delete(key) → remove item
//
//To get O(1), you must use:
//
//map for key → node
//
//doubly linked list for ordering
//
//✔ 3. Thread safe
//
//Use a mutex (sync.Mutex) or sync.RWMutex
//
//✔ 4. Optional TTL (bonus)
//✔ 5. Optional metrics (Prometheus)
//
//hits
//
//misses
//
//evictions
//
//✔ 6. Write unit tests
//
//Test:
//
//eviction
//
//updating existing key
//
//concurrency
//
//ordering
//
//boundary conditions

import (
	"bufio"
	"fmt"
	"os"
)

type Entity struct {
	value string
	prev  *Entity
	next  *Entity
}

type Cache struct {
	store map[string]*Entity
	last  *Entity
	first *Entity
}

func newCache(capacity int) *Cache {
	c := Cache{
		store: make(map[string]*Entity, capacity),
	}
	return &c
}

func (c *Cache) add(value string) {

}

func main() {
	cache := newCache(10)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Simple CLI. Type 'exit' to quit.")

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		runes := []rune(input)

		command := string(runes[0])

		switch command {
		case "exit":
			fmt.Println("Goodbye.")
			return

		case "get":

		case "set":
			cache.add(string(command[1]))

		default:
			fmt.Println("Unknown command.")
		}
	}

}
