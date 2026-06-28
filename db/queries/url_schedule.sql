-- name: InsertSchedule :one
INSERT INTO url_schedule (url_id, interval, threshold_value, response_time_threshold_ms, ping_timeout_ms)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetScheduleByURLID :one
SELECT url_schedule.*, urls.address
FROM url_schedule
JOIN urls ON url_schedule.url_id = urls.id
WHERE url_schedule.url_id = $1;

-- name: FetchAndMarkInFlight :many
UPDATE url_schedule
SET in_flight = true, in_flight_since = now()
FROM urls
WHERE url_schedule.url_id = urls.id
  AND ((url_schedule.in_flight = false AND url_schedule.next_ping_at <= now())
   OR  (url_schedule.in_flight = true  AND url_schedule.in_flight_since <= now() - $1::interval))
RETURNING url_schedule.*, urls.address;

-- name: UpdateAfterPing :one
UPDATE url_schedule
SET
    in_flight             = false,
    in_flight_since       = NULL,
    last_pinged_at        = now(),
    next_ping_at          = now() + make_interval(secs => $2::float8),
    consecutive_failures  = $3
WHERE url_id = $1
RETURNING *;
