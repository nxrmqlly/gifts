-- name: GetGift :one
SELECT * FROM gifts WHERE public_id = $1;
