-- name: GetRecording :one
SELECT *
FROM recordings
WHERE id = ?;
