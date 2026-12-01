\set QUIET on
SELECT pg_sleep(0.5) \g /dev/null
UPDATE link_stats SET clicks = 50 WHERE code = 'abc123';
SELECT pg_sleep(1) \g /dev/null
UPDATE link_stats SET clicks = 99 WHERE code = 'abc123';
