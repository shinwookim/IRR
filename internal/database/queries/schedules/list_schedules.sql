-- name: ListSchedules :many
SELECT *
FROM schedules
ORDER BY name COLLATE NOCASE;

-- name: ListEnabledSchedules :many
SELECT *
FROM schedules
WHERE enabled = TRUE
ORDER BY name COLLATE NOCASE;
