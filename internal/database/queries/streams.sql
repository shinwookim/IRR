-- name: CreateStream :one
INSERT INTO streams (name, stream_url, source_type)
VALUES (?, ?, ?)
RETURNING id, name, stream_url, source_type, created_at, updated_at;

-- name: GetStream :one
SELECT id, name, stream_url, source_type, created_at, updated_at
FROM streams
WHERE id = ?;

-- name: ListStreams :many
SELECT id, name, stream_url, source_type, created_at, updated_at
FROM streams
ORDER BY name COLLATE NOCASE;

-- name: UpdateStream :one
UPDATE streams
SET name = ?, stream_url = ?, source_type = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, name, stream_url, source_type, created_at, updated_at;

-- name: DeleteStream :execrows
DELETE FROM streams WHERE id = ?;
