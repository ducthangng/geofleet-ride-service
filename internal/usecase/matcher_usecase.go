package usecase

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/internal/domain/repository"
)

type MatcherUsecase struct {
	RedisDataService repository.RedisQuerier
	DataService      repository.RideStore
}

// MatchRide is a Listener for the NewRideRequest, then check the nearby driver, if fit then match them
func (matcher *MatcherUsecase) MatchRide(ctx context.Context) (err error) {

	handler := func(ride entity.Ride) error {
		// find available drivers near by

		// if one is free, lock it and matched, with transaction, then return the value

		return nil
	}

	err = matcher.RedisDataService.ListenNewRideRequest(ctx, handler)
	return err
}
