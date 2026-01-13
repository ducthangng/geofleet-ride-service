-- name: CreateRide :one
INSERT INTO rides (
    passenger_id, 
    pickup_point, 
    dropoff_point, 
    pickup_address, 
    dropoff_address, 
    estimated_fare, 
    final_fare,
    currency, 
    payment_method,
    status
) VALUES (
    $1, 
    ST_SetSRID(ST_MakePoint($2::float8, $3::float8), 4326)::geography, -- Pickup Long, Lat
    ST_SetSRID(ST_MakePoint($4::float8, $5::float8), 4326)::geography, -- Dropoff Long, Lat
    $6, $7, $8, $9, $10, $11, 
    'CREATED'
)
RETURNING *;

-- name: UpdateRide :one
UPDATE rides SET 
    driver_id = $2,
    pickup_point = ST_SetSRID(ST_MakePoint($3::float8, $4::float8), 4326)::geography,
    dropoff_point = ST_SetSRID(ST_MakePoint($5::float8, $6::float8), 4326)::geography,
    pickup_address = $7,
    dropoff_address = $8, 
    estimated_fare = $9,
    final_fare = $10, 
    currency = $11,
    payment_method = $12,
    cancel_reason = $13,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateRideStatus :exec
-- Updates the status and timestamp
UPDATE rides 
SET status = $2, updated_at = now()
WHERE id = $1;

-- name: CancelRide :exec
UPDATE rides 
SET 
    status = 'CANCELLED', 
    cancel_reason = $2,
    updated_at = now()
WHERE id = $1;

-- name: AssignDriver :one
-- Optimistic Locking: Only assign if currently MATCHING and no driver set
UPDATE rides 
SET 
    driver_id = $2, 
    status = 'ACCEPTED', 
    updated_at = NOW()
WHERE 
    id = $1 
    AND status = 'MATCHING' 
    AND driver_id IS NULL
RETURNING *;

-- name: GetRide :one
-- Returns the ride with basic info
SELECT 
    id, passenger_id, driver_id, status, 
    ST_X(pickup_point::geometry) as pickup_lon,
    ST_Y(pickup_point::geometry) as pickup_lat,
    ST_X(dropoff_point::geometry) as dropoff_lon,
    ST_Y(dropoff_point::geometry) as dropoff_lat,
    pickup_address, dropoff_address, estimated_fare, created_at
FROM rides
WHERE id = $1 LIMIT 1;

-- name: GetRidesByPassengerID :many
SELECT * FROM rides
WHERE passenger_id = $1
ORDER BY created_at DESC;

-- name: CreateAuditLog :exec
INSERT INTO ride_audit_logs (
    ride_id, old_status, new_status, action_by, note
) VALUES (
    $1, $2, $3, $4, $5
);