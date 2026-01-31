//go:build wireinject

package registry

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/handler"
	"github.com/google/wire"
)

func BuildHandlerSet(ctx context.Context) (*handler.RideHandler, error) {
	wire.Build(ProviderSet)

	return nil, nil
}
