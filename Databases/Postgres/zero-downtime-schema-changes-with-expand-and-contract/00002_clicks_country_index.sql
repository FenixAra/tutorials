-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY clicks_country ON clicks (country);

-- +goose Down
DROP INDEX CONCURRENTLY clicks_country;
