-- +goose Up
ALTER TABLE IF EXISTS materials
ALTER COLUMN project_id DROP NOT NULL;

-- +goose Down
ALTER TABLE IF EXISTS materials
ALTER COLUMN project_id SET NOT NULL;