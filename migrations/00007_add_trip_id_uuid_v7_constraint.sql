-- +goose Up

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM trips
        WHERE SUBSTRING(id::text FROM 15 FOR 1) != '7'
    ) THEN
        RAISE EXCEPTION
            'Migration 00007 aborted: trips with non-UUIDv7 identifiers found';
    END IF;
END;
$$;
-- +goose StatementEnd

ALTER TABLE trips
ADD CONSTRAINT trips_id_uuid_v7_check CHECK (
    SUBSTRING(id::TEXT FROM 15 FOR 1) = '7'
) NOT VALID;


-- +goose Down
ALTER TABLE trips DROP CONSTRAINT trips_id_uuid_v7_check;
