-- name: UpdateSchedule :one
UPDATE schedules
SET name = ?, stream_id = ?, recurrence = ?, start_date = ?, timezone = ?, end_date = ?, start_time = ?, end_time = ?, enabled = ?, pre_padding_secs = ?, post_padding_secs = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;
