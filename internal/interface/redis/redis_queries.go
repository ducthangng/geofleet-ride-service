package redis

import (
	"context"
	"time"

	"github.com/bytedance/sonic"
	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/singleton"
	"github.com/go-redis/redis/v8"
)

type RedisQueries struct {
	Client *redis.Client
}

func NewRedisQuerier() *RedisQueries {
	return &RedisQueries{
		Client: singleton.GetRedisClient(),
	}
}

func (r *RedisQueries) PublishNewRideRequest(ctx context.Context, arg entity.Ride) error {
	return nil
}

func (r *RedisQueries) ListenNewRideRequest(ctx context.Context, arg entity.Ride) error {
	return nil
}

func (r *RedisQueries) SetUserStatus(ctx context.Context, key string, val entity.UserStatus) error {
	if err := r.Client.Set(ctx, key, val.String(), time.Duration(0)).Err(); err != nil { // permanent\
		return err
	}

	return nil
}

func (r *RedisQueries) GetUserStatus(ctx context.Context, key string) (entity.UserStatus, error) {
	val := r.Client.Get(ctx, key).Val()

	return entity.ConvertToUserStatus(val), nil
}

func (r *RedisQueries) SetRide(ctx context.Context, key string, val entity.Ride) error {
	byteVal, err := sonic.Marshal(val)
	if err != nil {
		return err
	}

	if err := r.Client.Set(ctx, key, byteVal, time.Duration(0)).Err(); err != nil { // permanent\
		return err
	}

	return nil
}

func (r *RedisQueries) GetRide(ctx context.Context, key string) (entity.Ride, error) {
	val, err := r.Client.Get(ctx, key).Bytes()
	if err != nil {
		return entity.Ride{}, nil
	}

	var resp entity.Ride
	if err = sonic.Unmarshal(val, &resp); err != nil {
		return resp, nil
	}

	return resp, nil
}
