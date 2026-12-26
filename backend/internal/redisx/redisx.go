// Package redisx opens Redis for uses that must keep working without it.
package redisx

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrDown is returned without touching the network while the breaker is open.
var ErrDown = errors.New("redis is down")

const (
	ioTimeout = 150 * time.Millisecond
	coolDown  = 2 * time.Second
)

// Open returns a client that fails fast. After a connection error every command
// returns ErrDown for a short cool-down, so a dead Redis costs one timeout
// every few seconds rather than one per request.
func Open(url string) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	opts.DialTimeout = ioTimeout
	opts.ReadTimeout = ioTimeout
	opts.WriteTimeout = ioTimeout
	opts.PoolTimeout = ioTimeout
	opts.MaxRetries = -1
	opts.DialerRetries = 1
	redis.SetLogger(silent{}) // the breaker reports outages, once and as structured logs
	client := redis.NewClient(opts)
	client.AddHook(&breaker{})
	return client, nil
}

type silent struct{}

func (silent) Printf(context.Context, string, ...any) {}

type breaker struct {
	openUntil atomic.Int64 // Unix nanoseconds
}

func (b *breaker) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) { return next(ctx, network, addr) }
}

func (b *breaker) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		return b.guard(ctx, func() error { return next(ctx, cmd) }, cmd.SetErr)
	}
}

func (b *breaker) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		return b.guard(ctx, func() error { return next(ctx, cmds) }, func(err error) {
			for _, cmd := range cmds {
				cmd.SetErr(err)
			}
		})
	}
}

func (b *breaker) guard(ctx context.Context, run func() error, setErr func(error)) error {
	if time.Now().UnixNano() < b.openUntil.Load() {
		setErr(ErrDown)
		return ErrDown
	}
	err := run()
	if isOutage(ctx, err) {
		b.openUntil.Store(time.Now().Add(coolDown).UnixNano())
		slog.Warn("redis unavailable, using in-memory fallback", "error", err)
	}
	return err
}

// isOutage separates a broken connection from an ordinary reply (including a
// missing key) and from a caller that gave up.
func isOutage(ctx context.Context, err error) bool {
	var reply redis.Error
	return err != nil && ctx.Err() == nil && !errors.As(err, &reply)
}
