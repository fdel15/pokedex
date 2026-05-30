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

func NewCache() *Cache {
	return &Cache {
		entries: make(map[string]cacheEntry),
		clock: cacheClock{},
	}
}

func (pc *Cache) Add(key string, val []byte) {
	now := pc.clock.Now()

	pc.entries[key] = cacheEntry{val: val, createdAt: now}
}

func (pc *Cache) Get(key string) (*cacheEntry, bool) {
	entry, ok := pc.entries[key]

	if !ok {
		return nil, false
	}

	return &entry, true
}