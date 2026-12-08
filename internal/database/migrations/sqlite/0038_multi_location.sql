-- 0038: multi-location checks (spec 099).
--
-- check_locations: remote probes the operator registers; the main instance is
-- virtual (id 'main', not a row). resource_locations: which locations check a
-- monitor; no rows means main only (existing monitors need no data change).
-- resource_location_rules: the required number of failing locations ("N of M");
-- no row means a majority. check_rounds/check_round_results: only written for
-- monitors with a remote location. location_check_requests: the work queue the
-- probes pull from; it holds ids only, never a secret.
-- All times are epoch milliseconds (INTEGER/BIGINT) so ordering and comparison
-- behave the same on both dialects.

CREATE TABLE check_locations (
    id                TEXT PRIMARY KEY,
    name              TEXT NOT NULL,
    credential_hash   TEXT NOT NULL,
    credential_prefix TEXT NOT NULL,
    is_active         INTEGER NOT NULL DEFAULT 1,
    last_seen_ms      INTEGER,
    capabilities      TEXT NOT NULL DEFAULT '',
    capabilities_ms   INTEGER,
    state             TEXT NOT NULL DEFAULT 'never',
    offline_since_ms  INTEGER,
    alerted           INTEGER NOT NULL DEFAULT 0,
    created_ms        INTEGER NOT NULL,
    updated_ms        INTEGER NOT NULL
);
CREATE UNIQUE INDEX idx_check_locations_name ON check_locations (name);
CREATE UNIQUE INDEX idx_check_locations_credential_hash ON check_locations (credential_hash);

CREATE TABLE resource_locations (
    resource_id         TEXT NOT NULL,
    location_id         TEXT NOT NULL,
    allow_credentials   INTEGER NOT NULL DEFAULT 0,
    unsupported_alerted INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (resource_id, location_id)
);
CREATE INDEX idx_resource_locations_location ON resource_locations (location_id);

CREATE TABLE resource_location_rules (
    resource_id TEXT PRIMARY KEY,
    required    INTEGER NOT NULL
);

CREATE TABLE check_rounds (
    id          TEXT PRIMARY KEY,
    resource_id TEXT NOT NULL,
    started_ms  INTEGER NOT NULL,
    closed_ms   INTEGER,
    required    INTEGER NOT NULL,
    total       INTEGER NOT NULL,
    outcome     TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_check_rounds_resource ON check_rounds (resource_id, started_ms);

CREATE TABLE check_round_results (
    round_id         TEXT NOT NULL,
    location_id      TEXT NOT NULL,
    status           TEXT NOT NULL,
    response_time_ms INTEGER NOT NULL DEFAULT 0,
    cause            TEXT NOT NULL DEFAULT '',
    received_ms      INTEGER NOT NULL,
    late             INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (round_id, location_id)
);

CREATE TABLE location_check_requests (
    id          TEXT PRIMARY KEY,
    round_id    TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    location_id TEXT NOT NULL,
    created_ms  INTEGER NOT NULL,
    claimed_ms  INTEGER,
    expires_ms  INTEGER NOT NULL
);
CREATE INDEX idx_location_check_requests_pending ON location_check_requests (location_id, claimed_ms, expires_ms);
