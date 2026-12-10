-- +goose Up
ALTER TABLE trips RENAME CONSTRAINT trips_check TO trips_status_finished_check;
ALTER TABLE trips
    DROP CONSTRAINT trips_status_check,
    ADD CONSTRAINT trips_id_uuid_v7_check CHECK (substring(id::text FROM 15 FOR 1) = '7'),
    ADD CONSTRAINT trips_finished_after_started_check CHECK (finished_at IS NULL OR finished_at >= started_at);

ALTER TABLE trip_status_history
    DROP CONSTRAINT trip_status_history_to_status_check,
    ADD CONSTRAINT trip_status_history_status_check CHECK (
        (from_status IS NULL AND to_status = 'active')
        OR (from_status IS NOT DISTINCT FROM 'active' AND to_status = 'completed')
    );

COMMENT ON COLUMN trips.id IS 'Идентификатор поездки UUIDv7';
COMMENT ON COLUMN trips.price IS 'Цена в целых рублях (RUB)';
COMMENT ON COLUMN trips.updated_at IS 'При создании заполняется по умолчанию, затем обновляется запросами сервиса';

-- +goose Down
COMMENT ON COLUMN trips.updated_at IS NULL;
COMMENT ON COLUMN trips.price IS NULL;
COMMENT ON COLUMN trips.id IS NULL;

ALTER TABLE trip_status_history
    DROP CONSTRAINT trip_status_history_status_check,
    ADD CONSTRAINT trip_status_history_to_status_check CHECK (to_status IN ('active', 'completed'));

ALTER TABLE trips
    DROP CONSTRAINT trips_id_uuid_v7_check,
    DROP CONSTRAINT trips_finished_after_started_check,
    ADD CONSTRAINT trips_status_check CHECK (status IN ('active', 'completed'));
ALTER TABLE trips RENAME CONSTRAINT trips_status_finished_check TO trips_check;
