-- +goose Up
SET LOCAL lock_timeout = '3s';
ALTER TABLE links ADD COLUMN expires_at TIMESTAMPTZ;

-- +goose Down
SET LOCAL lock_timeout = '3s';
ALTER TABLE links DROP COLUMN expires_at;
