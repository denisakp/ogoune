-- name: CreateLocation :exec
INSERT INTO check_locations (id, name, credential_hash, credential_prefix, is_active, capabilities, state, alerted, created_ms, updated_ms)
VALUES (sqlc.arg('id'), sqlc.arg('name'), sqlc.arg('credential_hash'), sqlc.arg('credential_prefix'), sqlc.arg('is_active'), sqlc.arg('capabilities'), sqlc.arg('state'), sqlc.arg('alerted'), sqlc.arg('created_ms'), sqlc.arg('updated_ms'));

-- name: FindLocationByID :one
SELECT * FROM check_locations WHERE id = sqlc.arg('id');

-- name: FindActiveLocationByCredentialHash :one
SELECT * FROM check_locations
WHERE credential_hash = sqlc.arg('credential_hash') AND is_active = 1;

-- name: ListLocations :many
SELECT * FROM check_locations ORDER BY name ASC;

-- name: UpdateLocation :execrows
UPDATE check_locations
SET name = sqlc.arg('name'), is_active = sqlc.arg('is_active'), updated_ms = sqlc.arg('updated_ms')
WHERE id = sqlc.arg('id');

-- name: UpdateLocationCredential :execrows
UPDATE check_locations
SET credential_hash = sqlc.arg('credential_hash'), credential_prefix = sqlc.arg('credential_prefix'), updated_ms = sqlc.arg('updated_ms')
WHERE id = sqlc.arg('id');

-- name: DeleteLocation :execrows
DELETE FROM check_locations WHERE id = sqlc.arg('id');

-- name: TouchLocationSeen :execrows
UPDATE check_locations
SET last_seen_ms = sqlc.arg('seen_ms'), capabilities = sqlc.arg('capabilities'), capabilities_ms = sqlc.arg('seen_ms'),
    state = 'online', offline_since_ms = NULL, updated_ms = sqlc.arg('seen_ms')
WHERE id = sqlc.arg('id');

-- name: UpdateLocationLiveness :execrows
UPDATE check_locations
SET state = sqlc.arg('state'), offline_since_ms = sqlc.arg('offline_since_ms'), alerted = sqlc.arg('alerted'), updated_ms = sqlc.arg('updated_ms')
WHERE id = sqlc.arg('id');

-- name: ListResourceLocations :many
SELECT * FROM resource_locations WHERE resource_id = sqlc.arg('resource_id') ORDER BY location_id ASC;

-- name: DeleteResourceLocations :exec
DELETE FROM resource_locations WHERE resource_id = sqlc.arg('resource_id');

-- name: InsertResourceLocation :exec
INSERT INTO resource_locations (resource_id, location_id, allow_credentials, unsupported_alerted)
VALUES (sqlc.arg('resource_id'), sqlc.arg('location_id'), sqlc.arg('allow_credentials'), sqlc.arg('unsupported_alerted'));

-- name: UpsertResourceLocationRule :exec
INSERT INTO resource_location_rules (resource_id, required)
VALUES (sqlc.arg('resource_id'), sqlc.arg('required'))
ON CONFLICT (resource_id) DO UPDATE SET required = excluded.required;

-- name: DeleteResourceLocationRule :exec
DELETE FROM resource_location_rules WHERE resource_id = sqlc.arg('resource_id');

-- name: GetResourceLocationRule :one
SELECT required FROM resource_location_rules WHERE resource_id = sqlc.arg('resource_id');

-- name: ListResourceIDsForLocation :many
SELECT resource_id FROM resource_locations WHERE location_id = sqlc.arg('location_id') ORDER BY resource_id ASC;

-- name: DeleteLocationAssignments :exec
DELETE FROM resource_locations WHERE location_id = sqlc.arg('location_id');

-- name: CountRemoteResourceLocations :one
SELECT COUNT(*) FROM resource_locations
WHERE resource_id = sqlc.arg('resource_id') AND location_id <> 'main';

-- name: MarkUnsupportedAlerted :exec
UPDATE resource_locations SET unsupported_alerted = 1
WHERE resource_id = sqlc.arg('resource_id') AND location_id = sqlc.arg('location_id');

-- name: CreateCheckRound :exec
INSERT INTO check_rounds (id, resource_id, started_ms, closed_ms, required, total, outcome)
VALUES (sqlc.arg('id'), sqlc.arg('resource_id'), sqlc.arg('started_ms'), sqlc.arg('closed_ms'), sqlc.arg('required'), sqlc.arg('total'), sqlc.arg('outcome'));

-- name: CloseCheckRound :execrows
UPDATE check_rounds SET closed_ms = sqlc.arg('closed_ms'), outcome = sqlc.arg('outcome')
WHERE id = sqlc.arg('id');

-- name: FindCheckRound :one
SELECT * FROM check_rounds WHERE id = sqlc.arg('id');

-- name: InsertRoundResult :execrows
INSERT INTO check_round_results (round_id, location_id, status, response_time_ms, cause, received_ms, late)
VALUES (sqlc.arg('round_id'), sqlc.arg('location_id'), sqlc.arg('status'), sqlc.arg('response_time_ms'), sqlc.arg('cause'), sqlc.arg('received_ms'), sqlc.arg('late'))
ON CONFLICT (round_id, location_id) DO NOTHING;

-- name: ListRoundResults :many
SELECT * FROM check_round_results WHERE round_id = sqlc.arg('round_id') ORDER BY location_id ASC;

-- name: ListLatestRoundResults :many
SELECT r.round_id, r.location_id, r.status, r.response_time_ms, r.cause, r.received_ms, r.late
FROM check_round_results r
JOIN check_rounds ro ON ro.id = r.round_id
WHERE ro.resource_id = sqlc.arg('resource_id')
  AND r.received_ms = (
    SELECT MAX(r2.received_ms)
    FROM check_round_results r2
    JOIN check_rounds ro2 ON ro2.id = r2.round_id
    WHERE ro2.resource_id = ro.resource_id AND r2.location_id = r.location_id
  )
ORDER BY r.location_id ASC, r.round_id DESC;

-- name: DeleteRoundResultsBefore :exec
DELETE FROM check_round_results
WHERE round_id IN (SELECT id FROM check_rounds WHERE started_ms < sqlc.arg('before_ms'));

-- name: DeleteRoundsBefore :exec
DELETE FROM check_rounds WHERE started_ms < sqlc.arg('before_ms');

-- name: EnqueueLocationRequest :exec
INSERT INTO location_check_requests (id, round_id, resource_id, location_id, created_ms, claimed_ms, expires_ms)
VALUES (sqlc.arg('id'), sqlc.arg('round_id'), sqlc.arg('resource_id'), sqlc.arg('location_id'), sqlc.arg('created_ms'), sqlc.arg('claimed_ms'), sqlc.arg('expires_ms'));

-- name: ListClaimableLocationRequests :many
SELECT * FROM location_check_requests
WHERE location_id = sqlc.arg('location_id') AND claimed_ms IS NULL AND expires_ms > sqlc.arg('now_ms')
ORDER BY created_ms ASC, id ASC
LIMIT sqlc.arg('max_rows');

-- name: ClaimLocationRequest :execrows
UPDATE location_check_requests SET claimed_ms = sqlc.arg('claimed_ms')
WHERE id = sqlc.arg('id') AND claimed_ms IS NULL;

-- name: FindLocationRequest :one
SELECT * FROM location_check_requests WHERE id = sqlc.arg('id');

-- name: DeleteExpiredLocationRequests :exec
DELETE FROM location_check_requests WHERE expires_ms < sqlc.arg('before_ms');
