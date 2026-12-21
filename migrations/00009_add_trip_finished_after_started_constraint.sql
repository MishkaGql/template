-- +goose Up

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM trips
        WHERE finished_at < started_at
    ) THEN
        RAISE EXCEPTION
            'Migration 00008 aborted: trips with finished_at earlier than started_at found';
    END IF;
END;
$$;
-- +goose StatementEnd

ALTER TABLE trips
ADD CONSTRAINT trips_finished_after_started_check CHECK (
    finished_at IS NULL OR finished_at >= started_at
) NOT VALID;

-- +goose Down
ALTER TABLE trips DROP CONSTRAINT trips_finished_after_started_check;
