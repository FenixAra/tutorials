\set QUIET on
SELECT pg_sleep(0.5) \g /dev/null
BEGIN;
\timing on
SELECT clicks FROM link_stats WHERE code = 'abc123' FOR UPDATE;
\timing off
UPDATE link_stats SET clicks = 12 WHERE code = 'abc123';
COMMIT;
SELECT clicks FROM link_stats WHERE code = 'abc123';
