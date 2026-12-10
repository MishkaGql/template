-- +goose NO TRANSACTION

-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS trips_driver_id_one_active_trip_key;
CREATE UNIQUE INDEX CONCURRENTLY trips_driver_id_one_active_trip_key
    ON trips (driver_id) WHERE status = 'active';

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS trips_driver_id_one_active_trip_key;
