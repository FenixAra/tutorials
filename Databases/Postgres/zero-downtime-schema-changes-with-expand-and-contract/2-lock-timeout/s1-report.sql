\set QUIET on
-- a slow report that keeps its transaction open
BEGIN;
SELECT count(*) FROM links;
SELECT pg_sleep(4) \g /dev/null
COMMIT;
