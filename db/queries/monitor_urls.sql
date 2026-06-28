-- name: GetURLCurrentStatus :one
SELECT current_status FROM urls WHERE id = $1;

-- name: UpdateURLCurrentStatus :exec
UPDATE urls SET current_status = $2 WHERE id = $1;
