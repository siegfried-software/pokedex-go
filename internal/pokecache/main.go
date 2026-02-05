package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entries		map[string]cacheEntry
	interval	time.Duration
	mu				sync.Mutex
}

type cacheEntry struct {
	createdAt		time.Time
	val					[]byte
}

func NewCache(interval time.Duration) *Cache {
	newCache := Cache{entries: make(map[string]cacheEntry), interval: interval}

	go newCache.reapLoop()
	
	return &newCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{time.Now(), val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if ok {
		return entry.val, true
	}
	return nil, false
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		for key, val := range c.entries{
			if time.Since(val.createdAt) > c.interval {
				delete(c.entries, key)
			}
		}
		c.mu.Unlock()
	}
}
