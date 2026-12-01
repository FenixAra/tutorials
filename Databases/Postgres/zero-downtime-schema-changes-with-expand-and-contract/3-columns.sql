\timing on
SET lock_timeout = '2s';
-- constant default: metadata only, no rewrite (Postgres 11+)
ALTER TABLE clicks ADD COLUMN source text NOT NULL DEFAULT 'web';
-- volatile default: every row gets its own value, so the table is rewritten
ALTER TABLE clicks ADD COLUMN click_uuid uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE clicks DROP COLUMN click_uuid;

-- NOT NULL on an existing column without a long ACCESS EXCLUSIVE lock
ALTER TABLE links ADD COLUMN title text;
UPDATE links SET title = 'untitled' WHERE title IS NULL;
-- Postgres 18: NOT NULL can be added as NOT VALID, checked later
ALTER TABLE links ADD CONSTRAINT links_title_not_null NOT NULL title NOT VALID;
ALTER TABLE links VALIDATE CONSTRAINT links_title_not_null;
\d links
