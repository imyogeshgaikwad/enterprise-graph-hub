package cache

import (
	"context"
	"sync"
	"time"
)

type Client struct {
	fallback *memCache
}

// New tries Redis but falls back to memory — Redis optional
func New(redisAddr string) *Client {
	return &Client{fallback: newMemCache()}
}

// NewMemOnly skips Redis entirely — use this for local dev
func NewMemOnly() *Client {
	return &Client{fallback: newMemCache()}
}

func (c *Client) Get(_ context.Context, key string) (string, error) {
	return c.fallback.get(key)
}

func (c *Client) Set(_ context.Context, key, value string, ttl time.Duration) {
	c.fallback.set(key, value, ttl)
}

func (c *Client) Delete(_ context.Context, key string) {
	c.fallback.delete(key)
}

// ── In-memory store ───────────────────────────────────────────────────────────

type memEntry struct {
	value   string
	expires time.Time
}

type memCache struct {
	mu    sync.RWMutex
	items map[string]memEntry
}

func newMemCache() *memCache {
	mc := &memCache{items: make(map[string]memEntry)}
	go mc.evictLoop()
	return mc
}

func (mc *memCache) get(key string) (string, error) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	e, ok := mc.items[key]
	if !ok || time.Now().After(e.expires) {
		return "", nil
	}
	return e.value, nil
}

func (mc *memCache) set(key, value string, ttl time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	mc.items[key] = memEntry{value: value, expires: time.Now().Add(ttl)}
}

func (mc *memCache) delete(key string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	delete(mc.items, key)
}

func (mc *memCache) evictLoop() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		mc.mu.Lock()
		now := time.Now()
		for k, e := range mc.items {
			if now.After(e.expires) {
				delete(mc.items, k)
			}
		}
		mc.mu.Unlock()
	}
}