-- +goose Up
ALTER TABLE materials
ALTER COLUMN project_id DROP NOT NULL;
-- +goose Down
ALTER TABLE materials
ALTER COLUMN project_id SET NOT NULL;
