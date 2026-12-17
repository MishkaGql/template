-- +goose Up

SET LOCAL lock_timeout = '2s'

ALTER TABLE trips
    ADD CONSTRAINT trips_id_uuid_v7_check CHECK (
        SUBSTRING(id FROM 15 FOR 1) '7'
    ) NOT VALID;

-- +goose Down
ALTER TABLE trips
    DROP CONSTRAINT trips_id_uuid_v7_check;