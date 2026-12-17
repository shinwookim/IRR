-- name: GetRecording :one
SELECT *
FROM recordings
WHERE id = ?;

-- name: GetRecordingByScheduleAndStart :one
SELECT *
FROM recordings
WHERE schedule_id = ? and scheduled_start = ?;


-- name: GetDueRecordings :many
SELECT id
FROM recordings
WHERE status = 'scheduled'
    AND scheduled_start <= sqlc.arg(now)
    AND scheduled_end > sqlc.arg(now)
ORDER BY scheduled_start ASC
LIMIT sqlc.arg(limit);
