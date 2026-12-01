-- +goose NO TRANSACTION
-- +goose Up
-- a failed CONCURRENTLY build leaves an INVALID index behind; drop it before trying again
DROP INDEX CONCURRENTLY IF EXISTS links_url_lower_key;
CREATE UNIQUE INDEX CONCURRENTLY links_url_lower_key ON links (lower(url));

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS links_url_lower_key;
