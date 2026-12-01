\set QUIET on
SELECT pg_sleep(1) \g /dev/null
\timing on
-- a normal redirect lookup from the app
SELECT url FROM links WHERE code = 'c4ca4238a0';
