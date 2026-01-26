package handler

import (
	"context"
	"errors"
	"time"

	ride_v1 "github.com/ducthangng/geofleet-proto/gen/go/ride/v1"
	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	usecase "github.com/ducthangng/geofleet/ride-service/internal/usercase"
	"github.com/ducthangng/geofleet/ride-service/internal/usercase/usecase_dto"
	"github.com/google/uuid"
	"google.golang.org/grpc"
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

func (rhl *RideHandler) RequestRide(input *ride_v1.RequestRideRequest, stream grpc.ServerStreamingServer[ride_v1.RequestRideResponse]) error {
	// receive the ride request --> pass downto usecase
	ctx := stream.Context()

	userUUID, err := uuid.Parse(input.UserId)
	if err != nil {
		return errors.New("invalid user id")
	}

	// deep copy Pickup & Dropoff
	var PickupLocation entity.Point
	var DropoffLocation entity.Point

	PickupLocation.Copy(input.PickupPoint)
	DropoffLocation.Copy(input.DropoffPoint)

	// createdAt
	var createdAt time.Time
	if input.CreatedAt == nil {
		createdAt = time.Now()
	} else {
		createdAt = input.CreatedAt.AsTime()
	}

	_, err = rhl.RideUsecase.RequestRide(ctx, usecase_dto.RequestRideInput{
		UserId:          userUUID,
		PickupLocation:  PickupLocation,
		DropoffLocation: DropoffLocation,
		RideStatus:      entity.RideStatus(input.RideStatus),
		PaymentMethod:   entity.PaymentMethod(input.PaymentMethod),
		CreatedAt:       createdAt,
		UpdatedAt:       time.Now(),
	})

	if err != nil {
		return err
	}

	return nil
}

func (rhl *RideHandler) TrackMultipleRides(input *ride_v1.TrackMultipleRidesRequest, stream grpc.ServerStreamingServer[ride_v1.TrackMultipleRidesResponse]) error {
	ctx := stream.Context()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {

		// very important, if do not have, then loop forever
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			ride, err := rhl.RideUsecase.GetTripStatus(ctx, input.RideIds[0]) // assume
			if err != nil {
				return err
			}

			// err = stream.Send(&ride_v1.GetRideStatusResponse{
			// 	// RideId: ride.RideID,
			// 	///
			// })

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

func (rhl *RideHandler) AcceptRide(ctx context.Context) error {
	return nil
}

func (rhl *RideHandler) CancelRide(ctx context.Context) error {
	return nil
}

func (rhl *RideHandler) CompleteRide(ctx context.Context) error {
	return nil
}
