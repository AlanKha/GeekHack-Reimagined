package cache

import (
	"context"
	"errors"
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

// counter is a loader that returns how many times it has run.
type counter struct{ n atomic.Int64 }

func (c *counter) load(context.Context) (int64, error) { return c.n.Add(1), nil }

func get(t *testing.T, c *Cache, load func(context.Context) (int64, error)) int64 {
	t.Helper()
	v, err := Get(t.Context(), c, "k", time.Minute, load)
	require.NoError(t, err)
	return v
}

func newRedis(t *testing.T) (*Cache, *miniredis.Miniredis) {
	t.Helper()
	m := miniredis.RunT(t)
	client, err := redisx.Open("redis://" + m.Addr())
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	return New(client), m
}

func TestMemoryExpiryAndDelete(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, src := New(nil), &counter{}
		assert.EqualValues(t, 1, get(t, c, src.load))
		assert.EqualValues(t, 1, get(t, c, src.load))
		time.Sleep(time.Minute)
		assert.EqualValues(t, 2, get(t, c, src.load))
		c.Delete(t.Context(), "k")
		assert.EqualValues(t, 3, get(t, c, src.load))
	})
}

func TestRedisIsSharedBetweenInstances(t *testing.T) {
	a, m := newRedis(t)
	b, src := New(a.redis), &counter{}
	assert.EqualValues(t, 1, get(t, a, src.load))
	assert.EqualValues(t, 1, get(t, b, src.load))
	b.Delete(t.Context(), "k")
	assert.EqualValues(t, 2, get(t, a, src.load))
	m.FastForward(time.Minute)
	assert.EqualValues(t, 3, get(t, b, src.load))
}

func TestRedisDyingFallsBackToMemory(t *testing.T) {
	c, m := newRedis(t)
	src := &counter{}
	assert.EqualValues(t, 1, get(t, c, src.load))
	m.Close()
	assert.EqualValues(t, 1, get(t, c, src.load), "memory still has it")
	c.Delete(t.Context(), "k")
	assert.EqualValues(t, 2, get(t, c, src.load))
	assert.EqualValues(t, 2, get(t, c, src.load))
}

func TestErrorsAreReturnedAndNotCached(t *testing.T) {
	c, src, boom := New(nil), &counter{}, errors.New("boom")
	_, err := Get(t.Context(), c, "k", time.Minute, func(context.Context) (int64, error) { return 0, boom })
	assert.ErrorIs(t, err, boom)
	assert.EqualValues(t, 1, get(t, c, src.load))
}

func TestConcurrentMissesLoadOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, src := New(nil), &counter{}
		slow := func(ctx context.Context) (int64, error) {
			time.Sleep(time.Second)
			return src.load(ctx)
		}
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() { assert.EqualValues(t, 1, get(t, c, slow)) })
		}
		wg.Wait()
	})
}

func TestLoadOutlivesItsFirstCaller(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	v, err := Get(ctx, New(nil), "k", time.Minute, func(ctx context.Context) (int, error) { return 7, ctx.Err() })
	require.NoError(t, err)
	assert.Equal(t, 7, v)
}

func TestDeleteDuringLoadDiscardsStaleValue(t *testing.T) {
	c := New(nil)
	stale := get(t, c, func(ctx context.Context) (int64, error) {
		c.Delete(ctx, "k") // a write commits after this load read the old rows
		return 1, nil
	})
	assert.EqualValues(t, 1, stale)
	assert.EqualValues(t, 2, get(t, c, func(context.Context) (int64, error) { return 2, nil }))
}
