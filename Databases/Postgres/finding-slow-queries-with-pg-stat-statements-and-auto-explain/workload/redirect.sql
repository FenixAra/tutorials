\set id random(1, 200000)
SELECT url FROM links WHERE code = substr(md5(:id::text), 1, 10) AND deleted_at IS NULL;
