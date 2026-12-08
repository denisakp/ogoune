-- Spec 097: raw (still encrypted) values for the `ogoune rekey` command.
-- These queries deliberately bypass the decrypting repository wrappers.
-- Updates are compare-and-swap: they only apply when the column still holds
-- the value that was read, so a concurrent user edit is never overwritten.

-- name: ListChannelConfigsForRekey :many
SELECT id, config FROM notification_channels
WHERE id > sqlc.arg('after_id')
ORDER BY id
LIMIT sqlc.arg('page_size');

-- name: SwapChannelConfigForRekey :execrows
UPDATE notification_channels
SET config = sqlc.arg('new_value')
WHERE id = sqlc.arg('id') AND config = sqlc.arg('old_value');

-- name: ListCredentialsForRekey :many
SELECT id, password, options FROM resource_credentials
WHERE id > sqlc.arg('after_id')
ORDER BY id
LIMIT sqlc.arg('page_size');

-- name: SwapCredentialPasswordForRekey :execrows
UPDATE resource_credentials
SET password = sqlc.arg('new_value')
WHERE id = sqlc.arg('id') AND password = sqlc.arg('old_value');

-- name: SwapCredentialOptionsForRekey :execrows
UPDATE resource_credentials
SET options = sqlc.arg('new_value')
WHERE id = sqlc.arg('id') AND options = sqlc.arg('old_value');

-- Spec 098: the two-factor secret. Pre-098 values are clear base32.
-- name: ListUsersTwoFactorSecretForRekey :many
SELECT id, two_factor_secret FROM users
WHERE id > sqlc.arg('after_id')
ORDER BY id
LIMIT sqlc.arg('page_size');

-- name: SwapUserTwoFactorSecretForRekey :execrows
UPDATE users
SET two_factor_secret = sqlc.arg('new_value')
WHERE id = sqlc.arg('id') AND two_factor_secret = sqlc.arg('old_value');

-- name: AnyErasureRecord :many
SELECT id FROM erasure_records LIMIT 1;
