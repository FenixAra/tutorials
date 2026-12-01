\set QUIET on
BEGIN ISOLATION LEVEL REPEATABLE READ;
SELECT clicks FROM link_stats WHERE code = 'abc123';
SELECT pg_sleep(1) \g /dev/null
-- the app adds 1 to what it read: 10 + 1
UPDATE link_stats SET clicks = 11 WHERE code = 'abc123';
SELECT pg_sleep(1) \g /dev/null
COMMIT;
