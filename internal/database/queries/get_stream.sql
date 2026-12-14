-- name: GetStream :one
SELECT *
FROM streams
WHERE id = ?;
