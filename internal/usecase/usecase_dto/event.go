package usecase_dto

import "github.com/google/uuid"

type SubscribeUpdateRideParams struct {
	PassengerID uuid.UUID
	RideID      uuid.UUID
}
