package gate

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := New(1, 2*time.Second)
		require.NoError(t, g.Enter(t.Context()))

		start := time.Now()
		assert.ErrorIs(t, g.Enter(t.Context()), ErrBusy)
		assert.Equal(t, 2*time.Second, time.Since(start))

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		assert.ErrorIs(t, g.Enter(ctx), context.Canceled)

		go func() { time.Sleep(time.Second); g.Leave() }()
		assert.NoError(t, g.Enter(t.Context()), "a turn that frees up in time is used")
	})
}
