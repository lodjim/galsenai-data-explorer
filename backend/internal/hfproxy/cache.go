package hfproxy

import (
	"container/list"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

// CacheStatus reports how a value was obtained, for logs.
type CacheStatus string

// Cache statuses.
const (
	CacheHit    CacheStatus = "hit"
	CacheMiss   CacheStatus = "miss"
	CacheShared CacheStatus = "shared" // waited on an identical in-flight request
)

// ttlCache is a bounded LRU with per-entry expiry, plus singleflight so that
// concurrent identical misses make a single upstream request.
type ttlCache struct {
	mu      sync.Mutex
	max     int
	order   *list.List // front = most recently used
	entries map[string]*list.Element
	group   singleflight.Group
	now     func() time.Time

	hits   atomic.Int64
	misses atomic.Int64
}

type cacheItem struct {
	key     string
	value   any
	expires time.Time
}

func newTTLCache(maxEntries int, now func() time.Time) *ttlCache {
	if maxEntries < 1 {
		maxEntries = 1
	}
	return &ttlCache{
		max:     maxEntries,
		order:   list.New(),
		entries: make(map[string]*list.Element, maxEntries),
		now:     now,
	}
}

func (c *ttlCache) get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	element, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	item := element.Value.(*cacheItem)
	if !c.now().Before(item.expires) {
		c.order.Remove(element)
		delete(c.entries, key)
		return nil, false
	}
	c.order.MoveToFront(element)
	return item.value, true
}

func (c *ttlCache) put(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	expires := c.now().Add(ttl)
	if element, ok := c.entries[key]; ok {
		item := element.Value.(*cacheItem)
		item.value, item.expires = value, expires
		c.order.MoveToFront(element)
		return
	}
	c.entries[key] = c.order.PushFront(&cacheItem{key: key, value: value, expires: expires})
	for c.order.Len() > c.max {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.entries, oldest.Value.(*cacheItem).key)
	}
}

func (c *ttlCache) delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if element, ok := c.entries[key]; ok {
		c.order.Remove(element)
		delete(c.entries, key)
	}
}

// do returns the cached value for key, or runs load once for all concurrent
// callers and caches a successful result for ttl. Errors are never cached.
func (c *ttlCache) do(key string, ttl time.Duration, load func() (any, error)) (any, CacheStatus, error) {
	if value, ok := c.get(key); ok {
		c.hits.Add(1)
		return value, CacheHit, nil
	}
	value, err, shared := c.group.Do(key, func() (any, error) {
		// Another caller may have filled the entry while we waited for the lock.
		if value, ok := c.get(key); ok {
			return value, nil
		}
		value, err := load()
		if err == nil {
			c.put(key, value, ttl)
		}
		return value, err
	})
	if shared {
		c.hits.Add(1)
		return value, CacheShared, err
	}
	c.misses.Add(1)
	return value, CacheMiss, err
}

// hitRatio is hits / (hits + misses), or 0 before the first lookup.
func (c *ttlCache) hitRatio() float64 {
	hits, misses := c.hits.Load(), c.misses.Load()
	if hits+misses == 0 {
		return 0
	}
	return float64(hits) / float64(hits+misses)
}
