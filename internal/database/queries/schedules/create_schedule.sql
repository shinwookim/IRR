-- name: CreateSchedule :one
INSERT INTO schedules (name, stream_id, recurrence, start_time, end_time, timezone, start_date, end_date, enabled, pre_padding_secs, post_padding_secs)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;
