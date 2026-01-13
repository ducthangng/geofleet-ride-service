create database geofleet_rides;

set search_path = geofleet_rides;

-- Now you are inside the 'geofleet_ride' DATABASE
-- 1. Create a Schema (Optional, or just use public)
CREATE SCHEMA IF NOT EXISTS rideservice;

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

CREATE TABLE IF NOT EXISTS rides (
    -- ID for indexing
    id UUID PRIMARY KEY default uuid_generate_v4(),

    -- Participants
    passenger_id UUID NOT NULL,
    driver_id UUID, -- nullable until a driver is found

    -- Locations (PostGIS Geography for Meter calculations)
    -- SRID 4326 is standard GPS (Lat/Lon)
    pickup_point GEOGRAPHY(POINT, 4326) NOT NULL,
    dropoff_point GEOGRAPHY(POINT, 4326) NOT NULL,

    -- Ride status
    status ride_status NOT NULL DEFAULT 'CREATED',

    -- Address for display
    pickup_address TEXT NOT NULL,
    dropoff_address TEXT NOT NULL,

    -- Financial info
    estimated_fare NUMERIC(10, 2) NOT NULL, -- before fare, traffic jam, estimate at that moment only
    final_fare NUMERIC(10, 2),              -- The actual price paid (traffic, detours)
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    payment_method payment_method NOT NULL DEFAULT 'CASH',

     -- Metadata
    cancel_reason TEXT, -- "Driver requested", "Changed mind", etc.

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 4. Ride Logs (Audit Trail)
-- This table is IMMUTABLE (Insert only). It tells the story of the ride.
CREATE TABLE ride_audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ride_id UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,

    -- What changed?
    old_status ride_status, -- Nullable (for initial creation)
    new_status ride_status NOT NULL,

    -- Who did it?
    action_by UUID, -- User ID, Driver ID, or System ID (Null for system)
    note TEXT,      -- "Driver timeout", "User cancelled"

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 6. Indexes (Crucial for Performance)
-- Find active rides for a user quickly
CREATE INDEX idx_rides_passenger ON rides(passenger_id);
CREATE INDEX idx_rides_driver ON rides(driver_id);
-- Find "MATCHING" rides quickly
CREATE INDEX idx_rides_status ON rides(status);
-- Geospatial Index: Find rides starting near a point (for analytics/matching)
CREATE INDEX idx_rides_pickup_geo ON rides USING GIST(pickup_point);