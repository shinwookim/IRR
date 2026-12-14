-- name: ListStreams :many
SELECT *
FROM streams
ORDER BY name COLLATE NOCASE;
