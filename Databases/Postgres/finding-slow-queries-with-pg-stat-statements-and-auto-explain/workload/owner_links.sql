\set owner random(1, 5000)
SELECT id, code, created_at FROM links WHERE owner_id = :owner ORDER BY created_at DESC LIMIT 20;
