package handler

import (
	"context"
	"errors"
	"time"

	ride_v1 "github.com/ducthangng/geofleet-proto/gen/go/ride/v1"
	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/internal/usecase"
	"github.com/ducthangng/geofleet/ride-service/internal/usecase/usecase_dto"

	"github.com/ducthangng/geofleet/ride-service/service/debugger"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type RideHandler struct {
	RideUsecase  usecase.RideUsecase
	EventUsecase usecase.EventUsecase
	ride_v1.RideServiceServer
}

func NewRideHandler(ride usecase.RideUsecase, event usecase.EventUsecase) *RideHandler {
	return &RideHandler{
		RideUsecase:  ride,
		EventUsecase: event,
	}
}

/*
Gateway call request ride as a Unary call --> request ride returns only an RideID
Gateway then make a subscribe request to
*/
func (rhl *RideHandler) RequestRide(ctx context.Context, input *ride_v1.RequestRideRequest) (*ride_v1.RequestRideResponse, error) {
	// receive the ride request --> pass downto usecase
	userUUID, err := uuid.Parse(input.PassengerId)
	if err != nil {
		return nil, errors.New("invalid user id")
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

	output, err := rhl.RideUsecase.RequestRide(ctx, usecase_dto.RequestRideInput{
		UserId:          userUUID,
		PickupLocation:  PickupLocation,
		DropoffLocation: DropoffLocation,
		RideStatus:      entity.RideStatus(input.RideStatus),
		PaymentMethod:   entity.PaymentMethod(input.PaymentMethod),
		CreatedAt:       createdAt,
		UpdatedAt:       time.Now(),
	})

	if err != nil {
		return nil, err
	}

	result := &ride_v1.RequestRideResponse{
		RideId:      output.RideID,
		PassengerId: input.PassengerId,
		DriverId:    "",
		RideStatus:  ride_v1.RideStatus(output.RideStatus),
	}

	return result, nil
}

// Listen to the dispatcher of the ride_service
// gateway call this
func (rhl *RideHandler) TriggerRideUpdate(ctx context.Context, input *ride_v1.TriggerRideUpdateRequest) (*ride_v1.TriggerRideUpdateResponse, error) {
	if len(input.RideId) != 36 || len(input.UserId) != 36 {
		return nil, errors.New("invalid input")
	}

	// parse
	rideUUID, err := uuid.Parse(input.RideId)
	if err != nil {
		return nil, err
	}

	userUUID, err := uuid.Parse(input.UserId)
	if err != nil {
		return nil, err
	}

	// call to listen
	if err = rhl.EventUsecase.SubcribeRideUpdates(ctx, usecase_dto.SubscribeUpdateRideParams{
		PassengerID: userUUID,
		RideID:      rideUUID,
	}); err != nil {
		return nil, err
	}

	return &ride_v1.TriggerRideUpdateResponse{
		RideId:      input.GetRideId(),
		IsActivated: true,
	}, nil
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

func (rhl *RideHandler) AcceptRide(ctx context.Context, input *ride_v1.AcceptRideRequest) (*ride_v1.AcceptRideResponse, error) {
	rideUUID, isValidUUID := rhl.isValidUUID(ctx, input.GetValue().GetRideId())
	if !isValidUUID {
		return nil, errors.New("invalid UUID")
	}

	resp, err := rhl.RideUsecase.AcceptRide(ctx, usecase_dto.AcceptRideInput{
		RideID: rideUUID,
		CurrentLocation: entity.Point{
			Latitude:  input.GetValue().GetCurrentLocation().GetLat(),
			Longitude: input.GetValue().GetCurrentLocation().GetLng(),
		},
		CreatedAt: input.GetValue().GetCreatedAt().AsTime(),
	})

	if err != nil {
		debugger.Debugger(err)
		return nil, err
	}

	return &ride_v1.AcceptRideResponse{
		Value: &ride_v1.UniversalRideResponse{
			RideId:     resp.RideID.String(),
			RideStatus: ride_v1.RideStatus(resp.RideStatus),
		},
	}, nil
}

func (rhl *RideHandler) StartRide(ctx context.Context, input *ride_v1.StartRideRequest) (*ride_v1.StartRideResponse, error) {
	rideUUID, isValidUUID := rhl.isValidUUID(ctx, input.GetValue().GetRideId())
	if !isValidUUID {
		return nil, errors.New("invalid UUID")
	}

	resp, err := rhl.RideUsecase.StartRide(ctx, usecase_dto.StartRideInput{
		RideID: rideUUID,
		CurrentLocation: entity.Point{
			Latitude:  input.GetValue().GetCurrentLocation().GetLat(),
			Longitude: input.GetValue().GetCurrentLocation().GetLng(),
		},
		CreatedAt: input.GetValue().GetCreatedAt().AsTime(),
	})

	if err != nil {
		debugger.Debugger(err)
		return nil, err
	}

	return &ride_v1.StartRideResponse{
		Value: &ride_v1.UniversalRideResponse{
			RideId:     resp.RideID.String(),
			RideStatus: ride_v1.RideStatus(resp.RideStatus),
		},
	}, nil
}

func (rhl *RideHandler) CancelRide(ctx context.Context, input *ride_v1.CancelRideRequest) (*ride_v1.CancelRideResponse, error) {
	rideUUID, isValidRideUUID := rhl.isValidUUID(ctx, input.GetValue().GetRideId())
	if !isValidRideUUID {
		return nil, errors.New("invalid UUID")
	}

	userUUID, isValidUserUUID := rhl.isValidUUID(ctx, input.GetUserId())
	if !isValidUserUUID {
		return nil, errors.New("invalid UUID")
	}

	resp, err := rhl.RideUsecase.CancelRide(ctx, usecase_dto.CancelRideInput{
		RideID:        rideUUID,
		ProvokeUserID: userUUID,
		CurrentLocation: entity.Point{
			Latitude:  input.GetValue().GetCurrentLocation().GetLat(),
			Longitude: input.GetValue().GetCurrentLocation().GetLng(),
		},
		CreatedAt: input.GetValue().GetCreatedAt().AsTime(),
		Reason:    input.GetReason(),
		UserRole:  entity.UserRole(input.GetUserRole()),
	})

	if err != nil {
		debugger.Debugger(err)
		return nil, err
	}

	return &ride_v1.CancelRideResponse{
		Value: &ride_v1.UniversalRideResponse{
			RideId:     resp.RideID.String(),
			RideStatus: ride_v1.RideStatus(resp.RideStatus),
		},
		IsSuccess: resp.IsSuccess,
		Detail:    resp.Detail,
	}, nil
}

func (rhl *RideHandler) CompleteRide(ctx context.Context, input *ride_v1.CompleteRideRequest) (*ride_v1.CompleteRideResponse, error) {
	rideUUID, isValidRideUUID := rhl.isValidUUID(ctx, input.GetValue().GetRideId())
	if !isValidRideUUID {
		return nil, errors.New("invalid UUID")
	}

	resp, err := rhl.RideUsecase.CompleteRide(ctx, usecase_dto.CompleteRideRequest{
		RideID: rideUUID,
		CurrentLocation: entity.Point{
			Latitude:  input.GetValue().GetCurrentLocation().GetLat(),
			Longitude: input.GetValue().GetCurrentLocation().GetLng(),
		},
		CreatedAt: input.GetValue().GetCreatedAt().AsTime(),
	})

	if err != nil {
		debugger.Debugger(err)
		return nil, err
	}

	return &ride_v1.CompleteRideResponse{
		Value: &ride_v1.UniversalRideResponse{
			RideId:     resp.RideID.String(),
			RideStatus: ride_v1.RideStatus(resp.RideStatus),
		},
		TotalTravelDistanceM: resp.TotalTravelDistanceInM,
		DurationInSecond:     resp.DurationInSecond.Seconds(),
	}, nil
}

func (rhl *RideHandler) isValidUUID(ctx context.Context, id string) (res uuid.UUID, isValid bool) {
	if len(id) == 0 {
		return res, false
	}

	res, err := uuid.Parse(id)
	if err != nil {
		return res, false
	}

	return res, true
}

func SubscribeRideUpdate(input *ride_v1.SubscribeRideUpdateRequest, stream grpc.ServerStreamingServer[ride_v1.SubscribeRideUpdateResponse]) error {
	return nil
}
