-- +goose Up
ALTER TABLE trips
    VALIDATE CONSTRAINT trips_id_uuid_v7_check,
    VALIDATE CONSTRAINT trips_finished_after_started_check;
