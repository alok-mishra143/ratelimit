package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

var fixWindowScrip = redis.NewScript(`
	local count = redis.call('INCR', KEYS[1])
	if count == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
	end
	return {count, redis.call('PTTL', KEYS[1])}
	`)

// INFO making a constructure for that code

type fixedWindow struct {
	client *redis.Client
	limit  int
	window time.Duration
}

func NewFixedWindow(client *redis.Client, limit int, window time.Duration) *fixedWindow {
	return &fixedWindow{client: client, limit: limit, window: window}
}

func (f *fixedWindow) Allow(ctx context.Context, key string) (Result, error) {
	res, err := fixWindowScrip.Run(ctx, f.client, []string{key}, f.window.Milliseconds()).Result()

	if err != nil {
		return Result{}, err
	}

	v := res.([]any)
	count := v[0].(int64)
	ttl := v[1].(int64)

	return Result{
		Allowed:   count <= int64(f.limit),
		Limit:     f.limit,
		Remaining: max(0, f.limit-int(count)),
		ResetAt:   time.Now().Add(time.Duration(ttl) * time.Millisecond),
	}, nil
}
