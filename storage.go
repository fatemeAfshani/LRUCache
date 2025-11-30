package main

import "fmt"

type Entity struct {
	value string
	prev  *Entity
	next  *Entity
}

type Cache struct {
	store map[string]*Entity
	last  *Entity
}

func newCache(capacity int) *Cache {
	c := Cache{
		store: make(map[string]*Entity, capacity),
	}
	return &c
}

func (c *Cache) add(key string, value string) {
	currentValue, exists := c.store[key]
	if exists {
		currentValue.prev.next = currentValue.next
		currentValue.next.prev = currentValue.prev
	}
	entity := Entity{
		value: value,
		prev:  c.last,
		next:  nil,
	}
	c.store[key] = &entity
	c.last = &entity

}

func (c *Cache) get(key string) (string, error) {
	currentValue, exists := c.store[key]
	if !exists {
		return "", fmt.Errorf("key not found")
	}
	currentValue.prev.next = currentValue.next
	currentValue.next.prev = currentValue.prev

	entity := Entity{
		value: currentValue.value,
		prev:  c.last,
		next:  nil,
	}
	c.store[key] = &entity
	c.last = &entity

	return entity.value, nil
}

func (c *Cache) delete(key string) error {
	currentValue, exists := c.store[key]
	if !exists {
		return fmt.Errorf("key not found")
	}
	currentValue.prev.next = currentValue.next
	currentValue.next.prev = currentValue.prev

	c.store[key] = nil
	return nil
}
