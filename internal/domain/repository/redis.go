package repository

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/google/uuid"
)

type RedisQuerier interface {
	GetUpdateRideChannel(ctx context.Context, rideId uuid.UUID) string

	PublishNewRideRequest(ctx context.Context, arg entity.Ride) error
	ListenNewRideRequest(ctx context.Context, handler func(entity.Ride) error) error

	SetUserStatus(ctx context.Context, key string, val entity.UserStatus) error
	GetUserStatus(ctx context.Context, key string) (entity.UserStatus, error)

	SetRide(ctx context.Context, key string, val entity.Ride) error
	GetRide(ctx context.Context, key string) (entity.Ride, error)

	Subcribe(ctx context.Context, channelName string) (<-chan string, error)
}
