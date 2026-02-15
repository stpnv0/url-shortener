package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	goredis "github.com/go-redis/redis/v8"
	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/redis"
)

type RedisCache struct {
	client   *redis.Client
	cacheTTL time.Duration
}

func NewCache(addr, password string, db int, cacheTTl time.Duration) *RedisCache {
	return &RedisCache{
		client:   redis.New(addr, password, db),
		cacheTTL: cacheTTl,
	}
}

func cacheKey(key string) string {
	return "link:" + key
}

func (c *RedisCache) Set(ctx context.Context, key string, val *domain.Link) error {
	data, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return c.client.SetWithExpiration(ctx, cacheKey(key), string(data), c.cacheTTL)
}

func (c *RedisCache) Get(ctx context.Context, key string) (*domain.Link, error) {
	data, err := c.client.Get(ctx, cacheKey(key))
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domain.ErrCacheMiss
		}
		return nil, err
	}
	var l domain.Link
	if err = json.Unmarshal([]byte(data), &l); err != nil {
		_ = c.client.Del(ctx, cacheKey(key))
		return nil, err
	}

	return &l, nil
}

func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, cacheKey(key))
}

func (c *RedisCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx)
}

func (c *RedisCache) Close(ctx context.Context) error {
	return c.client.Close()
}
