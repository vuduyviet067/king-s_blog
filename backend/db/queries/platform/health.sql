-- name: DatabaseTime :one
-- Used by the readiness probe: proves the pool can run a real query.
SELECT now()::timestamptz AS now;
