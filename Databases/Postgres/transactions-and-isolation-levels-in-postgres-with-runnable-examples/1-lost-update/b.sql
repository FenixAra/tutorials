\set QUIET on
SELECT pg_sleep(0.5) \g /dev/null
BEGIN;
SELECT clicks FROM link_stats WHERE code = 'abc123';
SELECT pg_sleep(1) \g /dev/null
-- also 10 + 1; this UPDATE waits for A to commit
\timing on
UPDATE link_stats SET clicks = 11 WHERE code = 'abc123';
\timing off
COMMIT;
SELECT clicks FROM link_stats WHERE code = 'abc123';
