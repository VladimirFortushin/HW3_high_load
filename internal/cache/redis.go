package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"stream-analytics/internal/analytics"
)

const (
	latestAnalysesKey = "stream-analytics:latest"
	maxCachedResults  = 100
	cacheTTL          = 24 * time.Hour
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr, password string, db int) *RedisCache {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     20,
		MinIdleConns: 2,
	})

	return &RedisCache{client: client}
}

func (c *RedisCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *RedisCache) SaveAnalysis(
	ctx context.Context,
	result analytics.Analysis,
) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}

	pipe := c.client.Pipeline()

	pipe.LPush(ctx, latestAnalysesKey, data)
	pipe.LTrim(ctx, latestAnalysesKey, 0, maxCachedResults-1)
	pipe.Expire(ctx, latestAnalysesKey, cacheTTL)

	_, err = pipe.Exec(ctx)
	return err
}

func (c *RedisCache) GetLatest(
	ctx context.Context,
	limit int,
) ([]analytics.Analysis, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}

	if limit > maxCachedResults {
		limit = maxCachedResults
	}

	items, err := c.client.LRange(
		ctx,
		latestAnalysesKey,
		0,
		int64(limit-1),
	).Result()
	if err != nil {
		return nil, err
	}

	results := make([]analytics.Analysis, 0, len(items))

	for i := len(items) - 1; i >= 0; i-- {
		var result analytics.Analysis

		if err := json.Unmarshal([]byte(items[i]), &result); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	return results, nil
}

func (c *RedisCache) Close() error {
	return c.client.Close()
}
