// Package cache is a read-through cache for a few small, expensive, hot reads.
package cache

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const loadTimeout = 5 * time.Second

// Cache keeps values in Redis when it has a client and Redis answers, and in
// process memory otherwise. Use a fixed set of keys: memory has no eviction.
type Cache struct {
	redis  *redis.Client // may be nil
	flight singleflight.Group

	mu     sync.Mutex
	memory map[string]entry
	epoch  uint64 // incremented by Delete
}

type entry struct {
	data    []byte
	expires time.Time
}

func New(client *redis.Client) *Cache {
	return &Cache{redis: client, memory: make(map[string]entry)}
}

// Get returns the cached value for key, or loads and stores it. Concurrent
// misses share one load. Cache trouble is never an error, only a slower read.
func Get[T any](ctx context.Context, c *Cache, key string, ttl time.Duration, load func(context.Context) (T, error)) (T, error) {
	var value T
	if data, ok := c.read(ctx, key); ok && json.Unmarshal(data, &value) == nil {
		return value, nil
	}
	shared, err, _ := c.flight.Do(key, func() (any, error) {
		// Others may be waiting on this load, so it must outlive its first caller.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		epoch := c.currentEpoch()
		loaded, err := load(ctx)
		if err == nil {
			c.write(ctx, key, loaded, ttl, epoch)
		}
		return loaded, err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return shared.(T), nil
}

// Delete drops keys after a write. Loads already in flight may have read the old
// data, so later callers do not join them and their results are not stored.
// (Another instance's in-flight load can still store a stale value, for one TTL.)
func (c *Cache) Delete(ctx context.Context, keys ...string) {
	c.mu.Lock()
	c.epoch++
	for _, key := range keys {
		delete(c.memory, key)
		c.flight.Forget(key)
	}
	c.mu.Unlock()
	if c.redis != nil {
		// The write has already happened, so invalidate even if the client left.
		_ = c.redis.Del(context.WithoutCancel(ctx), prefixed(keys)...).Err()
	}
}

func (c *Cache) read(ctx context.Context, key string) ([]byte, bool) {
	if c.redis != nil {
		data, err := c.redis.Get(ctx, prefix+key).Bytes()
		if err == nil {
			return data, true
		}
		if err == redis.Nil {
			return nil, false
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.memory[key]
	return e.data, ok && time.Now().Before(e.expires)
}

func (c *Cache) write(ctx context.Context, key string, value any, ttl time.Duration, epoch uint64) {
	data, err := json.Marshal(value)
	if err != nil {
		slog.ErrorContext(ctx, "cache: value is not serializable", "key", key, "error", err)
		return
	}
	c.mu.Lock()
	stale := epoch != c.epoch
	if !stale {
		c.memory[key] = entry{data, time.Now().Add(ttl)}
	}
	c.mu.Unlock()
	if !stale && c.redis != nil {
		_ = c.redis.Set(ctx, prefix+key, data, ttl).Err()
	}
}

func (c *Cache) currentEpoch() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.epoch
}

const prefix = "cache:"

func prefixed(keys []string) []string {
	out := make([]string, len(keys))
	for i, key := range keys {
		out[i] = prefix + key
	}
	return out
}
