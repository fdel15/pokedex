package pokecache

import (
	"bytes"
	"testing"
	"time"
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

	if cache.clock == nil {
		t.Errorf("expected clock to be initialized and not nil")
	}
}

func TestSetAndGet(t *testing.T) {
	cases := []struct {
		key      string
		val      []byte
		expected cacheEntry
	}{
		{
			key:      "first_key",
			val:      []byte("cache value 1"),
			expected: cacheEntry{val: []byte("cache value 1")},
		},
	}

	for _, c := range cases {
		cache := NewCache()

		cache.Add(c.key, c.val)

		entry, ok := cache.Get(c.key)

		if !ok {
			t.Errorf("expected ok to be true")
		}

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
		{key: "invalid"},
	}

	for _, c := range cases {
		cache := NewCache()
		entry, ok := cache.Get(c.key)

		if ok {
			t.Errorf("expected ok to be false")
		}

		if entry != nil {
			t.Errorf("expected entry to be nil for invalid key. got: %v", entry)
		}
	}
}

type testClock struct {
	t time.Time
}

func (f testClock) Now() time.Time {
	return f.t
}
func TestCreatedAt(t *testing.T) {
	cases := []struct {
		key      string
		val      []byte
		expected time.Time
	}{
		{key: "testKey", val: []byte("test value"), expected: time.Now()},
	}

	for _, c := range cases {
		cache := NewCache()
		cacheClock := testClock{t: c.expected}
		cache.clock = cacheClock

		cache.Add(c.key, c.val)
		entry, ok := cache.Get(c.key)

		// make sure entry is not nil
		if entry == nil || !ok {
			t.Fatalf("expected cache entry to exist for key %s", c.key)
		}

		// test createdAt matches the stubbed testTime
		if entry.createdAt != c.expected {
			t.Errorf("incorrect createdAt. expected %v, got: %v", c.expected, entry.createdAt)
		}
	}
}

func TestReapLoop(t *testing.T) {
	cache := NewCache(50 * time.Millisecond)

	cache.Add("deleteMe", []byte("Please"))
	time.Sleep(60 * time.Millisecond)

	_, found := cache.Get("deleteMe")

	if found {
		t.Errorf("expected entry to be deleted")
	}
}
