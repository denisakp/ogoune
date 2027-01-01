-- name: InsertEscalationRun :execrows
INSERT INTO incident_escalations (incident_id, policy_id, policy_name, steps, state, next_step, next_due_ms, started_ms, updated_ms)
VALUES (sqlc.arg('incident_id'), sqlc.arg('policy_id'), sqlc.arg('policy_name'), sqlc.arg('steps'), sqlc.arg('state'),
        sqlc.arg('next_step'), sqlc.arg('next_due_ms'), sqlc.arg('started_ms'), sqlc.arg('updated_ms'))
ON CONFLICT (incident_id) DO NOTHING;

-- name: GetEscalationRun :one
SELECT * FROM incident_escalations WHERE incident_id = sqlc.arg('incident_id');

-- name: ListOpenIncidentsWithoutEscalationRun :many
SELECT i.id FROM incidents i
WHERE i.resolved_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM incident_escalations e WHERE e.incident_id = i.id)
ORDER BY i.started_at ASC
LIMIT 500;

-- name: ListEscalationRunsToHandle :many
-- Live chains with something to do: a step is due, or the chain has to end.
-- A lease far in the future comes from a clock that was wrong: ignore it.
SELECT e.incident_id FROM incident_escalations e
JOIN incidents i ON i.id = e.incident_id
JOIN resources r ON r.id = i.resource_id
WHERE e.state IN ('waiting', 'held')
  AND (e.lease_until_ms <= sqlc.arg('now_ms') OR e.lease_until_ms > sqlc.arg('absurd_ms'))
  AND (e.next_due_ms <= sqlc.arg('now_ms')
       OR i.resolved_at IS NOT NULL
       OR r.is_active = FALSE
       OR EXISTS (SELECT 1 FROM incident_acknowledgements a WHERE a.incident_id = e.incident_id))
ORDER BY e.updated_ms ASC, e.incident_id ASC
LIMIT 500;

-- name: TakeEscalationLease :execrows
UPDATE incident_escalations
SET lease_owner = sqlc.arg('lease_owner'), lease_until_ms = sqlc.arg('lease_until_ms')
WHERE incident_id = sqlc.arg('incident_id')
  AND state IN ('waiting', 'held')
  AND (lease_until_ms <= sqlc.arg('now_ms') OR lease_until_ms > sqlc.arg('absurd_ms'));

-- name: RenewEscalationLease :execrows
UPDATE incident_escalations SET lease_until_ms = sqlc.arg('lease_until_ms')
WHERE incident_id = sqlc.arg('incident_id')
  AND lease_owner = sqlc.arg('lease_owner')
  AND state IN ('waiting', 'held');

-- name: ReleaseEscalationLease :exec
UPDATE incident_escalations SET lease_owner = '', lease_until_ms = 0
WHERE incident_id = sqlc.arg('incident_id') AND lease_owner = sqlc.arg('lease_owner');

-- name: AdvanceEscalationRun :execrows
UPDATE incident_escalations
SET state = 'waiting', next_step = sqlc.arg('next_step'), next_due_ms = sqlc.arg('next_due_ms'),
    hold_reason = '', hold_seen_ms = 0, lease_owner = '', lease_until_ms = 0, updated_ms = sqlc.arg('updated_ms')
WHERE incident_id = sqlc.arg('incident_id')
  AND lease_owner = sqlc.arg('lease_owner')
  AND state IN ('waiting', 'held');

-- name: HoldEscalationRun :execrows
UPDATE incident_escalations
SET state = 'held', hold_reason = sqlc.arg('hold_reason'), hold_seen_ms = sqlc.arg('hold_seen_ms'),
    lease_owner = '', lease_until_ms = 0, updated_ms = sqlc.arg('hold_seen_ms')
WHERE incident_id = sqlc.arg('incident_id')
  AND lease_owner = sqlc.arg('lease_owner')
  AND state IN ('waiting', 'held');

-- name: EndEscalationRun :execrows
UPDATE incident_escalations
SET state = 'ended', end_reason = sqlc.arg('end_reason'), ended_ms = sqlc.arg('ended_ms'),
    hold_reason = '', next_due_ms = 0, lease_owner = '', lease_until_ms = 0, updated_ms = sqlc.arg('ended_ms')
WHERE incident_id = sqlc.arg('incident_id')
  AND state IN ('waiting', 'held');

-- name: InsertEscalationDelivery :execrows
INSERT INTO incident_escalation_deliveries (incident_id, step_order, channel_id, channel_name, channel_type, status, detail, attempted_ms, updated_ms)
VALUES (sqlc.arg('incident_id'), sqlc.arg('step_order'), sqlc.arg('channel_id'), sqlc.arg('channel_name'), sqlc.arg('channel_type'),
        sqlc.arg('status'), sqlc.arg('detail'), sqlc.arg('attempted_ms'), sqlc.arg('updated_ms'))
ON CONFLICT (incident_id, step_order, channel_id) DO NOTHING;

-- name: RetakeEscalationDelivery :execrows
-- Takes an existing row for sending: an owed recovery, or a send cut short by
-- a process that stopped ('sending' for longer than stale_ms allows).
UPDATE incident_escalation_deliveries
SET status = 'sending', detail = '', channel_name = sqlc.arg('channel_name'), channel_type = sqlc.arg('channel_type'),
    attempted_ms = sqlc.arg('attempted_ms'), updated_ms = sqlc.arg('attempted_ms')
WHERE incident_id = sqlc.arg('incident_id') AND step_order = sqlc.arg('step_order') AND channel_id = sqlc.arg('channel_id')
  AND (status = 'pending' OR (status = 'sending' AND attempted_ms <= sqlc.arg('stale_ms')));

-- name: FinishEscalationDelivery :execrows
UPDATE incident_escalation_deliveries
SET status = sqlc.arg('status'), detail = sqlc.arg('detail'), updated_ms = sqlc.arg('updated_ms')
WHERE incident_id = sqlc.arg('incident_id') AND step_order = sqlc.arg('step_order') AND channel_id = sqlc.arg('channel_id')
  AND status = 'sending' AND attempted_ms = sqlc.arg('attempted_ms');

-- name: ListEscalationDeliveries :many
SELECT * FROM incident_escalation_deliveries
WHERE incident_id = sqlc.arg('incident_id')
ORDER BY step_order ASC, attempted_ms ASC, channel_id ASC;

-- name: ListEscalationRecoveriesDue :many
-- Recoveries owed on resolved incidents. The caller leaves out the channels a
-- step is still being sent to.
SELECT d.incident_id, d.channel_id FROM incident_escalation_deliveries d
JOIN incidents i ON i.id = d.incident_id
WHERE d.step_order = 0
  AND d.status IN ('pending', 'sending')
  AND (d.status = 'pending' OR d.attempted_ms <= sqlc.arg('stale_ms'))
  AND i.resolved_at IS NOT NULL
ORDER BY d.incident_id ASC, d.channel_id ASC
LIMIT 500;

-- name: FailInterruptedEscalationDeliveries :exec
-- A step cut short on a chain that has ended is never taken again.
UPDATE incident_escalation_deliveries
SET status = 'failed', detail = 'interrupted', updated_ms = sqlc.arg('updated_ms')
WHERE status = 'sending' AND step_order > 0 AND attempted_ms <= sqlc.arg('stale_ms')
  AND incident_id IN (SELECT e.incident_id FROM incident_escalations e WHERE e.state = 'ended');

-- name: CountEscalatedIncidentsSince :one
SELECT COUNT(*) FROM incident_escalations e
WHERE e.started_ms >= sqlc.arg('since_ms')
  AND EXISTS (
    SELECT 1 FROM incident_escalation_deliveries d
    WHERE d.incident_id = e.incident_id AND d.step_order > 0 AND d.status IN ('sent', 'failed'));

-- name: InsertIncidentAcknowledgement :execrows
INSERT INTO incident_acknowledgements (incident_id, acknowledged_by, via, acknowledged_ms)
VALUES (sqlc.arg('incident_id'), sqlc.arg('acknowledged_by'), sqlc.arg('via'), sqlc.arg('acknowledged_ms'))
ON CONFLICT (incident_id) DO NOTHING;

-- name: GetIncidentAcknowledgement :one
SELECT * FROM incident_acknowledgements WHERE incident_id = sqlc.arg('incident_id');

-- name: ListIncidentAcknowledgementsByUser :many
SELECT * FROM incident_acknowledgements
WHERE acknowledged_by = sqlc.arg('acknowledged_by')
ORDER BY acknowledged_ms ASC;

-- name: UnlinkIncidentAcknowledgementsUser :execrows
UPDATE incident_acknowledgements SET acknowledged_by = '' WHERE acknowledged_by = sqlc.arg('acknowledged_by');

-- name: ListAcknowledgementDelaysSince :many
SELECT e.started_ms, a.acknowledged_ms FROM incident_acknowledgements a
JOIN incident_escalations e ON e.incident_id = a.incident_id
WHERE e.started_ms >= sqlc.arg('since_ms');
