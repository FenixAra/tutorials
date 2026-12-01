\timing on
-- the stats page query: clicks for one link in the last 7 days, newest first
EXPLAIN ANALYZE
SELECT clicked_at, country FROM clicks
WHERE link_id = 4242 AND clicked_at > now() - interval '7 days'
ORDER BY clicked_at DESC;

-- wrong order first
CREATE INDEX clicks_at_link ON clicks (clicked_at, link_id);
EXPLAIN ANALYZE
SELECT clicked_at, country FROM clicks
WHERE link_id = 4242 AND clicked_at > now() - interval '7 days'
ORDER BY clicked_at DESC;
DROP INDEX clicks_at_link;

-- equality column first, range column second
CREATE INDEX clicks_link_at ON clicks (link_id, clicked_at);
EXPLAIN ANALYZE
SELECT clicked_at, country FROM clicks
WHERE link_id = 4242 AND clicked_at > now() - interval '7 days'
ORDER BY clicked_at DESC;

-- the leading column alone still works
EXPLAIN ANALYZE SELECT count(*) FROM clicks WHERE link_id = 4242;
-- only the second column
EXPLAIN ANALYZE SELECT count(*) FROM clicks WHERE clicked_at > now() - interval '1 hour';

-- Postgres 18 skip scan: low-cardinality leading column
CREATE INDEX clicks_country_at ON clicks (country, clicked_at);
EXPLAIN ANALYZE SELECT count(*) FROM clicks WHERE clicked_at > now() - interval '1 hour';
DROP INDEX clicks_country_at;
