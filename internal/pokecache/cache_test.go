package pokecache

import (
	"bytes"
	"testing"
)

// should initialize a cache object and return a pointer to it
// cache should be a map[string]
// requirements:
//.   created_at
//.   val
//.   mutex

func TestNewCache(t *testing.T) {
	cache := NewCache()

	if cache == nil {
		t.Errorf("expected cache to exist. got nil")
	}

	if cache.entries == nil {
		t.Errorf("expected entries to be initialized. got nil")
	}
}

func TestSetAndGet(t *testing.T) {
	cases := []struct {
		key string
		val []byte
		expected cacheEntry
	} {
		{ 
			key: "first_key",
			val: []byte("cache value 1"),
			expected: cacheEntry{val: []byte("cache value 1")},
		},
	}

	for _, c := range(cases) {
		cache := NewCache()

		cache.Add(c.key, c.val)

		entry := cache.Get(c.key)

		if entry == nil {
			t.Fatalf("expected entry to exist. got nil")
		} 
		
		if !bytes.Equal(entry.val, c.expected.val) {
			t.Errorf("expected entry to have val %v, got: %v", c.expected.val, entry.val)
		}
	}
}

func TestInvalidKey(t *testing.T) {
	cases := []struct {
		key string
	}{
		{ key: "invalid" },
	}

	for _, c := range(cases) {
		cache := NewCache()
		entry := cache.Get(c.key)

		if entry != nil {
			t.Errorf("expected entry to be nil for invalid key. got: %v", entry)
		}
	}
}
