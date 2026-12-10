-- +goose Up
COMMENT ON COLUMN trips.id IS 'Только v7';
COMMENT ON COLUMN trips.price IS 'Цена в RUB. Хранится в РУБЛЯХ';
COMMENT ON COLUMN trips.updated_at IS 'Дефолт есть, но дальше sql явно указываем. Триггера нет';