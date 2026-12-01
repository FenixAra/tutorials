\set QUIET on
BEGIN;
SELECT clicks FROM link_stats WHERE code = 'abc123' FOR UPDATE;
SELECT pg_sleep(1) \g /dev/null
UPDATE link_stats SET clicks = 11 WHERE code = 'abc123';
COMMIT;
