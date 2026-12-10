-- +goose NO TRANSACTION

-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS trips_user_id_one_active_trip_key;
CREATE UNIQUE INDEX CONCURRENTLY trips_user_id_one_active_trip_key
    ON trips (user_id) WHERE status = 'active';

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS trips_user_id_one_active_trip_key;
