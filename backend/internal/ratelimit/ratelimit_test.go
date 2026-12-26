package ratelimit

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/redisx"
	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var limit = Limit{Burst: 3, Every: 10 * time.Second}

func TestMemoryRefills(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewMemory()
		take := func(key string) time.Duration { return m.Take(t.Context(), key, limit) }

		for range limit.Burst {
			assert.Zero(t, take("a"))
		}
		assert.Equal(t, 10*time.Second, take("a"))
		assert.Equal(t, 10*time.Second, take("a"), "a refused request must not extend the wait")
		assert.Zero(t, take("b"), "keys are independent")

		time.Sleep(10 * time.Second)
		assert.Zero(t, take("a"))
		assert.NotZero(t, take("a"))

		time.Sleep(time.Hour)
		for range limit.Burst {
			assert.Zero(t, take("a"))
		}
		assert.NotZero(t, take("a"), "idle time must not add more than a full bucket")
	})
}

func TestMemoryForgetsIdleClients(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewMemory()
		for i := range 10_000 {
			m.Take(t.Context(), strconv.Itoa(i), limit)
		}
		time.Sleep(2 * sweepEvery)
		for i := range 1000 { // enough to touch every shard
			m.Take(t.Context(), "new"+strconv.Itoa(i), limit)
		}
		total := 0
		for i := range m.shards {
			total += len(m.shards[i].fullAt)
		}
		assert.Equal(t, 1000, total)
	})
}

func newRedis(t *testing.T) (*Redis, *miniredis.Miniredis) {
	t.Helper()
	m := miniredis.RunT(t)
	client, err := redisx.Open("redis://" + m.Addr())
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	return NewRedis(client), m
}

func TestRedisRefills(t *testing.T) {
	r, m := newRedis(t)
	now := time.Now()
	m.SetTime(now)
	for range limit.Burst {
		assert.Zero(t, r.Take(t.Context(), "a", limit))
	}
	assert.Equal(t, 10*time.Second, r.Take(t.Context(), "a", limit))
	assert.Zero(t, r.Take(t.Context(), "b", limit))
	assert.Equal(t, 30*time.Second, m.TTL("rl:a"), "a bucket expires once it is full")

	m.SetTime(now.Add(10 * time.Second))
	assert.Zero(t, r.Take(t.Context(), "a", limit))
	assert.NotZero(t, r.Take(t.Context(), "a", limit))
}

func TestRedisFailureStillLimits(t *testing.T) {
	r, m := newRedis(t)
	assert.Zero(t, r.Take(t.Context(), "a", limit))
	m.Close()
	for range limit.Burst {
		assert.Zero(t, r.Take(t.Context(), "a", limit))
	}
	assert.NotZero(t, r.Take(t.Context(), "a", limit), "must not fail open")
}

func TestConcurrentTakesNeverExceedBurst(t *testing.T) {
	shared, _ := newRedis(t)
	for name, l := range map[string]Limiter{"memory": NewMemory(), "redis": shared} {
		t.Run(name, func(t *testing.T) {
			var allowed atomic.Int32
			var wg sync.WaitGroup
			for range 100 {
				wg.Go(func() {
					if l.Take(t.Context(), "a", Limit{Burst: 20, Every: time.Hour}) == 0 {
						allowed.Add(1)
					}
				})
			}
			wg.Wait()
			assert.EqualValues(t, 20, allowed.Load())
		})
	}
}

func BenchmarkMemoryManyClients(b *testing.B) {
	m, l := NewMemory(), Limit{Burst: 1 << 30, Every: time.Nanosecond}
	var next atomic.Int64
	b.RunParallel(func(pb *testing.PB) {
		key := strconv.FormatInt(next.Add(1), 10)
		for pb.Next() {
			m.Take(b.Context(), key, l)
		}
	})
}

func BenchmarkMemoryOneClient(b *testing.B) {
	m, l := NewMemory(), Limit{Burst: 1 << 30, Every: time.Nanosecond}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			m.Take(b.Context(), "a", l)
		}
	})
}
