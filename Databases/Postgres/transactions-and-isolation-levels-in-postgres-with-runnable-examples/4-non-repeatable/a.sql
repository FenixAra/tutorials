\set QUIET on
BEGIN;
SELECT clicks FROM link_stats WHERE code = 'abc123';
SELECT pg_sleep(1) \g /dev/null
SELECT clicks FROM link_stats WHERE code = 'abc123';
COMMIT;
BEGIN ISOLATION LEVEL REPEATABLE READ;
SELECT clicks FROM link_stats WHERE code = 'abc123';
SELECT pg_sleep(1) \g /dev/null
SELECT clicks FROM link_stats WHERE code = 'abc123';
COMMIT;
