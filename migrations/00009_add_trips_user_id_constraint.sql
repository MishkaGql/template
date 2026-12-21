-- +goose NO TRANSACTION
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
                'У юзеров есть две активные поездки - у 00009 миграции будет ошибка индекса';
        END IF;
    END;
$$;
-- +goose StatementEnd

CREATE UNIQUE INDEX CONCURRENTLY trips_user_id_one_active_trip_key
    ON trips(user_id)
    WHERE status = 'active';

-- +goose Down
DROP INDEX CONCURRENTLY trips_user_id_one_active_trip_key;
