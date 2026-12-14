package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

var tokenBucketScript = redis.NewScript(`
local now = tonumber(ARGV[1])
local capacity = tonumber(ARGV[2])
local interval = tonumber(ARGV[3])

local data = redis.call('HMGET', KEYS[1], 'tokens', 'last')
local tokens = tonumber(data[1])
local last = tonumber(data[2])

if tokens == nil then
  tokens = capacity
  last = now
end

local refill = math.floor((now - last) / interval)
if refill > 0 then
  tokens = math.min(capacity, tokens + refill)
  last = last + refill * interval
end

local allowed = 0
if tokens > 0 then
  tokens = tokens - 1
  allowed = 1
end

redis.call('HSET', KEYS[1], 'tokens', tokens, 'last', last)
redis.call('PEXPIRE', KEYS[1], ARGV[4])
return {allowed, tokens, last + interval}
`)

type TokenBucket struct {
	client         *redis.Client
	capacity       int
	refillInterval time.Duration
}

func NewTokenBucket(client *redis.Client, capacity int, refillInterval time.Duration) *TokenBucket {
	return &TokenBucket{client: client, capacity: capacity, refillInterval: refillInterval}
}

func (t *TokenBucket) Allow(ctx context.Context, key string) (Result, error) {
	ttl := time.Duration(t.capacity+1) * t.refillInterval // idle cleanup: full refill + buffer

	res, err := tokenBucketScript.Run(ctx, t.client, []string{key},
		time.Now().UnixMilli(), t.capacity, t.refillInterval.Milliseconds(), ttl.Milliseconds()).Result()
	if err != nil {
		return Result{}, err
	}

	v := res.([]any)
	tokens := v[1].(int64)

	return Result{
		Allowed:   v[0].(int64) == 1,
		Limit:     t.capacity,
		Remaining: int(tokens),
		ResetAt:   time.UnixMilli(v[2].(int64)),
	}, nil
}
