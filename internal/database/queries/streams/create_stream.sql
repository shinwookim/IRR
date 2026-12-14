-- name: CreateStream :one
INSERT INTO streams (name, stream_url)
VALUES (?, ?)
RETURNING *;
