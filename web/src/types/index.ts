import type { components } from '@ogoune/api-types'
import type { HostCapabilities, HostEvent } from './host'

/**
 * Resource metadata containing SSL and domain information
 */
export interface ResourceMetadata {
  ssl_expiration_date?: string
  ssl_issuer?: string
  domain_expiration_date?: string
  domain_registrar?: string
  ssl_days_remaining?: number | null
  domain_days_remaining?: number | null
}

/**
 * Resource represents a monitor target (HTTP, TCP, etc.)
 */
export interface Resource {
  id: string
  name: string
  type: 'http' | 'tcp' | 'dns' | 'icmp' | 'heartbeat' | 'keyword' | 'protocol'
  target: string
  interval: number // in seconds
  timeout: number // in seconds
  status: 'up' | 'down' | 'error' | 'unknown' | 'paused' | 'pending' | 'flapping' | 'waiting'
  is_active: boolean
  failure_count: number
  confirmation_checks: number
  confirmation_interval: number
  expiry_alert_thresholds?: string | null
  expiry_status?: 'ok' | 'warning' | 'critical' | 'expired'
  last_checked?: string
  created_at: string
  updated_at: string
  component_id?: string // Optional component assignment
  tags?: Tag[]
  incidents?: Incident[]
  incident_count_30d?: number
  uptime_7d?: number // 0..1 ratio over last 7 days
  uptime_30d?: number // 0..1 ratio over last 30 days
  response_time?: number // avg response time in ms over the same window
  uptime?: number // Overall uptime percentage
  hourly_uptime?: HourlyUptimeStat[] // Hourly uptime data for sparklines
  response_times?: ResponseTime[] // Response time history
  metadata?: ResourceMetadata // SSL and domain metadata
  metadata_pending?: boolean // true when backend enrichment is in progress
  /** Latest database health; detail path only, null on non-database monitors (spec 088) */
  database_health?: DatabaseHealth | null
  /** Set when the monitor was imported from a cloud account; detail path only (spec 100) */
  origin?: ResourceOrigin | null
  flap_detection_enabled?: boolean
  flap_threshold?: number
  flap_window_seconds?: number
  flap_max_duration_minutes?: number
  reminder_interval_minutes?: number
  last_status_transition?: string | null
  flap_started_at?: string | null
  // Heartbeat-specific fields (only present when type === 'heartbeat')
  heartbeat_slug?: string // UUID v4 — present only in detail response
  heartbeat_interval?: number // seconds (60–86400)
  heartbeat_grace?: number // seconds (60–3600)
  last_ping_at?: string | null // ISO 8601 or null
  waiting?: boolean // true when last_ping_at is null (never pinged)
  // Keyword-specific fields (only present when type === 'keyword')
  keyword?: string // literal string to search for (max 500 chars)
  keyword_mode?: 'contains' | 'not_contains'
  // Protocol-specific fields (only present when type === 'protocol')
  protocol_type?: 'redis' | 'mongodb' | 'ftp' | 'ssh' | 'mysql' | 'postgres' | 'rabbitmq' | 'kafka'
  protocol_port?: number // 1–65535; absent = use protocol default
}

/**
 * Hourly uptime statistics
 */
export interface HourlyUptimeStat {
  hour: string
  uptime_percent: number
  successful_count: number
  total_count: number
}

/**
 * Response time data point
 */
export interface ResponseTime {
  timestamp: string
  response_time: number // in milliseconds
}

/**
 * Stats summary for a given time range
 */
export interface StatsSummary {
  overall_uptime: number // Uptime percentage
  incidents: number // Number of incidents
  without_incidents_duration: string // Duration without incidents (e.g., "5h 30m")
  affected_monitors: number // Number of monitors affected
}

export interface CreateResource {
  name: string
  type: 'http' | 'tcp' | 'dns' | 'icmp' | 'heartbeat' | 'keyword' | 'protocol'
  target?: string
  interval?: number
  timeout?: number
  confirmation_checks?: number
  confirmation_interval?: number
  tags: string[]
  component_id?: string // Optional component assignment
  expiry_alert_thresholds?: string // Comma-separated days, e.g. "30,14,7,1"
  flap_detection_enabled?: boolean
  flap_threshold?: number
  flap_window_seconds?: number
  flap_max_duration_minutes?: number
  reminder_interval_minutes?: number
  // Heartbeat-specific
  heartbeat_interval?: number // seconds (60–86400)
  heartbeat_grace?: number // seconds (60–3600)
  // Keyword-specific
  keyword?: string
  keyword_mode?: 'contains' | 'not_contains'
  // Protocol-specific
  protocol_type?: 'redis' | 'mongodb' | 'ftp' | 'ssh' | 'mysql' | 'postgres' | 'rabbitmq' | 'kafka'
  protocol_port?: number // 1–65535; absent = use protocol default
}

export type UpdateResource = Partial<CreateResource>

/**
 * Tag represents a label for organizing resources
 */
export interface Tag {
  id: string
  name: string
  color?: string
  description?: string
  created_at: string
  updated_at: string
}

export interface CreateTag {
  name: string
  color?: string
  description?: string
}

/**
 * Event types for notifications
 */
export type EventType = 'down' | 'up' | 'expiry'

/**
 * MonitoringActivity represents a health check result
 */
export interface MonitoringActivity {
  id: string
  resource_id: string
  message: string
  success: boolean
  response_time: number // in milliseconds
  response_data?: string
  created_at: string
  updated_at: string
}

/**
 * Incident event step types
 */
export type IncidentEventStepType =
  | 'detected'
  | 'resolved'
  | 'alert_sent'
  | 'resource_down_alert'
  | 'resource_up_alert'
  | 'flapping'
  | 'flapping_stabilized'
  | 'reminder'
  | 'component_alert'
  | 'escalation_step'
  | 'escalation_held'
  | 'escalation_ended'
  | 'acknowledged'

/** Who took charge of an incident, and when (spec 101). */
export type IncidentAcknowledgement =
  components['schemas']['github_com_denisakp_ogoune_internal_dto_v1.AcknowledgementResponse']

/** What the escalation policy did for an incident (spec 101). */
export type IncidentEscalation =
  components['schemas']['github_com_denisakp_ogoune_internal_dto_v1.EscalationResponse']

export type IncidentEscalationDelivery =
  components['schemas']['github_com_denisakp_ogoune_internal_dto_v1.EscalationDeliveryResponse']

/**
 * Incident event step represents a step in the lifecycle of an incident
 */
export interface IncidentEventStep {
  id: string
  incident_id: string
  step: IncidentEventStepType
  message?: string
  created_at: string
  updated_at: string
}

/**
 * Incident diagnostics containing rich technical context about failures
 */
export interface IncidentDiagnostics {
  id: string
  incident_id: string
  // Request details
  request_method: string
  request_url: string
  request_headers?: Record<string, string>
  request_timeout: number
  // Response details
  http_status_code: number
  response_headers?: Record<string, string>
  response_body?: string
  response_size: number
  // Error context
  failure_type: string
  error_message: string
  error_summary: string
  // Timing breakdown
  total_duration: number // milliseconds
  dns_duration: number
  tls_duration: number
  first_byte_duration: number
  // Flags
  body_truncated: boolean
  body_encoded: boolean
  // ICMP network diagnostics (optional, present only when enrichment ran)
  icmp_available?: boolean | null
  icmp_reachable?: boolean | null
  icmp_rtt_ms?: number | null
  root_cause_hint?: string | null
  // Keyword monitor diagnostics (present only when type === 'keyword')
  keyword?: string | null
  keyword_mode?: string | null
  keyword_found?: boolean | null

  // Database health frozen at incident creation (spec 088). All four null on any
  // incident whose monitor is not a PostgreSQL or MySQL check. Distinct from the
  // monitor page's database_health, which is the CURRENT value and moves.
  db_connections_active?: number | null
  db_connections_max?: number | null
  db_longest_query_seconds?: number | null
  db_replication_lag_seconds?: number | null
}

/**
 * Incident represents a detected downtime event
 */
/** A single mount and its utilisation percentage. */
export interface WorstDisk {
  mount: string
  used_pct: number
}

/**
 * Host context attached to an incident. `resolution` says how much the peaks can
 * be trusted: `full` when every sample is at the agent's native rate, `reduced`
 * when retention has thinned them to one per minute. Treat any unknown value as
 * `reduced` -- the conservative reading.
 */
export interface HostContext {
  host_id: string
  host_name: string
  peak_cpu_pct: number
  peak_mem_pct: number
  /** Null when the host reported no mounts; never suppresses the other figures. */
  worst_disk?: WorstDisk | null
  /** Always >= 1 when the object is present. */
  sample_count: number
  resolution: 'full' | 'reduced'
  window_from: string
  /** May be earlier than the nominal window end while the window is still elapsing. */
  window_to: string
}

/**
 * A database monitor's latest self-reported health (spec 088). Every metric is
 * independently nullable and absence is meaningful: null because the credential
 * cannot read it, because the value does not apply, or because the server is too
 * old -- never because collection guessed.
 */
/** Where an imported monitor came from. Kept after its connection is removed (connection_id then absent). */
export interface ResourceOrigin {
  provider: string
  connection_name: string
  connection_id?: string
  imported_at: string
}

export interface DatabaseHealth {
  /** Present together with connections_max or not at all: a ratio needs the pair. */
  connections_active?: number | null
  connections_max?: number | null
  /** Age of the oldest running statement, in seconds. Its duration only -- never its text. */
  longest_query_seconds?: number | null
  /** Null when the instance is not replicating. Never 0, which would mean "in sync". */
  replication_lag_seconds?: number | null
  /** A grant would unlock more. Show it as an opportunity, never as a failure. */
  privilege_limited: boolean
  /** Server below PostgreSQL 12 / MySQL 8.0. Different advice than a missing grant. */
  unsupported_version: boolean
  /** When the producing check ran. Its age distinguishes current figures from a paused monitor's. */
  collected_at: string
}

export interface Incident {
  id: string
  resource_id: string
  resource?: Resource
  reason: string
  cause: string
  started_at: string
  resolved_at?: string | null
  details?: string
  diagnostics?: IncidentDiagnostics
  /**
   * What the monitor's host was doing around the moment the incident opened
   * (spec 089). Null whenever there is nothing to say: no host attached, no
   * samples in the correlation window, out of retention, or a failed lookup.
   * Absence is always null -- never a zero-filled object.
   */
  host_context?: HostContext | null
  /**
   * One sentence linking this failure to what the kernel reported on the same
   * host at nearly the same time (spec 091). Absent whenever no kernel event
   * fell in the correlation window -- which is the normal case.
   *
   * It states a co-occurrence, not a mechanism: `text` may read as an
   * explanation because a human knows a sentence is an interpretation, but there
   * is no score, no confidence and no causal identifier to treat as fact. Both
   * timestamps are always present so a reader can overrule it.
   */
  explanation?: IncidentExplanation | null
  /**
   * The kernel events inside the correlation window, newest first. Present even
   * when `explanation` is absent: an event of a kind this interface does not
   * recognise is still worth showing.
   *
   * Absent (rather than empty) when the monitor has no host, or on the list
   * endpoint, which never loads them.
   */
  host_events?: HostEvent[]
  /**
   * Which machine the host context and explanation describe, and how that is
   * known (spec 092). Absent when the incident has no machine to describe.
   *
   * `recorded` was written when the incident opened and is authoritative.
   * `inferred` is the monitor's machine today, for an incident created before
   * Ogoune recorded it -- possibly not the machine involved, and shown as such.
   * `exists: false` means that machine has since been deleted: the record
   * stands, its name and metrics cannot be shown.
   */
  host_link?: HostLink | null
  /**
   * What the host's agent could observe WHEN THIS INCIDENT OPENED (spec 093),
   * frozen at creation. Detail endpoint only; absent when there is nothing to
   * say (no machine, or a pre-feature incident with no host link).
   */
  host_capabilities?: HostCapabilities | null
  event_steps?: IncidentEventStep[]
  /** Detail only. Absent until someone acknowledges. */
  acknowledgement?: IncidentAcknowledgement
  /** Detail only. Absent when no policy applied. */
  escalation?: IncidentEscalation
  created_at: string
  updated_at: string
}

/** Which machine an incident describes, and how that is known (spec 092). */
export interface HostLink {
  host_id: string
  /** Treat an unknown value as `inferred` -- the conservative reading. */
  source: 'recorded' | 'inferred'
  exists: boolean
}

/**
 * Why an incident and a kernel event are shown together (spec 091).
 *
 * Derived on every read, never stored, so improving the wording improves every
 * past incident -- and the same incident always reads the same.
 */
export interface IncidentExplanation {
  /** The rendered sentence. Produced by the API so the wording exists once. */
  text: string
  host_id: string
  host_name: string
  /** When the failure was confirmed. */
  incident_at: string
  /** What the check observed. */
  cause: string
  /** The event the sentence names. Its kind is always one the API can phrase. */
  event: HostEvent
  /** Whether the event happened at or before the failure. Two clocks, not a claim. */
  precedes: boolean
  /** Other events in the window, unrecognised kinds included. Events, not reports. */
  other_events: number
  window_from: string
  /** May be earlier than the nominal end while the window is still elapsing. */
  window_to: string
}

/**
 * ICMP capability availability state returned by GET /system/capabilities
 */
export interface ICMPAvailabilityState {
  enabled: boolean
  capability_available: boolean
  reason: string
}

/**
 * System capabilities response
 */
export interface SystemCapabilities {
  icmp: ICMPAvailabilityState
}

export interface IncidentsQueryParams {
  unresolved?: boolean
  status?: 'open' | 'resolved'
  monitor_id?: string
  page?: number
  per_page?: number
}

/**
 * API Response wrapper for paginated results
 */
export interface PaginatedResponse<T> {
  data: T[]
  total: number
  limit: number
  offset: number
}

/**
 * API Error response
 */
export interface ApiError {
  message: string
  code?: string
}

export interface ExpirationStatus {
  text: string
  color: string
  type: 'success' | 'warning' | 'danger'
}

/**
 * Status page types based on /status endpoint
 */

/**
 * Status page settings
 */
export interface StatusPageSettings {
  name: string
  homepage_url?: string
  umami_website_id?: string
  umami_script_url?: string
  enable_details_page: boolean
  show_uptime_percentage: boolean
}

/**
 * Daily status for a single day in the 90-day window
 */
export type DailyStatus = 'up' | 'degraded' | 'down' | 'no_data'

/**
 * Current status of a resource (simplified for status page)
 */
export type ResourceCurrentStatus = 'up' | 'down' | 'degraded'

/**
 * Resource status information for status page
 */
export interface ResourceStatusInfo {
  id: string
  name: string
  current_status: ResourceCurrentStatus
  uptime_percentage_last_90_days: number
  daily_status_last_90_days: DailyStatus[]
}

/**
 * Global status for all systems
 */
export type GlobalStatus = 'all_systems_operational' | 'some_systems_down'

/**\n * Component status info for status page
 */
export interface ComponentStatusInfo {
  id: string
  name: string
  status: 'up' | 'degraded' | 'down'
  resources: ResourceStatusInfo[]
}

/**
 * Complete status page data response
 */
export interface StatusPageData {
  global_status: GlobalStatus
  generated_at: string
  resources: ResourceStatusInfo[]
  components?: ComponentStatusInfo[]
  settings?: StatusPageSettings
}

/**
 * Public monitor detail types based on /status/:id endpoint
 */

/**
 * Event type for recent events
 */
export type MonitorEventType = 'up' | 'down'

/**
 * Recent event in monitor timeline
 */
export interface MonitorRecentEvent {
  type: MonitorEventType
  timestamp: string
  duration: string | null
  reason: string
  details: string | null
}

/**
 * Uptime summary for different time periods
 */
export interface MonitorUptimeSummary {
  last_24_hours: number
  last_7_days: number
  last_30_days: number
  last_90_days: number
}

/**
 * Response time summary for 7 days
 */
export interface MonitorResponseTimeSummary {
  avg_ms: number
  min_ms: number
  max_ms: number
}

/**
 * Public monitor detail data
 */
export interface PublicMonitorDetail {
  id: string
  name: string
  current_status: ResourceCurrentStatus
  last_updated: string
  uptime_history_90_days: DailyStatus[]
  uptime_summary: MonitorUptimeSummary
  response_time_summary_7_days: MonitorResponseTimeSummary
  recent_events: MonitorRecentEvent[]
  maintenance?: MaintenanceBanner
}

// =====================================================================
// Spec 060 — Public Status Page DTOs
// =====================================================================

export type PublicVerdictStatus = 'operational' | 'partial_degradation' | 'major_outage'
export type PublicVerdictColor = 'green' | 'yellow' | 'orange' | 'red'

export interface PublicVerdict {
  status: PublicVerdictStatus
  label: string
  color: PublicVerdictColor
}

export type PublicAggregatedState = 'up' | 'degraded' | 'down' | 'maintenance' | 'unknown'

export interface PublicUptimeRibbonDay {
  day: string
  // null = no data for that day. The UI surfaces these as "unknown" cells,
  // and the 90-day average is computed over known days only.
  ratio: number | null
}

export interface PublicResourceSummary {
  id: string
  name: string
  host: string
  current_state: PublicAggregatedState
  uptime_90d_ratio: number
  uptime_ribbon: PublicUptimeRibbonDay[]
}

export interface PublicComponentSummary {
  id: string
  name: string
  aggregated_state: PublicAggregatedState
  resources: PublicResourceSummary[]
}

export type PublicIncidentSeverity = 'minor' | 'major' | 'critical'

export interface PublicIncidentSummary {
  id: string
  title: string
  started_at: string
  resolved_at: string | null
  severity: PublicIncidentSeverity
  component_id?: string
  resource_id?: string
}

export interface PublicBranding {
  name: string
  homepage_url?: string
  logo_url_light?: string
  logo_url_dark?: string
  favicon_url?: string
  primary_color?: string
}

export interface PublicUptimeWindow {
  earliest_day?: string
  latest_day: string
}

export interface PublicStatusSummary {
  generated_at: string
  branding: PublicBranding
  uptime_window: PublicUptimeWindow
  verdict: PublicVerdict
  components: PublicComponentSummary[]
  standalone_resources: PublicResourceSummary[]
  current_month_incidents: PublicIncidentSummary[]
}

export interface PublicIncidentMonth {
  year_month: string
  count: number
  incidents: PublicIncidentSummary[]
}

export interface PublicStatusIncidentsArchive {
  generated_at: string
  total: number
  months: PublicIncidentMonth[]
}

export interface PublicUptimeDay {
  day: string
  uptime_ratio: number
  samples: number
  incidents: number
  downtime_seconds: number
  related_incidents: PublicIncidentSummary[]
}

export interface PublicStatusUptimeRange {
  generated_at: string
  days: PublicUptimeDay[]
}

export type PublicIncidentUpdateStatus = 'investigating' | 'identified' | 'monitoring' | 'resolved'

export interface PublicIncidentUpdate {
  id: string
  status: PublicIncidentUpdateStatus
  message: string
  posted_at: string
}

export interface PublicIncidentDetail {
  id: string
  title: string
  severity: PublicIncidentSeverity
  started_at: string
  resolved_at: string | null
  component_id?: string
  resource_id?: string
  updates: PublicIncidentUpdate[]
}

export interface PublicResourceWindow {
  uptime_ratio: number
  incidents: number
}

export interface PublicStatusResourceWindows {
  id: string
  name: string
  windows: {
    '24h': PublicResourceWindow
    '7d': PublicResourceWindow
    '30d': PublicResourceWindow
    '90d': PublicResourceWindow
  }
  recent_incidents: PublicIncidentSummary[]
}

/**
 * Notification Channel Types
 */
export type NotificationChannelType = 'smtp' | 'slack' | 'webhook' | 'pagerduty'

/**
 * SMTP Configuration for notification channel
 */
export interface SMTPConfig {
  host: string
  port: number
  username: string
  password: string
  sender: string
  recipients: string[]
  cc?: string[]
  bcc?: string[]
  subject?: string
}

/**
 * Slack Configuration for notification channel
 */
export interface SlackConfig {
  webhook_url: string
  channel?: string
  username?: string
}

/**
 * Generic notification configuration
 */
export type NotificationConfig = SMTPConfig | SlackConfig

/**
 * Notification Channel
 */
export interface NotificationChannel {
  id: string
  name: string
  type: NotificationChannelType
  config: NotificationConfig
  enabled_by_default: boolean
  last_sent_at?: string | null
  last_failure_at?: string | null
  failures_24h?: number
  /** Set when the channel is switched off (spec 095); it sends nothing until re-enabled. */
  disabled_at?: string | null
  disabled_reason?: 'erasure' | null
  created_at: string
  updated_at: string
}

export interface CreateNotificationChannel {
  name: string
  type: NotificationChannelType
  config: NotificationConfig
  enabled_by_default: boolean
}

export type UpdateNotificationChannel = Partial<CreateNotificationChannel>

export interface TestNotificationChannelConfig {
  type: NotificationChannelType
  config: NotificationConfig
}

// Maintenance windows
export type MaintenanceStrategy = 'one_time' | 'cron'
export type MaintenanceStatus = 'scheduled' | 'active' | 'finished' | 'cancelled'

export interface Maintenance {
  id: string
  title: string
  description?: string | null
  strategy: MaintenanceStrategy
  status: MaintenanceStatus
  start_at?: string | null
  end_at?: string | null
  cron_expr?: string | null
  window_minutes?: number | null
  timezone?: string | null
  effective_from?: string | null
  effective_until?: string | null
  resources?: Resource[]
  created_at?: string
  updated_at?: string
}

export interface CreateMaintenance {
  title: string
  description?: string | null
  strategy: MaintenanceStrategy
  start_at?: string
  end_at?: string
  cron_expr?: string
  window_minutes?: number
  timezone?: string
  effective_from?: string
  effective_until?: string
  resource_ids: string[]
}

export type UpdateMaintenance = Partial<CreateMaintenance>

// Public maintenance banner attached to monitor detail
export interface MaintenanceBanner {
  status: MaintenanceStatus // expected: 'active' | 'scheduled'
  title: string
  start_at?: string | null
  end_at?: string | null
  timezone?: string | null
}

// Status Page Settings Management
export type StatusPageLogoSlot = 'light' | 'dark' | 'favicon'

export type StatusPageThemeKey =
  | '--status-bg'
  | '--status-text'
  | '--status-up'
  | '--status-degraded'
  | '--status-down'
  | '--status-radius'

export type StatusPageThemeOverrides = Partial<Record<StatusPageThemeKey, string>>

export interface StatusPageSettingsRequest {
  name: string
  homepage_url: string
  custom_domain: string
  umami_website_id: string
  umami_script_url: string
  enable_details_page: boolean
  show_uptime_percentage: boolean
  hide_paused_monitors: boolean
  show_incident_history: boolean
  logo_url_light?: string
  logo_url_dark?: string
  favicon_url?: string
  primary_color?: string
  theme_overrides?: StatusPageThemeOverrides
}

export interface StatusPageDNSRecord {
  type: 'CNAME' | 'TXT'
  host: string
  value: string
  status: 'pending' | 'verified' | 'failed'
  last_error?: string | null
}

export interface StatusPageSettingsResponse {
  id: string
  name: string
  homepage_url: string
  custom_domain: string
  umami_website_id: string
  umami_script_url: string
  enable_details_page: boolean
  show_uptime_percentage: boolean
  hide_paused_monitors: boolean
  show_incident_history: boolean
  custom_domain_status: 'pending' | 'verified' | 'failed'
  custom_domain_ssl_status: 'none' | 'provisioning' | 'active'
  custom_domain_dns_records: StatusPageDNSRecord[]
  logo_url_light: string
  logo_url_dark: string
  favicon_url: string
  primary_color: string
  theme_overrides: StatusPageThemeOverrides
  created_at: string
  updated_at: string
}

/**
 * User profile
 */
export interface User {
  email: string
  name: string
  user_id: string
  force_password_change: boolean
  two_factor_enabled: boolean
}

/**
 * Component represents a logical grouping of resources
 * Component status is derived from member resource statuses
 */
export interface Component {
  id: string
  name: string
  description?: string
  status: 'up' | 'degraded' | 'down'
  impacted_resources: ComponentResourceSnapshot[]
  resources: ComponentResourceSnapshot[]
  created_at: string
  updated_at: string
  grouping_window_seconds?: number
}

/**
 * Snapshot of a resource within a component context
 */
export interface ComponentResourceSnapshot {
  id: string
  name: string
  status: ResourceCurrentStatus
}

export interface CreateComponent {
  name: string
  description?: string
  resource_ids: string[] // Required: at least one resource
  grouping_window_seconds?: number
}

export type UpdateComponent = Partial<Omit<CreateComponent, 'resource_ids'>>

// Extend UpdateComponent to also allow updating grouping_window_seconds
export interface UpdateComponentPayload extends UpdateComponent {
  grouping_window_seconds?: number
}

/**
 * Bulk operation payloads for component management
 */
export interface BulkAssignPayload {
  resource_ids: string[]
}

export interface BulkRemovePayload {
  resource_ids: string[]
}

export interface LiveStats {
  uptime_2h: number | null
  uptime_24h: number | null
  uptime_7d: number | null
  uptime_30d: number | null
  avg_response_time_24h: number | null
  last_response_time: number | null
}

export interface LiveActiveIncident {
  id: string
  started_at: string
  cause: string
}

export interface LiveSnapshot {
  resource: Resource
  stats: LiveStats
  active_incident: LiveActiveIncident | null
  recent_activities: MonitoringActivity[]
  fetched_at: string
}

// ─── Feature 028: Resource credentials (auth variants) ──────────────────────

/**
 * Protocol types that accept optional authentication credentials.
 */
export type CredentialProtocolType = 'redis' | 'mysql' | 'postgres'

/**
 * Request payload for POST /resources/{id}/credentials and .../credentials/test.
 * Password is plaintext on the wire; it is encrypted server-side at rest and
 * never returned by any subsequent read.
 */
export interface CredentialCreatePayload {
  username?: string
  password: string
  options?: Record<string, unknown>
}

/**
 * Response of GET / POST /resources/{id}/credentials.
 * `password` is always the mask string `••••••••` — the plaintext value is never
 * returned by any endpoint.
 */
export interface CredentialResponse {
  resource_id: string
  has_credentials: boolean
  username?: string
  password: string
  created_at: string
  updated_at: string
}

/**
 * Response of POST /resources/{id}/credentials/test.
 */
export interface TestConnectionResponse {
  status: 'ok' | 'failed'
  cause?: string
  latency_ms: number
}

// ─── Spec 069: Cross-cutting UI ─────────────────────────────────────────────

export type {
  NotificationCategory,
  NotificationSeverity,
  NotificationFeedItem,
  NotificationReadState,
} from './notifications'
export type { SearchResultCategory, SearchResult } from './searchPalette'
export type {
  KeyboardShortcutSection,
  KeyboardShortcutKind,
  KeyboardShortcut,
} from './keyboard'

// ─── Spec 070: Reports + Dashboards ─────────────────────────────────────────

export type {
  MonthlyReport,
  ReportStatus,
  ReportResourceBreakdown,
  ReportHistoryEntry,
} from './reports'
export type {
  WidgetTypeId,
  WidgetArchetype,
  WidgetDefinition,
  WidgetInstance,
  ResourceType,
  DashboardScopeMode,
  DashboardScope,
  DashboardTimeRange,
  DashboardRefreshInterval,
  DashboardVisibility,
  Dashboard,
  DashboardHealthStatus,
  DashboardHealth,
} from './dashboards'

// ─── Spec 071: Toolbox + Metrics ────────────────────────────────────────────

export type {
  DnsRecordType,
  DnsResolver,
  DnsLookupRequest,
  DnsRecord,
  DnsLookupResponse,
  PortPreset,
  PortStatus,
  PortScanRequest,
  PortResult,
  PortScanResponse,
  SslCertificate,
  SslVulnCheck,
  SslCheckRequest,
  SslCheckResponse,
  WhoisRequest,
  WhoisResponse,
  DnsHistoryEntry,
} from './toolbox'

export type {
  DiskUsage,
  Host,
  HostEvent,
  HostEventDetail,
  HostCapabilities,
  Capability,
  CapabilityReason,
  HostMetricSample,
  HostCredentialResult,
  RegisterHostResult,
  HostMetricRange,
  MonitorSummary,
} from './host'

/** Personal data held about the signed-in user (spec 094) -- the privacy page. */
export interface PrivacyCategory {
  key:
    | 'account'
    | 'sessions'
    | 'api_keys'
    | 'incident_updates'
    | 'incident_acknowledgements'
    | 'notification_channels'
    | 'reports'
    | 'cloud_connections'
  count: number
  manage_path: string
}

export interface PrivacySummary {
  generated_at: string
  two_factor_enabled: boolean
  categories: PrivacyCategory[]
  not_personal_data: string[]
  /** Channels whose configuration could not be decrypted, so whether they hold the address is unknown. */
  unchecked_channels: { id: string; name: string; type: string }[]
}

/** Erasure of a person's data (spec 095). */
export interface ErasureAccount {
  id: string
  email: string
  last_login_at: string | null
}

export interface ErasureSubject {
  email?: string
  account_id?: string
}

export interface ErasureChannelHit {
  id: string
  name: string
  type: string
  fields: string[]
  will_disable: boolean
}

export interface ErasureManualReview {
  channel_id: string
  channel_name: string
  channel_type: string
  reason: 'undecryptable' | 'address_in_url'
}

export interface ErasureTransportChange {
  from_channel: { id: string; name: string }
  to_channel: { id: string; name: string } | null
}

export interface ErasurePreview {
  kind: 'address' | 'account'
  account: ErasureAccount | null
  channels: ErasureChannelHit[]
  report_recipient: boolean
  reports_sent: number
  sessions: number
  api_keys: number
  cloud_connections: number
  updates_unlinked: number
  acknowledgements_unlinked: number
  manual_review: ErasureManualReview[]
  previously_erased_at: string | null
  transport_change: ErasureTransportChange | null
}

export type ErasureRequest = ErasureSubject & {
  confirm_email: string
  password: string
  code?: string
}

export interface ErasureResult {
  record_id: string
  changes: Record<string, number>
  disabled_channels: ErasureChannelHit[]
  manual_review: ErasureManualReview[]
  transport_change: ErasureTransportChange | null
  report_recipient_cleared: boolean
}
