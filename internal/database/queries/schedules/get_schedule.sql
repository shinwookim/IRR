-- name: GetSchedule :one
SELECT *
FROM schedules
WHERE id = ?;
