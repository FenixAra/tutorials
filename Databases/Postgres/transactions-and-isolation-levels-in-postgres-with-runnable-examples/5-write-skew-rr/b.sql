\set QUIET on
SELECT pg_sleep(0.2) \g /dev/null
BEGIN ISOLATION LEVEL REPEATABLE READ;
SELECT count(*) FROM links_t WHERE owner_id = 7;
SELECT pg_sleep(0.5) \g /dev/null
-- count was 2, under the limit of 3, so add one
INSERT INTO links_t (owner_id, code) VALUES (7, 'b3');
COMMIT;
SELECT pg_sleep(0.5) \g /dev/null
SELECT count(*) FROM links_t WHERE owner_id = 7;
