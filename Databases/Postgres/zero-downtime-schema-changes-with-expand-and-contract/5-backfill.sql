\timing on
-- backfill in batches of 10k, one commit per batch
DO $$
DECLARE
    last_id bigint := 0;
    max_id  bigint;
    n       bigint;
BEGIN
    SELECT max(id) INTO max_id FROM links;
    WHILE last_id < max_id LOOP
        UPDATE links SET target_url = url
        WHERE id > last_id AND id <= last_id + 10000
          AND target_url IS NULL;
        GET DIAGNOSTICS n = ROW_COUNT;
        last_id := last_id + 10000;
        COMMIT;
        IF last_id % 50000 = 0 THEN
            RAISE NOTICE 'up to id %, last batch % rows', last_id, n;
        END IF;
        PERFORM pg_sleep(0.05);   -- give the app and autovacuum some room
    END LOOP;
END $$;

SELECT count(*) FILTER (WHERE target_url IS NULL) AS missing FROM links;

SET lock_timeout = '2s';
ALTER TABLE links ADD CONSTRAINT links_target_url_not_null NOT NULL target_url NOT VALID;
\d+ links
ALTER TABLE links VALIDATE CONSTRAINT links_target_url_not_null;
