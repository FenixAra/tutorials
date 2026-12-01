\timing on
CREATE INDEX CONCURRENTLY clicks_clicked_at ON clicks (clicked_at);
CREATE INDEX CONCURRENTLY links_owner_created ON links (owner_id, created_at DESC);
-- start fresh numbers for just these two queries
SELECT pg_stat_statements_reset(0, 0, queryid)
FROM pg_stat_statements
WHERE query LIKE 'SELECT date_trunc%' OR query LIKE 'SELECT id, code, created_at FROM links%';
