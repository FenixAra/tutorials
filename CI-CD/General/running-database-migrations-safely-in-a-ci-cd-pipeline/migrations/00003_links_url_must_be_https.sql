-- +goose Up
SET LOCAL lock_timeout = '3s';
-- NOT VALID: checks new and updated rows only, old http:// rows are left alone for now
ALTER TABLE links ADD CONSTRAINT links_url_https CHECK (url LIKE 'https://%') NOT VALID;

-- +goose Down
ALTER TABLE links DROP CONSTRAINT links_url_https;
