package presenter

import (
	"time"

	"github.com/google/uuid"
)

// LatLng ~ tracking.proto
type Point struct {
	Longitude float64
	Latitude  float64
}

type PaymentMethod int

const (
	PaymentMethodCash PaymentMethod = iota + 1
	PaymentMethodCard
	PaymentMethodWallet
)

func (p PaymentMethod) String() string {
	switch p {
	case PaymentMethodCash:
		return "PAYMENT_METHOD_CASH"
	case PaymentMethodCard:
		return "PAYMENT_METHOD_CARD"
	case PaymentMethodWallet:
		return "PAYMENT_METHOD_WALLET"

	default:
		return "PAYMENT_METHOD_UNSPECIFIED"

	}
}

// Hàm kiểm tra tính hợp lệ (Validation)
func (p PaymentMethod) IsValid() bool {
	return p == PaymentMethodCash || p == PaymentMethodCard
}

type RequestRideParam struct {
	UserId          uuid.UUID `json:"userId"`
	PickupLocation  Point     `json:"pickupLocation"`
	DropoffLocation Point     `json:"dropoffLocation"`

	PickupAddress  string `json:"pickupAddress"`
	DropoffAddress string `json:"dropoffAddress"`

	PaymentMethod PaymentMethod `json:"paymentMethod"`

	Timestamp time.Time `json:"timestamp"`
}

type RideStatus int

const (
	// User created the ride, system looking for driver
	RideStatusCreated RideStatus = iota + 1
	RideStatusAccepted
	RideStatusArrived
	RideStatusInProgress
	RideStatusCompleted
	RideStatusCancelled
)

func (rs RideStatus) String() string {
	switch rs {
	case RideStatusCreated:
		return "RIDE_STATUS_CREATED"
	case RideStatusAccepted:
		return "RIDE_STATUS_ACCEPTED"
	case RideStatusArrived:
		return "RIDE_STATUS_ARRIVED"
	case RideStatusInProgress:
		return "RIDE_STATUS_IN_PROGRESS"
	case RideStatusCompleted:
		return "RIDE_STATUS_COMPLETED"
	case RideStatusCancelled:
		return "RIDE_STATUS_CANCELLED"
	default:
		return "UNSPECIFIED"
	}
}

func (rs RideStatus) IsValid() bool {
	if rs == RideStatusCreated ||
		rs == RideStatusAccepted ||
		rs == RideStatusArrived ||
		rs == RideStatusInProgress ||
		rs == RideStatusCompleted ||
		rs == RideStatusCancelled {
		return true
	}

	return false
}

type ResponseRideParam struct {
	RideId          uuid.UUID
	DriverId        uuid.UUID
	UserId          uuid.UUID
	PickupLocation  Point
	DropoffLocation Point
	Status          RideStatus
}
