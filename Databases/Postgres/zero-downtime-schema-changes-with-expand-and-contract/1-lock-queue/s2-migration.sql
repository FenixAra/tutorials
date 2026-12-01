\set QUIET on
SELECT pg_sleep(0.5) \g /dev/null
\timing on
ALTER TABLE links ADD COLUMN title text;
