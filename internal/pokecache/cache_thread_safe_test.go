//go:build race

// To run thread safe tests you need to pass the -race flag
// ex: go test ./internal/pokecache -race
package pokecache

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestThreadSafe(t *testing.T) {
	const n = 100000
	const concurrentRoutines = 4
	var count atomic.Int64

	cache := NewCache(5000 * time.Millisecond)

	var wg sync.WaitGroup
	wg.Add(concurrentRoutines) // expecting 4 goroutines to complete

	for i := 0; i < concurrentRoutines; i++ {
		go func() {
			for j := 0; j < n; j++ {
				cache.Add("key", []byte("value"))
				count.Add(1)
			}
			wg.Done()
		}()
	}

	wg.Wait()

	// If mutex works, count should be exactly n * concurrentRoutines
	// Without mutex, count could be less (lost updates in atomic)
	expected := int64(n * concurrentRoutines)
	actual := count.Load()
	if actual != expected {
		t.Errorf("expected count %d, got %d", expected, actual)
	}
}
