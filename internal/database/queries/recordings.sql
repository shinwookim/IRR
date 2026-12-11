-- name: CreateRecording :one
INSERT INTO recordings (
    stream_id,
    name,
    status,
    file_path
) VALUES (?, ?, 'starting', ?)
RETURNING *;

-- name: StartRecording :exec
UPDATE recordings
SET
    status = 'starting',
    started_at = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: CompleteRecording :exec
UPDATE recordings
SET
    status = 'completed',
    completed_at = ?,
    file_size = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: FailRecording :exec
UPDATE recordings
SET
    status = 'failed',
    error = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: GetRecording :one
SELECT *
FROM recordings
WHERE id = ?;

-- name: ListRecordings :many
SELECT *
FROM recordings;

-- name: ListRecordingsByStream :many
SELECT *
FROM recordings
WHERE stream_id = ?;
