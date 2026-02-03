package usecase

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/usecase/usecase_dto"
)

type RideUsecase interface {
	// GetTripStatus returns the current status of a specific trip for the passenger.
	GetTripStatus(ctx context.Context, rideID string) (usecase_dto.RideStatusOutput, error)

	// RequestRide creates a new ride booking with status CREATED.
	RequestRide(ctx context.Context, input usecase_dto.RequestRideInput) (usecase_dto.RequestRideOutput, error)

	// AcceptRide handles a driver accepting a specific request (Optimistic Locking).
	AcceptRide(ctx context.Context, input usecase_dto.AcceptRideInput) (usecase_dto.AcceptRideOutput, error)

	StartRide(ctx context.Context, input usecase_dto.StartRideInput) (usecase_dto.StartRideOutput, error)

	// CancelRide handles cancellation by either party.
	CancelRide(ctx context.Context, input usecase_dto.CancelRideInput) (usecase_dto.CancelRideOutput, error)

	// SetTripStatus updates state (Arrived, Start Trip, End Trip).
	CompleteRide(ctx context.Context, input usecase_dto.CompleteRideRequest) (usecase_dto.CompleteRideResponse, error)
}

type EventUsecase interface {
	SubcribeRideUpdates(ctx context.Context, data usecase_dto.SubscribeUpdateRideParams) error
}
