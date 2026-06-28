-- name: ExistsByAddress :one
SELECT EXISTS(SELECT 1 FROM urls WHERE address = $1);

-- name: SaveURL :one
INSERT INTO urls (address, interval, threshold_value, current_status)
VALUES ($1, $2, $3, $4)
RETURNING id, address, interval, threshold_value, current_status, created_at;

-- name: GetURLCurrentStatus :one
SELECT current_status FROM urls WHERE id = $1;

-- name: ListURLs :many
SELECT
    u.id,
    u.address,
    u.interval,
    u.threshold_value,
    u.current_status,
    u.created_at,
    s.last_pinged_at,
    s.response_time_threshold_ms,
    COALESCE((SELECT response_time_ms FROM ping_results WHERE url_id = u.id ORDER BY checked_at DESC LIMIT 1), 0)::integer AS latest_response_time_ms
FROM urls u
LEFT JOIN url_schedule s ON u.id = s.url_id
ORDER BY u.created_at DESC;

-- name: GetURLByID :one
SELECT
    u.id,
    u.address,
    u.interval,
    u.threshold_value,
    u.current_status,
    u.created_at,
    s.last_pinged_at,
    s.response_time_threshold_ms,
    COALESCE((SELECT response_time_ms FROM ping_results WHERE url_id = u.id ORDER BY checked_at DESC LIMIT 1), 0)::integer AS latest_response_time_ms
FROM urls u
LEFT JOIN url_schedule s ON u.id = s.url_id
WHERE u.id = $1;
