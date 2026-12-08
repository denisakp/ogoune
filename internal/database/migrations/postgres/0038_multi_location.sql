-- 0038: multi-location checks (spec 099).
--
-- check_locations: remote probes the operator registers; the main instance is
-- virtual (id 'main', not a row). resource_locations: which locations check a
-- monitor; no rows means main only (existing monitors need no data change).
-- resource_location_rules: the required number of failing locations ("N of M");
-- no row means a majority. check_rounds/check_round_results: only written for
-- monitors with a remote location. location_check_requests: the work queue the
-- probes pull from; it holds ids only, never a secret.
-- All times are epoch milliseconds (BIGINT/BIGINT) so ordering and comparison
-- behave the same on both dialects.

CREATE TABLE check_locations (
    id                TEXT PRIMARY KEY,
    name              TEXT NOT NULL,
    credential_hash   TEXT NOT NULL,
    credential_prefix TEXT NOT NULL,
    is_active         BIGINT NOT NULL DEFAULT 1,
    last_seen_ms      BIGINT,
    capabilities      TEXT NOT NULL DEFAULT '',
    capabilities_ms   BIGINT,
    state             TEXT NOT NULL DEFAULT 'never',
    offline_since_ms  BIGINT,
    alerted           BIGINT NOT NULL DEFAULT 0,
    created_ms        BIGINT NOT NULL,
    updated_ms        BIGINT NOT NULL
);
CREATE UNIQUE INDEX idx_check_locations_name ON check_locations (name);
CREATE UNIQUE INDEX idx_check_locations_credential_hash ON check_locations (credential_hash);

CREATE TABLE resource_locations (
    resource_id         TEXT NOT NULL,
    location_id         TEXT NOT NULL,
    allow_credentials   BIGINT NOT NULL DEFAULT 0,
    unsupported_alerted BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (resource_id, location_id)
);
CREATE INDEX idx_resource_locations_location ON resource_locations (location_id);

CREATE TABLE resource_location_rules (
    resource_id TEXT PRIMARY KEY,
    required    BIGINT NOT NULL
);

CREATE TABLE check_rounds (
    id          TEXT PRIMARY KEY,
    resource_id TEXT NOT NULL,
    started_ms  BIGINT NOT NULL,
    closed_ms   BIGINT,
    required    BIGINT NOT NULL,
    total       BIGINT NOT NULL,
    outcome     TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_check_rounds_resource ON check_rounds (resource_id, started_ms);

CREATE TABLE check_round_results (
    round_id         TEXT NOT NULL,
    location_id      TEXT NOT NULL,
    status           TEXT NOT NULL,
    response_time_ms BIGINT NOT NULL DEFAULT 0,
    cause            TEXT NOT NULL DEFAULT '',
    received_ms      BIGINT NOT NULL,
    late             BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (round_id, location_id)
);

CREATE TABLE location_check_requests (
    id          TEXT PRIMARY KEY,
    round_id    TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    location_id TEXT NOT NULL,
    created_ms  BIGINT NOT NULL,
    claimed_ms  BIGINT,
    expires_ms  BIGINT NOT NULL
);
CREATE INDEX idx_location_check_requests_pending ON location_check_requests (location_id, claimed_ms, expires_ms);
