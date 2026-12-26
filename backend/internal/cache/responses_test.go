package cache

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func counting(n *atomic.Int64) func(context.Context) (any, error) {
	return func(context.Context) (any, error) { return n.Add(1), nil }
}

func TestResponsesExpireAndClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var loads atomic.Int64
		r := NewResponses(10*time.Second, 1<<20)
		get := func() string {
			data, err := r.Get(t.Context(), "k", counting(&loads))
			require.NoError(t, err)
			return string(data)
		}
		assert.Equal(t, "1", get())
		assert.Equal(t, "1", get())
		time.Sleep(11 * time.Second)
		assert.Equal(t, "2", get(), "expired")
		r.Clear()
		assert.Equal(t, "3", get(), "cleared")
		assert.Equal(t, "3", get())
	})
}

func TestResponsesDoNotStoreErrors(t *testing.T) {
	var loads atomic.Int64
	r := NewResponses(time.Minute, 1<<20)
	_, err := r.Get(t.Context(), "k", func(context.Context) (any, error) { return nil, errors.New("down") })
	require.Error(t, err)
	data, err := r.Get(t.Context(), "k", counting(&loads))
	require.NoError(t, err)
	assert.Equal(t, "1", string(data))
}

// A load that began before a write must neither be stored nor be joined by
// someone who asks after it: that is how a page would lose a reply just posted.
func TestResponsesClearDuringLoad(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewResponses(time.Minute, 1<<20)
		release := make(chan struct{})
		var early sync.WaitGroup
		early.Go(func() {
			data, err := r.Get(t.Context(), "k", func(context.Context) (any, error) { <-release; return "old", nil })
			assert.NoError(t, err)
			assert.Equal(t, `"old"`, string(data))
		})
		synctest.Wait()
		r.Clear()

		fresh := func(context.Context) (any, error) { return "new", nil }
		data, err := r.Get(t.Context(), "k", fresh)
		require.NoError(t, err)
		assert.Equal(t, `"new"`, string(data))

		close(release)
		early.Wait()
		data, err = r.Get(t.Context(), "k", fresh)
		require.NoError(t, err)
		assert.Equal(t, `"new"`, string(data), "the old load overwrote the new one")
	})
}

func TestResponsesStayWithinTheirSize(t *testing.T) {
	const limit = 10_000
	r := NewResponses(time.Minute, limit)
	value := strings.Repeat("x", 500)
	for i := range 200 {
		_, err := r.Get(t.Context(), fmt.Sprint(i), func(context.Context) (any, error) { return value, nil })
		require.NoError(t, err)
		require.LessOrEqual(t, r.bytes, limit)
	}
	sum := 0
	for key, e := range r.entries {
		sum += entrySize(key, e.data)
	}
	assert.Equal(t, sum, r.bytes)
	assert.NotEmpty(t, r.entries)

	data, err := r.Get(t.Context(), "huge", func(context.Context) (any, error) { return strings.Repeat("x", limit), nil })
	require.NoError(t, err)
	assert.Len(t, data, limit+2)
	assert.NotContains(t, r.entries, "huge")
}
