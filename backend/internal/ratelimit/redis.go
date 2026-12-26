package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// take mirrors Memory.Take, in microseconds. It uses the Redis clock so that
// API instances with skewed clocks agree. %.0f keeps all the digits, which
// Lua's default number formatting would round away.
var take = redis.NewScript(`
local t = redis.call('TIME')
local now = tonumber(t[1]) * 1000000 + tonumber(t[2])
local burst, every = tonumber(ARGV[1]), tonumber(ARGV[2])
local full_at = math.max(tonumber(redis.call('GET', KEYS[1]) or 0), now) + every
local wait = full_at - now - burst * every
if wait > 0 then return wait end
redis.call('SET', KEYS[1], string.format('%.0f', full_at), 'PX', math.ceil((full_at - now) / 1000))
return 0
`)

// Redis is a Limiter shared by every API instance. While Redis is failing each
// instance enforces the limits on its own rather than letting everything through.
type Redis struct {
	client   *redis.Client
	fallback *Memory
}

func NewRedis(client *redis.Client) *Redis {
	return &Redis{client: client, fallback: NewMemory()}
}

func (r *Redis) Take(ctx context.Context, key string, l Limit) time.Duration {
	wait, err := take.Run(ctx, r.client, []string{"rl:" + key}, l.Burst, l.Every.Microseconds()).Int64()
	if err != nil {
		return r.fallback.Take(ctx, key, l)
	}
	return time.Duration(wait) * time.Microsecond
}
