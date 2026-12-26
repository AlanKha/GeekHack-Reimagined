package tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStoreIsolatesTests(t *testing.T) {
	ctx := context.Background()
	a, b := NewStore(t), NewStore(t)

	_, err := a.CreateUser(ctx, "lubelord", "lube@example.com", "hash")
	require.NoError(t, err)

	inA, err := a.Stats(ctx)
	require.NoError(t, err)
	inB, err := b.Stats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, inA.Users)
	assert.Zero(t, inB.Users)
}
