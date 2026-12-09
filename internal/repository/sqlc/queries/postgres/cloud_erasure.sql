-- Spec 100 / 095: account erasure removes the connections the user created.

-- name: ClearOriginsForCreatorConnections :execrows
UPDATE resource_origins SET connection_id = ''
WHERE connection_id IN (SELECT id FROM cloud_connections WHERE created_by = sqlc.arg('created_by'));

-- name: DeleteCloudConnectionsByCreator :execrows
DELETE FROM cloud_connections WHERE created_by = sqlc.arg('created_by');
