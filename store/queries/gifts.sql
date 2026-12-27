-- name: GetGift :one
SELECT * FROM gifts WHERE public_id = $1;

-- name: ListGifts :many
SELECT * FROM gifts ORDER BY created_at DESC;

-- name: CreateGift :one
INSERT INTO gifts (
    public_id,
    message,
    secret_text,
    max_views,
    expires_at
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetGiftByID :one
SELECT * FROM gifts WHERE id = $1;


-- name: UpdateGift :one
UPDATE gifts
SET
    message = $2,
    secret_text = $3,
    max_views = $4,
    expires_at = $5,
    disabled = $6
WHERE id = $1
RETURNING *;

-- name: DeleteGift :exec
DELETE FROM gifts WHERE id = $1;


-- name: RevealGift :one
UPDATE gifts
SET views = views + 1
WHERE public_id = $1
  AND NOT disabled
  AND (max_views IS NULL OR views < max_views)
  AND (expires_at IS NULL OR expires_at > NOW())
  AND secret_text IS NOT NULL
RETURNING public_id, message, secret_text;
