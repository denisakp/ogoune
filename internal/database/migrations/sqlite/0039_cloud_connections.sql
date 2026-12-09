-- 0039: cloud integrations (spec 100).
--
-- cloud_connections: one row per connected cloud account. token_enc holds the
-- ogv1 envelope (never plaintext) and is only selected by the queries that need
-- it; token_fingerprint is an HMAC used solely to refuse the same token twice.
-- resource_origins: which connection and which discovered item a monitor came
-- from. Keyed by (provider, external_key), not by connection, so removing and
-- reconnecting an account still recognises items already imported. connection_id
-- is '' once its connection is removed (cleared explicitly, no foreign key).
-- All times are epoch milliseconds; 0 means "never" for last_used_ms.

CREATE TABLE cloud_connections (
    id                 TEXT PRIMARY KEY,
    provider           TEXT NOT NULL,
    name               TEXT NOT NULL,
    token_enc          BLOB NOT NULL,
    token_fingerprint  TEXT NOT NULL,
    status             TEXT NOT NULL DEFAULT 'connected',
    status_reason      TEXT NOT NULL DEFAULT '',
    read_only_verified INTEGER NOT NULL DEFAULT 0,
    last_used_ms       INTEGER NOT NULL DEFAULT 0,
    created_by         TEXT NOT NULL DEFAULT '',
    created_ms         INTEGER NOT NULL,
    updated_ms         INTEGER NOT NULL
);
CREATE UNIQUE INDEX idx_cloud_connections_name ON cloud_connections (provider, name);
CREATE UNIQUE INDEX idx_cloud_connections_fingerprint ON cloud_connections (provider, token_fingerprint);
CREATE INDEX idx_cloud_connections_created_by ON cloud_connections (created_by);

CREATE TABLE resource_origins (
    resource_id     TEXT PRIMARY KEY,
    provider        TEXT NOT NULL,
    external_key    TEXT NOT NULL,
    connection_id   TEXT NOT NULL DEFAULT '',
    connection_name TEXT NOT NULL DEFAULT '',
    created_ms      INTEGER NOT NULL,
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_resource_origins_key ON resource_origins (provider, external_key);
CREATE INDEX idx_resource_origins_connection ON resource_origins (connection_id);
