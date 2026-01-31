package usecase_dto

import (
	"time"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/google/uuid"
)

// ==========================================
// DTOs (Data Transfer Objects) for Inputs/Outputs
// ==========================================

type RequestRideInput struct {
	UserId          uuid.UUID
	PickupLocation  entity.Point
	DropoffLocation entity.Point

	RideStatus    entity.RideStatus
	PaymentMethod entity.PaymentMethod

	CreatedAt time.Time
	UpdatedAt time.Time
}

type RequestRideOutput struct {
	RideID     string
	RideStatus entity.RideStatus
}

type RideStatusOutput struct {
	RideID      string
	Status      int
	DriverID    string
	DriverName  string // Optional, if assigned
	PlateNumber string // Optional, if assigned
}

type AcceptRideInput struct {
	RideID          uuid.UUID
	DriverID        uuid.UUID
	CurrentLocation entity.Point
	CreatedAt       time.Time
	Note            string
}

type AcceptRideOutput struct {
	RideID     uuid.UUID
	RideStatus entity.RideStatus
	IsSuccess  bool
	Reason     string
}

type ArriveRideInput struct {
	RideID          uuid.UUID
	CurrentLocation entity.Point
	CreatedAt       time.Time
}

type ArrivedRideOutput struct {
	RideID     string
	RideStatus entity.RideStatus
}

type StartRideInput struct {
	RideID          uuid.UUID
	CurrentLocation entity.Point
	CreatedAt       time.Time
}

type StartRideOutput struct {
	RideID     uuid.UUID
	RideStatus entity.RideStatus
}

type CancelRideInput struct {
	RideID          uuid.UUID
	ProvokeUserID   uuid.UUID
	Reason          string
	UserRole        entity.UserRole
	CurrentLocation entity.Point
	CreatedAt       time.Time
}

type CancelRideOutput struct {
	IsSuccess  bool
	RideID     uuid.UUID
	RideStatus entity.RideStatus
	Detail     string
}

type CompleteRideRequest struct {
	RideID          uuid.UUID
	CurrentLocation entity.Point
	CreatedAt       time.Time
}

type CompleteRideResponse struct {
	RideID                 uuid.UUID
	RideStatus             entity.RideStatus
	DurationInSecond       time.Duration
	TotalTravelDistanceInM float64
}

type FareFinalOutput struct {
	TotalAmount float64
	Currency    string
	Breakdown   map[string]float64 // toll, surcharges, etc.
}

type RateInput struct {
	RideID  string
	UserID  string
	Rating  int // 1-5
	Comment string
}

type ToggleStatusInput struct {
	DriverID  string
	Latitude  float64
	Longitude float64
	Status    string // "ONLINE" or "OFFLINE"
}

type FareEstimationInput struct {
	OriginLat      float64
	OriginLon      float64
	DestinationLat float64
	DestinationLon float64
	ServiceType    string // e.g., "bike", "car-4", "car-7"
}

type FareEstimationOutput struct {
	EstimatedPrice float64
	Currency       string
	DistanceKM     float64
	ETAMinutes     int
}
