package redis

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(addr, password string, db int) *RedisClient {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &RedisClient{client: rdb}
}

func (r *RedisClient) SetRealtimeData(deviceID string, data interface{}) error {
	ctx := context.Background()
	key := "realtime:" + deviceID
	return r.client.Set(ctx, key, data, 5*time.Minute).Err()
}
