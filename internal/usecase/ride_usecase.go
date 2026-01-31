package usecase

import (
	"context"
	"time"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/entity"
	"github.com/ducthangng/geofleet/ride-service/internal/domain/repository"
	"github.com/ducthangng/geofleet/ride-service/internal/interface/postgis"
	"github.com/ducthangng/geofleet/ride-service/internal/usecase/usecase_dto"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type RideUsecaseService struct {
	DataService      repository.RideStore
	RedisDataService repository.RedisQuerier
}

func NewUserUsecaseInteractor(store repository.RideStore, rd repository.RedisQuerier) *RideUsecaseService {
	return &RideUsecaseService{
		DataService:      store,
		RedisDataService: rd,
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
func (rui *RideUsecaseService) AcceptRide(ctx context.Context, input usecase_dto.AcceptRideInput) (usecase_dto.AcceptRideOutput, error) {
	var (
		resp usecase_dto.AcceptRideOutput
		err  error
	)

	// @Logic: check if the driver - passenger is in ride
	// if NO -> allow || YES -> return
	driverStatus, err := rui.RedisDataService.GetUserStatus(ctx, input.DriverID.String())
	if err != nil {
		return resp, err
	}

	if driverStatus != entity.USER_STATUS_WAITING {
		return usecase_dto.AcceptRideOutput{
			RideID:     input.RideID,
			RideStatus: entity.RIDE_STATUS_CREATED,
			IsSuccess:  false,
			Reason:     "driver is not allowed to accept this ride",
		}, nil
	}

	// check if ride is valid
	currentRide, err := rui.getRide(ctx, input.RideID)
	if err != nil {
		return resp, err
	}

	if currentRide.RideStatus != entity.RIDE_STATUS_CREATED {
		return usecase_dto.AcceptRideOutput{
			RideID:     input.RideID,
			RideStatus: currentRide.RideStatus,
			IsSuccess:  false,
			Reason:     "ride is already occcupied",
		}, nil
	}

	/*
		@Logic: PG
		(1) start transaction
		(2) update into pg_rides
		(3) create & invalid into pg_ride_audit
		(4) commit
	*/

	transactionClosure := func(ctx context.Context, queries postgis.Querier) error {
		// get the ride
		if err = queries.UpdateRide(ctx, postgis.UpdateRideParams{
			ID:         input.RideID,
			DriverID:   input.DriverID,
			RideStatus: postgis.RideStatusACCEPTED,
		}); err != nil {
			return err
		}

		// create the audit log
		if err = queries.CreateAuditLog(ctx, postgis.CreateAuditLogParams{
			RideID:    input.RideID,
			OldStatus: postgis.RideStatusCREATED,
			NewStatus: postgis.RideStatusACCEPTED,
			ActionBy:  input.DriverID,
			Note: pgtype.Text{
				String: input.Note,
				Valid:  true,
			},
		}); err != nil {
			return err
		}

		return nil
	}

	if err = rui.DataService.ExecTx(ctx, transactionClosure); err != nil {
		return resp, err
	}

	/*
		@Logic: Redis
		(1) update into redis user's status
		(2) push to Redis Channel so that the listening function can know --> allow
	*/

	currentRide.RideStatus = entity.RIDE_STATUS_ACCEPTED
	currentRide.UpdateAt = time.Now()

	if err = rui.RedisDataService.SetUserStatus(ctx, input.DriverID.String(), entity.USER_STATUS_WITH_RIDE); err != nil {
		return resp, err
	}

	if err = rui.RedisDataService.SetRide(ctx, currentRide.RideID.String(), currentRide); err != nil {
		return resp, err
	}

	if err = rui.RedisDataService.PublishNewRideRequest(ctx, currentRide); err != nil {
		return resp, err
	}

	return resp, nil
}

/*
Status Updates (State Transitions)
Driver Arrived: Driver is at pickup point. Trigger "Waiting" timer.
Start Trip: Passenger enters car. Status -> IN_PROGRESS.
End Trip: Destination reached. Status -> COMPLETED.
*/
func (rui *RideUsecaseService) CancelRide(ctx context.Context, input usecase_dto.CancelRideInput) (usecase_dto.CancelRideOutput, error) {
	var (
		err  error
		resp usecase_dto.CancelRideOutput
	)

	if err = rui.updateRideStatus(ctx, updateRideStatusParams{
		RideID:        input.RideID,
		NewRideStatus: entity.RIDE_STATUS_CANCELLED,
		NewUserStatus: entity.USER_STATUS_WAITING,
	}); err != nil {
		return resp, err
	}

	return usecase_dto.CancelRideOutput{
		RideID:     input.RideID,
		RideStatus: entity.RIDE_STATUS_CANCELLED,
	}, nil
}

/*
@Logic: Driver taps "Accept".
@Tech: Database Transaction (Optimistic Locking). "Update ride set driver_id = X where id = Y and driver_id IS NULL".
@Outcome: If successful, status changes to ACCEPTED. Notify Passenger.
*/
func (rui *RideUsecaseService) SetDriverArrived(ctx context.Context, input usecase_dto.ArriveRideInput) (usecase_dto.StartRideOutput, error) {
	var (
		err error
	)

	if err = rui.updateRideStatus(ctx, updateRideStatusParams{
		RideID:        input.RideID,
		NewRideStatus: entity.RIDE_STATUS_ARRIVED,
		NewUserStatus: entity.USER_STATUS_WITH_RIDE,
	}); err != nil {

	}

	return usecase_dto.StartRideOutput{
		RideID:     input.RideID,
		RideStatus: entity.RIDE_STATUS_ARRIVED,
	}, nil
}

/*
@Logic: Driver taps "Accept".
@Tech: Database Transaction (Optimistic Locking). "Update ride set driver_id = X where id = Y and driver_id IS NULL".
@Outcome: If successful, status changes to ACCEPTED. Notify Passenger.
*/
func (rui *RideUsecaseService) StartRide(ctx context.Context, input usecase_dto.StartRideInput) (usecase_dto.StartRideOutput, error) {
	var (
		err  error
		resp usecase_dto.StartRideOutput
	)

	if err = rui.updateRideStatus(ctx, updateRideStatusParams{
		RideID:        input.RideID,
		NewRideStatus: entity.RIDE_STATUS_IN_PROGRESS,
		NewUserStatus: entity.USER_STATUS_WITH_RIDE,
	}); err != nil {
		return resp, err
	}

	return usecase_dto.StartRideOutput{
		RideID:     input.RideID,
		RideStatus: entity.RIDE_STATUS_IN_PROGRESS,
	}, nil
}

/*
@Logic: Passenger rates Driver (and vice versa).
@Tech: Store in a ratings table. Asynchronously update the Driver's average score in the User Service (via gRPC/Event).
*/
func (rui *RideUsecaseService) CompleteRide(ctx context.Context, input usecase_dto.CompleteRideRequest) (usecase_dto.CompleteRideResponse, error) {
	var (
		err  error
		resp usecase_dto.CompleteRideResponse
	)

	if err = rui.updateRideStatus(ctx, updateRideStatusParams{
		RideID:        input.RideID,
		NewRideStatus: entity.RIDE_STATUS_COMPLETED,
		NewUserStatus: entity.USER_STATUS_WITH_RIDE,
	}); err != nil {
		return resp, err
	}

	return usecase_dto.CompleteRideResponse{
		RideID:     input.RideID,
		RideStatus: entity.RIDE_STATUS_COMPLETED,
	}, nil
}

// func (rui *RideUsecaseService) setRedisRide(ctx context.Context, ride entity.Ride) error {

// 	if err = rui.RedisDataService.SetRide(ctx, input.RideID.String(), entity.RIDE_STATUS_ACCEPTED); err != nil {
// 		return resp, err
// 	}
// 	return nil
// }

func (rui *RideUsecaseService) getRide(ctx context.Context, rideId uuid.UUID) (entity.Ride, error) {

	var (
		resp entity.Ride
		err  error
	)

	// get the ride
	ride, err := rui.RedisDataService.GetRide(ctx, rideId.String())
	if err != nil {
		return resp, err
	}

	if ride.RideID.String() != "" {
		return resp, nil
	}

	// check if ride is valid
	currentRide, err := rui.DataService.GetRide(ctx, rideId)
	if err != nil {
		return resp, err
	}

	return entity.Ride{
		RideID:       currentRide.ID,
		UserID:       currentRide.UserID,
		DriverID:     currentRide.DriverID,
		PickupPoint:  currentRide.DropoffPoint,
		DropoffPoint: currentRide.DropoffPoint,
		CreatedAt:    currentRide.CreatedAt.Time,
		UpdateAt:     currentRide.UpdatedAt.Time,
	}, nil

}

type updateRideStatusParams struct {
	RideID        uuid.UUID
	NewUserStatus entity.UserStatus
	NewRideStatus entity.RideStatus
}

func (rui *RideUsecaseService) updateRideStatus(ctx context.Context, input updateRideStatusParams) error {
	/*
		--tx--
		UpdateRideStatus --> Postgres
		CreateRideAudit --> Postgres
		--tx--
	*/

	ride, err := rui.getRide(ctx, input.RideID)
	if err != nil {
		return err
	}

	transactionClosure := func(ctx context.Context, queries postgis.Querier) error {
		if err = rui.DataService.UpdateRideStatus(ctx, postgis.UpdateRideStatusParams{
			ID:         input.RideID,
			RideStatus: postgis.RideStatus(input.NewRideStatus.DBString()),
		}); err != nil {
			return err
		}

		if err = rui.DataService.CreateAuditLog(ctx, postgis.CreateAuditLogParams{
			RideID:    input.RideID,
			OldStatus: postgis.RideStatus(ride.RideStatus.DBString()),
			NewStatus: postgis.RideStatus(entity.RIDE_STATUS_ARRIVED.DBString()),
			ActionBy:  ride.DriverID,
			// current location
			Note: pgtype.Text{
				String: "",
				Valid:  true,
			},
		}); err != nil {
			return err
		}

		return nil
	}

	if err = rui.DataService.ExecTx(ctx, transactionClosure); err != nil {
		return err
	}

	// SetRedis
	if err = rui.RedisDataService.SetRide(ctx, input.RideID.String(), ride); err != nil {
		return err
	}

	if err = rui.RedisDataService.SetUserStatus(ctx, ride.DriverID.String(), input.NewUserStatus); err != nil {
		return err
	}

	ride.RideStatus = input.NewRideStatus
	if err = rui.RedisDataService.PublishNewRideRequest(ctx, ride); err != nil {
		return err
	}

	return nil
}
