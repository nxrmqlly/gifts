-- name: GetGift :one
SELECT * FROM gifts WHERE public_id = $1;

-- name: RevealGift :one
UPDATE gifts
SET views = views + 1
WHERE public_id = $1
  AND NOT disabled
  AND (max_views IS NULL OR views < max_views)
  AND (expires_at IS NULL OR expires_at > NOW())
  AND secret_text IS NOT NULL
RETURNING public_id, message, secret_text;
