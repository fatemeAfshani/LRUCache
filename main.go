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
	"strings"
)

func main() {
	cache := newCache(10)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Simple CLI. Type 'exit' to quit.")

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		clean := strings.TrimSpace(input)
		parts := strings.Fields(clean)

		if len(parts) == 0 {
			fmt.Println("please enter a command.")
		}

		command := parts[0]

		switch command {
		case "exit":
			fmt.Println("Goodbye.")
			return

		case "get":
			if len(parts) != 2 {
				fmt.Println("command usage: get <key>")
			}
			value, err := cache.get(parts[1])
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Printf("key: %v , value: %s\n", command[1], value)
			}

		case "set":
			if len(parts) != 3 {
				fmt.Println("command usage: set <key> <value>")
			}

			cache.add(parts[1], parts[2])
			fmt.Printf("key: %v was added successfully\n", parts[1])

		case "delete":
			if len(parts) != 2 {
				fmt.Println("command usage: delete <key>")
			}

			err := cache.delete(string(command[1]))
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Printf("key: %v was removed successfully\n", parts[1])
			}

		default:
			fmt.Println("Unknown command.")
		}
	}

}
