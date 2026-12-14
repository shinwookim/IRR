-- name: UpdateStream :one
UPDATE streams
SET name = ?, stream_url = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;
