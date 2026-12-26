// Package ratelimit implements token buckets, in memory or shared through Redis.
//
// Each bucket is stored as a single timestamp: the moment it will be full again
// (this formulation is known as GCRA). Taking a token pushes that moment back by
// one refill interval, and a request is refused when the moment would move
// further away than a full bucket takes to refill. Buckets that are full carry
// no information, so expiry is just "the timestamp has passed".
package ratelimit

import (
	"context"
	"time"
)

// Limit allows Burst requests at once, refilled at one per Every.
type Limit struct {
	Burst int
	Every time.Duration
}

// PerMinute allows n requests a minute, all of which may arrive at once.
func PerMinute(n int) Limit { return Limit{Burst: n, Every: time.Minute / time.Duration(n)} }

type Limiter interface {
	// Take takes one token from the bucket at key. If there is none it returns
	// how long to wait for one; otherwise it returns zero.
	Take(ctx context.Context, key string, l Limit) (wait time.Duration)
}
