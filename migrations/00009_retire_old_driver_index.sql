-- +goose NO TRANSACTION

-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS trips_driver_id_status_idx;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS trips_driver_id_status_idx;
CREATE UNIQUE INDEX CONCURRENTLY trips_driver_id_status_idx
    ON trips (driver_id, status) WHERE status = 'active';
