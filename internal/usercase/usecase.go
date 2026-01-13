package usecase

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/usercase/usecase_dto"
)

type RideUsecase interface {
	// GetTripStatus returns the current status of a specific trip for the passenger.
	GetTripStatus(ctx context.Context, rideID string) (usecase_dto.RideStatusOutput, error)

	// RequestRide creates a new ride booking with status CREATED.
	RequestRide(ctx context.Context, input usecase_dto.RequestRideInput) (usecase_dto.RequestRideOutput, error)

	// AcceptRide handles a driver accepting a specific request (Optimistic Locking).
	AcceptRide(ctx context.Context, input usecase_dto.AcceptRideInput) error

	// CancelRide handles cancellation by either party.
	CancelRide(ctx context.Context, rideID string, reason string) error

	// SetTripStatus updates state (Arrived, Start Trip, End Trip).
	SetTripStatus(ctx context.Context, input usecase_dto.UpdateTripStatusInput) error

	// Rate allows the passenger to rate the driver.
	Rate(ctx context.Context, input usecase_dto.RateInput) error
}
