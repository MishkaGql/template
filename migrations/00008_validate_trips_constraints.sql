-- +goose Up
SET LOCAL lock_timeout = '2s'

ALTER TABLE trips
    VALIDATE CONSTRAINT trips_id_uuid_v7_check;