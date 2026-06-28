-- name: InsertAlert :one
INSERT INTO alerts (url_id, old_status, new_status)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUnsentAlerts :many
SELECT * FROM alerts WHERE sent_at IS NULL ORDER BY created_at ASC;

-- name: MarkAlertSent :one
UPDATE alerts
SET sent_at = now()
WHERE id = $1
RETURNING *;

-- name: MarkAlertFailed :one
UPDATE alerts
SET
    attempts          = attempts + 1,
    last_attempted_at = now(),
    error             = $2
WHERE id = $1
RETURNING *;
