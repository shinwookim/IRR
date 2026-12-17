-- name: ClaimRecording :execrows
UPDATE recordings
SET
    status = 'starting',
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: StartRecording :exec
UPDATE recordings
SET
    status = 'recording',
    actual_start = ?,
    file_path = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;


-- name: CompleteRecording :exec
UPDATE recordings
SET
    status = 'completed',
    actual_end = ?,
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
