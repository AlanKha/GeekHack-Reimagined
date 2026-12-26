// Package gate limits how many expensive operations run at once, so that a
// flood of them queues up instead of starving everything else.
package gate

import (
	"context"
	"errors"
	"time"
)

// ErrBusy means the wait for a turn was too long.
var ErrBusy = errors.New("too many operations are already waiting")

type Gate struct {
	slots   chan struct{}
	maxWait time.Duration
}

func New(slots int, maxWait time.Duration) *Gate {
	return &Gate{slots: make(chan struct{}, slots), maxWait: maxWait}
}

// Enter waits for a turn. If it succeeds the caller must Leave.
func (g *Gate) Enter(ctx context.Context) error {
	timeout := time.NewTimer(g.maxWait)
	defer timeout.Stop()
	select {
	case g.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-timeout.C:
		return ErrBusy
	}
}

func (g *Gate) Leave() { <-g.slots }
