package redis

import (
	"context"
	"errors"
	"time"

	"github.com/bytedance/sonic"
	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/singleton"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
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

func (r *RedisQueries) Subcribe(ctx context.Context, channelName string) (<-chan string, error) {
	if len(channelName) == 0 {
		return nil, errors.New("channelName is empty")
	}

	pubsub := r.Client.Subscribe(ctx, channelName)
	defer pubsub.Close()

	if _, err := pubsub.Receive(ctx); err != nil {
		return nil, err
	}

	output := make(chan string)
	defer close(output)

	go func() {
		ch := pubsub.Channel()

		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}

				output <- msg.Payload
			}
		}
	}()

	return output, nil
}

func (r *RedisQueries) GetUpdateRideChannel(ctx context.Context, rideId uuid.UUID) string {
	return rideId.String() + "update_rides"
}
