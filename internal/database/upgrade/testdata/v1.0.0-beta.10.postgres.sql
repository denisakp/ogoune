--
-- PostgreSQL database dump
--

\restrict O4ILVhZ8zLBE4Lghg6qZAxdnfFqJKUIxWjqbdEU5QsgjmjQvX526E9alHSWmg7Z

-- Dumped from database version 16.16
-- Dumped by pg_dump version 16.16

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_table_access_method = heap;

--
-- Name: announcements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.announcements (
    id text NOT NULL,
    severity text NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    dismissible boolean NOT NULL,
    active boolean NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: api_keys; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.api_keys (
    id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id text NOT NULL,
    name text NOT NULL,
    key_hash text NOT NULL,
    key_prefix text NOT NULL,
    scope text DEFAULT 'read'::text NOT NULL,
    expires_at timestamp with time zone,
    last_used_at timestamp with time zone,
    last_used_ip text DEFAULT ''::text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    CONSTRAINT api_keys_scope_check CHECK ((scope = ANY (ARRAY['read'::text, 'read_write'::text])))
);


--
-- Name: check_locations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.check_locations (
    id text NOT NULL,
    name text NOT NULL,
    credential_hash text NOT NULL,
    credential_prefix text NOT NULL,
    is_active bigint DEFAULT 1 NOT NULL,
    last_seen_ms bigint,
    capabilities text DEFAULT ''::text NOT NULL,
    capabilities_ms bigint,
    state text DEFAULT 'never'::text NOT NULL,
    offline_since_ms bigint,
    alerted bigint DEFAULT 0 NOT NULL,
    created_ms bigint NOT NULL,
    updated_ms bigint NOT NULL
);


--
-- Name: check_round_results; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.check_round_results (
    round_id text NOT NULL,
    location_id text NOT NULL,
    status text NOT NULL,
    response_time_ms bigint DEFAULT 0 NOT NULL,
    cause text DEFAULT ''::text NOT NULL,
    received_ms bigint NOT NULL,
    late bigint DEFAULT 0 NOT NULL
);


--
-- Name: check_rounds; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.check_rounds (
    id text NOT NULL,
    resource_id text NOT NULL,
    started_ms bigint NOT NULL,
    closed_ms bigint,
    required bigint NOT NULL,
    total bigint NOT NULL,
    outcome text DEFAULT ''::text NOT NULL
);


--
-- Name: component_notification_channels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.component_notification_channels (
    component_id text NOT NULL,
    notification_channel_id text NOT NULL
);


--
-- Name: components; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.components (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name text NOT NULL,
    description text,
    last_notification_status text DEFAULT 'up'::text NOT NULL,
    grouping_window_seconds integer DEFAULT 30 NOT NULL
);


--
-- Name: dashboards; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.dashboards (
    id text NOT NULL,
    owner_id text NOT NULL,
    name text NOT NULL,
    scope jsonb NOT NULL,
    widgets jsonb NOT NULL,
    default_time_range text NOT NULL,
    refresh_interval text NOT NULL,
    visibility text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: erasure_records; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.erasure_records (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    operator_id text NOT NULL,
    subject_kind text NOT NULL,
    subject_fingerprint text NOT NULL,
    changes jsonb NOT NULL,
    manual_review integer DEFAULT 0 NOT NULL
);


--
-- Name: escalation_policies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.escalation_policies (
    id text NOT NULL,
    name text NOT NULL,
    scope_kind text NOT NULL,
    scope_value text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    priority integer NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: escalation_steps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.escalation_steps (
    id text NOT NULL,
    policy_id text NOT NULL,
    step_order integer NOT NULL,
    delay_minutes integer NOT NULL,
    channel_ids jsonb DEFAULT '[]'::jsonb NOT NULL
);


--
-- Name: expiry_notification_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.expiry_notification_logs (
    id text NOT NULL,
    resource_id text NOT NULL,
    expiry_type text NOT NULL,
    threshold integer NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT expiry_notification_logs_expiry_type_check CHECK ((expiry_type = ANY (ARRAY['ssl'::text, 'domain'::text])))
);


--
-- Name: host_alert_state; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.host_alert_state (
    host_id text NOT NULL,
    state text NOT NULL,
    offline_since timestamp with time zone,
    alerted boolean NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: host_credentials; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.host_credentials (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    host_id text NOT NULL,
    hash text NOT NULL,
    prefix text NOT NULL,
    is_active boolean NOT NULL,
    last_used_at timestamp with time zone
);


--
-- Name: host_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.host_events (
    id text NOT NULL,
    host_id text NOT NULL,
    occurred_at timestamp with time zone NOT NULL,
    kind text NOT NULL,
    source text NOT NULL,
    occurrences integer NOT NULL,
    detail jsonb
);


--
-- Name: host_metrics; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.host_metrics (
    id text NOT NULL,
    host_id text NOT NULL,
    sampled_at timestamp with time zone NOT NULL,
    cpu_pct double precision NOT NULL,
    mem_pct double precision NOT NULL,
    net_in bigint NOT NULL,
    net_out bigint NOT NULL,
    disks jsonb
);


--
-- Name: hosts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hosts (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name text NOT NULL,
    os text,
    agent_version text,
    last_seen_at timestamp with time zone,
    last_cpu_pct double precision,
    last_mem_pct double precision,
    last_disk_pct double precision,
    last_net_in bigint,
    last_net_out bigint,
    last_disks jsonb,
    capabilities jsonb,
    capabilities_at timestamp with time zone
);


--
-- Name: incident_diagnostics; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.incident_diagnostics (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    incident_id text NOT NULL,
    request_method text DEFAULT ''::text NOT NULL,
    request_url text DEFAULT ''::text NOT NULL,
    request_headers text DEFAULT '{}'::text NOT NULL,
    request_timeout integer DEFAULT 0 NOT NULL,
    http_status_code integer DEFAULT '-1'::integer NOT NULL,
    response_headers text DEFAULT '{}'::text NOT NULL,
    response_body text DEFAULT ''::text NOT NULL,
    response_size integer DEFAULT 0 NOT NULL,
    failure_type text DEFAULT ''::text NOT NULL,
    error_message text DEFAULT ''::text NOT NULL,
    error_summary text DEFAULT ''::text NOT NULL,
    total_duration integer DEFAULT 0 NOT NULL,
    dns_duration integer DEFAULT 0 NOT NULL,
    tls_duration integer DEFAULT 0 NOT NULL,
    first_byte_duration integer DEFAULT 0 NOT NULL,
    body_truncated boolean DEFAULT false NOT NULL,
    body_encoded boolean DEFAULT false NOT NULL,
    icmp_available boolean,
    icmp_reachable boolean,
    icmp_rtt_ms integer,
    root_cause_hint text DEFAULT ''::text NOT NULL,
    keyword text,
    keyword_mode text,
    keyword_found boolean,
    db_connections_active bigint,
    db_connections_max bigint,
    db_longest_query_seconds double precision,
    db_replication_lag_seconds double precision
);


--
-- Name: incident_event_steps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.incident_event_steps (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    incident_id text NOT NULL,
    step text NOT NULL,
    message text
);


--
-- Name: incident_updates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.incident_updates (
    id text NOT NULL,
    incident_id text NOT NULL,
    status text NOT NULL,
    message text DEFAULT ''::text NOT NULL,
    posted_by text DEFAULT ''::text NOT NULL,
    posted_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: incidents; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.incidents (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    resource_id text NOT NULL,
    cause text DEFAULT 'unknown_failure'::text NOT NULL,
    resolved_at timestamp with time zone,
    started_at timestamp with time zone NOT NULL,
    details bytea,
    host_id text,
    host_link_recorded boolean DEFAULT false NOT NULL,
    host_capabilities jsonb,
    host_capabilities_state text
);


--
-- Name: location_check_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.location_check_requests (
    id text NOT NULL,
    round_id text NOT NULL,
    resource_id text NOT NULL,
    location_id text NOT NULL,
    created_ms bigint NOT NULL,
    claimed_ms bigint,
    expires_ms bigint NOT NULL
);


--
-- Name: maintenance_resources; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.maintenance_resources (
    maintenance_id text NOT NULL,
    resource_id text NOT NULL
);


--
-- Name: maintenances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.maintenances (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    title text NOT NULL,
    description text,
    strategy text NOT NULL,
    status text DEFAULT ''::text NOT NULL,
    start_at timestamp with time zone,
    end_at timestamp with time zone,
    cron_expr text,
    window_minutes integer,
    timezone text,
    effective_from timestamp with time zone,
    effective_until timestamp with time zone,
    started_at timestamp with time zone,
    ended_at timestamp with time zone
);


--
-- Name: monitoring_activities; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.monitoring_activities (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    resource_id text NOT NULL,
    message text NOT NULL,
    success boolean DEFAULT false NOT NULL,
    response_time integer DEFAULT 0 NOT NULL,
    response_data bytea,
    is_maintenance boolean DEFAULT false NOT NULL
);


--
-- Name: notification_channels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_channels (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name text NOT NULL,
    type text NOT NULL,
    config bytea NOT NULL,
    enabled_by_default boolean DEFAULT false NOT NULL,
    last_sent_at timestamp with time zone,
    last_failure_at timestamp with time zone,
    failures_24h integer DEFAULT 0 NOT NULL,
    disabled_at timestamp with time zone,
    disabled_reason text
);


--
-- Name: notification_escalation_state; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_escalation_state (
    id text NOT NULL,
    last_digest_at timestamp with time zone,
    watermark_occurred_at timestamp with time zone,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: notification_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_events (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    incident_id text NOT NULL,
    type text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    claim_owner text,
    claimed_at timestamp with time zone,
    processed_at timestamp with time zone,
    last_error text DEFAULT ''::text NOT NULL
);


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id text NOT NULL,
    user_id text,
    category text NOT NULL,
    severity text NOT NULL,
    title text NOT NULL,
    description text,
    deep_link text,
    payload jsonb,
    occurred_at timestamp with time zone NOT NULL,
    read_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: report_history; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.report_history (
    id text NOT NULL,
    period text NOT NULL,
    sent_at timestamp with time zone NOT NULL,
    status text NOT NULL,
    uptime_pct double precision NOT NULL,
    incident_count integer NOT NULL,
    downtime_seconds bigint NOT NULL,
    recipient_email text NOT NULL,
    resource_breakdown jsonb NOT NULL,
    created_at timestamp with time zone NOT NULL
);


--
-- Name: report_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.report_settings (
    id text NOT NULL,
    enabled boolean NOT NULL,
    recipient_email text NOT NULL,
    schedule text NOT NULL,
    scope text NOT NULL,
    last_sent_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: resource_credentials; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.resource_credentials (
    id character varying(26) NOT NULL,
    resource_id character varying(26) NOT NULL,
    username character varying(128),
    password bytea NOT NULL,
    options bytea,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: resource_health; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.resource_health (
    resource_id text NOT NULL,
    collected_at timestamp with time zone NOT NULL,
    connections_active bigint,
    connections_max bigint,
    longest_query_seconds double precision,
    replication_lag_seconds double precision,
    privilege_limited boolean NOT NULL,
    unsupported_version boolean NOT NULL
);


--
-- Name: resource_location_rules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.resource_location_rules (
    resource_id text NOT NULL,
    required bigint NOT NULL
);


--
-- Name: resource_locations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.resource_locations (
    resource_id text NOT NULL,
    location_id text NOT NULL,
    allow_credentials bigint DEFAULT 0 NOT NULL,
    unsupported_alerted bigint DEFAULT 0 NOT NULL
);


--
-- Name: resource_notification_channels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.resource_notification_channels (
    resource_id text NOT NULL,
    notification_channel_id text NOT NULL
);


--
-- Name: resource_tags; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.resource_tags (
    resource_id text NOT NULL,
    tag_id text NOT NULL
);


--
-- Name: resources; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.resources (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name text NOT NULL,
    type text NOT NULL,
    "interval" integer DEFAULT 300 NOT NULL,
    timeout integer DEFAULT 10 NOT NULL,
    target text NOT NULL,
    last_checked timestamp with time zone,
    status text DEFAULT 'pending'::text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    failure_count integer DEFAULT 0 NOT NULL,
    ssl_expiration_date timestamp with time zone,
    ssl_issuer text,
    domain_expiration_date timestamp with time zone,
    domain_registrar text,
    component_id text,
    confirmation_checks integer DEFAULT 2 NOT NULL,
    confirmation_interval integer DEFAULT 30 NOT NULL,
    expiry_alert_thresholds text,
    flap_detection_enabled boolean DEFAULT true NOT NULL,
    flap_threshold integer DEFAULT 4 NOT NULL,
    flap_window_seconds integer DEFAULT 600 NOT NULL,
    flap_max_duration_minutes integer DEFAULT 30 NOT NULL,
    last_status_transition timestamp with time zone,
    flap_started_at timestamp with time zone,
    reminder_interval_minutes integer DEFAULT 0 NOT NULL,
    heartbeat_slug text,
    heartbeat_interval integer,
    heartbeat_grace integer,
    last_ping_at timestamp without time zone,
    keyword text,
    keyword_mode text,
    protocol_type text,
    protocol_port integer,
    host_id text
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version text NOT NULL,
    name text NOT NULL,
    applied_at timestamp with time zone NOT NULL
);


--
-- Name: sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sessions (
    id text NOT NULL,
    user_id text NOT NULL,
    browser text DEFAULT ''::text NOT NULL,
    os text DEFAULT ''::text NOT NULL,
    ip text DEFAULT ''::text NOT NULL,
    location text,
    last_active_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone
);


--
-- Name: status_page_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.status_page_settings (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name text DEFAULT 'Status Page'::text NOT NULL,
    homepage_url text DEFAULT ''::text NOT NULL,
    custom_domain text DEFAULT ''::text NOT NULL,
    google_analytics_id text DEFAULT ''::text NOT NULL,
    enable_details_page boolean DEFAULT true NOT NULL,
    show_uptime_percentage boolean DEFAULT true NOT NULL,
    hide_paused_monitors boolean DEFAULT true NOT NULL,
    show_incident_history boolean DEFAULT true NOT NULL,
    custom_domain_status text DEFAULT 'pending'::text NOT NULL,
    custom_domain_ssl_status text DEFAULT 'none'::text NOT NULL,
    custom_domain_dns_records jsonb DEFAULT '[]'::jsonb NOT NULL,
    logo_url_light text DEFAULT ''::text NOT NULL,
    logo_url_dark text DEFAULT ''::text NOT NULL,
    favicon_url text DEFAULT ''::text NOT NULL,
    primary_color text DEFAULT '#4f46e5'::text NOT NULL,
    theme_overrides jsonb DEFAULT '{}'::jsonb NOT NULL,
    umami_website_id text DEFAULT ''::text NOT NULL,
    umami_script_url text DEFAULT ''::text NOT NULL
);


--
-- Name: tags; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tags (
    id text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name text NOT NULL,
    color text,
    description text
);


--
-- Name: two_factor_reset_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.two_factor_reset_tokens (
    token_hash text NOT NULL,
    user_id text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    used_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL
);


--
-- Name: uptime_daily_agg; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.uptime_daily_agg (
    resource_id text NOT NULL,
    day date NOT NULL,
    samples integer DEFAULT 0 NOT NULL,
    up integer DEFAULT 0 NOT NULL,
    degraded integer DEFAULT 0 NOT NULL,
    down integer DEFAULT 0 NOT NULL,
    uptime_ratio numeric(5,4) DEFAULT 1.0000 NOT NULL,
    computed_at timestamp with time zone NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id text NOT NULL,
    email text NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    hashed_password text NOT NULL,
    password_initialized boolean DEFAULT false NOT NULL,
    force_password_change boolean DEFAULT false NOT NULL,
    two_factor_enabled boolean DEFAULT false NOT NULL,
    two_factor_secret text DEFAULT ''::text NOT NULL,
    two_factor_backup_codes bytea,
    last_login_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Data for Name: announcements; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: api_keys; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: check_locations; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.check_locations VALUES ('01M9DX76YMV2QXX8GJ984J9B4V', 'fixture-location', '3c18c2d5a44dc0c769c74f25583ae80cf27a559b0231510d3fcb59811f4e3743', 'lc_live_e7c3', 1, NULL, '', NULL, 'never', NULL, 0, 1796836924372, 1796836924372);


--
-- Data for Name: check_round_results; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: check_rounds; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: component_notification_channels; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: components; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: dashboards; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: erasure_records; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: escalation_policies; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: escalation_steps; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: expiry_notification_logs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: host_alert_state; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: host_credentials; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.host_credentials VALUES ('01M9DX70YZH4BAP0J7CHS6XJTF', '2026-12-09 17:21:58.239657+00', '2026-12-09 17:21:58.239657+00', '01M9DX70YW25X6V63DRAERE1E0', 'be7a29a1c6dc4b380e1f4237b524b41e92279f213ac124d1c96c3fd50baaf043', 'ag_live_e646', true, '2026-12-09 17:21:58.302487+00');


--
-- Data for Name: host_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: host_metrics; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.host_metrics VALUES ('01M9DX711SH3CZF4SRM28MVVSJ', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:21:58.329821+00', 14.266531239490687, 76.89158121744792, 131561594421, 37792076908, '[{"mount": "/", "used_pct": 68.30516897377123}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30516897377123}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30516897377123}, {"mount": "/System/Volumes/Update", "used_pct": 68.30516897377123}, {"mount": "/System/Volumes/VM", "used_pct": 68.30516897377123}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.056816557162463}, {"mount": "/Volumes/Recovery", "used_pct": 68.30516897377123}]');
INSERT INTO public.host_metrics VALUES ('01M9DX731FVXHP7075TAHS6935', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:00.367839+00', 8.042675420409351, 77.02630360921223, 131561619829, 37792087657, '[{"mount": "/", "used_pct": 68.30535290175769}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30535290175769}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30535290175769}, {"mount": "/System/Volumes/Update", "used_pct": 68.30535290175769}, {"mount": "/System/Volumes/VM", "used_pct": 68.30535290175769}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.056816557162463}, {"mount": "/Volumes/Recovery", "used_pct": 68.30535290175769}]');
INSERT INTO public.host_metrics VALUES ('01M9DX74ZNRRJ65BS1ETG9NGPA', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:02.357197+00', 9.613769941261971, 76.86659495035808, 131561634853, 37792096137, '[{"mount": "/", "used_pct": 68.30548214845088}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30548214845088}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30548214845088}, {"mount": "/System/Volumes/Update", "used_pct": 68.30548214845088}, {"mount": "/System/Volumes/VM", "used_pct": 68.30548214845088}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.056816557162463}, {"mount": "/Volumes/Recovery", "used_pct": 68.30548214845088}]');
INSERT INTO public.host_metrics VALUES ('01M9DX76Y7PYK1FK0VMK1Z69WJ', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:04.359292+00', 8.63939899958782, 76.80435180664062, 131561668550, 37792125412, '[{"mount": "/", "used_pct": 68.30555174282414}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30555174282414}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30555174282414}, {"mount": "/System/Volumes/Update", "used_pct": 68.30555174282414}, {"mount": "/System/Volumes/VM", "used_pct": 68.30555174282414}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.056816557162463}, {"mount": "/Volumes/Recovery", "used_pct": 68.30555174282414}]');
INSERT INTO public.host_metrics VALUES ('01M9DX78WJ8CH2DFRRHR8WRP51', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:06.354322+00', 10.14675052395511, 75.8008321126302, 131561720278, 37792184268, '[{"mount": "/", "used_pct": 68.30562382271071}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30562382271071}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30562382271071}, {"mount": "/System/Volumes/Update", "used_pct": 68.30562382271071}, {"mount": "/System/Volumes/VM", "used_pct": 68.30562382271071}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.056816557162463}, {"mount": "/Volumes/Recovery", "used_pct": 68.30562382271071}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7AVVT8QRPP5F2V788ANE', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:08.379434+00', 12.148760328329878, 76.71070098876953, 131561746313, 37792204982, '[{"mount": "/", "used_pct": 68.3059775941081}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.3059775941081}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.3059775941081}, {"mount": "/System/Volumes/Update", "used_pct": 68.3059775941081}, {"mount": "/System/Volumes/VM", "used_pct": 68.3059775941081}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.056816557162463}, {"mount": "/Volumes/Recovery", "used_pct": 68.3059775941081}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7CT1SVW054Y0MQMJMHVH', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:10.369245+00', 74.69422184827606, 78.2358169555664, 131562473314, 37792305251, '[{"mount": "/", "used_pct": 68.29993116867934}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.2999303401749}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.2999303401749}, {"mount": "/System/Volumes/Update", "used_pct": 68.2999303401749}, {"mount": "/System/Volumes/VM", "used_pct": 68.2999303401749}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.2999303401749}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7ERRNZ4MGVP15ZJKC6RW', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:12.376848+00', 99.83416252443081, 77.09312438964844, 131562486226, 37792317564, '[{"mount": "/", "used_pct": 68.30140176406657}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30140176406657}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30140176406657}, {"mount": "/System/Volumes/Update", "used_pct": 68.30140176406657}, {"mount": "/System/Volumes/VM", "used_pct": 68.30140176406657}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30140176406657}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7GPV8XM6XNV1VGV4PXNB', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:14.363088+00', 96.79595277956862, 77.5128682454427, 131562551130, 37792415270, '[{"mount": "/", "used_pct": 68.30289555757822}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30289555757822}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30289555757822}, {"mount": "/System/Volumes/Update", "used_pct": 68.30289555757822}, {"mount": "/System/Volumes/VM", "used_pct": 68.30289555757822}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30289555757822}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7JN7GVV6Y63ZTFJEZA65', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:16.359177+00', 66.13107822424634, 76.54069264729817, 131562672957, 37792469261, '[{"mount": "/", "used_pct": 68.3029253837382}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.3029253837382}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.3029253837382}, {"mount": "/System/Volumes/Update", "used_pct": 68.3029253837382}, {"mount": "/System/Volumes/VM", "used_pct": 68.3029253837382}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.3029253837382}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7MWP50P8MGYMDN27HNMH', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:18.646687+00', 48.68068833570836, 76.4437993367513, 131562712789, 37792512039, '[{"mount": "/", "used_pct": 68.30296349494259}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30296349494259}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30296349494259}, {"mount": "/System/Volumes/Update", "used_pct": 68.30296349494259}, {"mount": "/System/Volumes/VM", "used_pct": 68.30296349494259}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30296349494259}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7PJ762ZNJX948WM8NK6T', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:20.359512+00', 32.46024321863307, 77.37477620442708, 131562725085, 37792518792, '[{"mount": "/", "used_pct": 68.30303226081142}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30303226081142}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30303226081142}, {"mount": "/System/Volumes/Update", "used_pct": 68.30303226081142}, {"mount": "/System/Volumes/VM", "used_pct": 68.30303226081142}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30303226081142}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7RGNGB61B4KA0AP41K3S', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:22.357095+00', 16.645754916027734, 76.1343002319336, 131562744936, 37792527930, '[{"mount": "/", "used_pct": 68.30305794444917}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30305794444917}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30305794444917}, {"mount": "/System/Volumes/Update", "used_pct": 68.30305794444917}, {"mount": "/System/Volumes/VM", "used_pct": 68.30305794444917}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30305794444917}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7TF59HNZP8R8RJWB1D25', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:24.357501+00', 16.20718462812351, 77.33516693115234, 131562756395, 37792536402, '[{"mount": "/", "used_pct": 68.30330235326}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30330235326}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30330235326}, {"mount": "/System/Volumes/Update", "used_pct": 68.30330235326}, {"mount": "/System/Volumes/VM", "used_pct": 68.30330235326}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30330235326}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7WDQ0TQ9QA9MWN38QETJ', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:26.359394+00', 21.679197993281225, 78.12302907307942, 131562765041, 37792568187, '[{"mount": "/", "used_pct": 68.30343905649318}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30343905649318}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30343905649318}, {"mount": "/System/Volumes/Update", "used_pct": 68.30343905649318}, {"mount": "/System/Volumes/VM", "used_pct": 68.30343905649318}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30343905649318}]');
INSERT INTO public.host_metrics VALUES ('01M9DX7YCR1JH2B4CZ1CCN6G8N', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:28.376499+00', 17.97426317946821, 75.44205983479817, 131562777637, 37792597987, '[{"mount": "/", "used_pct": 68.30484999956047}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30484999956047}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30484999956047}, {"mount": "/System/Volumes/Update", "used_pct": 68.30484999956047}, {"mount": "/System/Volumes/VM", "used_pct": 68.30484999956047}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30484999956047}]');
INSERT INTO public.host_metrics VALUES ('01M9DX80B2YWXASD1SYEQEA45Q', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:30.370662+00', 10.645431685250228, 75.52649180094402, 131562841733, 37792639547, '[{"mount": "/", "used_pct": 68.30511014995574}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30511014995574}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30511014995574}, {"mount": "/System/Volumes/Update", "used_pct": 68.30511014995574}, {"mount": "/System/Volumes/VM", "used_pct": 68.30511014995574}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.1273437500000005}, {"mount": "/System/Volumes/xarts", "used_pct": 4.1273437500000005}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30511014995574}]');
INSERT INTO public.host_metrics VALUES ('01M9DX829PPETSD0FSFE25BMSA', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:32.374603+00', 13.308302045559211, 74.70550537109375, 131562939418, 37792679198, '[{"mount": "/", "used_pct": 68.30540095501541}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30540095501541}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30540095501541}, {"mount": "/System/Volumes/Update", "used_pct": 68.30540095501541}, {"mount": "/System/Volumes/VM", "used_pct": 68.30540095501541}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30540095501541}]');
INSERT INTO public.host_metrics VALUES ('01M9DX847XB9T9AGJE02CB8FBP', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:34.365168+00', 9.014675050208758, 74.93934631347656, 131562962832, 37792707848, '[{"mount": "/", "used_pct": 68.30541918211317}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30541918211317}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30541918211317}, {"mount": "/System/Volumes/Update", "used_pct": 68.30541918211317}, {"mount": "/System/Volumes/VM", "used_pct": 68.30541918211317}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30541918211317}]');
INSERT INTO public.host_metrics VALUES ('01M9DX866RX3KG56YRDNN6FQBC', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:36.376321+00', 10.625000002692104, 77.54096984863281, 131563002101, 37792726658, '[{"mount": "/", "used_pct": 68.30543575220204}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30543575220204}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30543575220204}, {"mount": "/System/Volumes/Update", "used_pct": 68.30543575220204}, {"mount": "/System/Volumes/VM", "used_pct": 68.30543575220204}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30543575220204}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8856CZBY4VY4GMEX2XD4', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:38.374098+00', 11.474036848458452, 77.43415832519531, 131563019275, 37792747950, '[{"mount": "/", "used_pct": 68.30562216570183}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30562216570183}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30562216570183}, {"mount": "/System/Volumes/Update", "used_pct": 68.30562216570183}, {"mount": "/System/Volumes/VM", "used_pct": 68.30562216570183}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30562216570183}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8A3DZ2XNEC5ST0BVSQQC', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:40.365629+00', 10.126050420873415, 76.84249877929688, 131563035648, 37792762757, '[{"mount": "/", "used_pct": 68.30565033485291}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30565033485291}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30565033485291}, {"mount": "/System/Volumes/Update", "used_pct": 68.30565033485291}, {"mount": "/System/Volumes/VM", "used_pct": 68.30565033485291}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063019357303528}, {"mount": "/Volumes/Recovery", "used_pct": 68.30565033485291}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8C2B32AYV9375C9R5MED', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:42.379802+00', 7.756117793802382, 76.7635981241862, 131563051269, 37792771130, '[{"mount": "/", "used_pct": 68.30512423453128}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30512423453128}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30512423453128}, {"mount": "/System/Volumes/Update", "used_pct": 68.30512423453128}, {"mount": "/System/Volumes/VM", "used_pct": 68.30512423453128}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30512423453128}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8E00WVSD7RY1964FFSWH', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:44.352472+00', 12.447078745048564, 76.53611501057942, 131563092059, 37792901866, '[{"mount": "/", "used_pct": 68.3051341765846}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.3051341765846}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.3051341765846}, {"mount": "/System/Volumes/Update", "used_pct": 68.3051341765846}, {"mount": "/System/Volumes/VM", "used_pct": 68.3051341765846}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.3051341765846}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8FYXMWNKF0G2ZH2VZHZV', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:46.365423+00', 10.09975062546369, 76.21873219807942, 131563124455, 37792941394, '[{"mount": "/", "used_pct": 68.30515737470903}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30515737470903}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30515737470903}, {"mount": "/System/Volumes/Update", "used_pct": 68.30515737470903}, {"mount": "/System/Volumes/VM", "used_pct": 68.30515737470903}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30515737470903}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8HXSXDS458JHAFQG544H', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:48.377336+00', 13.905079100387796, 75.50468444824219, 131563142869, 37792963753, '[{"mount": "/", "used_pct": 68.30556748440856}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30556748440856}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30556748440856}, {"mount": "/System/Volumes/Update", "used_pct": 68.30556748440856}, {"mount": "/System/Volumes/VM", "used_pct": 68.30556748440856}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30556748440856}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8KW8C32EEME0K2TT8HRH', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:50.376415+00', 9.265442402932726, 76.3528823852539, 131563166074, 37792985045, '[{"mount": "/", "used_pct": 68.30559151103742}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30559151103742}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30559151103742}, {"mount": "/System/Volumes/Update", "used_pct": 68.30559151103742}, {"mount": "/System/Volumes/VM", "used_pct": 68.30559151103742}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30559151103742}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8NTPP778S09S7EDEMSAP', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:52.374629+00', 7.364016739248419, 76.76150004069011, 131563178876, 37792992812, '[{"mount": "/", "used_pct": 68.30560725262185}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30560725262185}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30560725262185}, {"mount": "/System/Volumes/Update", "used_pct": 68.30560725262185}, {"mount": "/System/Volumes/VM", "used_pct": 68.30560725262185}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30560725262185}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8QS1FE1Z4JTJ6XV9JRC1', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:54.369746+00', 10.347716798188793, 76.9845962524414, 131563202750, 37793005145, '[{"mount": "/", "used_pct": 68.30567933250845}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30567933250845}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30567933250845}, {"mount": "/System/Volumes/Update", "used_pct": 68.30567933250845}, {"mount": "/System/Volumes/VM", "used_pct": 68.30567933250845}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30567933250845}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8SQW8NA94C1Y4FNGS79F', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:56.380132+00', 8.724553384639483, 76.81719462076823, 131563230957, 37793015762, '[{"mount": "/", "used_pct": 68.30567767549954}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30567767549954}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30567767549954}, {"mount": "/System/Volumes/Update", "used_pct": 68.30567767549954}, {"mount": "/System/Volumes/VM", "used_pct": 68.30567767549954}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30567767549954}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8VPHKH9NC1FZZZARF9AE', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:22:58.385756+00', 10.249999999844778, 76.49218241373698, 131563258744, 37793052103, '[{"mount": "/", "used_pct": 68.30571081567729}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30571081567729}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30571081567729}, {"mount": "/System/Volumes/Update", "used_pct": 68.30571081567729}, {"mount": "/System/Volumes/VM", "used_pct": 68.30571081567729}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30571081567729}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8XMB31ACV9XTFTA39S0P', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:23:00.363023+00', 10.810810812724139, 76.29915873209636, 131563556679, 37793137829, '[{"mount": "/", "used_pct": 68.30584917591935}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30584917591935}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30584917591935}, {"mount": "/System/Volumes/Update", "used_pct": 68.30584917591935}, {"mount": "/System/Volumes/VM", "used_pct": 68.30584917591935}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30584917591935}]');
INSERT INTO public.host_metrics VALUES ('01M9DX8ZK49MTRZJ567EPH7392', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:23:02.372545+00', 15.90150250310616, 76.21542612711589, 131564213811, 37793164066, '[{"mount": "/", "used_pct": 68.30623940151224}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30623940151224}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30623940151224}, {"mount": "/System/Volumes/Update", "used_pct": 68.30623940151224}, {"mount": "/System/Volumes/VM", "used_pct": 68.30623940151224}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30623940151224}]');
INSERT INTO public.host_metrics VALUES ('01M9DX91HRPCZ9F8PTAXZJHVPT', '01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:23:04.376087+00', 20.48393825620215, 75.21622975667317, 131565286994, 37793192939, '[{"mount": "/", "used_pct": 68.30677212986943}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/Update", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/VM", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30677212986943}]');


--
-- Data for Name: hosts; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.hosts VALUES ('01M9DX70YW25X6V63DRAERE1E0', '2026-12-09 17:21:58.23642+00', '2026-12-09 17:23:04.388057+00', 'fixture-host', 'darwin 27.2.1', '0.1.0', '2026-12-09 17:23:04.376087+00', 20.48393825620215, 75.21622975667317, 97.3957857077542, 131565286994, 37793192939, '[{"mount": "/", "used_pct": 68.30677212986943}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23A8464", "used_pct": 97.3957857077542}, {"mount": "/Library/Developer/CoreSimulator/Volumes/iOS_23B86", "used_pct": 97.3812414220074}, {"mount": "/System/Volumes/Data", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/Hardware", "used_pct": 4.12578125}, {"mount": "/System/Volumes/Preboot", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/Update", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/VM", "used_pct": 68.30677212986943}, {"mount": "/System/Volumes/iSCPreboot", "used_pct": 4.12578125}, {"mount": "/System/Volumes/xarts", "used_pct": 4.12578125}, {"mount": "/Users/yaovi/OrbStack", "used_pct": 10.063798740754626}, {"mount": "/Volumes/Recovery", "used_pct": 68.30677212986943}]', '{"kmsg": {"reason": "platform", "available": false}, "segfault": {"reason": "platform", "available": false}, "cgroup_oom": {"reason": "platform", "available": false}}', '2026-12-09 17:23:04.376087+00');


--
-- Data for Name: incident_diagnostics; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.incident_diagnostics VALUES ('01M9DX80XJ7HHFH8H3HV5GJ9RG', '2026-12-09 17:22:30.96292+00', '2026-12-09 17:22:30.96292+00', '01M9DX80XDK65NC9K6F5MPCS5F', 'HEAD', 'http://example.com:81/', '{}', 2, -1, '{}', '', 0, 'Connection Timeout', 'request error: Head "http://example.com:81/": context deadline exceeded', '', 2001, 0, 0, 0, false, false, NULL, NULL, NULL, '', NULL, NULL, NULL, NULL, NULL, NULL, NULL);


--
-- Data for Name: incident_event_steps; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.incident_event_steps VALUES ('01M9DX80XQK7G9JK4VR41GXZDX', '2026-12-09 17:22:30.96794+00', '2026-12-09 17:22:30.96794+00', '01M9DX80XDK65NC9K6F5MPCS5F', 'detected', 'Incident detected: Connection timeout');


--
-- Data for Name: incident_updates; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.incident_updates VALUES ('01M9DX80XVWD47Q21ZDSW5K6ED', '01M9DX80XDK65NC9K6F5MPCS5F', 'investigating', 'We are currently investigating this issue.', '', '2026-12-09 17:22:30.971321+00', '2026-12-09 17:22:30.971322+00', '2026-12-09 17:22:30.971322+00');


--
-- Data for Name: incidents; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.incidents VALUES ('01M9DX80XDK65NC9K6F5MPCS5F', '2026-12-09 17:22:30.957904+00', '2026-12-09 17:22:30.957904+00', '01M9DX76XG9KH6YC2DS876YJEB', 'Connection Timeout', NULL, '2026-12-09 17:22:30.956547+00', '\x72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564', '01M9DX70YW25X6V63DRAERE1E0', true, '{"kmsg": {"reason": "platform", "available": false}, "segfault": {"reason": "platform", "available": false}, "cgroup_oom": {"reason": "platform", "available": false}}', 'declared');


--
-- Data for Name: location_check_requests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: maintenance_resources; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: maintenances; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: monitoring_activities; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.monitoring_activities VALUES ('01M9DX7M6M30R79RV2TR91DB6Y', '2026-12-09 17:22:17.9404+00', '2026-12-09 17:22:17.9404+00', '01M9DX76XG9KH6YC2DS876YJEB', 'Check http - Status: down', false, 2001, '\x72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564', false);
INSERT INTO public.monitoring_activities VALUES ('01M9DX80X1WD3DYJV7HKXBNW00', '2026-12-09 17:22:30.945356+00', '2026-12-09 17:22:30.945356+00', '01M9DX76XG9KH6YC2DS876YJEB', 'Check http - Status: down', false, 2002, '\x72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564', false);
INSERT INTO public.monitoring_activities VALUES ('01M9DX8EJWYRY7ADMSR206HMY7', '2026-12-09 17:22:44.956665+00', '2026-12-09 17:22:44.956665+00', '01M9DX76XG9KH6YC2DS876YJEB', 'Check http - Status: down', false, 2002, '\x72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564', false);
INSERT INTO public.monitoring_activities VALUES ('01M9DX8W8239KG09ZKKEFKYRJT', '2026-12-09 17:22:58.946666+00', '2026-12-09 17:22:58.946666+00', '01M9DX76XG9KH6YC2DS876YJEB', 'Check http - Status: down', false, 2002, '\x72657175657374206572726f723a20486561642022687474703a2f2f6578616d706c652e636f6d3a38312f223a20636f6e7465787420646561646c696e65206578636565646564', false);


--
-- Data for Name: notification_channels; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: notification_escalation_state; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: notification_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: notifications; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.notifications VALUES ('01M9DX80XJDX7V76GKNZ32P8HM', NULL, 'incident', 'error', 'fixture-monitor is down', NULL, '/incidents/01M9DX80XDK65NC9K6F5MPCS5F', '{"incident_id": "01M9DX80XDK65NC9K6F5MPCS5F", "resource_id": "01M9DX76XG9KH6YC2DS876YJEB"}', '2026-12-09 17:22:30.962887+00', NULL, '2026-12-09 17:22:30.962981+00', '2026-12-09 17:22:30.962981+00');


--
-- Data for Name: report_history; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: report_settings; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: resource_credentials; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: resource_health; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: resource_location_rules; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: resource_locations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: resource_notification_channels; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: resource_tags; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.resource_tags VALUES ('01M9DX76XG9KH6YC2DS876YJEB', '01M9DX76WKRKBQHA1VVVX8SXQR');


--
-- Data for Name: resources; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.resources VALUES ('01M9DX76XG9KH6YC2DS876YJEB', '2026-12-09 17:22:04.336043+00', '2026-12-09 17:22:04.361841+00', 'fixture-monitor', 'http', 10, 2, 'http://example.com:81/', '2026-12-09 17:22:58.951948+00', 'down', true, 4, '2027-02-22 23:53:08+00', 'SSL Corporation', '2027-08-13 04:00:00+00', 'RESERVED-Internet Assigned Numbers Authority', NULL, 2, 9, NULL, true, 4, 600, 30, '2026-12-09 17:22:17.947314+00', NULL, 0, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '01M9DX70YW25X6V63DRAERE1E0');


--
-- Data for Name: schema_migrations; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.schema_migrations VALUES ('0000', 'schema_migrations', '2026-12-09 17:21:42.622478+00');
INSERT INTO public.schema_migrations VALUES ('0001', 'initial', '2026-12-09 17:21:42.679387+00');
INSERT INTO public.schema_migrations VALUES ('0002', 'indexes', '2026-12-09 17:21:42.74934+00');
INSERT INTO public.schema_migrations VALUES ('0003', 'confirmation_fields', '2026-12-09 17:21:42.751561+00');
INSERT INTO public.schema_migrations VALUES ('0004', 'expiry_notification_logs', '2026-12-09 17:21:42.763104+00');
INSERT INTO public.schema_migrations VALUES ('0005', 'intelligent_alerting_fields', '2026-12-09 17:21:42.768622+00');
INSERT INTO public.schema_migrations VALUES ('0006', 'live_monitor_indexes', '2026-12-09 17:21:42.771542+00');
INSERT INTO public.schema_migrations VALUES ('0007', 'api_keys', '2026-12-09 17:21:42.780272+00');
INSERT INTO public.schema_migrations VALUES ('0008', 'pending_notification_retry', '2026-12-09 17:21:42.784406+00');
INSERT INTO public.schema_migrations VALUES ('0009', 'icmp_diagnostics_fields', '2026-12-09 17:21:42.785889+00');
INSERT INTO public.schema_migrations VALUES ('0010', 'heartbeat_fields', '2026-12-09 17:21:42.789875+00');
INSERT INTO public.schema_migrations VALUES ('0011', 'keyword_fields', '2026-12-09 17:21:42.791838+00');
INSERT INTO public.schema_migrations VALUES ('0012', 'protocol_fields', '2026-12-09 17:21:42.793269+00');
INSERT INTO public.schema_migrations VALUES ('0013', 'resource_credentials', '2026-12-09 17:21:42.800242+00');
INSERT INTO public.schema_migrations VALUES ('0014', 'sessions.up', '2026-12-09 17:21:42.805108+00');
INSERT INTO public.schema_migrations VALUES ('0015', 'two_factor.up', '2026-12-09 17:21:42.812627+00');
INSERT INTO public.schema_migrations VALUES ('0016', 'escalation_policies.up', '2026-12-09 17:21:42.822797+00');
INSERT INTO public.schema_migrations VALUES ('0017', 'custom_domains.up', '2026-12-09 17:21:42.828812+00');
INSERT INTO public.schema_migrations VALUES ('0018', 'statuspage_domain_state.up', '2026-12-09 17:21:42.831239+00');
INSERT INTO public.schema_migrations VALUES ('0019', 'statuspage_branding.up', '2026-12-09 17:21:42.833113+00');
INSERT INTO public.schema_migrations VALUES ('0020', 'uptime_daily_agg.up', '2026-12-09 17:21:42.838025+00');
INSERT INTO public.schema_migrations VALUES ('0021', 'incident_updates.up', '2026-12-09 17:21:42.842938+00');
INSERT INTO public.schema_migrations VALUES ('0022', 'notification_channel_dispatch_stats.up', '2026-12-09 17:21:42.844612+00');
INSERT INTO public.schema_migrations VALUES ('0023', 'replace_ga_with_umami.up', '2026-12-09 17:21:42.846078+00');
INSERT INTO public.schema_migrations VALUES ('0024', 'notifications.up', '2026-12-09 17:21:42.851875+00');
INSERT INTO public.schema_migrations VALUES ('0025', 'dashboards.up', '2026-12-09 17:21:42.858056+00');
INSERT INTO public.schema_migrations VALUES ('0026', 'report_history.up', '2026-12-09 17:21:42.863934+00');
INSERT INTO public.schema_migrations VALUES ('0027', 'announcements.up', '2026-12-09 17:21:42.868478+00');
INSERT INTO public.schema_migrations VALUES ('0028', 'hosts.up', '2026-12-09 17:21:42.881995+00');
INSERT INTO public.schema_migrations VALUES ('0029', 'host_alert_state.up', '2026-12-09 17:21:42.885293+00');
INSERT INTO public.schema_migrations VALUES ('0030', 'notification_escalation_state.up', '2026-12-09 17:21:42.889118+00');
INSERT INTO public.schema_migrations VALUES ('0031', 'resource_health.up', '2026-12-09 17:21:42.892314+00');
INSERT INTO public.schema_migrations VALUES ('0032', 'incident_diagnostics_db_health', '2026-12-09 17:21:42.893976+00');
INSERT INTO public.schema_migrations VALUES ('0033', 'host_events.up', '2026-12-09 17:21:42.898213+00');
INSERT INTO public.schema_migrations VALUES ('0034', 'report_settings.up', '2026-12-09 17:21:42.901637+00');
INSERT INTO public.schema_migrations VALUES ('0035', 'incident_host_link', '2026-12-09 17:21:42.903067+00');
INSERT INTO public.schema_migrations VALUES ('0036', 'capability_declaration', '2026-12-09 17:21:42.904813+00');
INSERT INTO public.schema_migrations VALUES ('0037', 'gdpr_erasure', '2026-12-09 17:21:42.909533+00');
INSERT INTO public.schema_migrations VALUES ('0038', 'multi_location', '2026-12-09 17:21:42.929336+00');


--
-- Data for Name: sessions; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.sessions VALUES ('01M9DX70Y9AHAQ14PT23XGVXCH', '01M9DX6J69AK3YAFEN048K71CK', 'Unknown', 'Unknown', '127.0.0.1:54639', NULL, '2026-12-09 17:23:04.391533+00', '2026-12-09 17:21:58.217322+00', NULL);


--
-- Data for Name: status_page_settings; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: tags; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.tags VALUES ('01M9DX76WKRKBQHA1VVVX8SXQR', '2026-12-09 17:22:04.307569+00', '2026-12-09 17:22:04.307569+00', 'fixture-tag', NULL, NULL);


--
-- Data for Name: two_factor_reset_tokens; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: uptime_daily_agg; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.users VALUES ('01M9DX6J69AK3YAFEN048K71CK', 'fixture@ogoune.test', 'Administrator', '$2a$12$DJXDfQgvRaqAxzFejwaqneTEkwLw0r6HqQ1sOSL72/n2HPgl7Z686', true, false, false, '', NULL, '2026-12-09 17:21:58.224889+00', '2026-12-09 17:21:43.113836+00', '2026-12-09 17:21:43.113836+00');


--
-- Name: announcements announcements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.announcements
    ADD CONSTRAINT announcements_pkey PRIMARY KEY (id);


--
-- Name: api_keys api_keys_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.api_keys
    ADD CONSTRAINT api_keys_pkey PRIMARY KEY (id);


--
-- Name: check_locations check_locations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.check_locations
    ADD CONSTRAINT check_locations_pkey PRIMARY KEY (id);


--
-- Name: check_round_results check_round_results_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.check_round_results
    ADD CONSTRAINT check_round_results_pkey PRIMARY KEY (round_id, location_id);


--
-- Name: check_rounds check_rounds_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.check_rounds
    ADD CONSTRAINT check_rounds_pkey PRIMARY KEY (id);


--
-- Name: component_notification_channels component_notification_channels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.component_notification_channels
    ADD CONSTRAINT component_notification_channels_pkey PRIMARY KEY (component_id, notification_channel_id);


--
-- Name: components components_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.components
    ADD CONSTRAINT components_pkey PRIMARY KEY (id);


--
-- Name: dashboards dashboards_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dashboards
    ADD CONSTRAINT dashboards_pkey PRIMARY KEY (id);


--
-- Name: erasure_records erasure_records_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.erasure_records
    ADD CONSTRAINT erasure_records_pkey PRIMARY KEY (id);


--
-- Name: escalation_policies escalation_policies_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.escalation_policies
    ADD CONSTRAINT escalation_policies_pkey PRIMARY KEY (id);


--
-- Name: escalation_steps escalation_steps_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.escalation_steps
    ADD CONSTRAINT escalation_steps_pkey PRIMARY KEY (id);


--
-- Name: expiry_notification_logs expiry_notification_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expiry_notification_logs
    ADD CONSTRAINT expiry_notification_logs_pkey PRIMARY KEY (id);


--
-- Name: expiry_notification_logs expiry_notification_logs_resource_id_expiry_type_threshold_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expiry_notification_logs
    ADD CONSTRAINT expiry_notification_logs_resource_id_expiry_type_threshold_key UNIQUE (resource_id, expiry_type, threshold);


--
-- Name: host_alert_state host_alert_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.host_alert_state
    ADD CONSTRAINT host_alert_state_pkey PRIMARY KEY (host_id);


--
-- Name: host_credentials host_credentials_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.host_credentials
    ADD CONSTRAINT host_credentials_pkey PRIMARY KEY (id);


--
-- Name: host_events host_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.host_events
    ADD CONSTRAINT host_events_pkey PRIMARY KEY (id);


--
-- Name: host_metrics host_metrics_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.host_metrics
    ADD CONSTRAINT host_metrics_pkey PRIMARY KEY (id);


--
-- Name: hosts hosts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hosts
    ADD CONSTRAINT hosts_pkey PRIMARY KEY (id);


--
-- Name: incident_diagnostics incident_diagnostics_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.incident_diagnostics
    ADD CONSTRAINT incident_diagnostics_pkey PRIMARY KEY (id);


--
-- Name: incident_event_steps incident_event_steps_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.incident_event_steps
    ADD CONSTRAINT incident_event_steps_pkey PRIMARY KEY (id);


--
-- Name: incident_updates incident_updates_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.incident_updates
    ADD CONSTRAINT incident_updates_pkey PRIMARY KEY (id);


--
-- Name: incidents incidents_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.incidents
    ADD CONSTRAINT incidents_pkey PRIMARY KEY (id);


--
-- Name: location_check_requests location_check_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.location_check_requests
    ADD CONSTRAINT location_check_requests_pkey PRIMARY KEY (id);


--
-- Name: maintenance_resources maintenance_resources_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.maintenance_resources
    ADD CONSTRAINT maintenance_resources_pkey PRIMARY KEY (maintenance_id, resource_id);


--
-- Name: maintenances maintenances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.maintenances
    ADD CONSTRAINT maintenances_pkey PRIMARY KEY (id);


--
-- Name: monitoring_activities monitoring_activities_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.monitoring_activities
    ADD CONSTRAINT monitoring_activities_pkey PRIMARY KEY (id);


--
-- Name: notification_channels notification_channels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_channels
    ADD CONSTRAINT notification_channels_pkey PRIMARY KEY (id);


--
-- Name: notification_escalation_state notification_escalation_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_escalation_state
    ADD CONSTRAINT notification_escalation_state_pkey PRIMARY KEY (id);


--
-- Name: notification_events notification_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_events
    ADD CONSTRAINT notification_events_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);


--
-- Name: report_history report_history_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.report_history
    ADD CONSTRAINT report_history_pkey PRIMARY KEY (id);


--
-- Name: report_settings report_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.report_settings
    ADD CONSTRAINT report_settings_pkey PRIMARY KEY (id);


--
-- Name: resource_credentials resource_credentials_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_credentials
    ADD CONSTRAINT resource_credentials_pkey PRIMARY KEY (id);


--
-- Name: resource_credentials resource_credentials_resource_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_credentials
    ADD CONSTRAINT resource_credentials_resource_id_key UNIQUE (resource_id);


--
-- Name: resource_health resource_health_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_health
    ADD CONSTRAINT resource_health_pkey PRIMARY KEY (resource_id);


--
-- Name: resource_location_rules resource_location_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_location_rules
    ADD CONSTRAINT resource_location_rules_pkey PRIMARY KEY (resource_id);


--
-- Name: resource_locations resource_locations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_locations
    ADD CONSTRAINT resource_locations_pkey PRIMARY KEY (resource_id, location_id);


--
-- Name: resource_notification_channels resource_notification_channels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_notification_channels
    ADD CONSTRAINT resource_notification_channels_pkey PRIMARY KEY (resource_id, notification_channel_id);


--
-- Name: resource_tags resource_tags_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_tags
    ADD CONSTRAINT resource_tags_pkey PRIMARY KEY (resource_id, tag_id);


--
-- Name: resources resources_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);


--
-- Name: status_page_settings status_page_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.status_page_settings
    ADD CONSTRAINT status_page_settings_pkey PRIMARY KEY (id);


--
-- Name: tags tags_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tags
    ADD CONSTRAINT tags_pkey PRIMARY KEY (id);


--
-- Name: two_factor_reset_tokens two_factor_reset_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.two_factor_reset_tokens
    ADD CONSTRAINT two_factor_reset_tokens_pkey PRIMARY KEY (token_hash);


--
-- Name: uptime_daily_agg uptime_daily_agg_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.uptime_daily_agg
    ADD CONSTRAINT uptime_daily_agg_pkey PRIMARY KEY (resource_id, day);


--
-- Name: api_keys uq_api_keys_key_hash; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.api_keys
    ADD CONSTRAINT uq_api_keys_key_hash UNIQUE (key_hash);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_announcements_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_announcements_active ON public.announcements USING btree (active, created_at DESC);


--
-- Name: idx_api_keys_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_api_keys_active ON public.api_keys USING btree (user_id, is_active);


--
-- Name: idx_api_keys_key_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_api_keys_key_hash ON public.api_keys USING btree (key_hash);


--
-- Name: idx_api_keys_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_api_keys_user_id ON public.api_keys USING btree (user_id);


--
-- Name: idx_check_locations_credential_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_check_locations_credential_hash ON public.check_locations USING btree (credential_hash);


--
-- Name: idx_check_locations_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_check_locations_name ON public.check_locations USING btree (name);


--
-- Name: idx_check_rounds_resource; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_check_rounds_resource ON public.check_rounds USING btree (resource_id, started_ms);


--
-- Name: idx_component_notification_channels_channel_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_component_notification_channels_channel_id ON public.component_notification_channels USING btree (notification_channel_id);


--
-- Name: idx_components_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_components_created_at ON public.components USING btree (created_at);


--
-- Name: idx_components_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_components_name ON public.components USING btree (name);


--
-- Name: idx_dashboards_owner; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_dashboards_owner ON public.dashboards USING btree (owner_id);


--
-- Name: idx_dashboards_updated; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_dashboards_updated ON public.dashboards USING btree (updated_at DESC);


--
-- Name: idx_erasure_records_fingerprint; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_erasure_records_fingerprint ON public.erasure_records USING btree (subject_fingerprint);


--
-- Name: idx_escalation_policies_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_escalation_policies_active ON public.escalation_policies USING btree (is_active, priority);


--
-- Name: idx_expiry_notification_logs_expiry_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_expiry_notification_logs_expiry_type ON public.expiry_notification_logs USING btree (expiry_type);


--
-- Name: idx_expiry_notification_logs_resource_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_expiry_notification_logs_resource_id ON public.expiry_notification_logs USING btree (resource_id);


--
-- Name: idx_expiry_notification_logs_sent_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_expiry_notification_logs_sent_at ON public.expiry_notification_logs USING btree (sent_at);


--
-- Name: idx_host_credentials_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_host_credentials_hash ON public.host_credentials USING btree (hash);


--
-- Name: idx_host_credentials_host_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_host_credentials_host_id ON public.host_credentials USING btree (host_id);


--
-- Name: idx_host_events_host_occurred; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_host_events_host_occurred ON public.host_events USING btree (host_id, occurred_at DESC);


--
-- Name: idx_host_metrics_host_sampled; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_host_metrics_host_sampled ON public.host_metrics USING btree (host_id, sampled_at);


--
-- Name: idx_hosts_last_seen_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hosts_last_seen_at ON public.hosts USING btree (last_seen_at);


--
-- Name: idx_incident_diagnostics_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incident_diagnostics_created_at ON public.incident_diagnostics USING btree (created_at);


--
-- Name: idx_incident_diagnostics_failure_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incident_diagnostics_failure_type ON public.incident_diagnostics USING btree (failure_type);


--
-- Name: idx_incident_diagnostics_http_status_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incident_diagnostics_http_status_code ON public.incident_diagnostics USING btree (http_status_code);


--
-- Name: idx_incident_diagnostics_incident_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_incident_diagnostics_incident_id ON public.incident_diagnostics USING btree (incident_id);


--
-- Name: idx_incident_event_steps_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incident_event_steps_created_at ON public.incident_event_steps USING btree (created_at);


--
-- Name: idx_incident_event_steps_incident_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incident_event_steps_incident_id ON public.incident_event_steps USING btree (incident_id);


--
-- Name: idx_incident_event_steps_step; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incident_event_steps_step ON public.incident_event_steps USING btree (step);


--
-- Name: idx_incident_updates_incident_posted; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incident_updates_incident_posted ON public.incident_updates USING btree (incident_id, posted_at DESC);


--
-- Name: idx_incidents_cause; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incidents_cause ON public.incidents USING btree (cause);


--
-- Name: idx_incidents_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incidents_created_at ON public.incidents USING btree (created_at);


--
-- Name: idx_incidents_resolved_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incidents_resolved_at ON public.incidents USING btree (resolved_at);


--
-- Name: idx_incidents_resource_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incidents_resource_active ON public.incidents USING btree (resource_id, started_at DESC) WHERE (resolved_at IS NULL);


--
-- Name: idx_incidents_resource_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incidents_resource_id ON public.incidents USING btree (resource_id);


--
-- Name: idx_incidents_started_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_incidents_started_at ON public.incidents USING btree (started_at);


--
-- Name: idx_location_check_requests_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_location_check_requests_pending ON public.location_check_requests USING btree (location_id, claimed_ms, expires_ms);


--
-- Name: idx_maintenance_resources_resource_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenance_resources_resource_id ON public.maintenance_resources USING btree (resource_id);


--
-- Name: idx_maintenances_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_created_at ON public.maintenances USING btree (created_at);


--
-- Name: idx_maintenances_cron_expr; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_cron_expr ON public.maintenances USING btree (cron_expr);


--
-- Name: idx_maintenances_effective_from; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_effective_from ON public.maintenances USING btree (effective_from);


--
-- Name: idx_maintenances_effective_until; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_effective_until ON public.maintenances USING btree (effective_until);


--
-- Name: idx_maintenances_end_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_end_at ON public.maintenances USING btree (end_at);


--
-- Name: idx_maintenances_ended_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_ended_at ON public.maintenances USING btree (ended_at);


--
-- Name: idx_maintenances_start_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_start_at ON public.maintenances USING btree (start_at);


--
-- Name: idx_maintenances_started_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_started_at ON public.maintenances USING btree (started_at);


--
-- Name: idx_maintenances_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_status ON public.maintenances USING btree (status);


--
-- Name: idx_maintenances_strategy; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_maintenances_strategy ON public.maintenances USING btree (strategy);


--
-- Name: idx_monitoring_activities_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitoring_activities_created_at ON public.monitoring_activities USING btree (created_at);


--
-- Name: idx_monitoring_activities_resource_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitoring_activities_resource_created ON public.monitoring_activities USING btree (resource_id, created_at);


--
-- Name: idx_monitoring_activities_resource_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitoring_activities_resource_id ON public.monitoring_activities USING btree (resource_id);


--
-- Name: idx_notification_channels_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_channels_created_at ON public.notification_channels USING btree (created_at);


--
-- Name: idx_notification_channels_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_channels_type ON public.notification_channels USING btree (type);


--
-- Name: idx_notification_events_claim_owner; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_events_claim_owner ON public.notification_events USING btree (claim_owner);


--
-- Name: idx_notification_events_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_events_created_at ON public.notification_events USING btree (created_at);


--
-- Name: idx_notification_events_incident_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_events_incident_id ON public.notification_events USING btree (incident_id);


--
-- Name: idx_notification_events_status_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_events_status_created_at ON public.notification_events USING btree (status, created_at);


--
-- Name: idx_notification_events_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_events_type ON public.notification_events USING btree (type);


--
-- Name: idx_notifications_occurred; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_occurred ON public.notifications USING btree (occurred_at DESC);


--
-- Name: idx_notifications_user_occurred; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_user_occurred ON public.notifications USING btree (user_id, occurred_at DESC);


--
-- Name: idx_report_history_period; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_report_history_period ON public.report_history USING btree (period);


--
-- Name: idx_report_history_sent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_report_history_sent ON public.report_history USING btree (sent_at DESC);


--
-- Name: idx_resource_credentials_resource_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resource_credentials_resource_id ON public.resource_credentials USING btree (resource_id);


--
-- Name: idx_resource_locations_location; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resource_locations_location ON public.resource_locations USING btree (location_id);


--
-- Name: idx_resource_notification_channels_channel_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resource_notification_channels_channel_id ON public.resource_notification_channels USING btree (notification_channel_id);


--
-- Name: idx_resource_tags_tag_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resource_tags_tag_id ON public.resource_tags USING btree (tag_id);


--
-- Name: idx_resources_component_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resources_component_id ON public.resources USING btree (component_id);


--
-- Name: idx_resources_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resources_created_at ON public.resources USING btree (created_at);


--
-- Name: idx_resources_heartbeat_missed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resources_heartbeat_missed ON public.resources USING btree (type, status, last_ping_at) WHERE ((type = 'heartbeat'::text) AND (is_active = true));


--
-- Name: idx_resources_heartbeat_slug_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_resources_heartbeat_slug_unique ON public.resources USING btree (heartbeat_slug) WHERE (heartbeat_slug IS NOT NULL);


--
-- Name: idx_resources_host_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resources_host_id ON public.resources USING btree (host_id);


--
-- Name: idx_resources_last_transition; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resources_last_transition ON public.resources USING btree (last_status_transition);


--
-- Name: idx_resources_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resources_status ON public.resources USING btree (status);


--
-- Name: idx_resources_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_resources_type ON public.resources USING btree (type);


--
-- Name: idx_sessions_user_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sessions_user_active ON public.sessions USING btree (user_id, revoked_at);


--
-- Name: idx_status_page_settings_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_status_page_settings_created_at ON public.status_page_settings USING btree (created_at);


--
-- Name: idx_tags_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tags_created_at ON public.tags USING btree (created_at);


--
-- Name: idx_tags_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_tags_name ON public.tags USING btree (name);


--
-- Name: idx_two_factor_reset_tokens_expires; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_two_factor_reset_tokens_expires ON public.two_factor_reset_tokens USING btree (expires_at);


--
-- Name: idx_two_factor_reset_tokens_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_two_factor_reset_tokens_user ON public.two_factor_reset_tokens USING btree (user_id);


--
-- Name: idx_uptime_daily_agg_day; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_uptime_daily_agg_day ON public.uptime_daily_agg USING btree (day);


--
-- Name: idx_users_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_created_at ON public.users USING btree (created_at);


--
-- Name: idx_users_email; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_users_email ON public.users USING btree (email);


--
-- Name: uniq_escalation_priority_active; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uniq_escalation_priority_active ON public.escalation_policies USING btree (priority) WHERE (is_active = true);


--
-- Name: uniq_escalation_steps_order; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uniq_escalation_steps_order ON public.escalation_steps USING btree (policy_id, step_order);


--
-- Name: api_keys api_keys_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.api_keys
    ADD CONSTRAINT api_keys_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: dashboards dashboards_owner_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dashboards
    ADD CONSTRAINT dashboards_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: escalation_steps escalation_steps_policy_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.escalation_steps
    ADD CONSTRAINT escalation_steps_policy_id_fkey FOREIGN KEY (policy_id) REFERENCES public.escalation_policies(id) ON DELETE CASCADE;


--
-- Name: expiry_notification_logs expiry_notification_logs_resource_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.expiry_notification_logs
    ADD CONSTRAINT expiry_notification_logs_resource_id_fkey FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: component_notification_channels fk_component_notification_channels_channel; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.component_notification_channels
    ADD CONSTRAINT fk_component_notification_channels_channel FOREIGN KEY (notification_channel_id) REFERENCES public.notification_channels(id) ON DELETE CASCADE;


--
-- Name: component_notification_channels fk_component_notification_channels_component; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.component_notification_channels
    ADD CONSTRAINT fk_component_notification_channels_component FOREIGN KEY (component_id) REFERENCES public.components(id) ON DELETE CASCADE;


--
-- Name: incident_diagnostics fk_incident_diagnostics_incident; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.incident_diagnostics
    ADD CONSTRAINT fk_incident_diagnostics_incident FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE;


--
-- Name: incident_event_steps fk_incident_event_steps_incident; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.incident_event_steps
    ADD CONSTRAINT fk_incident_event_steps_incident FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE;


--
-- Name: incidents fk_incidents_resource; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.incidents
    ADD CONSTRAINT fk_incidents_resource FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: maintenance_resources fk_maintenance_resources_maintenance; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.maintenance_resources
    ADD CONSTRAINT fk_maintenance_resources_maintenance FOREIGN KEY (maintenance_id) REFERENCES public.maintenances(id) ON DELETE CASCADE;


--
-- Name: maintenance_resources fk_maintenance_resources_resource; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.maintenance_resources
    ADD CONSTRAINT fk_maintenance_resources_resource FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: monitoring_activities fk_monitoring_activities_resource; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.monitoring_activities
    ADD CONSTRAINT fk_monitoring_activities_resource FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: notification_events fk_notification_events_incident; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_events
    ADD CONSTRAINT fk_notification_events_incident FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE;


--
-- Name: resource_notification_channels fk_resource_notification_channels_channel; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_notification_channels
    ADD CONSTRAINT fk_resource_notification_channels_channel FOREIGN KEY (notification_channel_id) REFERENCES public.notification_channels(id) ON DELETE CASCADE;


--
-- Name: resource_notification_channels fk_resource_notification_channels_resource; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_notification_channels
    ADD CONSTRAINT fk_resource_notification_channels_resource FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: resource_tags fk_resource_tags_resource; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_tags
    ADD CONSTRAINT fk_resource_tags_resource FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: resource_tags fk_resource_tags_tag; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_tags
    ADD CONSTRAINT fk_resource_tags_tag FOREIGN KEY (tag_id) REFERENCES public.tags(id) ON DELETE CASCADE;


--
-- Name: resources fk_resources_component; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT fk_resources_component FOREIGN KEY (component_id) REFERENCES public.components(id) ON DELETE SET NULL;


--
-- Name: host_alert_state host_alert_state_host_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.host_alert_state
    ADD CONSTRAINT host_alert_state_host_id_fkey FOREIGN KEY (host_id) REFERENCES public.hosts(id) ON DELETE CASCADE;


--
-- Name: host_events host_events_host_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.host_events
    ADD CONSTRAINT host_events_host_id_fkey FOREIGN KEY (host_id) REFERENCES public.hosts(id) ON DELETE CASCADE;


--
-- Name: notifications notifications_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: resource_credentials resource_credentials_resource_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_credentials
    ADD CONSTRAINT resource_credentials_resource_id_fkey FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: resource_health resource_health_resource_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.resource_health
    ADD CONSTRAINT resource_health_resource_id_fkey FOREIGN KEY (resource_id) REFERENCES public.resources(id) ON DELETE CASCADE;


--
-- Name: sessions sessions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: two_factor_reset_tokens two_factor_reset_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.two_factor_reset_tokens
    ADD CONSTRAINT two_factor_reset_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict O4ILVhZ8zLBE4Lghg6qZAxdnfFqJKUIxWjqbdEU5QsgjmjQvX526E9alHSWmg7Z

