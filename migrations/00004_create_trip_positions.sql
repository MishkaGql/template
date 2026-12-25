-- +goose Up
CREATE TABLE trip_positions (
    id bigserial primary key,
    trip_id uuid not null references trips (id) on delete cascade,
    latitude double precision not null check (latitude between -90 and 90),
    longitude double precision not null check (longitude between -180 and 180),
    recorded_at timestamptz not null,
    created_at timestamptz not null default now()
);

CREATE INDEX trip_positions_trip_recorded_idx
on trip_positions (trip_id, recorded_at, id);

-- +goose Down
DROP TABLE trip_positions;
