package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

var slidingWindowScript = redis.NewScript(`

	local now = tonumber(ARGV[1])
	local window = tonumber(ARGV[2])

	redis.call('ZREMRANGEBYSCORE', KEYS[1], 0, now - window)
	local count = redis.call('ZCARD', KEYS[1])

	local allowed = 1
	if count >= tonumber(ARGV[3]) then
  allowed = 0
	else
  redis.call('ZADD', KEYS[1], now, ARGV[4])
  redis.call('PEXPIRE', KEYS[1], window)
  count = count + 1
	end

	local oldest = tonumber(redis.call('ZRANGE', KEYS[1], 0, 0, 'WITHSCORES')[2])
	return {allowed, count, oldest + window}
	`)

type slidWindow struct {
	client *redis.Client
	limit  int
	window time.Duration
}

func NewSlidingWindow(client *redis.Client, limit int, window time.Duration) *slidWindow {
	return &slidWindow{client: client, limit: limit, window: window}
}

func (s *slidWindow) Allow(ctx context.Context, key string) (Result, error) {
	now := time.Now()
	res, err := slidingWindowScript.Run(ctx, s.client, []string{key}, now.UnixMilli(), s.window.Milliseconds(), s.limit, now.UnixNano()).Result()

	if err != nil {
		return Result{}, err

	}

	v := res.([]any)
	count := v[1].(int64)

	return Result{
		Allowed:   v[0].(int64) == 1,
		Limit:     s.limit,
		Remaining: max(0, s.limit-int(count)),
		ResetAt:   time.UnixMilli(v[2].(int64)),
	}, nil

}
