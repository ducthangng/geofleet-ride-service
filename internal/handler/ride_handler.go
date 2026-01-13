package handler

import (
	"context"
	"time"

	ride_v1 "github.com/ducthangng/geofleet-proto/gen/go/ride/v1"
	usecase "github.com/ducthangng/geofleet/ride-service/internal/usercase"
)

type RideHandler struct {
	RideUsecase usecase.RideUsecase
	ride_v1.UnimplementedRideServiceServer
}

func NewRideHandler() *RideHandler {
	return &RideHandler{
		// RideUsecase: usecase,
	}
}

func (rhl *RideHandler) GetRideStatus(input *ride_v1.GetRideStatusRequest, stream ride_v1.RideService_GetRideStatusServer) error {
	ctx := stream.Context()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {

		// very important, if do not have, then loop forever
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			ride, err := rhl.RideUsecase.GetTripStatus(ctx, input.RideId)
			if err != nil {
				return err
			}

			err = stream.Send(&ride_v1.GetRideStatusResponse{
				RideId: ride.RideID,
				///
			})

			if err != nil {
				return err
			}

			if isTerminatedTrip(ride_v1.RideStatus(ride.Status)) {
				return nil
			}
		}
	}
}

func isTerminatedTrip(s ride_v1.RideStatus) bool {
	if s == ride_v1.RideStatus_RIDE_STATUS_CANCELLED || s == ride_v1.RideStatus_RIDE_STATUS_COMPLETED {
		return true
	}

	return false
}

func (rhl *RideHandler) TrackMultipleRides(input *ride_v1.TrackMultipleRidesRequest, stream ride_v1.RideService_TrackMultipleRidesServer) error {
	return nil
}

func (rhl *RideHandler) RequestRide(ctx context.Context) error {
	return nil
}

func (rhl *RideHandler) AcceptRide(ctx context.Context) error {
	return nil
}

func (rhl *RideHandler) CancelRide(ctx context.Context) error {
	return nil
}

func (rhl *RideHandler) CompleteRide(ctx context.Context) error {
	return nil
}
