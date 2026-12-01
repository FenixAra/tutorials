\timing on
SET lock_timeout = '2s';
-- expand: new column, plus a trigger so writes from the old code reach it
ALTER TABLE links ADD COLUMN target_url text;

CREATE FUNCTION links_sync_target_url() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.target_url IS NULL THEN
        NEW.target_url := NEW.url;          -- old code wrote url only
    ELSIF NEW.url IS NULL OR NEW.url IS DISTINCT FROM NEW.target_url THEN
        NEW.url := NEW.target_url;          -- new code wrote target_url
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER links_sync_target_url
BEFORE INSERT OR UPDATE ON links
FOR EACH ROW EXECUTE FUNCTION links_sync_target_url();

-- old code keeps inserting with url only
INSERT INTO links (code, url, owner_id, title)
VALUES ('oldapp0001', 'https://example.com/from-old-code', 1, 'untitled')
RETURNING code, url, target_url;
