// Package auth handles the two secrets the API deals in: passwords and session tokens.
package auth

import (
	"context"
	"errors"
	"runtime"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/gate"
	"golang.org/x/crypto/bcrypt"
)

// MaxPasswordBytes is bcrypt's input limit.
const MaxPasswordBytes = 72

const maxWait = 5 * time.Second

// Passwords hashes with bcrypt, using at most half the cores at a time so a
// login flood cannot starve the rest of the API.
type Passwords struct {
	cost  int
	gate  *gate.Gate
	decoy []byte
}

func NewPasswords(cost int) *Passwords {
	decoy, err := bcrypt.GenerateFromPassword([]byte("no account has this password"), cost)
	if err != nil {
		panic(err) // only an invalid cost can cause this
	}
	return &Passwords{
		cost:  cost,
		gate:  gate.New(max(1, runtime.GOMAXPROCS(0)/2), maxWait),
		decoy: decoy,
	}
}

func (p *Passwords) Hash(ctx context.Context, password string) (string, error) {
	if err := p.gate.Enter(ctx); err != nil {
		return "", err
	}
	defer p.gate.Leave()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), p.cost)
	return string(hash), err
}

// Verify compares password with hash. Pass an empty hash when the account does
// not exist: the same work is done against a decoy, so timing reveals nothing.
func (p *Passwords) Verify(ctx context.Context, hash, password string) (bool, error) {
	if err := p.gate.Enter(ctx); err != nil {
		return false, err
	}
	defer p.gate.Leave()
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(p.decoy, []byte(password))
		return false, nil
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return err == nil, err
}
