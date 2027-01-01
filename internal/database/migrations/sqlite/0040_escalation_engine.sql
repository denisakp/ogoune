-- 0040: escalation engine (spec 101).
--
-- incident_escalations: one row per evaluated incident, including those no
-- policy matches (state 'none'). No row means "not evaluated yet". steps is a
-- JSON copy of the policy taken when the incident opened.
-- incident_escalation_deliveries: one row per incident, step and channel. Its
-- primary key is what prevents a second send. step_order 0 is the recovery.
-- incident_acknowledgements: who took charge of an incident. Not a column of
-- incidents: a resolution rewrites that whole row and could erase it.
-- All times are epoch milliseconds, 0 meaning "none". No channel secret here.

CREATE TABLE incident_escalations (
    incident_id    TEXT PRIMARY KEY,
    policy_id      TEXT NOT NULL DEFAULT '',
    policy_name    TEXT NOT NULL DEFAULT '',
    steps          TEXT NOT NULL DEFAULT '[]',
    state          TEXT NOT NULL,
    end_reason     TEXT NOT NULL DEFAULT '',
    next_step      INTEGER NOT NULL DEFAULT 0,
    next_due_ms    INTEGER NOT NULL DEFAULT 0,
    hold_reason    TEXT NOT NULL DEFAULT '',
    hold_seen_ms   INTEGER NOT NULL DEFAULT 0,
    lease_owner    TEXT NOT NULL DEFAULT '',
    lease_until_ms INTEGER NOT NULL DEFAULT 0,
    started_ms     INTEGER NOT NULL DEFAULT 0,
    ended_ms       INTEGER NOT NULL DEFAULT 0,
    updated_ms     INTEGER NOT NULL DEFAULT 0,
    CONSTRAINT fk_incident_escalations_incident FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);
CREATE INDEX idx_incident_escalations_due ON incident_escalations (state, next_due_ms);
CREATE INDEX idx_incident_escalations_started ON incident_escalations (started_ms);

CREATE TABLE incident_escalation_deliveries (
    incident_id  TEXT NOT NULL,
    step_order   INTEGER NOT NULL,
    channel_id   TEXT NOT NULL,
    channel_name TEXT NOT NULL DEFAULT '',
    channel_type TEXT NOT NULL DEFAULT '',
    status       TEXT NOT NULL,
    detail       TEXT NOT NULL DEFAULT '',
    attempted_ms INTEGER NOT NULL DEFAULT 0,
    updated_ms   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (incident_id, step_order, channel_id),
    CONSTRAINT fk_incident_escalation_deliveries_incident FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);
CREATE INDEX idx_incident_escalation_deliveries_status ON incident_escalation_deliveries (status, attempted_ms);

CREATE TABLE incident_acknowledgements (
    incident_id     TEXT PRIMARY KEY,
    acknowledged_by TEXT NOT NULL DEFAULT '',
    via             TEXT NOT NULL,
    acknowledged_ms INTEGER NOT NULL,
    CONSTRAINT fk_incident_acknowledgements_incident FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);
CREATE INDEX idx_incident_acknowledgements_by ON incident_acknowledgements (acknowledged_by);

-- Incidents already open must not start paging people after the upgrade.
INSERT INTO incident_escalations (incident_id, state, end_reason)
SELECT id, 'ended', 'before_upgrade' FROM incidents WHERE resolved_at IS NULL;
