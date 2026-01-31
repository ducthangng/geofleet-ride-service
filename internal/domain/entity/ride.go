package entity

import (
	"time"

	"github.com/google/uuid"
)

type Ride struct {
	RideID       uuid.UUID
	UserID       uuid.UUID
	DriverID     uuid.UUID
	RideStatus   RideStatus
	PickupPoint  Point
	DropoffPoint Point
	CreatedAt    time.Time
	UpdateAt     time.Time
}
