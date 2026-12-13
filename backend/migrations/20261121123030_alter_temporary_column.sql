-- +goose Up
ALTER TABLE IF EXISTS materials
ALTER COLUMN temporary SET DEFAULT TRUE;

-- +goose Down
ALTER TABLE IF EXISTS materials
ALTER COLUMN temporary DROP DEFAULT;