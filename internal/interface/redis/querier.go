package redis

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
)

type Querier interface {
	PublishNewRideRequest(ctx context.Context, arg entity.Ride) error
	ListenNewRideRequest(ctx context.Context, arg entity.Ride) error
	Set(ctx context.Context, key string, val interface{}) error
	Get(ctx context.Context, key string) (interface{}, error)
}
