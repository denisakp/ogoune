PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE schema_migrations (
    version TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    applied_at DATETIME NOT NULL
);
INSERT INTO schema_migrations VALUES('0000','schema_migrations','2027-01-01 23:48:51.15809 +0000 UTC');
INSERT INTO schema_migrations VALUES('0001','initial','2027-01-01 23:48:51.158881 +0000 UTC');
INSERT INTO schema_migrations VALUES('0002','indexes','2027-01-01 23:48:51.160113 +0000 UTC');
INSERT INTO schema_migrations VALUES('0003','confirmation_fields','2027-01-01 23:48:51.160866 +0000 UTC');
INSERT INTO schema_migrations VALUES('0004','expiry_notification_logs','2027-01-01 23:48:51.16132 +0000 UTC');
INSERT INTO schema_migrations VALUES('0005','intelligent_alerting_fields','2027-01-01 23:48:51.163623 +0000 UTC');
INSERT INTO schema_migrations VALUES('0006','live_monitor_indexes','2027-01-01 23:48:51.163864 +0000 UTC');
INSERT INTO schema_migrations VALUES('0007','api_keys','2027-01-01 23:48:51.164118 +0000 UTC');
INSERT INTO schema_migrations VALUES('0008','pending_notification_retry','2027-01-01 23:48:51.165448 +0000 UTC');
INSERT INTO schema_migrations VALUES('0009','icmp_diagnostics_fields','2027-01-01 23:48:51.166519 +0000 UTC');
INSERT INTO schema_migrations VALUES('0010','heartbeat_fields','2027-01-01 23:48:51.169881 +0000 UTC');
INSERT INTO schema_migrations VALUES('0011','keyword_fields','2027-01-01 23:48:51.171525 +0000 UTC');
INSERT INTO schema_migrations VALUES('0012','protocol_fields','2027-01-01 23:48:51.172389 +0000 UTC');
INSERT INTO schema_migrations VALUES('0013','resource_credentials','2027-01-01 23:48:51.172775 +0000 UTC');
INSERT INTO schema_migrations VALUES('0014','sessions.up','2027-01-01 23:48:51.173046 +0000 UTC');
INSERT INTO schema_migrations VALUES('0015','two_factor.up','2027-01-01 23:48:51.173426 +0000 UTC');
INSERT INTO schema_migrations VALUES('0016','escalation_policies.up','2027-01-01 23:48:51.173793 +0000 UTC');
INSERT INTO schema_migrations VALUES('0017','custom_domains.up','2027-01-01 23:48:51.174091 +0000 UTC');
INSERT INTO schema_migrations VALUES('0018','statuspage_domain_state.up','2027-01-01 23:48:51.175423 +0000 UTC');
INSERT INTO schema_migrations VALUES('0019','statuspage_branding.up','2027-01-01 23:48:51.17706 +0000 UTC');
INSERT INTO schema_migrations VALUES('0020','uptime_daily_agg.up','2027-01-01 23:48:51.177331 +0000 UTC');
INSERT INTO schema_migrations VALUES('0021','incident_updates.up','2027-01-01 23:48:51.177556 +0000 UTC');
INSERT INTO schema_migrations VALUES('0022','notification_channel_dispatch_stats.up','2027-01-01 23:48:51.178731 +0000 UTC');
INSERT INTO schema_migrations VALUES('0023','replace_ga_with_umami.up','2027-01-01 23:48:51.179526 +0000 UTC');
INSERT INTO schema_migrations VALUES('0024','notifications.up','2027-01-01 23:48:51.179899 +0000 UTC');
INSERT INTO schema_migrations VALUES('0025','dashboards.up','2027-01-01 23:48:51.180156 +0000 UTC');
INSERT INTO schema_migrations VALUES('0026','report_history.up','2027-01-01 23:48:51.180648 +0000 UTC');
INSERT INTO schema_migrations VALUES('0027','announcements.up','2027-01-01 23:48:51.180932 +0000 UTC');
INSERT INTO schema_migrations VALUES('0028','hosts.up','2027-01-01 23:48:51.181841 +0000 UTC');
INSERT INTO schema_migrations VALUES('0029','host_alert_state.up','2027-01-01 23:48:51.18208 +0000 UTC');
INSERT INTO schema_migrations VALUES('0030','notification_escalation_state.up','2027-01-01 23:48:51.18223 +0000 UTC');
INSERT INTO schema_migrations VALUES('0031','resource_health.up','2027-01-01 23:48:51.182384 +0000 UTC');
INSERT INTO schema_migrations VALUES('0032','incident_diagnostics_db_health','2027-01-01 23:48:51.184289 +0000 UTC');
INSERT INTO schema_migrations VALUES('0033','host_events.up','2027-01-01 23:48:51.184766 +0000 UTC');
INSERT INTO schema_migrations VALUES('0034','report_settings.up','2027-01-01 23:48:51.185273 +0000 UTC');
INSERT INTO schema_migrations VALUES('0035','incident_host_link','2027-01-01 23:48:51.186569 +0000 UTC');
INSERT INTO schema_migrations VALUES('0036','capability_declaration','2027-01-01 23:48:51.188467 +0000 UTC');
INSERT INTO schema_migrations VALUES('0037','gdpr_erasure','2027-01-01 23:48:51.189583 +0000 UTC');
INSERT INTO schema_migrations VALUES('0038','multi_location','2027-01-01 23:48:51.190246 +0000 UTC');
INSERT INTO schema_migrations VALUES('0039','cloud_connections','2027-01-01 23:48:51.191338 +0000 UTC');
CREATE TABLE tags (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    name TEXT NOT NULL,
    color TEXT,
    description TEXT
);
INSERT INTO tags VALUES('01MB9TFZK1HFY2JYYZ2XQ2DBZ2','2027-01-01 23:48:51.937726 +0000 GMT m=+0.794431751','2027-01-01 23:48:51.937726 +0000 GMT m=+0.794431751','fixture',NULL,NULL);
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
INSERT INTO resources VALUES('01MB9TFZKBGF3JG6D7D7J8RN1V','2027-01-01 23:48:51.947526 +0000 GMT m=+0.804231584','2027-01-01 23:48:51.947526 +0000 GMT m=+0.804231584','fixture-job','heartbeat',300,10,'heartbeat',NULL,'up',1,0,NULL,'',NULL,'',NULL,2,30,NULL,1,4,600,30,NULL,NULL,0,'5d5b40e7-94b2-4e96-b03c-b9c53c0636b8',3600,300,NULL,NULL,NULL,NULL,NULL,NULL);
INSERT INTO resources VALUES('01MB9TG5F8VW7B8A56X96483TB','2027-01-01 23:48:57.96069 +0000 GMT m=+6.817439001','2027-01-01 23:48:57.962834 +0000 GMT m=+6.819583043','fixture-down','http',10,2,'http://127.0.0.1:9','2027-01-01 23:49:20.197992 +0000 GMT m=+29.054903168','down',1,2,NULL,'',NULL,'',NULL,2,9,NULL,1,4,600,30,'2027-01-01 23:49:09.19842 +0000 GMT',NULL,0,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'01MB9TFZKE84MRWAQQXCN6CX39');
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
INSERT INTO incidents VALUES('01MB9TGV66MQ1KK8QKJTY21S1G','2027-01-01 23:49:20.19831 +0000 GMT m=+29.055220584','2027-01-01 23:49:20.19831 +0000 GMT m=+29.055220584','01MB9TG5F8VW7B8A56X96483TB','HTTP Request Failed',NULL,'2027-01-01 23:49:20.198251 +0000 GMT m=+29.055162209',x'72657175657374206572726f723a20486561642022687474703a2f2f3132372e302e302e313a39223a20736166656e65743a206661696c656420746f20636f6e6e65637420746f20616e79207265736f6c76656420495020666f72203132372e302e302e313a39','01MB9TFZKE84MRWAQQXCN6CX39',1,'{"kmsg":{"available":false,"reason":"platform"},"cgroup_oom":{"available":false,"reason":"platform"},"segfault":{"available":false,"reason":"platform"}}','declared');
CREATE TABLE incident_event_steps (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    incident_id TEXT NOT NULL,
    step TEXT NOT NULL,
    message TEXT,
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);
INSERT INTO incident_event_steps VALUES('01MB9TGV660PY0NW5J6ZKF05YK','2027-01-01 23:49:20.19863 +0000 GMT m=+29.055540959','2027-01-01 23:49:20.19863 +0000 GMT m=+29.055540959','01MB9TGV66MQ1KK8QKJTY21S1G','detected','Incident detected: HTTP request failed');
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
INSERT INTO incident_diagnostics VALUES('01MB9TGV662D7DWH70D9B7H6QM','2027-01-01 23:49:20.19845 +0000 GMT m=+29.055361001','2027-01-01 23:49:20.19845 +0000 GMT m=+29.055361001','01MB9TGV66MQ1KK8QKJTY21S1G','HEAD','http://127.0.0.1:9','{}',2,-1,'{}','',0,'HTTP Request Failed','request error: Head "http://127.0.0.1:9": safenet: failed to connect to any resolved IP for 127.0.0.1:9','',0,0,0,0,0,0,NULL,NULL,NULL,'',NULL,NULL,NULL,NULL,NULL,NULL,NULL);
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
INSERT INTO notification_channels VALUES('01MB9TFZK3FTKJ6CFY182GM9F3','2027-01-01 23:48:51.939287 +0000 GMT m=+0.795992418','2027-01-01 23:48:51.939287 +0000 GMT m=+0.795992418','fixture-hook','webhook',x'6f6776313a656e763a30394a7a337a7448673255635672477a376b7337537944622f6144487657536f70347178766f44444f45633543446953747a517855325a555941635a5a736264687572357543434445796762557a7768797333746f6c453d',0,NULL,NULL,0,NULL,NULL);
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
INSERT INTO maintenances VALUES('01MB9TFZKDA3YZKMSGJ2VV3P19','2027-01-01 23:48:51.949066 +0000 GMT m=+0.805771251','2027-01-01 23:48:51.949066 +0000 GMT m=+0.805771251','fixture-weekly',NULL,'cron','scheduled',NULL,NULL,'0 3 * * 0',60,'Europe/Paris',NULL,NULL,NULL,NULL);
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
INSERT INTO monitoring_activities VALUES('01MB9TGGEE3SCEDKDJH7CDA57F','2027-01-01 23:49:09.198228 +0000 GMT m=+18.055059251','2027-01-01 23:49:09.198228 +0000 GMT m=+18.055059251','01MB9TG5F8VW7B8A56X96483TB','Check http - Status: down',0,1,x'72657175657374206572726f723a20486561642022687474703a2f2f3132372e302e302e313a39223a20736166656e65743a206661696c656420746f20636f6e6e65637420746f20616e79207265736f6c76656420495020666f72203132372e302e302e313a39',0);
INSERT INTO monitoring_activities VALUES('01MB9TGV65RKS5SS8YYEWWHMV8','2027-01-01 23:49:20.197833 +0000 GMT m=+29.054744001','2027-01-01 23:49:20.197833 +0000 GMT m=+29.054744001','01MB9TG5F8VW7B8A56X96483TB','Check http - Status: down',0,1,x'72657175657374206572726f723a20486561642022687474703a2f2f3132372e302e302e313a39223a20736166656e65743a206661696c656420746f20636f6e6e65637420746f20616e79207265736f6c76656420495020666f72203132372e302e302e313a39',0);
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
INSERT INTO users VALUES('01MB9TFZ3185FD5MY151A55Z0T','fixture@ogoune.test','Administrator','$2a$12$IC4AP8O3vMfTncHhu.HwgOrjKLjceII7lQ.p4iJm08SZHZT/HggpK',1,0,0,'',NULL,'2027-01-01 23:48:51','2027-01-01 23:48:51.425181 +0000 GMT m=+0.281882959','2027-01-01 23:48:51.425181 +0000 GMT m=+0.281882959');
CREATE TABLE resource_tags (
    resource_id TEXT NOT NULL,
    tag_id TEXT NOT NULL,
    PRIMARY KEY (resource_id, tag_id),
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);
INSERT INTO resource_tags VALUES('01MB9TG5F8VW7B8A56X96483TB','01MB9TFZK1HFY2JYYZ2XQ2DBZ2');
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
INSERT INTO maintenance_resources VALUES('01MB9TFZKDA3YZKMSGJ2VV3P19','01MB9TFZKBGF3JG6D7D7J8RN1V');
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
INSERT INTO sessions VALUES('01MB9TFZJWBZZ3K4Q3SVCZEV0G','01MB9TFZ3185FD5MY151A55Z0T','Unknown','Unknown','[::1]:63061',NULL,'2027-01-01 23:49:22.006661 +0000 UTC','2027-01-01 23:48:51.932895 +0000 UTC',NULL);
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
INSERT INTO escalation_policies VALUES('01MB9TFZK5S61X5FYHGME4MTSX','fixture-policy','tag','01MB9TFZK1HFY2JYYZ2XQ2DBZ2',1,1,'2027-01-01 23:48:51.941096 +0000 GMT m=+0.797801376','2027-01-01 23:48:51.941096 +0000 GMT m=+0.797801376');
CREATE TABLE escalation_steps (
    id            TEXT PRIMARY KEY,
    policy_id     TEXT NOT NULL,
    step_order    INTEGER NOT NULL,
    delay_minutes INTEGER NOT NULL,
    channel_ids   TEXT NOT NULL DEFAULT '[]',
    FOREIGN KEY (policy_id) REFERENCES escalation_policies(id) ON DELETE CASCADE
);
INSERT INTO escalation_steps VALUES('01MB9TFZK5ZS336Z6ESYF5HTG8','01MB9TFZK5S61X5FYHGME4MTSX',1,5,'["01MB9TFZK3FTKJ6CFY182GM9F3"]');
INSERT INTO escalation_steps VALUES('01MB9TFZK53ESQME55NCC0Y6DA','01MB9TFZK5S61X5FYHGME4MTSX',2,10,'["01MB9TFZK3FTKJ6CFY182GM9F3"]');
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
INSERT INTO incident_updates VALUES('01MB9TGV66HPE6QQE7Y6TX73QP','01MB9TGV66MQ1KK8QKJTY21S1G','investigating','We are currently investigating this issue.','','2027-01-01 23:49:20.19892 +0000 UTC','2027-01-01 23:49:20.19892 +0000 GMT m=+29.055830668','2027-01-01 23:49:20.19892 +0000 GMT m=+29.055830668');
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
INSERT INTO notifications VALUES('01MB9TGV66AHJTXMFXHRDVC1G2',NULL,'incident','error','fixture-down is down',NULL,'/incidents/01MB9TGV66MQ1KK8QKJTY21S1G','{"incident_id":"01MB9TGV66MQ1KK8QKJTY21S1G","resource_id":"01MB9TG5F8VW7B8A56X96483TB"}','2027-01-01 23:49:20.198425 +0000 GMT m=+29.055335626',NULL,'2027-01-01 23:49:20.19847 +0000 GMT m=+29.055380584','2027-01-01 23:49:20.19847 +0000 GMT m=+29.055380584');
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
INSERT INTO hosts VALUES('01MB9TFZKE84MRWAQQXCN6CX39','2027-01-01 23:48:51.950215 +0000 GMT m=+0.806920084','2027-01-01 23:49:22.470693 +0000 GMT m=+31.327620043','fixture-host','darwin 27.2.1','0.1.0','2027-01-01 23:49:22.470454 +0000 UTC',23.340040241363859,74.825159708658859,97.3957857077542,129129748829,112623896478,'[{"mount":"/","used_pct":85.5973765174815},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Developer","used_pct":33.46354166666667},{"mount":"/System/Volumes/Data","used_pct":85.5973765174815},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":85.5973765174815},{"mount":"/System/Volumes/Update","used_pct":85.5973765174815},{"mount":"/System/Volumes/VM","used_pct":85.5973765174815},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/fixture/Library/Developer/CoreDevice/DeviceFS","used_pct":0},{"mount":"/Users/fixture/OrbStack","used_pct":39.028755909998495},{"mount":"/Volumes/Recovery","used_pct":85.5973765174815},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.WatchOS.SimulatorRuntime-v24.19.308.0.uioXNW","used_pct":96.87245631647492},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.iPhoneOS.SimulatorRuntime-v24.3.64.0.s6kE9I","used_pct":97.34957025925344}]','{"kmsg":{"available":false,"reason":"platform"},"cgroup_oom":{"available":false,"reason":"platform"},"segfault":{"available":false,"reason":"platform"}}','2027-01-01 23:49:22.470454 +0000 UTC');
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
INSERT INTO host_credentials VALUES('01MB9TFZKE5NY6WRCSKZ2QZ1WX','2027-01-01 23:48:51.950435 +0000 GMT m=+0.807139918','2027-01-01 23:48:51.950435 +0000 GMT m=+0.807139918','01MB9TFZKE84MRWAQQXCN6CX39','c3bb6a5922e2c2ea4b589822dd091e68a5b82f7dfe2eacf482f0ec45e6a54997','ag_live_d6a3',1,'2027-01-01 23:48:52.37841 +0000 UTC');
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
INSERT INTO host_metrics VALUES('01MB9TG02N91VYNNCTE0RSFP8M','01MB9TFZKE84MRWAQQXCN6CX39','2027-01-01 23:48:52.437752 +0000 UTC',17.346770004300399,74.651463826497391,129121641838,112619274175,'[{"mount":"/","used_pct":85.59033671522496},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Developer","used_pct":33.46354166666667},{"mount":"/System/Volumes/Data","used_pct":85.59033671522496},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":85.59033671522496},{"mount":"/System/Volumes/Update","used_pct":85.59033671522496},{"mount":"/System/Volumes/VM","used_pct":85.59033671522496},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/fixture/Library/Developer/CoreDevice/DeviceFS","used_pct":0},{"mount":"/Users/fixture/OrbStack","used_pct":39.017108091753315},{"mount":"/Volumes/Recovery","used_pct":85.59033671522496},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.WatchOS.SimulatorRuntime-v24.19.308.0.uioXNW","used_pct":96.87245631647492},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.iPhoneOS.SimulatorRuntime-v24.3.64.0.s6kE9I","used_pct":97.34957025925344}]');
INSERT INTO host_metrics VALUES('01MB9TG9W8M3JY309QGDYWFFQE','01MB9TFZKE84MRWAQQXCN6CX39','2027-01-01 23:49:02.472733 +0000 UTC',55.908141962382828,73.971494038899735,129121898073,112619572458,'[{"mount":"/","used_pct":85.59857122088904},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Developer","used_pct":33.46354166666667},{"mount":"/System/Volumes/Data","used_pct":85.59857122088904},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":85.59857122088904},{"mount":"/System/Volumes/Update","used_pct":85.59857122088904},{"mount":"/System/Volumes/VM","used_pct":85.59857122088904},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/fixture/Library/Developer/CoreDevice/DeviceFS","used_pct":0},{"mount":"/Users/fixture/OrbStack","used_pct":39.017108091753315},{"mount":"/Volumes/Recovery","used_pct":85.59857122088904},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.WatchOS.SimulatorRuntime-v24.19.308.0.uioXNW","used_pct":96.87245631647492},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.iPhoneOS.SimulatorRuntime-v24.3.64.0.s6kE9I","used_pct":97.34957025925344}]');
INSERT INTO host_metrics VALUES('01MB9TGKMR6ZN7XTZ87W3KESDK','01MB9TFZKE84MRWAQQXCN6CX39','2027-01-01 23:49:12.472215 +0000 UTC',46.384583158826345,73.826154073079422,129124378308,112621900183,'[{"mount":"/","used_pct":85.59899790067745},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Developer","used_pct":33.46354166666667},{"mount":"/System/Volumes/Data","used_pct":85.59899790067745},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":85.59899790067745},{"mount":"/System/Volumes/Update","used_pct":85.59899790067745},{"mount":"/System/Volumes/VM","used_pct":85.59899790067745},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/fixture/Library/Developer/CoreDevice/DeviceFS","used_pct":0},{"mount":"/Users/fixture/OrbStack","used_pct":39.017108091753315},{"mount":"/Volumes/Recovery","used_pct":85.59899790067745},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.WatchOS.SimulatorRuntime-v24.19.308.0.uioXNW","used_pct":96.87245631647492},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.iPhoneOS.SimulatorRuntime-v24.3.64.0.s6kE9I","used_pct":97.34957025925344}]');
INSERT INTO host_metrics VALUES('01MB9TGXD6MH5F8RCX8Q3NWN28','01MB9TFZKE84MRWAQQXCN6CX39','2027-01-01 23:49:22.470454 +0000 UTC',23.340040241363859,74.825159708658859,129129748829,112623896478,'[{"mount":"/","used_pct":85.5973765174815},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23A8464","used_pct":97.3957857077542},{"mount":"/Library/Developer/CoreSimulator/Volumes/iOS_23B86","used_pct":97.3812414220074},{"mount":"/System/Developer","used_pct":33.46354166666667},{"mount":"/System/Volumes/Data","used_pct":85.5973765174815},{"mount":"/System/Volumes/Hardware","used_pct":4.125},{"mount":"/System/Volumes/Preboot","used_pct":85.5973765174815},{"mount":"/System/Volumes/Update","used_pct":85.5973765174815},{"mount":"/System/Volumes/VM","used_pct":85.5973765174815},{"mount":"/System/Volumes/iSCPreboot","used_pct":4.125},{"mount":"/System/Volumes/xarts","used_pct":4.125},{"mount":"/Users/fixture/Library/Developer/CoreDevice/DeviceFS","used_pct":0},{"mount":"/Users/fixture/OrbStack","used_pct":39.028755909998495},{"mount":"/Volumes/Recovery","used_pct":85.5973765174815},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.WatchOS.SimulatorRuntime-v24.19.308.0.uioXNW","used_pct":96.87245631647492},{"mount":"/private/var/run/com.apple.security.cryptexd/mnt/com.apple.iPhoneOS.SimulatorRuntime-v24.3.64.0.s6kE9I","used_pct":97.34957025925344}]');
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
CREATE TABLE resource_origins (
    resource_id     TEXT PRIMARY KEY,
    provider        TEXT NOT NULL,
    external_key    TEXT NOT NULL,
    connection_id   TEXT NOT NULL DEFAULT '',
    connection_name TEXT NOT NULL DEFAULT '',
    created_ms      INTEGER NOT NULL,
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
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
CREATE UNIQUE INDEX idx_cloud_connections_name ON cloud_connections (provider, name);
CREATE UNIQUE INDEX idx_cloud_connections_fingerprint ON cloud_connections (provider, token_fingerprint);
CREATE INDEX idx_cloud_connections_created_by ON cloud_connections (created_by);
CREATE UNIQUE INDEX idx_resource_origins_key ON resource_origins (provider, external_key);
CREATE INDEX idx_resource_origins_connection ON resource_origins (connection_id);
COMMIT;
