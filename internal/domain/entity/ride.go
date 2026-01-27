package entity

import (
	"github.com/google/uuid"
)

type Ride struct {
	RideID       uuid.UUID
	UserID       uuid.UUID
	DriverID     uuid.UUID
	PickupPoint  Point
	DropoffPoint Point
}
