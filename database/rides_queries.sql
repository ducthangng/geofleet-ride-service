-- name: CreateRide :one
INSERT INTO ride_service.rides (
    user_id, 
    pickup_point, 
    dropoff_point, 
    pickup_address, 
    dropoff_address, 
    payment_method
) VALUES (
    @user_id, 
    ST_SetSRID(ST_MakePoint(@pickup_longitude::float8, @pickup_latitude::float8), 4326), -- Pickup Long, Lat
    ST_SetSRID(ST_MakePoint(@dropoff_longitude::float8, @dropoff_latitude::float8), 4326), -- Dropoff Long, Lat
    @pickup_address, 
    @dropoff_address, 
    @payment_method
)
RETURNING 
    id, user_id, 
    ST_AsBinary(pickup_point)::bytea as pickup_point,  -- cast to bytea to map to overrides
    ST_AsBinary(dropoff_point)::bytea as dropoff_point,  -- cast to bytea to map to overrides
    pickup_address, dropoff_address, payment_method, created_at;

-- name: UpdateRideLocation :exec
UPDATE ride_service.rides SET 
    pickup_point = ST_SetSRID(ST_MakePoint(@pickup_longitude::float8, @pickup_latitude::float8), 4326), -- Pickup Long, Lat
    dropoff_point = ST_SetSRID(ST_MakePoint(@dropoff_longitude::float8, @dropoff_latitude::float8), 4326), -- Dropoff Long, Lat
    pickup_address = @pickup_address,
    dropoff_address = @dropoff_address, 
    payment_method = @payment_method,
    updated_at = NOW()
WHERE id = $1;

-- name: UpdateRide :exec
UPDATE ride_service.rides SET
    driver_id = $2,
    ride_status = $3,
    updated_at = now()
WHERE id = $1;

-- name: UpdateRideStatus :exec
UPDATE ride_service.rides   
SET ride_status = $2, updated_at = now()
WHERE id = $1;

-- name: CancelRide :one
-- return all the data for status update
UPDATE ride_service.rides 
SET 
    ride_status = 'CANCELLED', 
    cancel_reason = $2,
    updated_at = now()
WHERE id = $1
RETURNING
    id, user_id, 
    ST_AsBinary(pickup_point)::bytea as pickup_point,  -- cast to bytea to map to overrides
    ST_AsBinary(dropoff_point)::bytea as dropoff_point,  -- cast to bytea to map to overrides
    pickup_address, dropoff_address, payment_method, created_at;

-- name: GetRide :one
-- Returns the ride with basic info
SELECT 
    id, user_id, driver_id, ride_status, 
    ST_AsBinary(pickup_point)::bytea as pickup_point,  -- cast to bytea to map to overrides
    ST_AsBinary(dropoff_point)::bytea as dropoff_point,  -- cast to bytea to map to overrides
    pickup_address, dropoff_address, payment_method, created_at, updated_at
FROM ride_service.rides
WHERE id = $1 LIMIT 1;

-- name: GetRidesByPassengerID :many
SELECT 
    id, user_id, driver_id, ride_status, 
    ST_AsBinary(pickup_point)::bytea as pickup_point,  -- cast to bytea to map to overrides
    ST_AsBinary(dropoff_point)::bytea as dropoff_point,  -- cast to bytea to map to overrides
    pickup_address, dropoff_address, payment_method, created_at, updated_at
FROM ride_service.rides
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: CreateAuditLog :exec
INSERT INTO ride_service.ride_audit_logs (
    ride_id, old_status, new_status, action_by, note
) VALUES (
    $1, $2, $3, $4, $5
);