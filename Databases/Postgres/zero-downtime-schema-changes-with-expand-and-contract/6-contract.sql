\timing on
SET lock_timeout = '2s';
-- new code writes target_url only
INSERT INTO links (code, target_url, owner_id, title)
VALUES ('newapp0001', 'https://example.com/from-new-code', 1, 'untitled')
RETURNING code, url, target_url;

-- contract, once no running code reads or writes url any more
BEGIN;
DROP TRIGGER links_sync_target_url ON links;
DROP FUNCTION links_sync_target_url();
ALTER TABLE links DROP COLUMN url;
COMMIT;
