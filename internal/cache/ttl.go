// SPDX-License-Identifier: AGPL-3.0-only

package cache

import (
	"sync"
	"time"
)

type entry[T any] struct {
	value     T
	expiresAt time.Time
}

// TTL is a small concurrency-safe in-memory TTL cache.
type TTL[T any] struct {
	mu    sync.RWMutex
	items map[string]entry[T]
}

// NewTTL creates an empty TTL cache.
func NewTTL[T any]() *TTL[T] {
	return &TTL[T]{items: make(map[string]entry[T])}
}

// Get returns a cached value when it is still valid.
func (c *TTL[T]) Get(key string) (T, bool) {
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()
	var zero T
	if !ok {
		return zero, false
	}
	if time.Now().After(item.expiresAt) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return zero, false
	}
	return item.value, true
}

// Set stores a value with the given TTL.
func (c *TTL[T]) Set(key string, value T, ttl time.Duration) {
	c.mu.Lock()
	c.items[key] = entry[T]{value: value, expiresAt: time.Now().Add(ttl)}
	c.mu.Unlock()
}
