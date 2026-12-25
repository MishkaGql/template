-- +goose Up

-- Дропаем в 00007
ALTER TABLE trips
VALIDATE CONSTRAINT trips_id_uuid_v7_check;
