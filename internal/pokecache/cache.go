package pokecache

import "time"

type Cache struct{
	entries map[string]cacheEntry
	clock Clock
}

type Clock interface {
	Now() time.Time
}

type cacheEntry struct {
	val []byte
	createdAt time.Time
}

type cacheClock struct{}

func (c cacheClock) Now() time.Time {
	return time.Now()
}

func NewCache(interval ...time.Duration) *Cache {
	cache := Cache{
		entries: make(map[string]cacheEntry),
		clock: cacheClock{},
	}
	if len(interval) > 0 {
		go cache.reapLoop(interval[0])
	}
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	now := c.clock.Now()

	c.entries[key] = cacheEntry{val: val, createdAt: now}
}

func (c *Cache) Get(key string) (*cacheEntry, bool) {
	entry, ok := c.entries[key]

	if !ok {
		return nil, false
	}

	return &entry, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		<-ticker.C
		for key, entry := range(c.entries){
			if time.Since(entry.createdAt) > interval {
				delete(c.entries, key)
			}
		}
	}
}
