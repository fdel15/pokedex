package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entries map[string]cacheEntry
	clock   Clock
	mu      sync.RWMutex
}

type Clock interface {
	Now() time.Time
}

type cacheEntry struct {
	val       []byte
	createdAt time.Time
}

type cacheClock struct{}

func (c cacheClock) Now() time.Time {
	return time.Now()
}

func NewCache(interval ...time.Duration) *Cache {
	cache := Cache{
		entries: make(map[string]cacheEntry),
		clock:   cacheClock{},
	}
	if len(interval) > 0 {
		go cache.reapLoop(interval[0])
	}
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.clock.Now()

	c.entries[key] = cacheEntry{val: val, createdAt: now}
}

func (c *Cache) Get(key string) (*cacheEntry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[key]

	if !ok {
		return nil, false
	}

	return &entry, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	defer c.mu.Unlock()
	for {
		<-ticker.C
		c.mu.Lock()
		for key, entry := range c.entries {
			if time.Since(entry.createdAt) > interval {
				delete(c.entries, key)
			}
		}
		c.mu.Unlock()
	}
}
