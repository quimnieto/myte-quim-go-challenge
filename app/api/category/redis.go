package category

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	categoryCacheKeyPrefix = "category:"
	categoryCacheTTL       = 24 * time.Hour
)

type RedisCache struct {
	rdb *redis.Client
}

func NewRedisCache(rdb *redis.Client) *RedisCache {
	return &RedisCache{
		rdb: rdb,
	}
}

func (c *RedisCache) Get(id uint) (*Category, error) {
	ctx := context.Background()
	key := fmt.Sprintf("%s%d", categoryCacheKeyPrefix, id)

	val, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var cat Category
	if err := json.Unmarshal([]byte(val), &cat); err != nil {
		return nil, err
	}

	return &cat, nil
}

func (c *RedisCache) Set(cat Category) error {
	ctx := context.Background()
	key := fmt.Sprintf("%s%d", categoryCacheKeyPrefix, cat.ID)

	data, err := json.Marshal(cat)
	if err != nil {
		return err
	}

	return c.rdb.Set(ctx, key, data, categoryCacheTTL).Err()
}

func (c *RedisCache) GetByCode(code string) (*Category, error) {
	ctx := context.Background()
	key := fmt.Sprintf("%scode:%s", categoryCacheKeyPrefix, code)

	val, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var cat Category
	if err := json.Unmarshal([]byte(val), &cat); err != nil {
		return nil, err
	}

	return &cat, nil
}

func (c *RedisCache) SetByCode(code string, cat Category) error {
	ctx := context.Background()
	key := fmt.Sprintf("%scode:%s", categoryCacheKeyPrefix, code)

	data, err := json.Marshal(cat)
	if err != nil {
		return err
	}

	return c.rdb.Set(ctx, key, data, categoryCacheTTL).Err()
}
