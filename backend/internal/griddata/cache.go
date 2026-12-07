package griddata

import "sync"

type inflightCall[T any] struct {
	done chan struct{}
	val  T
	err  error
}

// SeriesCache provides a strictly in-memory cache with per-key in-flight deduplication.
// Failed loads are never cached so subsequent callers can retry cleanly.
type SeriesCache[T any] struct {
	mu       sync.Mutex
	items    map[string]T
	inflight map[string]*inflightCall[T]
}

// NewSeriesCache constructs an empty in-memory SeriesCache.
func NewSeriesCache[T any]() *SeriesCache[T] {
	return &SeriesCache[T]{
		items:    map[string]T{},
		inflight: map[string]*inflightCall[T]{},
	}
}

// GetOrLoad returns a cached value for key or invokes loader once across concurrent callers.
func (c *SeriesCache[T]) GetOrLoad(key string, loader func() (T, error)) (T, error) {
	c.mu.Lock()
	if val, ok := c.items[key]; ok {
		c.mu.Unlock()
		return val, nil
	}
	if call, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-call.done
		return call.val, call.err
	}
	call := &inflightCall[T]{done: make(chan struct{})}
	c.inflight[key] = call
	c.mu.Unlock()

	val, err := loader()

	c.mu.Lock()
	if err == nil {
		c.items[key] = val
	}
	delete(c.inflight, key)
	call.val = val
	call.err = err
	close(call.done)
	c.mu.Unlock()

	return val, err
}

// Len returns the number of successfully cached entries.
func (c *SeriesCache[T]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}
