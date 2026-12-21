-- +goose Up

-- дропаем в 00009
ALTER TABLE trips
VALIDATE CONSTRAINT trips_finished_after_started_check;
