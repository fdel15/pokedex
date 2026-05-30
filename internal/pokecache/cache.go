package pokecache

type Cache struct{
	entries map[string]cacheEntry
}

type cacheEntry struct {
	val []byte
}

func NewCache() *Cache {
	return &Cache {
		entries: make(map[string]cacheEntry),
	}
}

func (pc *Cache) Add(key string, val []byte) {
	pc.entries[key] = cacheEntry{val: val}
}

func (pc *Cache) Get(key string) *cacheEntry {
	entry, ok := pc.entries[key]

	if !ok {
		return nil
	}

	return &entry
}