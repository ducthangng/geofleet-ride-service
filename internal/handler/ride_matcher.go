package handler

import (
	"context"
	"time"

	commonv1 "github.com/ducthangng/geofleet-proto/gen/go/common/v1"
	tracking_v1 "github.com/ducthangng/geofleet-proto/gen/go/tracking/v1"
	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/internal/usecase"
)

type RideMatcher struct {
	client  tracking_v1.TrackingServiceClient
	usecase usecase.MatcherUsecase
}

func NewRideMatcher() *RideMatcher {
	return &RideMatcher{}
}

// Matching is a event-driven function, trigger when a ride is requested
// It returns a list of 10 drivers near by
// Then, ping all 10 drivers, who ever accept first will gain the ride
func (matcher *RideMatcher) Matching(ctx context.Context, ride entity.Ride) error {
	for {
		drivers, err := matcher.client.GetDriverNearby(ctx, &tracking_v1.GetDriverNearbyRequest{
			Location: &commonv1.LatLng{
				Lat: ride.PickupPoint.Latitude,
				Lng: ride.PickupPoint.Longitude,
			},
		})
		if err != nil {
			return err
		}

		if len(drivers.GetDrivers()) == 0 {
			// retry in 5 seconds
			time.Sleep(5 * time.Second)
			continue
		}

		for _, driver := range drivers.GetDrivers() {
			go matcher.PingDriver(ctx, ride, driver.DriverId)
		}

	}

}

func (matcher *RideMatcher) PingDriver(ctx context.Context, ride entity.Ride, driverId string) error {
	return nil
}

func (matcher *RideMatcher) GetInfo(ctx context.Context) error {
	return nil
}
