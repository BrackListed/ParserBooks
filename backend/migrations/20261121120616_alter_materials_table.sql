-- +goose Up
ALTER TABLE IF EXISTS materials
ADD temporary BOOLEAN,
ADD temporary_id TEXT;
-- +goose Down
ALTER TABLE IF EXISTS materials
DROP COLUMN temporary,
DROP COLUMN temporary_id;

