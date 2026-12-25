-- +goose Up

-- +goose StatementBegin
DO $$
    BEGIN
        IF EXISTS (
           SELECT 1 FROM trips
           WHERE status = 'active'
           GROUP BY user_id
           HAVING COUNT(*) > 1
        ) THEN
            RAISE EXCEPTION
                'Migration 00009 aborted: users with multiple active trips found';
        END IF;
    END;
$$;

-- +goose StatementEnd
-- С concurently придется отключить транзакцию -> можем получить невалидный индекс
-- чинить дольше, чем подождать
-- squawk-ignore require-concurrent-index-creation
CREATE UNIQUE INDEX trips_user_id_one_active_trip_key
ON trips (user_id)
WHERE status = 'active';

-- +goose Down
-- squawk-ignore require-concurrent-index-deletion
DROP INDEX trips_user_id_one_active_trip_key;
