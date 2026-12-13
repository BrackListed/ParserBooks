-- +goose Up
ALTER TABLE IF EXISTS materials
DROP COLUMN IF EXISTS temporary_id,
ADD COLUMN temporary_id UUID;

-- +goose Down
ALTER TABLE IF EXISTS materials
ADD COLUMN IF NOT EXISTS temporary_id TEXT,
DROP COLUMN IF EXISTS temporary_id;