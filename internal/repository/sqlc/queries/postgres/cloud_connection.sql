-- Spec 100: cloud connections and resource origins.
-- Only GetCloudConnectionToken and the rekey queries read token_enc; every other
-- query lists its columns so the ciphertext is never loaded by accident.

-- name: CreateCloudConnection :exec
INSERT INTO cloud_connections (id, provider, name, token_enc, token_fingerprint, status, status_reason, read_only_verified, last_used_ms, created_by, created_ms, updated_ms)
VALUES (sqlc.arg('id'), sqlc.arg('provider'), sqlc.arg('name'), sqlc.arg('token_enc'), sqlc.arg('token_fingerprint'), sqlc.arg('status'), sqlc.arg('status_reason'), sqlc.arg('read_only_verified'), sqlc.arg('last_used_ms'), sqlc.arg('created_by'), sqlc.arg('created_ms'), sqlc.arg('updated_ms'));

-- name: FindCloudConnectionByID :one
SELECT id, provider, name, status, status_reason, read_only_verified, last_used_ms, created_by, created_ms, updated_ms
FROM cloud_connections WHERE id = sqlc.arg('id');

-- name: ListCloudConnections :many
SELECT id, provider, name, status, status_reason, read_only_verified, last_used_ms, created_by, created_ms, updated_ms
FROM cloud_connections ORDER BY name ASC;

-- name: ListCloudConnectionsByCreator :many
SELECT id, provider, name, status, status_reason, read_only_verified, last_used_ms, created_by, created_ms, updated_ms
FROM cloud_connections WHERE created_by = sqlc.arg('created_by') ORDER BY name ASC;

-- name: GetCloudConnectionToken :one
SELECT token_enc FROM cloud_connections WHERE id = sqlc.arg('id');

-- name: CloudConnectionIDByFingerprint :one
SELECT id FROM cloud_connections
WHERE provider = sqlc.arg('provider') AND token_fingerprint = sqlc.arg('token_fingerprint');

-- name: RenameCloudConnection :execrows
UPDATE cloud_connections SET name = sqlc.arg('name'), updated_ms = sqlc.arg('updated_ms') WHERE id = sqlc.arg('id');

-- name: ReplaceCloudConnectionToken :execrows
UPDATE cloud_connections
SET token_enc = sqlc.arg('token_enc'), token_fingerprint = sqlc.arg('token_fingerprint'),
    read_only_verified = sqlc.arg('read_only_verified'), status = sqlc.arg('status'),
    status_reason = sqlc.arg('status_reason'), last_used_ms = sqlc.arg('last_used_ms'),
    updated_ms = sqlc.arg('updated_ms')
WHERE id = sqlc.arg('id');

-- name: SetCloudConnectionStatus :execrows
UPDATE cloud_connections
SET status = sqlc.arg('status'), status_reason = sqlc.arg('status_reason'),
    read_only_verified = sqlc.arg('read_only_verified'), last_used_ms = sqlc.arg('last_used_ms'),
    updated_ms = sqlc.arg('updated_ms')
WHERE id = sqlc.arg('id');

-- name: DeleteCloudConnection :execrows
DELETE FROM cloud_connections WHERE id = sqlc.arg('id');

-- name: InsertResourceOrigin :exec
INSERT INTO resource_origins (resource_id, provider, external_key, connection_id, connection_name, created_ms)
VALUES (sqlc.arg('resource_id'), sqlc.arg('provider'), sqlc.arg('external_key'), sqlc.arg('connection_id'), sqlc.arg('connection_name'), sqlc.arg('created_ms'));

-- Live origins only: a monitor that was deleted (is_active = 0) no longer counts.
-- name: ListLiveResourceOrigins :many
SELECT o.resource_id, o.provider, o.external_key, o.connection_id, o.connection_name, o.created_ms
FROM resource_origins o
JOIN resources r ON r.id = o.resource_id
WHERE o.provider = sqlc.arg('provider') AND r.is_active = TRUE
ORDER BY o.external_key ASC;

-- The origin of one live monitor, for the monitor detail view.
-- name: FindResourceOriginByResource :one
SELECT o.resource_id, o.provider, o.external_key, o.connection_id, o.connection_name, o.created_ms
FROM resource_origins o
JOIN resources r ON r.id = o.resource_id
WHERE o.resource_id = sqlc.arg('resource_id') AND r.is_active = TRUE;

-- Frees the item of a deleted monitor so it can be imported again.
-- name: DeleteStaleResourceOrigin :execrows
DELETE FROM resource_origins
WHERE provider = sqlc.arg('provider') AND external_key = sqlc.arg('external_key')
  AND resource_id IN (SELECT id FROM resources WHERE is_active = FALSE);

-- name: ClearResourceOriginsConnection :execrows
UPDATE resource_origins SET connection_id = '' WHERE connection_id = sqlc.arg('connection_id');

-- name: CountLiveOriginsForConnection :one
SELECT COUNT(*) FROM resource_origins o
JOIN resources r ON r.id = o.resource_id
WHERE o.connection_id = sqlc.arg('connection_id') AND r.is_active = TRUE;

-- name: ListCloudTokensForRekey :many
SELECT id, token_enc FROM cloud_connections
WHERE id > sqlc.arg('after_id')
ORDER BY id
LIMIT sqlc.arg('page_size');

-- name: SwapCloudTokenForRekey :execrows
UPDATE cloud_connections
SET token_enc = sqlc.arg('new_value')
WHERE id = sqlc.arg('id') AND token_enc = sqlc.arg('old_value');
