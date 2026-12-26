package ratelimit

import (
	"context"
	"hash/maphash"
	"sync"
	"time"
)

const (
	shardCount = 64
	sweepEvery = time.Minute
)

// Memory is a Limiter local to this process. Keys are spread over shards so
// that concurrent clients rarely contend for the same lock.
type Memory struct {
	seed   maphash.Seed
	shards [shardCount]shard
}

type shard struct {
	mu     sync.Mutex
	fullAt map[string]time.Time
	swept  time.Time
}

func NewMemory() *Memory {
	m := &Memory{seed: maphash.MakeSeed()}
	for i := range m.shards {
		m.shards[i].fullAt = make(map[string]time.Time)
		m.shards[i].swept = time.Now()
	}
	return m
}

func (m *Memory) Take(_ context.Context, key string, l Limit) time.Duration {
	s := &m.shards[maphash.String(m.seed, key)%shardCount]
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.sweep(now)
	fullAt := s.fullAt[key]
	if fullAt.Before(now) {
		fullAt = now
	}
	fullAt = fullAt.Add(l.Every)
	if wait := fullAt.Sub(now) - time.Duration(l.Burst)*l.Every; wait > 0 {
		return wait
	}
	s.fullAt[key] = fullAt
	return 0
}

// sweep drops full buckets, which bounds memory by the recently active clients.
func (s *shard) sweep(now time.Time) {
	if now.Sub(s.swept) < sweepEvery {
		return
	}
	s.swept = now
	for key, fullAt := range s.fullAt {
		if fullAt.Before(now) {
			delete(s.fullAt, key)
		}
	}
}
