-- name: GetRecording :one
SELECT *
FROM recordings
WHERE id = ?;

-- name: GetRecordingByScheduleAndStart :one
SELECT *
FROM recordings
WHERE schedule_id = ? and scheduled_start = ?;
