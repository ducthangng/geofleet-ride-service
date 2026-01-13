package usecase_dto

import "time"

// ==========================================
// DTOs (Data Transfer Objects) for Inputs/Outputs
// ==========================================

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

type RequestRideInput struct {
	PassengerID    string
	OriginLat      float64
	OriginLon      float64
	DestinationLat float64
	DestinationLon float64
	EstimatedPrice float64
	PaymentMethod  string
}

type RequestRideOutput struct {
	RideID string
	Status string
}

type RideStatusOutput struct {
	RideID      string
	Status      int
	DriverID    string
	DriverName  string // Optional, if assigned
	PlateNumber string // Optional, if assigned
}

type AcceptRideInput struct {
	RideID   string
	DriverID string
}

type UpdateTripStatusInput struct {
	RideID string
	Status string  // "ARRIVED", "IN_PROGRESS", "COMPLETED"
	Lat    float64 // Location where status changed
	Lon    float64
}

type LocationOutput struct {
	Lat       float64
	Lon       float64
	Bearing   float64
	Timestamp time.Time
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
