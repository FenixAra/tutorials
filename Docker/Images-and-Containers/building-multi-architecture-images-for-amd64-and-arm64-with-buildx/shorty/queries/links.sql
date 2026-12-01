-- name: CreateLink :one
-- ON CONFLICT DO NOTHING returns no row when the code is taken;
-- the Go side sees pgx.ErrNoRows and tries another code.
INSERT INTO links (code, url)
VALUES ($1, $2)
ON CONFLICT (code) DO NOTHING
RETURNING id, code, url, clicks, created_at;

-- name: GetLinkByCode :one
SELECT id, code, url, clicks, created_at
FROM links
WHERE code = $1;

-- name: AddClicks :exec
UPDATE links
SET clicks = clicks + sqlc.arg(delta)
WHERE code = sqlc.arg(code);

-- name: DeleteLink :execrows
DELETE FROM links
WHERE code = $1;
