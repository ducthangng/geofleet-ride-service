package registry

import (
	"context"
	"errors"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/repository"
	"github.com/ducthangng/geofleet/ride-service/internal/handler"
	"github.com/ducthangng/geofleet/ride-service/internal/interface/kafka"
	"github.com/ducthangng/geofleet/ride-service/internal/interface/postgis"
	"github.com/ducthangng/geofleet/ride-service/internal/interface/redis"
	"github.com/ducthangng/geofleet/ride-service/internal/usecase"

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

func ProvideRedisRepository(ctx context.Context) *redis.RedisQueries {
	return redis.NewRedisQuerier()
}

func ProvideKafkaRepository(ctx context.Context) *kafka.KafkaManager {
	return kafka.NewEventManager()
}

func ProvideStoreRepository(ctx context.Context, queries *postgis.Queries) *repository.DataStore {
	return &repository.DataStore{
		DB:      singleton.GetConn().DB,
		Queries: queries,
	}
}

// ProvideUserUsecase provides the usecase struct
func ProvideRideUsecase(querier *repository.DataStore, redisQuerier *redis.RedisQueries) *usecase.RideUsecaseService {
	return usecase.NewUserUsecaseInteractor(querier, redisQuerier)
}

// ProvideUserUsecase provides the usecase struct
func ProvideEventUsecase(querier *redis.RedisQueries, kafka *kafka.KafkaManager) *usecase.EventManager {
	return usecase.NewEventManager(querier, kafka)
}

// ProviderSet groups these together (Optional, but clean)
var ProviderSet = wire.NewSet(
	ProvideDBPool,
	ProvideRepository,
	ProvideRedisRepository,
	ProvideKafkaRepository,
	ProvideStoreRepository,
	ProvideRideUsecase,
	ProvideEventUsecase,
	wire.Bind(new(usecase.RideUsecase), new(*usecase.RideUsecaseService)),
	wire.Bind(new(usecase.EventUsecase), new(*usecase.EventManager)),
	handler.NewRideHandler,
)
