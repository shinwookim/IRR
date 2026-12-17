-- name: CreateScheduledRecording :one
INSERT INTO recordings (name, stream_id, schedule_id, timezone, scheduled_start, scheduled_end)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(schedule_id, scheduled_start) DO NOTHING
RETURNING *;
