package pokecache

type PokeCache struct{
	entries map[string]cacheEntry
}

type cacheEntry struct {
	val []byte
}

func NewCache() *PokeCache {
	return &PokeCache {
		entries: make(map[string]cacheEntry),
	}
}

func (pc *PokeCache) Add(key string, val []byte) {
	pc.entries[key] = cacheEntry{val: val}
}

func (pc *PokeCache) Get(key string) *cacheEntry {
	entry, ok := pc.entries[key]

	if !ok {
		return nil
	}

	return &entry
}