-- +goose Up

-- +goose StatementBegin
DO $$
    BEGIN
        IF EXISTS (
            SELECT 1 FROM trips
            WHERE SUBSTRING(id::text FROM 15 FOR 1) != '7'
        ) THEN
            RAISE EXCEPTION 'Есть поездки не с uuidv7 - 00007 миграция отменена';
        END IF;

        IF EXISTS (
           SELECT 1 FROM trips WHERE finished_at < started_at
        ) THEN
            RAISE EXCEPTION 'Есть поездки где finished_at < started_at - 00007 миграция отменена';
        END IF;
    END;
$$;
-- +goose StatementEnd

ALTER TABLE trips
    ADD CONSTRAINT trips_id_uuid_v7_check CHECK (
        SUBSTRING(id::text FROM 15 FOR 1) = '7'
    ) NOT VALID,

    ADD CONSTRAINT trips_finished_after_started_check CHECK (
        finished_at IS NULL OR finished_at >= started_at
    ) NOT VALID;

-- +goose Down
ALTER TABLE trips
    DROP CONSTRAINT trips_id_uuid_v7_check,
    DROP CONSTRAINT trips_finished_after_started_check;
