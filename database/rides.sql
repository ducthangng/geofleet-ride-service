
-- ride_domain
CREATE SCHEMA IF NOT EXISTS ride_service;

-- 1. Enable extentions:
-- postgis: Geospatial calculations (MUST be installed on the DB server)
-- uuid-ossp: Generating UUIDs.
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";

-- Enum for strict controls
CREATE TYPE ride_status AS ENUM (
    'CREATED', -- User requested, searching for drivers
    'MATCHING', -- System is actively pinging drivers
    'ACCEPTED', -- Driver accepted
    'ARRIVED', -- Driver is at pick-up points
    'IN_PROGRESS', -- Riders is in the car
    'COMPLETED', -- The rider & the driver arrived at the destination
    'CANCELLED' -- The rider || driver cancelled the trip
);

CREATE TYPE payment_method AS ENUM (
    'CASH',
    'WALLET',
    'CARD'
);

CREATE TABLE IF NOT EXISTS ride_service.rides (
    -- ID for indexing
    id UUID PRIMARY KEY default uuid_generate_v4(),

    -- Participants
    user_id UUID NOT NULL,
    driver_id UUID, -- nullable until a driver is found

    -- Locations (PostGIS Geography for Meter calculations)
    -- SRID 4326 is standard GPS (Lat/Lon)
    pickup_point GEOGRAPHY(POINT, 4326) NOT NULL,
    dropoff_point GEOGRAPHY(POINT, 4326) NOT NULL,

    -- Ride status
    ride_status ride_status NOT NULL DEFAULT 'CREATED',

    -- Address for display
    pickup_address TEXT NOT NULL,
    dropoff_address TEXT NOT NULL,

    -- Financial info
    estimated_fare NUMERIC(10, 2) NOT NULL DEFAULT 0, -- before fare, traffic jam, estimate at that moment only
    final_fare NUMERIC(10, 2) NOT NULL DEFAULT 0,              -- The actual price paid (traffic, detours)
    currency VARCHAR(3) NOT NULL DEFAULT 'VND',
    payment_method payment_method NOT NULL DEFAULT 'CASH',

     -- Metadata
    cancel_reason TEXT, -- "Driver requested", "Changed mind", etc.

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 4. Ride Logs (Audit Trail)
-- This table is IMMUTABLE (Insert only). It tells the story of the ride.
CREATE TABLE ride_service.ride_audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ride_id UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,

    -- What changed?
    old_status ride_status NOT NULL, -- Nullable (for initial creation)
    new_status ride_status NOT NULL,

    -- Who did it?
    action_by UUID NOT NULL, -- User ID, Driver ID, or System ID (Null for system)
    note TEXT,      -- "Driver timeout", "User cancelled"

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 6. Indexes (Crucial for Performance)
-- Find active rides for a user quickly
CREATE INDEX idx_rides_user ON ride_service.rides(user_id);
CREATE INDEX idx_rides_driver ON ride_service.rides(driver_id);
-- Find "MATCHING" rides quickly
-- CREATE INDEX idx_rides_status ON rides(status);
-- Geospatial Index: Find rides starting near a point (for analytics/matching)
-- CREATE INDEX idx_rides_pickup_geo ON ride_service.rides USING GIST(pickup_point);