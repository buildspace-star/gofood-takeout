package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	rdb *redis.Client
}

func NewRedisRepo(rdb *redis.Client) *RedisRepo {
	return &RedisRepo{rdb: rdb}
}

func (r *RedisRepo) Set(key, value string) error {
	return r.rdb.Set(context.Background(), key, value, 0).Err()
}

func (r *RedisRepo) Get(key string) (string, error) {
	return r.rdb.Get(context.Background(), key).Result()
}

func (r *RedisRepo) SetWithExpire(key, value string, expiration time.Duration) error {
	return r.rdb.Set(context.Background(), key, value, expiration).Err()
}

func (r *RedisRepo) Del(key string) error {
	return r.rdb.Del(context.Background(), key).Err()
}
