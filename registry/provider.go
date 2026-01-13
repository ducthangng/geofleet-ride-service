package registry

import (
	"context"
	"errors"

	"github.com/ducthangng/geofleet/ride-service/internal/handler"
	"github.com/ducthangng/geofleet/ride-service/internal/interface/postgis"
	usecase "github.com/ducthangng/geofleet/ride-service/internal/usercase"
	"github.com/ducthangng/geofleet/ride-service/singleton"
	"github.com/google/wire"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ProvideDBPool provides the database connection
func ProvideDBPool(ctx context.Context) (*pgxpool.Pool, error) {
	conn := singleton.GetConn()
	if conn == nil || conn.DB == nil {
		return nil, errors.New("database connection is not initialized")
	}
	return conn.DB, nil
}

// ProvideRepository provides the SQLC queries
func ProvideRepository(db *pgxpool.Pool) *postgis.Queries {
	return postgis.New(db)
}

// ProvideUserUsecase provides the usecase struct
func ProvideRideUsecase(querier *postgis.Queries) *usecase.RideUsecaseService {
	return usecase.NewUserUsecaseInteractor(querier)
}

// ProviderSet groups these together (Optional, but clean)
var ProviderSet = wire.NewSet(
	ProvideDBPool,
	ProvideRepository,
	ProvideRideUsecase,
	wire.Bind(new(usecase.RideUsecaseService), new(*usecase.RideUsecaseService)),
	handler.NewRideHandler,
)
