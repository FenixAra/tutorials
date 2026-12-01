\timing on
-- the redirect: code -> url, the hottest query in shorty
EXPLAIN ANALYZE SELECT url FROM links WHERE code = 'c4ca4238a0' AND deleted_at IS NULL;

CREATE UNIQUE INDEX links_code_live_inc ON links (code) INCLUDE (url) WHERE deleted_at IS NULL;
DROP INDEX links_code_live;
EXPLAIN ANALYZE SELECT url FROM links WHERE code = 'c4ca4238a0' AND deleted_at IS NULL;

-- touch some rows, the visibility map is no longer all-visible
UPDATE links SET url = url WHERE id % 50 = 0;
EXPLAIN ANALYZE SELECT url FROM links WHERE code BETWEEN 'c4' AND 'c5' AND deleted_at IS NULL;
VACUUM links;
EXPLAIN ANALYZE SELECT url FROM links WHERE code BETWEEN 'c4' AND 'c5' AND deleted_at IS NULL;
