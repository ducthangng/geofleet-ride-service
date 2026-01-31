package repository

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
)

type RedisQuerier interface {
	PublishNewRideRequest(ctx context.Context, arg entity.Ride) error
	ListenNewRideRequest(ctx context.Context, arg entity.Ride) error

	SetUserStatus(ctx context.Context, key string, val entity.UserStatus) error
	GetUserStatus(ctx context.Context, key string) (entity.UserStatus, error)

	SetRide(ctx context.Context, key string, val entity.Ride) error
	GetRide(ctx context.Context, key string) (entity.Ride, error)
}
