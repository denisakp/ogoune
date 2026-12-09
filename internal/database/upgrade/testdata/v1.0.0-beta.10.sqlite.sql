PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE schema_migrations (
    version TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    applied_at DATETIME NOT NULL
);
INSERT INTO schema_migrations VALUES('0000','schema_migrations','2026-12-09 17:18:58.31873 +0000 UTC');
INSERT INTO schema_migrations VALUES('0001','initial','2026-12-09 17:18:58.319583 +0000 UTC');
INSERT INTO schema_migrations VALUES('0002','indexes','2026-12-09 17:18:58.321207 +0000 UTC');
INSERT INTO schema_migrations VALUES('0003','confirmation_fields','2026-12-09 17:18:58.322148 +0000 UTC');
INSERT INTO schema_migrations VALUES('0004','expiry_notification_logs','2026-12-09 17:18:58.322627 +0000 UTC');
INSERT INTO schema_migrations VALUES('0005','intelligent_alerting_fields','2026-12-09 17:18:58.326005 +0000 UTC');
INSERT INTO schema_migrations VALUES('0006','live_monitor_indexes','2026-12-09 17:18:58.326438 +0000 UTC');
INSERT INTO schema_migrations VALUES('0007','api_keys','2026-12-09 17:18:58.326753 +0000 UTC');
INSERT INTO schema_migrations VALUES('0008','pending_notification_retry','2026-12-09 17:18:58.328126 +0000 UTC');
INSERT INTO schema_migrations VALUES('0009','icmp_diagnostics_fields','2026-12-09 17:18:58.329178 +0000 UTC');
INSERT INTO schema_migrations VALUES('0010','heartbeat_fields','2026-12-09 17:18:58.330276 +0000 UTC');
INSERT INTO schema_migrations VALUES('0011','keyword_fields','2026-12-09 17:18:58.331547 +0000 UTC');
INSERT INTO schema_migrations VALUES('0012','protocol_fields','2026-12-09 17:18:58.332111 +0000 UTC');
INSERT INTO schema_migrations VALUES('0013','resource_credentials','2026-12-09 17:18:58.332324 +0000 UTC');
INSERT INTO schema_migrations VALUES('0014','sessions.up','2026-12-09 17:18:58.332528 +0000 UTC');
INSERT INTO schema_migrations VALUES('0015','two_factor.up','2026-12-09 17:18:58.332749 +0000 UTC');
INSERT INTO schema_migrations VALUES('0016','escalation_policies.up','2026-12-09 17:18:58.333071 +0000 UTC');
INSERT INTO schema_migrations VALUES('0017','custom_domains.up','2026-12-09 17:18:58.333313 +0000 UTC');
INSERT INTO schema_migrations VALUES('0018','statuspage_domain_state.up','2026-12-09 17:18:58.334425 +0000 UTC');
INSERT INTO schema_migrations VALUES('0019','statuspage_branding.up','2026-12-09 17:18:58.335987 +0000 UTC');
INSERT INTO schema_migrations VALUES('0020','uptime_daily_agg.up','2026-12-09 17:18:58.3362 +0000 UTC');
INSERT INTO schema_migrations VALUES('0021','incident_updates.up','2026-12-09 17:18:58.336389 +0000 UTC');
INSERT INTO schema_migrations VALUES('0022','notification_channel_dispatch_stats.up','2026-12-09 17:18:58.337419 +0000 UTC');
INSERT INTO schema_migrations VALUES('0023','replace_ga_with_umami.up','2026-12-09 17:18:58.338178 +0000 UTC');
INSERT INTO schema_migrations VALUES('0024','notifications.up','2026-12-09 17:18:58.338407 +0000 UTC');
INSERT INTO schema_migrations VALUES('0025','dashboards.up','2026-12-09 17:18:58.338617 +0000 UTC');
INSERT INTO schema_migrations VALUES('0026','report_history.up','2026-12-09 17:18:58.338842 +0000 UTC');
INSERT INTO schema_migrations VALUES('0027','announcements.up','2026-12-09 17:18:58.339019 +0000 UTC');
INSERT INTO schema_migrations VALUES('0028','hosts.up','2026-12-09 17:18:58.339737 +0000 UTC');
INSERT INTO schema_migrations VALUES('0029','host_alert_state.up','2026-12-09 17:18:58.339946 +0000 UTC');
INSERT INTO schema_migrations VALUES('0030','notification_escalation_state.up','2026-12-09 17:18:58.340085 +0000 UTC');
INSERT INTO schema_migrations VALUES('0031','resource_health.up','2026-12-09 17:18:58.34024 +0000 UTC');
INSERT INTO schema_migrations VALUES('0032','incident_diagnostics_db_health','2026-12-09 17:18:58.34175 +0000 UTC');
INSERT INTO schema_migrations VALUES('0033','host_events.up','2026-12-09 17:18:58.341941 +0000 UTC');
INSERT INTO schema_migrations VALUES('0034','report_settings.up','2026-12-09 17:18:58.342092 +0000 UTC');
INSERT INTO schema_migrations VALUES('0035','incident_host_link','2026-12-09 17:18:58.342948 +0000 UTC');
INSERT INTO schema_migrations VALUES('0036','capability_declaration','2026-12-09 17:18:58.344498 +0000 UTC');
INSERT INTO schema_migrations VALUES('0037','gdpr_erasure','2026-12-09 17:18:58.34536 +0000 UTC');
INSERT INTO schema_migrations VALUES('0038','multi_location','2026-12-09 17:18:58.345892 +0000 UTC');
CREATE TABLE tags (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    name TEXT NOT NULL,
    color TEXT,
    description TEXT
);
INSERT INTO tags VALUES('01M9DX21YKE8K90KTG3RQR0P6X','2026-12-09 17:19:15.411041 +0000 GMT m=+17.120980251','2026-12-09 17:19:15.411041 +0000 GMT m=+17.120980251','fixture-tag',NULL,NULL);
CREATE TABLE components (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    last_notification_status TEXT NOT NULL DEFAULT 'up'
, grouping_window_seconds INTEGER NOT NULL DEFAULT 30);
CREATE TABLE resources (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    interval INTEGER NOT NULL DEFAULT 300,
    timeout INTEGER NOT NULL DEFAULT 10,
    target TEXT NOT NULL,
    last_checked DATETIME,
    status TEXT NOT NULL DEFAULT 'pending',
    is_active INTEGER NOT NULL DEFAULT 1,
    failure_count INTEGER NOT NULL DEFAULT 0,
    ssl_expiration_date DATETIME,
    ssl_issuer TEXT,
    domain_expiration_date DATETIME,
    domain_registrar TEXT,
    component_id TEXT, confirmation_checks INTEGER NOT NULL DEFAULT 2, confirmation_interval INTEGER NOT NULL DEFAULT 30, expiry_alert_thresholds TEXT DEFAULT NULL, flap_detection_enabled INTEGER NOT NULL DEFAULT 1, flap_threshold INTEGER NOT NULL DEFAULT 4, flap_window_seconds INTEGER NOT NULL DEFAULT 600, flap_max_duration_minutes INTEGER NOT NULL DEFAULT 30, last_status_transition DATETIME, flap_started_at DATETIME, reminder_interval_minutes INTEGER NOT NULL DEFAULT 0, heartbeat_slug TEXT, heartbeat_interval INTEGER, heartbeat_grace INTEGER, last_ping_at DATETIME, keyword TEXT, keyword_mode TEXT, protocol_type TEXT, protocol_port INTEGER, host_id TEXT,
    FOREIGN KEY (component_id) REFERENCES components(id) ON DELETE SET NULL
);
INSERT INTO resources VALUES('01M9DX48ZHCEZENZNNRQXDHNMY','2026-12-09 17:20:28.145353 +0000 GMT m=+89.855874251','2026-12-09 17:20:28.189891 +0000 GMT m=+89.900413168','fixture-monitor','http',10,2,'http://example.com:81/','2026-12-09 17:21:22.34801 +0000 GMT m=+144.058965376','down',1,4,'2027-02-22 23:53:08 +0000 UTC','SSL Corporation','2027-08-13 04:00:00 +0000 UTC','RESERVED-Internet Assigned Numbers Authority',NULL,2,9,NULL,1,4,600,30,'2026-12-09 17:20:41.348358 +0000 GMT',NULL,0,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'01M9DX1PMAR5FJNB7V6VJ8VHYR');
CREATE TABLE incidents (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    resource_id TEXT NOT NULL,
    cause TEXT NOT NULL DEFAULT 'unknown_failure',
    resolved_at DATETIME,
    started_at DATETIME NOT NULL,
    details BLOB, host_id TEXT, host_link_recorded INTEGER NOT NULL DEFAULT 0, host_capabilities TEXT, host_capabilities_state TEXT,
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
);
INSERT INTO incidents VALUES('01M9DX52JE43M05RB4GH9NZGXR','2026-12-09 17:20:54.350048 +0000 GMT m=+116.060779543','2026-12-09 17:20:54.350048 +0000 GMT m=+116.060779543','01M9DX48ZHCEZENZNNRQXDHNMY','Connection Timeout',NULL,'2026-12-09 17:20:54.349848 +0000 GMT m=+116.060578918',x'72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564','01M9DX1PMAR5FJNB7V6VJ8VHYR',1,'{"kmsg":{"available":false,"reason":"platform"},"cgroup_oom":{"available":false,"reason":"platform"},"segfault":{"available":false,"reason":"platform"}}','declared');
CREATE TABLE incident_event_steps (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    incident_id TEXT NOT NULL,
    step TEXT NOT NULL,
    message TEXT,
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);
INSERT INTO incident_event_steps VALUES('01M9DX52JFBWKERFEPJXAE2S1X','2026-12-09 17:20:54.351236 +0000 GMT m=+116.061967418','2026-12-09 17:20:54.351236 +0000 GMT m=+116.061967418','01M9DX52JE43M05RB4GH9NZGXR','detected','Incident detected: Connection timeout');
CREATE TABLE incident_diagnostics (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    incident_id TEXT NOT NULL,
    request_method TEXT NOT NULL DEFAULT '',
    request_url TEXT NOT NULL DEFAULT '',
    request_headers TEXT NOT NULL DEFAULT '{}',
    request_timeout INTEGER NOT NULL DEFAULT 0,
    http_status_code INTEGER NOT NULL DEFAULT -1,
    response_headers TEXT NOT NULL DEFAULT '{}',
    response_body TEXT NOT NULL DEFAULT '',
    response_size INTEGER NOT NULL DEFAULT 0,
    failure_type TEXT NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    error_summary TEXT NOT NULL DEFAULT '',
    total_duration INTEGER NOT NULL DEFAULT 0,
    dns_duration INTEGER NOT NULL DEFAULT 0,
    tls_duration INTEGER NOT NULL DEFAULT 0,
    first_byte_duration INTEGER NOT NULL DEFAULT 0,
    body_truncated INTEGER NOT NULL DEFAULT 0,
    body_encoded INTEGER NOT NULL DEFAULT 0, icmp_available INTEGER DEFAULT NULL, icmp_reachable INTEGER DEFAULT NULL, icmp_rtt_ms INTEGER DEFAULT NULL, root_cause_hint TEXT NOT NULL DEFAULT '', keyword TEXT, keyword_mode TEXT, keyword_found BOOLEAN, db_connections_active INTEGER, db_connections_max INTEGER, db_longest_query_seconds REAL, db_replication_lag_seconds REAL,
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);
INSERT INTO incident_diagnostics VALUES('01M9DX52JEXQ489F81QWJTFDP1','2026-12-09 17:20:54.350552 +0000 GMT m=+116.061283543','2026-12-09 17:20:54.350552 +0000 GMT m=+116.061283543','01M9DX52JE43M05RB4GH9NZGXR','HEAD','http://example.com:81/','{}',2,-1,'{}','',0,'Connection Timeout','request error: Head "http://example.com:81/": context deadline exceeded','',2000,0,0,0,0,0,NULL,NULL,NULL,'',NULL,NULL,NULL,NULL,NULL,NULL,NULL);
CREATE TABLE notification_events (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    incident_id TEXT NOT NULL,
    type TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending', claim_owner TEXT, claimed_at DATETIME, processed_at DATETIME, last_error TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);
CREATE TABLE notification_channels (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    config BLOB NOT NULL,
    enabled_by_default INTEGER NOT NULL DEFAULT 0
, last_sent_at    DATETIME NULL, last_failure_at DATETIME NULL, failures_24h    INTEGER  NOT NULL DEFAULT 0, disabled_at DATETIME, disabled_reason TEXT);
CREATE TABLE maintenances (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    strategy TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT '',
    start_at DATETIME,
    end_at DATETIME,
    cron_expr TEXT,
    window_minutes INTEGER,
    timezone TEXT,
    effective_from DATETIME,
    effective_until DATETIME,
    started_at DATETIME,
    ended_at DATETIME
);
CREATE TABLE monitoring_activities (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    resource_id TEXT NOT NULL,
    message TEXT NOT NULL,
    success INTEGER NOT NULL DEFAULT 0,
    response_time INTEGER NOT NULL DEFAULT 0,
    response_data BLOB,
    is_maintenance INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
);
INSERT INTO monitoring_activities VALUES('01M9DX4NW3CDCHPJKC7CSR411S','2026-12-09 17:20:41.347811 +0000 GMT m=+103.058438084','2026-12-09 17:20:41.347811 +0000 GMT m=+103.058438084','01M9DX48ZHCEZENZNNRQXDHNMY','Check http - Status: down',0,2001,x'72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564',0);
INSERT INTO monitoring_activities VALUES('01M9DX52JB16CMB4CY0D7FZNME','2026-12-09 17:20:54.347692 +0000 GMT m=+116.058423751','2026-12-09 17:20:54.347692 +0000 GMT m=+116.058423751','01M9DX48ZHCEZENZNNRQXDHNMY','Check http - Status: down',0,2001,x'72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564',0);
INSERT INTO monitoring_activities VALUES('01M9DX5G7VC68G8GM03N9BNMAE','2026-12-09 17:21:08.34751 +0000 GMT m=+130.058353751','2026-12-09 17:21:08.34751 +0000 GMT m=+130.058353751','01M9DX48ZHCEZENZNNRQXDHNMY','Check http - Status: down',0,2001,x'72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564',0);
INSERT INTO monitoring_activities VALUES('01M9DX5XXBKG0G8RZB1FJQGSG0','2026-12-09 17:21:22.347749 +0000 GMT m=+144.058704043','2026-12-09 17:21:22.347749 +0000 GMT m=+144.058704043','01M9DX48ZHCEZENZNNRQXDHNMY','Check http - Status: down',0,2001,x'72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564',0);
CREATE TABLE status_page_settings (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    name TEXT NOT NULL DEFAULT 'Status Page',
    homepage_url TEXT NOT NULL DEFAULT '',
    custom_domain TEXT NOT NULL DEFAULT '',
    google_analytics_id TEXT NOT NULL DEFAULT '',
    enable_details_page INTEGER NOT NULL DEFAULT 1,
    show_uptime_percentage INTEGER NOT NULL DEFAULT 1,
    hide_paused_monitors INTEGER NOT NULL DEFAULT 1,
    show_incident_history INTEGER NOT NULL DEFAULT 1
, custom_domain_status      TEXT NOT NULL DEFAULT 'pending', custom_domain_ssl_status  TEXT NOT NULL DEFAULT 'none', custom_domain_dns_records TEXT NOT NULL DEFAULT '[]', logo_url_light  TEXT NOT NULL DEFAULT '', logo_url_dark   TEXT NOT NULL DEFAULT '', favicon_url     TEXT NOT NULL DEFAULT '', primary_color   TEXT NOT NULL DEFAULT '#4f46e5', theme_overrides TEXT NOT NULL DEFAULT '{}', umami_website_id TEXT NOT NULL DEFAULT '', umami_script_url TEXT NOT NULL DEFAULT '');
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    hashed_password TEXT NOT NULL,
    password_initialized INTEGER NOT NULL DEFAULT 0,
    force_password_change INTEGER NOT NULL DEFAULT 0,
    two_factor_enabled INTEGER NOT NULL DEFAULT 0,
    two_factor_secret TEXT NOT NULL DEFAULT '',
    two_factor_backup_codes BLOB,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
INSERT INTO users VALUES('01M9DX1HF1KJ3SB0202E7VAN5C','fixture@ogoune.test','Administrator','$2a$12$SVFiXiTuXQ9iZcaFKZChEO1lcVi5UdhQW52a849viEOY6KIAdZNbK',1,0,0,'',NULL,'2026-12-09 17:20:21','2026-12-09 17:18:58.529903 +0000 GMT m=+0.239707293','2026-12-09 17:18:58.529903 +0000 GMT m=+0.239707293');
CREATE TABLE resource_tags (
    resource_id TEXT NOT NULL,
    tag_id TEXT NOT NULL,
    PRIMARY KEY (resource_id, tag_id),
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);
INSERT INTO resource_tags VALUES('01M9DX48ZHCEZENZNNRQXDHNMY','01M9DX21YKE8K90KTG3RQR0P6X');
CREATE TABLE resource_notification_channels (
    resource_id TEXT NOT NULL,
    notification_channel_id TEXT NOT NULL,
    PRIMARY KEY (resource_id, notification_channel_id),
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE,
    FOREIGN KEY (notification_channel_id) REFERENCES notification_channels(id) ON DELETE CASCADE
);
CREATE TABLE component_notification_channels (
    component_id TEXT NOT NULL,
    notification_channel_id TEXT NOT NULL,
    PRIMARY KEY (component_id, notification_channel_id),
    FOREIGN KEY (component_id) REFERENCES components(id) ON DELETE CASCADE,
    FOREIGN KEY (notification_channel_id) REFERENCES notification_channels(id) ON DELETE CASCADE
);
CREATE TABLE maintenance_resources (
    maintenance_id TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    PRIMARY KEY (maintenance_id, resource_id),
    FOREIGN KEY (maintenance_id) REFERENCES maintenances(id) ON DELETE CASCADE,
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
);
CREATE TABLE expiry_notification_logs (
    id          TEXT     PRIMARY KEY,
    resource_id TEXT     NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    expiry_type TEXT     NOT NULL CHECK (expiry_type IN ('ssl', 'domain')),
    threshold   INTEGER  NOT NULL,
    sent_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (resource_id, expiry_type, threshold)
);
CREATE TABLE api_keys (
    id           TEXT     NOT NULL PRIMARY KEY,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_id      TEXT     NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name         TEXT     NOT NULL,
    key_hash     TEXT     NOT NULL UNIQUE,
    key_prefix   TEXT     NOT NULL,
    scope        TEXT     NOT NULL DEFAULT 'read',
    expires_at   DATETIME,
    last_used_at DATETIME,
    last_used_ip TEXT     NOT NULL DEFAULT '',
    is_active    INTEGER  NOT NULL DEFAULT 1
);
CREATE TABLE resource_credentials (
    id          TEXT PRIMARY KEY,
    resource_id TEXT NOT NULL UNIQUE,
    username    TEXT,
    password    BLOB NOT NULL,
    options     BLOB,
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL,
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
);
CREATE TABLE sessions (
    id             TEXT PRIMARY KEY,
    user_id        TEXT NOT NULL,
    browser        TEXT NOT NULL DEFAULT '',
    os             TEXT NOT NULL DEFAULT '',
    ip             TEXT NOT NULL DEFAULT '',
    location       TEXT,
    last_active_at DATETIME NOT NULL,
    created_at     DATETIME NOT NULL,
    revoked_at     DATETIME,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
INSERT INTO sessions VALUES('01M9DX1PKZZSS8VGDY9YTJ71MQ','01M9DX1HF1KJ3SB0202E7VAN5C','Unknown','Unknown','127.0.0.1:54548',NULL,'2026-12-09 17:19:03.818485 +0000 UTC','2026-12-09 17:19:03.807005 +0000 UTC',NULL);
INSERT INTO sessions VALUES('01M9DX1W1W6H2EX4CJ4BFDPECM','01M9DX1HF1KJ3SB0202E7VAN5C','Unknown','Unknown','127.0.0.1:54550',NULL,'2026-12-09 17:19:15.494279 +0000 UTC','2026-12-09 17:19:09.37242 +0000 UTC',NULL);
INSERT INTO sessions VALUES('01M9DX27WG3833B2PC7RVTPAZH','01M9DX1HF1KJ3SB0202E7VAN5C','Unknown','Unknown','127.0.0.1:54561',NULL,'2026-12-09 17:20:13.993236 +0000 UTC','2026-12-09 17:19:21.488894 +0000 UTC',NULL);
INSERT INTO sessions VALUES('01M9DX42WZ5M7MKXPQGGAKGGFT','01M9DX1HF1KJ3SB0202E7VAN5C','Unknown','Unknown','127.0.0.1:54593',NULL,'2026-12-09 17:21:28.221743 +0000 UTC','2026-12-09 17:20:21.919892 +0000 UTC',NULL);
CREATE TABLE two_factor_reset_tokens (
    token_hash  TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL,
    expires_at  DATETIME NOT NULL,
    used_at     DATETIME,
    created_at  DATETIME NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE TABLE escalation_policies (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    scope_kind  TEXT NOT NULL,
    scope_value TEXT NOT NULL,
    is_active   INTEGER NOT NULL DEFAULT 1,
    priority    INTEGER NOT NULL,
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL
);
CREATE TABLE escalation_steps (
    id            TEXT PRIMARY KEY,
    policy_id     TEXT NOT NULL,
    step_order    INTEGER NOT NULL,
    delay_minutes INTEGER NOT NULL,
    channel_ids   TEXT NOT NULL DEFAULT '[]',
    FOREIGN KEY (policy_id) REFERENCES escalation_policies(id) ON DELETE CASCADE
);
CREATE TABLE uptime_daily_agg (
    resource_id   TEXT     NOT NULL,
    day           TEXT     NOT NULL,
    samples       INTEGER  NOT NULL DEFAULT 0,
    up            INTEGER  NOT NULL DEFAULT 0,
    degraded      INTEGER  NOT NULL DEFAULT 0,
    down          INTEGER  NOT NULL DEFAULT 0,
    uptime_ratio  REAL     NOT NULL DEFAULT 1.0,
    computed_at   DATETIME NOT NULL,
    PRIMARY KEY (resource_id, day)
);
CREATE TABLE incident_updates (
    id          TEXT     NOT NULL PRIMARY KEY,
    incident_id TEXT     NOT NULL,
    status      TEXT     NOT NULL,
    message     TEXT     NOT NULL DEFAULT '',
    posted_by   TEXT     NOT NULL DEFAULT '',
    posted_at   DATETIME NOT NULL,
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL
);
INSERT INTO incident_updates VALUES('01M9DX52JGJWV4B4PCTHKV3GGE','01M9DX52JE43M05RB4GH9NZGXR','investigating','We are currently investigating this issue.','','2026-12-09 17:20:54.352024 +0000 UTC','2026-12-09 17:20:54.352024 +0000 GMT m=+116.062755418','2026-12-09 17:20:54.352024 +0000 GMT m=+116.062755418');
CREATE TABLE notifications (
    id          TEXT PRIMARY KEY,
    user_id     TEXT,
    category    TEXT NOT NULL,
    severity    TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT,
    deep_link   TEXT,
    payload     TEXT,
    occurred_at DATETIME NOT NULL,
    read_at     DATETIME,
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
INSERT INTO notifications VALUES('01M9DX52JEPD5NK8ZHBGPB84S4',NULL,'incident','error','fixture-monitor is down',NULL,'/incidents/01M9DX52JE43M05RB4GH9NZGXR','{"incident_id":"01M9DX52JE43M05RB4GH9NZGXR","resource_id":"01M9DX48ZHCEZENZNNRQXDHNMY"}','2026-12-09 17:20:54.350499 +0000 GMT m=+116.061230209',NULL,'2026-12-09 17:20:54.350648 +0000 GMT m=+116.061379334','2026-12-09 17:20:54.350648 +0000 GMT m=+116.061379334');
CREATE TABLE dashboards (
    id                 TEXT PRIMARY KEY,
    owner_id           TEXT NOT NULL,
    name               TEXT NOT NULL,
    scope              TEXT NOT NULL,
    widgets            TEXT NOT NULL,
    default_time_range TEXT NOT NULL,
    refresh_interval   TEXT NOT NULL,
    visibility         TEXT NOT NULL,
    created_at         DATETIME NOT NULL,
    updated_at         DATETIME NOT NULL,
    FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE TABLE report_history (
    id                 TEXT PRIMARY KEY,
    period             TEXT NOT NULL,
    sent_at            DATETIME NOT NULL,
    status             TEXT NOT NULL,
    uptime_pct         REAL NOT NULL,
    incident_count     INTEGER NOT NULL,
    downtime_seconds   INTEGER NOT NULL,
    recipient_email    TEXT NOT NULL,
    resource_breakdown TEXT NOT NULL,
    created_at         DATETIME NOT NULL
);
CREATE TABLE announcements (
    id          TEXT PRIMARY KEY,
    severity    TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT NOT NULL,
    dismissible INTEGER NOT NULL,
    active      INTEGER NOT NULL,
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL
);
CREATE TABLE hosts (
    id            TEXT PRIMARY KEY,
    created_at    DATETIME NOT NULL,
    updated_at    DATETIME NOT NULL,
    name          TEXT NOT NULL,
    os            TEXT,
    agent_version TEXT,
    last_seen_at  DATETIME,
    last_cpu_pct  REAL,
    last_mem_pct  REAL,
    last_disk_pct REAL,
    last_net_in   INTEGER,
    last_net_out  INTEGER,
    last_disks    TEXT
, capabilities TEXT, capabilities_at DATETIME);
INSERT INTO hosts VALUES('01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:19:03.818507 +0000 GMT m=+5.528353418','2026-12-09 17:21:32.007983 +0000 GMT m=+153.719016209','fixture-host','darwin 27.2.1','0.1.0','2026-12-09 17:21:32.007668 +0000 UTC',10.292887028972398,76.038996378580734,97.3957857077542,131561049717,37790919083,'[{"mount":"/","used_pct":68.28314815416708},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28314815416708},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28314815416708},{"mount":"/System/Volumes/Update","used_pct":68.28314815416708},{"mount":"/System/Volumes/VM","used_pct":68.28314815416708},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.031997910259506},{"mount":"/Volumes/Recovery","used_pct":68.28314815416708}]','{"kmsg":{"available":false,"reason":"platform"},"cgroup_oom":{"available":false,"reason":"platform"},"segfault":{"available":false,"reason":"platform"}}','2026-12-09 17:21:32.007668 +0000 UTC');
CREATE TABLE host_credentials (
    id           TEXT PRIMARY KEY,
    created_at   DATETIME NOT NULL,
    updated_at   DATETIME NOT NULL,
    host_id      TEXT NOT NULL,
    hash         TEXT NOT NULL,
    prefix       TEXT NOT NULL,
    is_active    INTEGER NOT NULL,
    last_used_at DATETIME
);
INSERT INTO host_credentials VALUES('01M9DX1PMAQ6NPSCPTJ4B8RE89','2026-12-09 17:19:03.818765 +0000 GMT m=+5.528611501','2026-12-09 17:19:03.818765 +0000 GMT m=+5.528611501','01M9DX1PMAR5FJNB7V6VJ8VHYR','7c3ab7e042de688d870a37952958ab50f9feaa6120e5bc2fe449cf3fbf073ab1','ag_live_1313',1,'2026-12-09 17:20:21.932511 +0000 UTC');
CREATE TABLE host_metrics (
    id         TEXT PRIMARY KEY,
    host_id    TEXT NOT NULL,
    sampled_at DATETIME NOT NULL,
    cpu_pct    REAL NOT NULL,
    mem_pct    REAL NOT NULL,
    net_in     INTEGER NOT NULL,
    net_out    INTEGER NOT NULL,
    disks      TEXT
);
INSERT INTO host_metrics VALUES('01M9DX42Y7T0V2RSKWSGEGFR63','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:21.959927 +0000 UTC',14.266742365095194,76.647377014160156,131560448893,37790260045,'[{"mount":"/","used_pct":68.28864776666312},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28864776666312},{"mount":"/System/Volumes/Hardware","used_pct":4.1273437500000005},{"mount":"/System/Volumes/Preboot","used_pct":68.28864776666312},{"mount":"/System/Volumes/Update","used_pct":68.28864776666312},{"mount":"/System/Volumes/VM","used_pct":68.28864776666312},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.1273437500000005},{"mount":"/System/Volumes/xarts","used_pct":4.1273437500000005},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045552728815068},{"mount":"/Volumes/Recovery","used_pct":68.28864776666312}]');
INSERT INTO host_metrics VALUES('01M9DX44Y64T9B34TZ30TMN6F1','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:24.006025 +0000 UTC',9.2094539552510373,76.72036488850911,131560455242,37790263051,'[{"mount":"/","used_pct":68.28865522320312},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28865522320312},{"mount":"/System/Volumes/Hardware","used_pct":4.1273437500000005},{"mount":"/System/Volumes/Preboot","used_pct":68.28865522320312},{"mount":"/System/Volumes/Update","used_pct":68.28865522320312},{"mount":"/System/Volumes/VM","used_pct":68.28865522320312},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.1273437500000005},{"mount":"/System/Volumes/xarts","used_pct":4.1273437500000005},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045552728815068},{"mount":"/Volumes/Recovery","used_pct":68.28865522320312}]');
INSERT INTO host_metrics VALUES('01M9DX46WS48BYBE7BGN1PC838','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:26.009391 +0000 UTC',9.6153846146358681,75.171407063802079,131560464032,37790294834,'[{"mount":"/","used_pct":68.28865936572534},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28865936572534},{"mount":"/System/Volumes/Hardware","used_pct":4.1273437500000005},{"mount":"/System/Volumes/Preboot","used_pct":68.28865936572534},{"mount":"/System/Volumes/Update","used_pct":68.28865936572534},{"mount":"/System/Volumes/VM","used_pct":68.28865936572534},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.1273437500000005},{"mount":"/System/Volumes/xarts","used_pct":4.1273437500000005},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045552728815068},{"mount":"/Volumes/Recovery","used_pct":68.28865936572534}]');
INSERT INTO host_metrics VALUES('01M9DX48TSG0ZYA0S0FB0M29YF','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:27.993231 +0000 UTC',7.6599326576395646,76.714706420898438,131560480466,37790304216,'[{"mount":"/","used_pct":68.28866102273422},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28866102273422},{"mount":"/System/Volumes/Hardware","used_pct":4.1273437500000005},{"mount":"/System/Volumes/Preboot","used_pct":68.28866102273422},{"mount":"/System/Volumes/Update","used_pct":68.28866102273422},{"mount":"/System/Volumes/VM","used_pct":68.28866102273422},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.1273437500000005},{"mount":"/System/Volumes/xarts","used_pct":4.1273437500000005},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045552728815068},{"mount":"/Volumes/Recovery","used_pct":68.28866102273422}]');
INSERT INTO host_metrics VALUES('01M9DX4ASTDK8YM07ZGSDE40P3','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:30.010591 +0000 UTC',9.8258706471839865,76.615015665690109,131560508193,37790358414,'[{"mount":"/","used_pct":68.28864693815868},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28864693815868},{"mount":"/System/Volumes/Hardware","used_pct":4.1273437500000005},{"mount":"/System/Volumes/Preboot","used_pct":68.28864693815868},{"mount":"/System/Volumes/Update","used_pct":68.28864693815868},{"mount":"/System/Volumes/VM","used_pct":68.28864693815868},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.1273437500000005},{"mount":"/System/Volumes/xarts","used_pct":4.1273437500000005},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045552728815068},{"mount":"/Volumes/Recovery","used_pct":68.28864693815868}]');
INSERT INTO host_metrics VALUES('01M9DX4CQSP948JEJKC0FQGT52','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:31.9932 +0000 UTC',8.8879528235695453,76.601092020670578,131560523479,37790363296,'[{"mount":"/","used_pct":68.28847958026108},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28847958026108},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28847958026108},{"mount":"/System/Volumes/Update","used_pct":68.28847958026108},{"mount":"/System/Volumes/VM","used_pct":68.28847958026108},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28847958026108}]');
INSERT INTO host_metrics VALUES('01M9DX4EPSRD8S9C0CZ1MX7WA9','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:34.009604 +0000 UTC',8.3367897127686916,76.57318115234375,131560537977,37790366867,'[{"mount":"/","used_pct":68.28849366483662},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28849366483662},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28849366483662},{"mount":"/System/Volumes/Update","used_pct":68.28849366483662},{"mount":"/System/Volumes/VM","used_pct":68.28849366483662},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28849366483662}]');
INSERT INTO host_metrics VALUES('01M9DX4GNA0NSBYFVFG3Z7GRK9','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:36.010383 +0000 UTC',10.794979080062038,77.775510152180985,131560551765,37790370319,'[{"mount":"/","used_pct":68.28850029287217},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28850029287217},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28850029287217},{"mount":"/System/Volumes/Update","used_pct":68.28850029287217},{"mount":"/System/Volumes/VM","used_pct":68.28850029287217},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28850029287217}]');
INSERT INTO host_metrics VALUES('01M9DX4JKNP9BFM2NNG1MRR9RV','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:38.005717 +0000 UTC',8.1658291462283934,77.054023742675781,131560572945,37790381104,'[{"mount":"/","used_pct":68.2885027783855},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.2885027783855},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.2885027783855},{"mount":"/System/Volumes/Update","used_pct":68.2885027783855},{"mount":"/System/Volumes/VM","used_pct":68.2885027783855},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.2885027783855}]');
INSERT INTO host_metrics VALUES('01M9DX4MJ5NN4ZER7N38ZWFHH5','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:40.005802 +0000 UTC',9.2654424032928731,76.128133138020829,131560581593,37790385759,'[{"mount":"/","used_pct":68.28852017697882},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28852017697882},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28852017697882},{"mount":"/System/Volumes/Update","used_pct":68.28852017697882},{"mount":"/System/Volumes/VM","used_pct":68.28852017697882},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28852017697882}]');
INSERT INTO host_metrics VALUES('01M9DX4PGHB3G7DH0DMXWSHYPE','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:42.001843 +0000 UTC',11.069182392176909,74.974377950032547,131560588284,37790388790,'[{"mount":"/","used_pct":68.28849780735885},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28849780735885},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28849780735885},{"mount":"/System/Volumes/Update","used_pct":68.28849780735885},{"mount":"/System/Volumes/VM","used_pct":68.28849780735885},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28849780735885}]');
INSERT INTO host_metrics VALUES('01M9DX4RF8GVZ4DSBKM4VYT4PD','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:44.00809 +0000 UTC',9.3032957844804862,76.177914937337235,131560596020,37790392039,'[{"mount":"/","used_pct":68.28849863586329},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28849863586329},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28849863586329},{"mount":"/System/Volumes/Update","used_pct":68.28849863586329},{"mount":"/System/Volumes/VM","used_pct":68.28849863586329},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28849863586329}]');
INSERT INTO host_metrics VALUES('01M9DX4TDR80WYD7DPNSN83DKC','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:46.008418 +0000 UTC',10.263929619500601,76.458422342936203,131560606751,37790396257,'[{"mount":"/","used_pct":68.28855414566101},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28855414566101},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28855414566101},{"mount":"/System/Volumes/Update","used_pct":68.28855414566101},{"mount":"/System/Volumes/VM","used_pct":68.28855414566101},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28855414566101}]');
INSERT INTO host_metrics VALUES('01M9DX4WBPDPHDVQ8B2NHAN2BB','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:47.990534 +0000 UTC',11.69269733902046,76.194826761881515,131560623443,37790403994,'[{"mount":"/","used_pct":68.28790708369063},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28790708369063},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28790708369063},{"mount":"/System/Volumes/Update","used_pct":68.28790708369063},{"mount":"/System/Volumes/VM","used_pct":68.28790708369063},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28790708369063}]');
INSERT INTO host_metrics VALUES('01M9DX4YA6BTQTH8THJ8NF1D6F','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:49.99062 +0000 UTC',17.120133946207385,76.283454895019531,131560632116,37790409201,'[{"mount":"/","used_pct":68.28799407665718},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28799407665718},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28799407665718},{"mount":"/System/Volumes/Update","used_pct":68.28799407665718},{"mount":"/System/Volumes/VM","used_pct":68.28799407665718},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28799407665718}]');
INSERT INTO host_metrics VALUES('01M9DX508Y6SY31SFR02FFP3S3','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:51.998703 +0000 UTC',14.452798666812217,76.001294453938797,131560646979,37790414408,'[{"mount":"/","used_pct":68.28744974923781},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28744974923781},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28744974923781},{"mount":"/System/Volumes/Update","used_pct":68.28744974923781},{"mount":"/System/Volumes/VM","used_pct":68.28744974923781},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28744974923781}]');
INSERT INTO host_metrics VALUES('01M9DX527S16CJB9GX57SS80HX','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:54.009689 +0000 UTC',9.4465251752655401,76.416015625,131560652716,37790417130,'[{"mount":"/","used_pct":68.28745472026446},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28745472026446},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28745472026446},{"mount":"/System/Volumes/Update","used_pct":68.28745472026446},{"mount":"/System/Volumes/VM","used_pct":68.28745472026446},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28745472026446}]');
INSERT INTO host_metrics VALUES('01M9DX545VFVKSM0CXSG9J4R78','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:55.995996 +0000 UTC',9.8989048038941743,76.973470052083329,131560673628,37790430884,'[{"mount":"/","used_pct":68.28746051979557},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28746051979557},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28746051979557},{"mount":"/System/Volumes/Update","used_pct":68.28746051979557},{"mount":"/System/Volumes/VM","used_pct":68.28746051979557},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28746051979557}]');
INSERT INTO host_metrics VALUES('01M9DX564MKG3G2N2DTATYC0PS','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:58.004284 +0000 UTC',9.7083333301399968,75.865364074707031,131560690296,37790435358,'[{"mount":"/","used_pct":68.28748288941554},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28748288941554},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28748288941554},{"mount":"/System/Volumes/Update","used_pct":68.28748288941554},{"mount":"/System/Volumes/VM","used_pct":68.28748288941554},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28748288941554}]');
INSERT INTO host_metrics VALUES('01M9DX582JF4P4Q1BACVV7RCND','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:20:59.986675 +0000 UTC',15.934065936012443,76.519775390625,131560717495,37790441859,'[{"mount":"/","used_pct":68.28759556601986},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28759556601986},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28759556601986},{"mount":"/System/Volumes/Update","used_pct":68.28759556601986},{"mount":"/System/Volumes/VM","used_pct":68.28759556601986},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.045609817411803},{"mount":"/Volumes/Recovery","used_pct":68.28759556601986}]');
INSERT INTO host_metrics VALUES('01M9DX5A1A70VCPVKBA80AZ9PE','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:01.994902 +0000 UTC',14.148580966903149,77.266311645507813,131560737043,37790448859,'[{"mount":"/","used_pct":68.28262536786323},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28262536786323},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28262536786323},{"mount":"/System/Volumes/Update","used_pct":68.28262536786323},{"mount":"/System/Volumes/VM","used_pct":68.28262536786323},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28262536786323}]');
INSERT INTO host_metrics VALUES('01M9DX5C089CJFE5QYB8F2M4N2','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:04.008656 +0000 UTC',10.165975104664463,76.46249135335286,131560758227,37790452813,'[{"mount":"/","used_pct":68.2827181603609},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.2827181603609},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.2827181603609},{"mount":"/System/Volumes/Update","used_pct":68.2827181603609},{"mount":"/System/Volumes/VM","used_pct":68.2827181603609},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.2827181603609}]');
INSERT INTO host_metrics VALUES('01M9DX5DYNJGG33MBDVHVH8TV2','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:06.005637 +0000 UTC',10.422771034580967,76.348622639973954,131560776260,37790465009,'[{"mount":"/","used_pct":68.28276289960084},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28276289960084},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28276289960084},{"mount":"/System/Volumes/Update","used_pct":68.28276289960084},{"mount":"/System/Volumes/VM","used_pct":68.28276289960084},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28276289960084}]');
INSERT INTO host_metrics VALUES('01M9DX5FX7WH0N6F6RRRRSHY9Q','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:08.007985 +0000 UTC',12.588874946707335,76.861890157063797,131560789497,37790470118,'[{"mount":"/","used_pct":68.28276787062751},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28276787062751},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28276787062751},{"mount":"/System/Volumes/Update","used_pct":68.28276787062751},{"mount":"/System/Volumes/VM","used_pct":68.28276787062751},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28276787062751}]');
INSERT INTO host_metrics VALUES('01M9DX5HVDKEDPH8K0RF8TMAMQ','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:09.997365 +0000 UTC',15.012615644486438,77.285448710123703,131560824929,37790490096,'[{"mount":"/","used_pct":68.28281012435411},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28281012435411},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28281012435411},{"mount":"/System/Volumes/Update","used_pct":68.28281012435411},{"mount":"/System/Volumes/VM","used_pct":68.28281012435411},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28281012435411}]');
INSERT INTO host_metrics VALUES('01M9DX5KT628HT58893ZV0M26N','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:12.006091 +0000 UTC',12.051709756977019,76.686286926269531,131560847542,37790714248,'[{"mount":"/","used_pct":68.28280432482302},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28280432482302},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28280432482302},{"mount":"/System/Volumes/Update","used_pct":68.28280432482302},{"mount":"/System/Volumes/VM","used_pct":68.28280432482302},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28280432482302}]');
INSERT INTO host_metrics VALUES('01M9DX5NRF8ERV1M0EVM87WG3D','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:13.999973 +0000 UTC',8.8888888894963198,76.32904052734375,131560872604,37790729746,'[{"mount":"/","used_pct":68.28324011816031},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28324011816031},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28324011816031},{"mount":"/System/Volumes/Update","used_pct":68.28324011816031},{"mount":"/System/Volumes/VM","used_pct":68.28324011816031},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28324011816031}]');
INSERT INTO host_metrics VALUES('01M9DX5QQ463PZH53A14PZFXFX','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:16.004226 +0000 UTC',11.858037577573699,76.195780436197921,131560889458,37790735886,'[{"mount":"/","used_pct":68.28326994432028},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28326994432028},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28326994432028},{"mount":"/System/Volumes/Update","used_pct":68.28326994432028},{"mount":"/System/Volumes/VM","used_pct":68.28326994432028},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28326994432028}]');
INSERT INTO host_metrics VALUES('01M9DX5SNFDPGHWDWYXF87YEW8','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:17.999155 +0000 UTC',8.8284518841104074,76.755015055338546,131560901702,37790743462,'[{"mount":"/","used_pct":68.283317997578},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.283317997578},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.283317997578},{"mount":"/System/Volumes/Update","used_pct":68.283317997578},{"mount":"/System/Volumes/VM","used_pct":68.283317997578},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.283317997578}]');
INSERT INTO host_metrics VALUES('01M9DX5VKZ3FNCB06D0CB3E3AY','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:19.999594 +0000 UTC',10.823234433277243,77.333259582519531,131560914637,37790750618,'[{"mount":"/","used_pct":68.28334202420686},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28334202420686},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28334202420686},{"mount":"/System/Volumes/Update","used_pct":68.28334202420686},{"mount":"/System/Volumes/VM","used_pct":68.28334202420686},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28334202420686}]');
INSERT INTO host_metrics VALUES('01M9DX5XJRFFYSW64KM5CBFD22','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:22.008312 +0000 UTC',9.7123801586194123,76.355298360188797,131560930271,37790787809,'[{"mount":"/","used_pct":68.28333539617132},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28333539617132},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28333539617132},{"mount":"/System/Volumes/Update","used_pct":68.28333539617132},{"mount":"/System/Volumes/VM","used_pct":68.28333539617132},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28333539617132}]');
INSERT INTO host_metrics VALUES('01M9DX5ZH8F900HCJBRMDW96R5','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:24.008994 +0000 UTC',10.033444814139321,74.601236979166671,131560946162,37790804757,'[{"mount":"/","used_pct":68.28335279476462},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28335279476462},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28335279476462},{"mount":"/System/Volumes/Update","used_pct":68.28335279476462},{"mount":"/System/Volumes/VM","used_pct":68.28335279476462},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28335279476462}]');
INSERT INTO host_metrics VALUES('01M9DX61F49A2Q836ED9B7ER1H','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:25.988515 +0000 UTC',8.7689713322753171,75.964736938476563,131560961125,37790831564,'[{"mount":"/","used_pct":68.28335528027796},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28335528027796},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28335528027796},{"mount":"/System/Volumes/Update","used_pct":68.28335528027796},{"mount":"/System/Volumes/VM","used_pct":68.28335528027796},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28335528027796}]');
INSERT INTO host_metrics VALUES('01M9DX63E95K61J123JA0QDREQ','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:28.009519 +0000 UTC',8.8162251689007718,76.3916015625,131560984244,37790887575,'[{"mount":"/","used_pct":68.28336107980905},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28336107980905},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28336107980905},{"mount":"/System/Volumes/Update","used_pct":68.28336107980905},{"mount":"/System/Volumes/VM","used_pct":68.28336107980905},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28336107980905}]');
INSERT INTO host_metrics VALUES('01M9DX65CSCBSZ8BG0V7H55D5M','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:30.009662 +0000 UTC',9.6908938989859763,76.154581705729171,131561016211,37790906632,'[{"mount":"/","used_pct":68.28335942280017},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28335942280017},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28335942280017},{"mount":"/System/Volumes/Update","used_pct":68.28335942280017},{"mount":"/System/Volumes/VM","used_pct":68.28335942280017},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.03194082166277},{"mount":"/Volumes/Recovery","used_pct":68.28335942280017}]');
INSERT INTO host_metrics VALUES('01M9DX67B7Y1BH6ZFQ7MZ6WA92','01M9DX1PMAR5FJNB7V6VJ8VHYR','2026-12-09 17:21:32.007668 +0000 UTC',10.292887028972398,76.038996378580734,131561049717,37790919083,'[{"mount":"/","used_pct":68.28314815416708},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Volumes/Data","used_pct":68.28314815416708},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":68.28314815416708},{"mount":"/System/Volumes/Update","used_pct":68.28314815416708},{"mount":"/System/Volumes/VM","used_pct":68.28314815416708},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/yaovi/OrbStack","used_pct":10.031997910259506},{"mount":"/Volumes/Recovery","used_pct":68.28314815416708}]');
CREATE TABLE host_alert_state (
    host_id       TEXT PRIMARY KEY REFERENCES hosts(id) ON DELETE CASCADE,
    state         TEXT NOT NULL,
    offline_since DATETIME,
    alerted       INTEGER NOT NULL,
    updated_at    DATETIME NOT NULL
);
CREATE TABLE notification_escalation_state (
    id                    TEXT PRIMARY KEY,
    last_digest_at        DATETIME,
    watermark_occurred_at DATETIME,
    updated_at            DATETIME NOT NULL
);
CREATE TABLE resource_health (
    resource_id             TEXT PRIMARY KEY REFERENCES resources(id) ON DELETE CASCADE,
    collected_at            DATETIME NOT NULL,
    connections_active      INTEGER,
    connections_max         INTEGER,
    longest_query_seconds   REAL,
    replication_lag_seconds REAL,
    privilege_limited       INTEGER NOT NULL,
    unsupported_version     INTEGER NOT NULL
);
CREATE TABLE host_events (
    id          TEXT PRIMARY KEY,
    host_id     TEXT NOT NULL REFERENCES hosts(id) ON DELETE CASCADE,
    occurred_at DATETIME NOT NULL,
    kind        TEXT NOT NULL,
    source      TEXT NOT NULL,
    occurrences INTEGER NOT NULL,
    detail      TEXT
);
CREATE TABLE report_settings (
    id              TEXT PRIMARY KEY,
    enabled         INTEGER NOT NULL,
    recipient_email TEXT NOT NULL,
    schedule        TEXT NOT NULL,
    scope           TEXT NOT NULL,
    last_sent_at    DATETIME,
    created_at      DATETIME NOT NULL,
    updated_at      DATETIME NOT NULL
);
CREATE TABLE erasure_records (
    id                  TEXT PRIMARY KEY,
    created_at          DATETIME NOT NULL,
    operator_id         TEXT NOT NULL,
    subject_kind        TEXT NOT NULL,
    subject_fingerprint TEXT NOT NULL,
    changes             TEXT NOT NULL,
    manual_review       INTEGER NOT NULL DEFAULT 0
);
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
INSERT INTO check_locations VALUES('01M9DX22167RFYND7NE3PFM1PZ','fixture-location','05310b5fe5ff4c35276b266112c491234a69536aa72604ff10b90bbf5f6be535','lc_live_2b3c',1,NULL,'',NULL,'never',NULL,0,1796836755494,1796836755494);
CREATE TABLE resource_locations (
    resource_id         TEXT NOT NULL,
    location_id         TEXT NOT NULL,
    allow_credentials   INTEGER NOT NULL DEFAULT 0,
    unsupported_alerted INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (resource_id, location_id)
);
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
CREATE UNIQUE INDEX idx_tags_name ON tags(name);
CREATE INDEX idx_tags_created_at ON tags(created_at);
CREATE UNIQUE INDEX idx_components_name ON components(name);
CREATE INDEX idx_components_created_at ON components(created_at);
CREATE INDEX idx_resources_created_at ON resources(created_at);
CREATE INDEX idx_resources_type ON resources(type);
CREATE INDEX idx_resources_status ON resources(status);
CREATE INDEX idx_resources_component_id ON resources(component_id);
CREATE INDEX idx_incidents_created_at ON incidents(created_at);
CREATE INDEX idx_incidents_resource_id ON incidents(resource_id);
CREATE INDEX idx_incidents_cause ON incidents(cause);
CREATE INDEX idx_incidents_resolved_at ON incidents(resolved_at);
CREATE INDEX idx_incidents_started_at ON incidents(started_at);
CREATE INDEX idx_incident_event_steps_created_at ON incident_event_steps(created_at);
CREATE INDEX idx_incident_event_steps_incident_id ON incident_event_steps(incident_id);
CREATE INDEX idx_incident_event_steps_step ON incident_event_steps(step);
CREATE INDEX idx_incident_diagnostics_created_at ON incident_diagnostics(created_at);
CREATE UNIQUE INDEX idx_incident_diagnostics_incident_id ON incident_diagnostics(incident_id);
CREATE INDEX idx_incident_diagnostics_http_status_code ON incident_diagnostics(http_status_code);
CREATE INDEX idx_incident_diagnostics_failure_type ON incident_diagnostics(failure_type);
CREATE INDEX idx_notification_events_created_at ON notification_events(created_at);
CREATE INDEX idx_notification_events_incident_id ON notification_events(incident_id);
CREATE INDEX idx_notification_events_type ON notification_events(type);
CREATE INDEX idx_notification_channels_created_at ON notification_channels(created_at);
CREATE INDEX idx_notification_channels_type ON notification_channels(type);
CREATE INDEX idx_maintenances_created_at ON maintenances(created_at);
CREATE INDEX idx_maintenances_strategy ON maintenances(strategy);
CREATE INDEX idx_maintenances_status ON maintenances(status);
CREATE INDEX idx_maintenances_start_at ON maintenances(start_at);
CREATE INDEX idx_maintenances_end_at ON maintenances(end_at);
CREATE INDEX idx_maintenances_cron_expr ON maintenances(cron_expr);
CREATE INDEX idx_maintenances_effective_from ON maintenances(effective_from);
CREATE INDEX idx_maintenances_effective_until ON maintenances(effective_until);
CREATE INDEX idx_maintenances_started_at ON maintenances(started_at);
CREATE INDEX idx_maintenances_ended_at ON maintenances(ended_at);
CREATE INDEX idx_monitoring_activities_created_at ON monitoring_activities(created_at);
CREATE INDEX idx_monitoring_activities_resource_id ON monitoring_activities(resource_id);
CREATE INDEX idx_status_page_settings_created_at ON status_page_settings(created_at);
CREATE UNIQUE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_created_at ON users(created_at);
CREATE INDEX idx_resource_tags_tag_id ON resource_tags(tag_id);
CREATE INDEX idx_resource_notification_channels_channel_id ON resource_notification_channels(notification_channel_id);
CREATE INDEX idx_component_notification_channels_channel_id ON component_notification_channels(notification_channel_id);
CREATE INDEX idx_maintenance_resources_resource_id ON maintenance_resources(resource_id);
CREATE INDEX idx_expiry_notification_logs_resource_id ON expiry_notification_logs(resource_id);
CREATE INDEX idx_expiry_notification_logs_expiry_type ON expiry_notification_logs(expiry_type);
CREATE INDEX idx_expiry_notification_logs_sent_at ON expiry_notification_logs(sent_at);
CREATE INDEX idx_monitoring_activities_resource_created
    ON monitoring_activities(resource_id, created_at);
CREATE INDEX idx_resources_last_transition
    ON resources(last_status_transition);
CREATE INDEX idx_incidents_resource_resolved
  ON incidents (resource_id, resolved_at, started_at DESC);
CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX idx_api_keys_key_hash ON api_keys(key_hash);
CREATE INDEX idx_api_keys_active ON api_keys(user_id, is_active);
CREATE INDEX idx_notification_events_status_created_at
    ON notification_events(status, created_at);
CREATE INDEX idx_notification_events_claim_owner
    ON notification_events(claim_owner);
CREATE UNIQUE INDEX idx_resources_heartbeat_slug_unique
    ON resources (heartbeat_slug)
    WHERE heartbeat_slug IS NOT NULL;
CREATE INDEX idx_resources_heartbeat_missed
    ON resources (type, status, last_ping_at);
CREATE INDEX idx_resource_credentials_resource_id ON resource_credentials(resource_id);
CREATE INDEX idx_sessions_user_active ON sessions(user_id, revoked_at);
CREATE INDEX idx_two_factor_reset_tokens_user ON two_factor_reset_tokens(user_id);
CREATE INDEX idx_two_factor_reset_tokens_expires ON two_factor_reset_tokens(expires_at);
CREATE INDEX idx_escalation_policies_active ON escalation_policies(is_active, priority);
CREATE UNIQUE INDEX uniq_escalation_priority_active
    ON escalation_policies(priority) WHERE is_active = 1;
CREATE UNIQUE INDEX uniq_escalation_steps_order
    ON escalation_steps(policy_id, step_order);
CREATE INDEX idx_uptime_daily_agg_day ON uptime_daily_agg(day);
CREATE INDEX idx_incident_updates_incident_posted
    ON incident_updates(incident_id, posted_at DESC);
CREATE INDEX idx_notifications_user_occurred ON notifications(user_id, occurred_at DESC);
CREATE INDEX idx_notifications_occurred ON notifications(occurred_at DESC);
CREATE INDEX idx_dashboards_owner ON dashboards(owner_id);
CREATE INDEX idx_dashboards_updated ON dashboards(updated_at DESC);
CREATE UNIQUE INDEX idx_report_history_period ON report_history(period);
CREATE INDEX idx_report_history_sent ON report_history(sent_at DESC);
CREATE INDEX idx_announcements_active ON announcements(active, created_at DESC);
CREATE INDEX idx_hosts_last_seen_at ON hosts(last_seen_at);
CREATE INDEX idx_host_credentials_hash ON host_credentials(hash);
CREATE INDEX idx_host_credentials_host_id ON host_credentials(host_id);
CREATE INDEX idx_host_metrics_host_sampled ON host_metrics(host_id, sampled_at);
CREATE INDEX idx_resources_host_id ON resources(host_id);
CREATE INDEX idx_host_events_host_occurred ON host_events(host_id, occurred_at DESC);
CREATE INDEX idx_erasure_records_fingerprint ON erasure_records(subject_fingerprint);
CREATE UNIQUE INDEX idx_check_locations_name ON check_locations (name);
CREATE UNIQUE INDEX idx_check_locations_credential_hash ON check_locations (credential_hash);
CREATE INDEX idx_resource_locations_location ON resource_locations (location_id);
CREATE INDEX idx_check_rounds_resource ON check_rounds (resource_id, started_ms);
CREATE INDEX idx_location_check_requests_pending ON location_check_requests (location_id, claimed_ms, expires_ms);
COMMIT;
