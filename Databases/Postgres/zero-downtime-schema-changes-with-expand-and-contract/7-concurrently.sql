\timing on
-- plain CREATE INDEX blocks writes for the whole build
CREATE INDEX clicks_country_plain ON clicks (country);
DROP INDEX clicks_country_plain;

-- CONCURRENTLY lets writes continue, but can't run inside a transaction
BEGIN;
CREATE INDEX CONCURRENTLY clicks_country ON clicks (country);
ROLLBACK;

CREATE INDEX CONCURRENTLY clicks_country ON clicks (country);

-- a failed concurrent build leaves an INVALID index behind
INSERT INTO links (code, target_url, owner_id, title)
VALUES ('dupe', 'https://example.com/a', 1, 'x'), ('dupe2', 'https://example.com/a', 1, 'x');
CREATE UNIQUE INDEX CONCURRENTLY links_target_url_key ON links (target_url);
SELECT indexrelid::regclass AS index, indisvalid
FROM pg_index WHERE indrelid = 'links'::regclass;
DROP INDEX CONCURRENTLY links_target_url_key;
