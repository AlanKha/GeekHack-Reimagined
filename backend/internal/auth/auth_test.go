package auth

import (
	"crypto/sha256"
	"testing"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/gate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestToken(t *testing.T) {
	a, hash := NewToken()
	b, _ := NewToken()
	assert.NotEqual(t, a, b)
	assert.Len(t, a, 43, "32 bytes in unpadded base64url")

	want := sha256.Sum256([]byte(a))
	assert.Equal(t, want[:], hash)

	again, ok := HashToken(a)
	assert.True(t, ok)
	assert.Equal(t, hash, again)
	_, ok = HashToken("short")
	assert.False(t, ok)
}

func TestPasswords(t *testing.T) {
	p := NewPasswords(bcrypt.MinCost)
	hash, err := p.Hash(t.Context(), "correct horse")
	require.NoError(t, err)

	for _, tt := range []struct {
		name, hash, password string
		want                 bool
	}{
		{"match", hash, "correct horse", true},
		{"mismatch", hash, "battery staple", false},
		{"unknown account", "", "correct horse", false},
		{"decoy password", "", "no account has this password", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := p.Verify(t.Context(), tt.hash, tt.password)
			require.NoError(t, err)
			assert.Equal(t, tt.want, ok)
		})
	}

	_, err = p.Verify(t.Context(), "not a bcrypt hash", "x")
	assert.Error(t, err)
}

// The decoy must cost as much as a real hash or unknown emails answer faster.
func TestDecoyCostMatches(t *testing.T) {
	p := NewPasswords(bcrypt.MinCost + 1)
	cost, err := bcrypt.Cost(p.decoy)
	require.NoError(t, err)
	assert.Equal(t, bcrypt.MinCost+1, cost)
}

func TestPasswordsBoundConcurrency(t *testing.T) {
	p := NewPasswords(bcrypt.MinCost)
	p.gate = gate.New(1, time.Millisecond)
	require.NoError(t, p.gate.Enter(t.Context()))
	_, err := p.Hash(t.Context(), "x")
	assert.ErrorIs(t, err, gate.ErrBusy)
	_, err = p.Verify(t.Context(), "", "x")
	assert.ErrorIs(t, err, gate.ErrBusy)
	p.gate.Leave()
	_, err = p.Hash(t.Context(), "x")
	assert.NoError(t, err)
}
