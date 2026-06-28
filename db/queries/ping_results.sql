-- name: InsertPingResult :one
INSERT INTO ping_results (url_id, reachable, status_code, response_time_ms, timed_out, checked_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetRecentPingResults :many
SELECT id, url_id, reachable, status_code, response_time_ms, timed_out, checked_at
FROM ping_results
WHERE url_id = $1
ORDER BY checked_at DESC
LIMIT $2::int;
