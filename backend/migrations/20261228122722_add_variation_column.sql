-- +goose Up
ALTER TABLE IF EXISTS materials
ADD is_variation BOOLEAN;
-- +goose Down
ALTER TABLE IF EXISTS materials
DROP COLUMN is_variation;