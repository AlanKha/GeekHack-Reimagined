package redisx

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func open(t *testing.T, url string) *redis.Client {
	t.Helper()
	c, err := Open(url)
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestOpenRejectsBadURL(t *testing.T) {
	_, err := Open("http://nope")
	assert.Error(t, err)
}

func TestRepliesDoNotTripTheBreaker(t *testing.T) {
	c := open(t, "redis://"+miniredis.RunT(t).Addr())
	assert.ErrorIs(t, c.Get(t.Context(), "missing").Err(), redis.Nil)
	assert.Error(t, c.Do(t.Context(), "NOTACOMMAND").Err())
	assert.NoError(t, c.Set(t.Context(), "k", "v", 0).Err())
}

func TestOutageTripsTheBreaker(t *testing.T) {
	m := miniredis.RunT(t)
	c := open(t, "redis://"+m.Addr())
	require.NoError(t, c.Ping(t.Context()).Err())

	m.Close()
	err := c.Ping(t.Context()).Err()
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrDown)
	assert.ErrorIs(t, c.Ping(t.Context()).Err(), ErrDown)
	_, err = c.Pipelined(t.Context(), func(p redis.Pipeliner) error { p.Ping(t.Context()); return nil })
	assert.ErrorIs(t, err, ErrDown)
}

func TestBreakerRecovers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b breaker
		noop := func(error) {}
		fail := func() error { return context.DeadlineExceeded }
		ok := func() error { return nil }

		assert.ErrorIs(t, b.guard(t.Context(), fail, noop), context.DeadlineExceeded)
		assert.ErrorIs(t, b.guard(t.Context(), ok, noop), ErrDown)
		time.Sleep(coolDown)
		assert.NoError(t, b.guard(t.Context(), ok, noop))
	})
}

func TestCallerCancellationIsNotAnOutage(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	assert.False(t, isOutage(ctx, context.Canceled))
}
