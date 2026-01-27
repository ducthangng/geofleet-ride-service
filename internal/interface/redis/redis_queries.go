package redis

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/singleton"
	"github.com/go-redis/redis/v8"
)

func NewRedisQuerier() *RedisQueries {
	return &RedisQueries{
		Client: singleton.GetRedisClient(),
	}
}

type RedisQueries struct {
	Client *redis.Client
}

func (r *RedisQueries) PublishNewRideRequest(ctx context.Context, arg entity.Ride) error {
	return nil
}

func (r *RedisQueries) ListenNewRideRequest(ctx context.Context, arg entity.Ride) error {
	return nil
}

func (r *RedisQueries) Set(ctx context.Context, key string, val interface{}) error {
	return nil
}

func (r *RedisQueries) Get(ctx context.Context, key string) (interface{}, error) {
	return nil, nil
}
