-- name: GetBlob :one
SELECT data FROM blobs WHERE key = $1;

-- name: PutBlob :exec
INSERT INTO blobs (key, data) VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET data = excluded.data, updated_at = now();

-- LockBlob makes others who lock the key wait for the end of the transaction,
-- also when there is no row yet.
-- name: LockBlob :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(key)::text, 0));
