\timing on
-- dashboard: an owner's active links, newest first
EXPLAIN ANALYZE
SELECT id, code, url FROM links
WHERE owner_id = 77 AND deleted_at IS NULL
ORDER BY created_at DESC LIMIT 20;

CREATE INDEX links_owner_full ON links (owner_id, created_at DESC);
CREATE INDEX links_owner_active ON links (owner_id, created_at DESC) WHERE deleted_at IS NULL;

SELECT indexrelname, pg_size_pretty(pg_relation_size(indexrelid)) AS size
FROM pg_stat_user_indexes WHERE relname = 'links' ORDER BY indexrelname;

EXPLAIN ANALYZE
SELECT id, code, url FROM links
WHERE owner_id = 77 AND deleted_at IS NULL
ORDER BY created_at DESC LIMIT 20;

-- the partial index can not answer this one
EXPLAIN SELECT id FROM links WHERE owner_id = 77 ORDER BY created_at DESC LIMIT 20;
DROP INDEX links_owner_full;
EXPLAIN SELECT id FROM links WHERE owner_id = 77 ORDER BY created_at DESC LIMIT 20;

-- unique only among live rows: a deleted code can be reused
DROP INDEX links_code_key;
CREATE UNIQUE INDEX links_code_live ON links (code) WHERE deleted_at IS NULL;
