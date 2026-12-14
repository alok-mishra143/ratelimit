package redis

import (
	"context"
	"fmt"

	"github.com/alok-mishra143/ratelimit/internal/config"
	goredis "github.com/redis/go-redis/v9"
)

func NewClient(ctx context.Context) (*goredis.Client, error) {
	url := config.Load().RedisURL
	if url == "" {
		return nil, fmt.Errorf("REDIS_URL is not set (check .env)")
	}

	opts, err := goredis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}

	opts.PoolSize = 10

	client := goredis.NewClient(opts)

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return client, nil
}
