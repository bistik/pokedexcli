package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	entries  map[string]cacheEntry
	mu       sync.Mutex
	interval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		entries:  make(map[string]cacheEntry),
		interval: interval,
	}
	go cache.reapLoop()
	return &cache
}

func (cache *Cache) Add(key string, val []byte) {
	cacheEntry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.entries[key] = cacheEntry
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cacheEntry, ok := cache.entries[key]; ok {
		return cacheEntry.val, true
	}
	return nil, false
}

func (cache *Cache) reapLoop() {
	ticker := time.NewTicker(cache.interval)
	for range ticker.C {
		expireTime := time.Now()
		expireTime = expireTime.Add(-1 * cache.interval)
		cache.mu.Lock()
		for key, entry := range cache.entries {
			if entry.createdAt.Before(expireTime) {
				delete(cache.entries, key)
			}
		}
		cache.mu.Unlock()
	}
}
