package griddata

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSeriesCacheDeduplicatesInFlightAndSkipsFailedLoads(t *testing.T) {
	cache := NewSeriesCache[string]()
	var calls atomic.Int32
	gate := make(chan struct{})

	var wg sync.WaitGroup
	results := make([]string, 8)
	errs := make([]error, 8)
	for i := range results {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = cache.GetOrLoad("2953533", func() (string, error) {
				calls.Add(1)
				<-gate
				return "loaded", nil
			})
		}(i)
	}
	time.Sleep(10 * time.Millisecond)
	close(gate)
	wg.Wait()

	if calls.Load() != 1 {
		t.Fatalf("expected 1 loader call across concurrent callers, got %d", calls.Load())
	}
	for i := range results {
		if errs[i] != nil || results[i] != "loaded" {
			t.Fatalf("caller %d got (%q, %v)", i, results[i], errs[i])
		}
	}
	if cache.Len() != 1 {
		t.Fatalf("expected 1 cached entry, got %d", cache.Len())
	}

	// Failed load must not be cached.
	_, err := cache.GetOrLoad("bad", func() (string, error) {
		return "", errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error from failing loader")
	}
	if cache.Len() != 1 {
		t.Fatalf("failed load poisoned cache: len=%d", cache.Len())
	}
}
