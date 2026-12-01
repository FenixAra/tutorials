\timing on
CREATE UNIQUE INDEX links_code_key ON links (code);
EXPLAIN ANALYZE SELECT url FROM links WHERE code = 'c4ca4238a0';
EXPLAIN ANALYZE SELECT url FROM links WHERE code LIKE 'c4ca%';
EXPLAIN ANALYZE SELECT url FROM links WHERE lower(code) = 'c4ca4238a0';

-- prefix search needs a pattern_ops index when the collation is not C
SELECT datcollate FROM pg_database WHERE datname = current_database();
CREATE INDEX links_code_prefix ON links (code text_pattern_ops);
EXPLAIN ANALYZE SELECT url FROM links WHERE code LIKE 'c4ca%';
DROP INDEX links_code_prefix;
