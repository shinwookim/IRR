-- name: ListRecordings :many
SELECT *
FROM recordings;

-- name: ListRecordingsByStream :many
SELECT *
FROM recordings
WHERE stream_id = ?;

-- name: ListRecordingsByStatus :many
SELECT *
FROM recordings
WHERE status = ?;
