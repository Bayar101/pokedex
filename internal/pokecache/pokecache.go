package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	CacheEntries map[string]CacheEntry
	mu sync.Mutex
}

type CacheEntry struct {
	CreatedAt time.Time
	Val []byte
}

func NewCache(interval time.Duration) *Cache {
	c := Cache{
		CacheEntries: make(map[string]CacheEntry),
		mu: sync.Mutex{},
	}
	go c.reapLoop(interval)

	return &c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item := CacheEntry{
		Val: val,
		CreatedAt: time.Now(),
	}
	c.CacheEntries[key] = item
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, exists := c.CacheEntries[key]

	if exists {
		return item.Val, true
	}
	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration){
	ticker := time.NewTicker(interval)

	for range ticker.C {
		c.mu.Lock()
		for key, entry := range  c.CacheEntries {
			if time.Since(entry.CreatedAt) > interval {
				delete(c.CacheEntries, key)
			}
		}
		c.mu.Unlock()
	}
}