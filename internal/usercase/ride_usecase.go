package usecase

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/internal/interface/postgis"
	"github.com/ducthangng/geofleet/ride-service/internal/interface/redis"
	"github.com/ducthangng/geofleet/ride-service/internal/usercase/usecase_dto"
)

type RideUsecaseService struct {
	DataService      postgis.Querier
	RedisDataService redis.Querier
}

func NewUserUsecaseInteractor(dataService postgis.Querier, redis redis.Querier) *RideUsecaseService {
	return &RideUsecaseService{
		DataService:      dataService,
		RedisDataService: redis,
	}
}

/*
Passenger get the current status of the trips
*/
func (rui *RideUsecaseService) GetTripStatus(ctx context.Context, rideID string) (usecase_dto.RideStatusOutput, error) {
	return usecase_dto.RideStatusOutput{}, nil
}

/*
@Logic: Before booking, the user needs to know the cost.
@Tech: Calculate distance (Haversine or Google Routes API) × Base Rate + Time factor.
@Output: estimated_price, currency, distance_km, eta_minutes.
*/
func (rui *RideUsecaseService) CalculateFare(ctx context.Context, input usecase_dto.FareEstimationInput) (usecase_dto.FareEstimationOutput, error) {
	return usecase_dto.FareEstimationOutput{}, nil
}

/*
@Logic: Passenger confirms the booking.
@Tech: Create a record in Postgres with status CREATED. No driver assigned yet.
*/
func (rui *RideUsecaseService) RequestRide(ctx context.Context, input usecase_dto.RequestRideInput) (usecase_dto.RequestRideOutput, error) {
	// create new ride to database

	var (
		output usecase_dto.RequestRideOutput
		err    error
	)

	newRide, err := rui.DataService.CreateRide(ctx, postgis.CreateRideParams{
		UserID:           input.UserId,
		PickupLongitude:  input.PickupLocation.Longitude,
		PickupLatitude:   input.PickupLocation.Latitude,
		DropoffLongitude: input.DropoffLocation.Longitude,
		DropoffLatitude:  input.DropoffLocation.Latitude,
		PickupAddress:    input.PickupLocation.Address,
		DropoffAddress:   input.DropoffLocation.Address,
		PaymentMethod:    ToDBPaymentMethod(input.PaymentMethod),
	})

	if err != nil {
		return output, err
	}

	// push to redis pub/sub
	err = rui.RedisDataService.PublishNewRideRequest(ctx, entity.Ride{
		RideID:       newRide.ID,
		UserID:       input.UserId,
		PickupPoint:  input.PickupLocation,
		DropoffPoint: input.DropoffLocation,
	})

	if err != nil {
		return output, err
	}

	// return to gateway
	return usecase_dto.RequestRideOutput{
		RideID:     newRide.ID.String(),
		RideStatus: entity.RIDE_STATUS_CREATED, // default
	}, nil
}

func ToDBPaymentMethod(input entity.PaymentMethod) postgis.PaymentMethod {
	switch input {
	case entity.PAYMENT_METHOD_CASH:
		return postgis.PaymentMethodCASH
	case entity.PAYMENT_METHOD_CARD:
		return postgis.PaymentMethodCARD
	case entity.PAYMENT_METHOD_WALLET:
		return postgis.PaymentMethodWALLET
	default:
		return postgis.PaymentMethodCARD // default
	}
}

/*
@Logic: Driver taps "Accept".
@Tech: Database Transaction (Optimistic Locking). "Update ride set driver_id = X where id = Y and driver_id IS NULL".
@Outcome: If successful, status changes to ACCEPTED. Notify Passenger.
*/
func (rui *RideUsecaseService) AcceptRide(ctx context.Context, input usecase_dto.AcceptRideInput) error {
	return nil
}

/*
@Logic: Driver taps "Accept".
@Tech: Database Transaction (Optimistic Locking). "Update ride set driver_id = X where id = Y and driver_id IS NULL".
@Outcome: If successful, status changes to ACCEPTED. Notify Passenger.
*/
func (rui *RideUsecaseService) CancelRide(ctx context.Context, rideID string, reason string) error {
	return nil
}

/*
Status Updates (State Transitions)
Driver Arrived: Driver is at pickup point. Trigger "Waiting" timer.
Start Trip: Passenger enters car. Status -> IN_PROGRESS.
End Trip: Destination reached. Status -> COMPLETED.
*/
func (rui *RideUsecaseService) SetTripStatus(ctx context.Context, input usecase_dto.UpdateTripStatusInput) error {
	return nil
}

/*
@Logic: Passenger rates Driver (and vice versa).
@Tech: Store in a ratings table. Asynchronously update the Driver's average score in the User Service (via gRPC/Event).
*/
func (rui *RideUsecaseService) Rate(ctx context.Context, input usecase_dto.RateInput) error {
	return nil
}
