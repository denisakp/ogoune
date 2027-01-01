package port

import (
	"context"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/sqlc/dynquery"
)

// TagsRepository manages tag lifecycle.
type TagsRepository interface {
	Create(ctx context.Context, t *domain.Tags) error
	FindByID(ctx context.Context, id string) (*domain.Tags, error)
	FindByIDs(ctx context.Context, ids []string) ([]*domain.Tags, error)
	FindByName(ctx context.Context, name string) (*domain.Tags, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Tags, error)
	Update(ctx context.Context, t *domain.Tags) error
	Delete(ctx context.Context, id string) error
}

// UpdateMonitoringStateRequest carries the columns mutated by the monitoring
// worker after a check cycle. Pointer semantics: nil preserves the existing
// column value; a non-nil pointer writes it. For nullable timestamp columns
// the outer pointer is double-indirected so callers can distinguish
// "preserve" (outer nil) from "set to NULL" (outer non-nil, inner nil).
type UpdateMonitoringStateRequest struct {
	Status               *domain.ResourceStatus
	FailureCount         *int
	LastChecked          **time.Time
	LastStatusTransition **time.Time
	FlapStartedAt        **time.Time
}

// UpdateMetadataRequest carries the SSL/domain expiry fields populated by the
// metadata-enrichment path. Same nil-vs-non-nil semantics as
// UpdateMonitoringStateRequest; nullable timestamps use **time.Time.
type UpdateMetadataRequest struct {
	SSLExpirationDate    **time.Time
	SSLIssuer            *string
	DomainExpirationDate **time.Time
	DomainRegistrar      *string
}

// ResourceRepository manages monitored resources.
type ResourceRepository interface {
	Create(ctx context.Context, r *domain.Resource) (*domain.Resource, error)
	FindByID(ctx context.Context, id string) (*domain.Resource, error)
	FindByHeartbeatSlug(ctx context.Context, slug string) (*domain.Resource, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Resource, error)
	Update(ctx context.Context, r *domain.Resource) error
	Delete(ctx context.Context, id string) error
	FindActive(ctx context.Context, limit, offset int) ([]*domain.Resource, error)
	FindByTag(ctx context.Context, tagName string, limit, offset int) ([]*domain.Resource, error)
	FindByComponentID(ctx context.Context, componentID string) ([]*domain.Resource, error)
	CountByComponentID(ctx context.Context, componentID string) (int64, error)
	FindMissedHeartbeats(ctx context.Context, now time.Time, limit int) ([]*domain.Resource, error)
	UpdateLastPingAt(ctx context.Context, id string, at time.Time) error
	UpdateStatus(ctx context.Context, id string, status domain.ResourceStatus) error
	UpdateMonitoringState(ctx context.Context, id string, req UpdateMonitoringStateRequest) error
	UpdateMetadata(ctx context.Context, id string, req UpdateMetadataRequest) error
	FindScheduledResources(ctx context.Context) ([]*domain.Resource, error)
	ListResourcesByFilter(ctx context.Context, f dynquery.MonitorFilter, page, perPage int) ([]*domain.Resource, int, error)
	// Host link — additive. SetResourceHostID links a monitor to a
	// host; ClearResourceHostIDByHost unlinks every monitor of a host (host delete).
	SetResourceHostID(ctx context.Context, resourceID string, hostID *string) error
	ClearResourceHostIDByHost(ctx context.Context, hostID string) error
}

// ---------------------------------------------------------------------------
// Agent device monitoring
// ---------------------------------------------------------------------------

// HostRepository persists monitored hosts and their denormalized latest snapshot.
type HostRepository interface {
	Create(ctx context.Context, h *domain.Host) error
	FindByID(ctx context.Context, id string) (*domain.Host, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Host, error)
	Count(ctx context.Context) (int64, error)
	Delete(ctx context.Context, id string) error
	UpdateSnapshot(ctx context.Context, h *domain.Host) error
}

// HostAlertStateRepository persists per-host agent-down alert state (spec 083)
// so alerts fire once per offline episode and survive restarts.
type HostAlertStateRepository interface {
	// Get returns the state for a host, or repository.ErrNotFound if none exists.
	Get(ctx context.Context, hostID string) (*domain.HostAlertState, error)
	// Upsert inserts or updates the state row for a host.
	Upsert(ctx context.Context, s *domain.HostAlertState) error
}

// HostCredentialRepository persists per-host bearer credentials (hash only).
type HostCredentialRepository interface {
	Create(ctx context.Context, c *domain.HostCredential) error
	FindActiveByHash(ctx context.Context, hash string) (*domain.HostCredential, error)
	ListByHost(ctx context.Context, hostID string) ([]*domain.HostCredential, error)
	DeactivateByID(ctx context.Context, id string) error
	DeactivateAllForHost(ctx context.Context, hostID string) error
	TouchLastUsed(ctx context.Context, id string, at time.Time) error
	DeleteByHost(ctx context.Context, hostID string) error
}

// HostEventRepository persists kernel events reported by host agents (spec 090).
//
// Events have their own retention, longer than metrics and never thinned
// (ADR 0011): metrics are dense and individually cheap, a kernel event is rare,
// discrete, and is the point of the feature.
type HostEventRepository interface {
	Create(ctx context.Context, e *domain.HostEvent) error
	// ListByHost returns a host's events newest first, bounded by limit.
	ListByHost(ctx context.Context, hostID string, limit int) ([]*domain.HostEvent, error)
	// ListInWindow returns a host's events that occurred within [from, to),
	// newest first, bounded by limit.
	//
	// Half-open on purpose, matching how the incident host context treats the
	// same window: an event landing exactly on the far edge belongs to one
	// window and not to two.
	ListInWindow(ctx context.Context, hostID string, from, to time.Time, limit int) ([]*domain.HostEvent, error)
	DeleteOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
	DeleteByHost(ctx context.Context, hostID string) error
}

// ResourceHealthRepository persists the latest database health per monitor
// (spec 088). No List: nothing ever enumerates this table, and it must never be
// loaded on a monitor list path.
type ResourceHealthRepository interface {
	// Upsert replaces the monitor's record. There is at most one per monitor, so
	// storage stays constant no matter how long a monitor runs.
	Upsert(ctx context.Context, h *domain.ResourceHealth) error
	// FindByResourceID returns nil, nil when the monitor has no record --
	// absence is expressed by absence, never by a zero-filled struct.
	FindByResourceID(ctx context.Context, resourceID string) (*domain.ResourceHealth, error)
	// DeleteByResourceID clears the record when a check collected nothing, so
	// stale figures never pass as current.
	DeleteByResourceID(ctx context.Context, resourceID string) error
}

// HostMetricsRepository persists and prunes host metric samples.
type HostMetricsRepository interface {
	Insert(ctx context.Context, s *domain.HostMetricSample) error
	ListInRange(ctx context.Context, hostID string, from, to time.Time) ([]*domain.HostMetricSample, error)
	// AggregateWindow reduces a bounded time window to its peaks and sample count.
	// The numeric peaks are computed by the database; the disk documents come back
	// undecided so the caller can pick the worst mount (spec 089, FR-021/FR-021a).
	// Returns nil, nil when the window holds no samples — absence is expressed by
	// absence, never by a zero-filled aggregate.
	AggregateWindow(ctx context.Context, hostID string, from, to time.Time) (*domain.HostMetricsWindowAggregate, error)
	DeleteOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
	DeleteByHost(ctx context.Context, hostID string) error
	Decimate(ctx context.Context, cutoff time.Time) (int64, error)
}

// ComponentRepository manages logical component groups.
type ComponentRepository interface {
	Create(ctx context.Context, c *domain.Component) (*domain.Component, error)
	FindByID(ctx context.Context, id string) (*domain.Component, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Component, error)
	Update(ctx context.Context, c *domain.Component) error
	Delete(ctx context.Context, id string) error
	UpdateLastNotificationStatus(ctx context.Context, id string, status domain.ComponentStatus) error
}

// IncidentRepository manages incidents (unresolved vs resolved).
type IncidentRepository interface {
	Create(ctx context.Context, i *domain.Incident) (*domain.Incident, error)
	FindByID(ctx context.Context, id string) (*domain.Incident, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Incident, error)
	Update(ctx context.Context, i *domain.Incident) error
	Delete(ctx context.Context, id string) error
	FindUnresolved(ctx context.Context, limit, offset int) ([]*domain.Incident, error)
	FindByResource(ctx context.Context, resourceID string, limit, offset int) ([]*domain.Incident, error)
	GetIncidentStats(ctx context.Context, hours int) (int, int, error)
	FindActiveByResourceID(ctx context.Context, resourceID string) (*domain.Incident, error)
	HasActiveIncident(ctx context.Context) (bool, error)
	FindLastResolved(ctx context.Context) (*domain.Incident, error)
	CountByResourceID(ctx context.Context, resourceID string) (int64, error)
	ListIncidentsByFilter(ctx context.Context, f dynquery.IncidentFilter, page, perPage int) ([]*domain.Incident, int, error)
}

// IncidentEventStepRepository manages lifecycle steps.
type IncidentEventStepRepository interface {
	Create(ctx context.Context, s *domain.IncidentEventStep) (*domain.IncidentEventStep, error)
	FindByID(ctx context.Context, id string) (*domain.IncidentEventStep, error)
	FindLastByIncidentAndStep(ctx context.Context, incidentID string, step domain.IncidentEventStepType) (*domain.IncidentEventStep, error)
	List(ctx context.Context, limit, offset int) ([]*domain.IncidentEventStep, error)
	// ListByIncident returns the whole timeline of one incident, newest first.
	ListByIncident(ctx context.Context, incidentID string) ([]*domain.IncidentEventStep, error)
	Update(ctx context.Context, s *domain.IncidentEventStep) error
	Delete(ctx context.Context, id string) error
}

// NotificationRepository handles notification events.
type NotificationRepository interface {
	Create(ctx context.Context, n *domain.NotificationEvent) error
	FindByID(ctx context.Context, id string) (*domain.NotificationEvent, error)
	List(ctx context.Context, limit, offset int) ([]*domain.NotificationEvent, error)
	Update(ctx context.Context, n *domain.NotificationEvent) error
	Delete(ctx context.Context, id string) error
	FindPending(ctx context.Context, limit, offset int) ([]*domain.NotificationEvent, error)
	ClaimPending(ctx context.Context, id, claimOwner string, claimedAt time.Time) (bool, error)
	MarkAsSent(ctx context.Context, id string, processedAt time.Time) error
	MarkAsFailed(ctx context.Context, id, lastError string, processedAt time.Time) error
	MarkAsExpired(ctx context.Context, id, lastError string, processedAt time.Time) error
}

// MonitoringActivityRepository manages monitoring activity records.
type MonitoringActivityRepository interface {
	Create(ctx context.Context, activity *domain.MonitoringActivity) error
	List(ctx context.Context, limit, offset int) ([]*domain.MonitoringActivity, error)
	FindByResourceID(ctx context.Context, resourceID string, limit, offset int) ([]*domain.MonitoringActivity, error)
	CountTransitionsInWindow(ctx context.Context, resourceID string, windowStart time.Time) (int, error)
	GetUptimeStats(ctx context.Context, resourceID string) ([]domain.UptimeStat, error)
	GetRecentResponseTimes(ctx context.Context, resourceID string, limit int) ([]domain.ResponseTimePoint, error)
	GetGlobalUptimeStats(ctx context.Context, hours int) (float64, error)
	GetUptimeByWindow(ctx context.Context, resourceID string, hours int) (*float64, error)
	GetAvgResponseTimeByWindow(ctx context.Context, resourceID string, hours int) (*int, error)
}

// ResourceScheduler defines the interface for scheduling monitoring tasks
// at the service layer (schedule/unschedule with domain.Resource).
// Named ResourceScheduler to avoid collision with the full Scheduler interface.
type ResourceScheduler interface {
	Schedule(ctx context.Context, r *domain.Resource) error
	Unschedule(ctx context.Context, resourceID string) error
}

// NotificationChannelRepository manages notification channels.
// ResourceCredentialRepository manages optional auth credentials for protocol-aware resources.
type ResourceCredentialRepository interface {
	Get(ctx context.Context, resourceID string) (*domain.ResourceCredential, error)
	Upsert(ctx context.Context, cred *domain.ResourceCredential) error
	Delete(ctx context.Context, resourceID string) error
	Exists(ctx context.Context, resourceID string) (bool, error)
}

type NotificationChannelRepository interface {
	Create(ctx context.Context, channel *domain.NotificationChannel) error
	FindByID(ctx context.Context, id string) (*domain.NotificationChannel, error)
	List(ctx context.Context, limit, offset int) ([]*domain.NotificationChannel, error)
	Update(ctx context.Context, channel *domain.NotificationChannel) error
	Delete(ctx context.Context, id string) error
	FindByType(ctx context.Context, channelType domain.NotificationChannelType) ([]*domain.NotificationChannel, error)
	FindDefaultChannels(ctx context.Context) ([]*domain.NotificationChannel, error)
	FindByResourceID(ctx context.Context, resourceID string) ([]*domain.NotificationChannel, error)
	FindByComponentID(ctx context.Context, componentID string) ([]*domain.NotificationChannel, error)
	// Spec 060 follow-up — per-channel dispatch counters.
	MarkSent(ctx context.Context, channelID string, at time.Time) error
	MarkFailure(ctx context.Context, channelID string, at time.Time) error
	// Enable clears a channel's disabled state (spec 095).
	Enable(ctx context.Context, id string) error
	// ListForScan returns every channel with its configuration decrypted row
	// by row (spec 094). A row that cannot be decrypted is returned with
	// DecryptErr set and no Config, instead of failing the whole list as List
	// does; an error is returned only when the query itself fails.
	ListForScan(ctx context.Context) ([]ChannelScanRow, error)
}

// ChannelScanRow is one channel as seen by a personal-data scan: either its
// decrypted configuration, or the reason it could not be read.
type ChannelScanRow struct {
	Channel    *domain.NotificationChannel
	DecryptErr error
}

// MaintenanceRepository manages maintenance windows.
type MaintenanceRepository interface {
	Create(ctx context.Context, m *domain.Maintenance) (*domain.Maintenance, error)
	FindByID(ctx context.Context, id string) (*domain.Maintenance, error)
	List(ctx context.Context, status string, limit, offset int) ([]*domain.Maintenance, error)
	Update(ctx context.Context, m *domain.Maintenance) error
	Delete(ctx context.Context, id string) error
	FindActiveForResource(ctx context.Context, resourceID string, now time.Time) ([]*domain.Maintenance, error)
	// HasEndedForResource reports whether a window of the monitor ended after
	// since and no later than now.
	HasEndedForResource(ctx context.Context, resourceID string, since, now time.Time) (bool, error)
}

// StatusPageSettingsRepository manages status page configuration.
type StatusPageSettingsRepository interface {
	Get(ctx context.Context) (*domain.StatusPageSettings, error)
	Upsert(ctx context.Context, settings *domain.StatusPageSettings) error
}

// UserRepository manages user accounts and authentication.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	// List returns every account, ordered by email (spec 095).
	List(ctx context.Context) ([]*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
	UpdatePassword(ctx context.Context, userID string, hashedPassword string) error
	UpdateLastLogin(ctx context.Context, userID string) error
	UpdateTwoFactorSecret(ctx context.Context, userID string, secret string, enabled bool) error
	// UpdateTwoFactorBackupCodes replaces the stored (hashed) backup-code set;
	// nil clears it.
	UpdateTwoFactorBackupCodes(ctx context.Context, userID string, codes []byte) error
	// SwapTwoFactorBackupCodes writes next only when the stored set still
	// equals expected (compare-and-swap) and reports whether it did. It is
	// how a backup code is consumed exactly once.
	SwapTwoFactorBackupCodes(ctx context.Context, userID string, expected, next []byte) (bool, error)
}

// APIKeyRepository manages API key persistence and lookup.
type APIKeyRepository interface {
	Create(ctx context.Context, key *domain.APIKey) error
	FindByID(ctx context.Context, id, userID string) (*domain.APIKey, error)
	FindByKeyHash(ctx context.Context, keyHash string) (*domain.APIKey, error)
	ListByUserID(ctx context.Context, userID string) ([]domain.APIKey, error)
	UpdateLastUsed(ctx context.Context, id string, at time.Time, ip string) error
	Revoke(ctx context.Context, id, userID string) error
	CountByUserID(ctx context.Context, userID string) (int64, error)
}

// IncidentDiagnosticsRepository manages detailed diagnostic information for incidents.
type IncidentDiagnosticsRepository interface {
	Create(ctx context.Context, d *domain.IncidentDiagnostics) (*domain.IncidentDiagnostics, error)
	FindByIncidentID(ctx context.Context, incidentID string) (*domain.IncidentDiagnostics, error)
	Update(ctx context.Context, d *domain.IncidentDiagnostics) error
	Delete(ctx context.Context, id string) error
}

// ExpiryNotificationLogRepository manages deduplication records for expiry alerts.
type ExpiryNotificationLogRepository interface {
	CountByKey(ctx context.Context, resourceID, expiryType string, threshold int) (int64, error)
	Create(ctx context.Context, log *domain.ExpiryNotificationLog) error
	DeleteByResourceIDAndType(ctx context.Context, resourceID, expiryType string) error
	DeleteOlderThan(ctx context.Context, cutoff time.Time) error
}

// DashboardRepository persists custom dashboards. Config-only.
type DashboardRepository interface {
	Create(ctx context.Context, d *domain.Dashboard) (*domain.Dashboard, error)
	FindByID(ctx context.Context, id string) (*domain.Dashboard, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Dashboard, error)
	Update(ctx context.Context, d *domain.Dashboard) error
	UpdateWidgets(ctx context.Context, id string, widgets []domain.WidgetInstance, at time.Time) error
	Delete(ctx context.Context, id string) error
}

// AnnouncementRepository persists operator announcement banners (option 2).
type AnnouncementRepository interface {
	Create(ctx context.Context, a *domain.Announcement) (*domain.Announcement, error)
	ListActive(ctx context.Context) ([]*domain.Announcement, error)
	Delete(ctx context.Context, id string) error
}

// ReportSettingsRepository persists the single instance-wide monthly-report
// configuration. Get returns repository.ErrNotFound when unsaved.
type ReportSettingsRepository interface {
	Get(ctx context.Context) (*domain.ReportSettings, error)
	Upsert(ctx context.Context, s *domain.ReportSettings) (*domain.ReportSettings, error)
}

// ReportHistoryRepository persists generated monthly reports.
type ReportHistoryRepository interface {
	Create(ctx context.Context, r *domain.ReportHistory) (*domain.ReportHistory, error)
	ListRecent(ctx context.Context, limit int) ([]*domain.ReportHistory, error)
	// ListByRecipient returns reports sent to a normalised address (spec 094).
	ListByRecipient(ctx context.Context, email string) ([]*domain.ReportHistory, error)
	FindByPeriod(ctx context.Context, period string) (*domain.ReportHistory, error)
}

// NotificationFeedRepository persists in-app notification-feed items.
// Distinct from NotificationRepository (outbound dispatch events).
type NotificationFeedRepository interface {
	Create(ctx context.Context, n *domain.FeedNotification) (*domain.FeedNotification, error)
	ListForUser(ctx context.Context, userID string, category *string, limit, offset int) ([]*domain.FeedNotification, error)
	CountForUser(ctx context.Context, userID string, category *string) (int64, error)
	MarkRead(ctx context.Context, id string, at time.Time) (int64, error)
	MarkAllRead(ctx context.Context, userID string, before, at time.Time) (int64, error)
	DeleteOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
	// ListUnreadForEscalation returns instance-wide unread notifications in the
	// given categories with occurred_at <= cutoff, newest first (spec 083 US2).
	ListUnreadForEscalation(ctx context.Context, categories []string, cutoff time.Time, limit int) ([]*domain.FeedNotification, error)
	// CountUnreadForEscalation counts the same qualifying set.
	CountUnreadForEscalation(ctx context.Context, categories []string, cutoff time.Time) (int, error)
}

// NotificationEscalationStateRepository persists the unread-digest high-water
// mark (single row) so the digest is not re-sent while unchanged (spec 083 US2).
type NotificationEscalationStateRepository interface {
	// Get returns the state, or repository.ErrNotFound if none exists yet.
	Get(ctx context.Context) (*domain.NotificationEscalationState, error)
	Upsert(ctx context.Context, s *domain.NotificationEscalationState) error
}

// SessionRepository — spec 059 FR-008/009/009a.
type SessionRepository interface {
	Create(ctx context.Context, s *domain.Session) error
	FindByID(ctx context.Context, id string) (*domain.Session, error)
	ListActiveByUser(ctx context.Context, userID string) ([]*domain.Session, error)
	// ListAllByUser includes revoked sessions (spec 094 inventory).
	ListAllByUser(ctx context.Context, userID string) ([]*domain.Session, error)
	UpdateLastActive(ctx context.Context, id string, at time.Time) error
	Revoke(ctx context.Context, id string, at time.Time) error
	RevokeAllExcept(ctx context.Context, userID, currentSessionID string, at time.Time) (int64, error)
}

// TwoFactorResetTokenRepository — spec 059 FR-012a magic-link recovery.
type TwoFactorResetTokenRepository interface {
	Create(ctx context.Context, t *domain.TwoFactorResetToken) error
	ConsumeByHash(ctx context.Context, tokenHash string, at time.Time) (*domain.TwoFactorResetToken, error)
	CountRecentByUser(ctx context.Context, userID string, since time.Time) (int64, error)
	DeleteExpired(ctx context.Context, cutoff time.Time) error
}

// EscalationRepository — spec 059 FR-023..FR-026a.
type EscalationRepository interface {
	Create(ctx context.Context, p *domain.EscalationPolicy) error
	FindByID(ctx context.Context, id string) (*domain.EscalationPolicy, error)
	List(ctx context.Context) ([]*domain.EscalationPolicy, error)
	Update(ctx context.Context, p *domain.EscalationPolicy) error
	Delete(ctx context.Context, id string) error
	Reorder(ctx context.Context, order []string) error
	NextPriority(ctx context.Context) (int, error)
}

// EscalationRunRepository stores the chain of each incident and its messages
// (spec 101). Every write that moves a chain requires it to be live, so a
// resolution or an acknowledgement always wins.
type EscalationRunRepository interface {
	// InsertRun stores the chain unless the incident already has one.
	InsertRun(ctx context.Context, r *domain.EscalationRun) (inserted bool, err error)
	// GetRun returns repository.ErrNotFound when the incident was not evaluated.
	GetRun(ctx context.Context, incidentID string) (*domain.EscalationRun, error)
	// ListIncidentsWithoutRun returns open incidents that were never evaluated.
	ListIncidentsWithoutRun(ctx context.Context) ([]string, error)
	// ListRunsToHandle returns live chains, free of any lease, that have a step
	// due or a reason to end.
	ListRunsToHandle(ctx context.Context, now time.Time) ([]string, error)

	// TakeLease reserves a live chain for one caller until the given time.
	TakeLease(ctx context.Context, incidentID, owner string, now, until time.Time) (bool, error)
	// RenewLease returns false when the lease was lost or the chain has ended.
	RenewLease(ctx context.Context, incidentID, owner string, until time.Time) (bool, error)
	ReleaseLease(ctx context.Context, incidentID, owner string) error
	// Advance plans the next step and releases the lease. Hold does the same for
	// a step that must wait. Both need the lease.
	Advance(ctx context.Context, incidentID, owner string, nextStep int, due, now time.Time) (bool, error)
	Hold(ctx context.Context, incidentID, owner string, reason domain.EscalationHoldReason, now time.Time) (bool, error)
	// End ends a live chain; false when it had already ended.
	End(ctx context.Context, incidentID string, reason domain.EscalationEndReason, now time.Time) (bool, error)

	// InsertDelivery stores a row as given unless it exists.
	InsertDelivery(ctx context.Context, d *domain.StepDelivery) (inserted bool, err error)
	// ClaimDelivery reserves the right to send one message. It succeeds once per
	// incident, step and channel, and again for a row that is pending, or was
	// left "sending" since before stale.
	ClaimDelivery(ctx context.Context, d *domain.StepDelivery, stale time.Time) (bool, error)
	// FinishDelivery records the result of the claim made at d.AttemptedAt.
	FinishDelivery(ctx context.Context, d *domain.StepDelivery) error
	ListDeliveries(ctx context.Context, incidentID string) ([]domain.StepDelivery, error)
	// ListRecoveriesDue returns the recovery messages owed on resolved incidents.
	ListRecoveriesDue(ctx context.Context, stale time.Time) ([]domain.StepDelivery, error)
	// FailInterrupted closes the steps cut short on chains that have ended.
	FailInterrupted(ctx context.Context, stale, now time.Time) error

	// Figures covers the incidents opened since the given time.
	Figures(ctx context.Context, since time.Time) (domain.EscalationFigures, error)
}

// AcknowledgementRepository stores who took charge of an incident (spec 101).
type AcknowledgementRepository interface {
	// Acknowledge keeps the first acknowledgement; false when there was one.
	Acknowledge(ctx context.Context, a *domain.IncidentAcknowledgement) (bool, error)
	// GetAcknowledgement returns repository.ErrNotFound when there is none.
	GetAcknowledgement(ctx context.Context, incidentID string) (*domain.IncidentAcknowledgement, error)
	ListAcknowledgementsByUser(ctx context.Context, userID string) ([]domain.IncidentAcknowledgement, error)
}

// Custom-domain DNS state has been folded into StatusPageSettings — see
// migration 0018. The standalone CustomDomainRepository has been removed.

// UptimeDailyAggRepository — spec 060 FR-004 / FR-008 / FR-026.
// Persists per-resource, per-UTC-day uptime aggregates produced by the cron.
type UptimeDailyAggRepository interface {
	// Upsert inserts or updates the row for (ResourceID, Day).
	Upsert(ctx context.Context, agg *domain.UptimeDailyAgg) error
	// FindRange returns aggregates for the given resources between [from, to] (inclusive).
	FindRange(ctx context.Context, resourceIDs []string, from, to time.Time) ([]*domain.UptimeDailyAgg, error)
	// FindForResource returns the daily aggregates of one resource over [from, to].
	FindForResource(ctx context.Context, resourceID string, from, to time.Time) ([]*domain.UptimeDailyAgg, error)
	// FindEarliestDay returns the smallest Day across all resources.
	// Returns the zero time when the table is empty.
	FindEarliestDay(ctx context.Context) (time.Time, error)
}

// IncidentUpdateRepository — spec 060 / US7. Persists per-incident lifecycle
// status updates (investigating / identified / monitoring / resolved).
type IncidentUpdateRepository interface {
	Create(ctx context.Context, u *domain.IncidentUpdate) (*domain.IncidentUpdate, error)
	FindByID(ctx context.Context, id string) (*domain.IncidentUpdate, error)
	ListByIncident(ctx context.Context, incidentID string) ([]*domain.IncidentUpdate, error)
	// ListByPostedBy returns the updates one user authored (spec 094).
	ListByPostedBy(ctx context.Context, userID string) ([]*domain.IncidentUpdate, error)
	Update(ctx context.Context, u *domain.IncidentUpdate) error
	Delete(ctx context.Context, id string) error
}

// ErasureRepository applies an erasure plan in one transaction and finds
// earlier erasures of the same address by fingerprint (spec 095).
type ErasureRepository interface {
	Apply(ctx context.Context, plan domain.ErasurePlan) error
	FindRecordsByFingerprint(ctx context.Context, fingerprint string) ([]domain.ErasureRecord, error)
	// AnyRecords reports whether at least one erasure record exists (spec 097:
	// start-up guard on the fingerprint key).
	AnyRecords(ctx context.Context) (bool, error)
}

// RekeyTarget names one encrypted column handled by `ogoune rekey` (spec 097).
type RekeyTarget string

const (
	RekeyChannelConfig     RekeyTarget = "notification_channels.config"
	RekeyCredentialPasswd  RekeyTarget = "resource_credentials.password"
	RekeyCredentialOptions RekeyTarget = "resource_credentials.options"
	// RekeyTwoFactorSecret is users.two_factor_secret (spec 098). Unlike the
	// other targets its pre-098 form is clear text, not legacy ciphertext.
	RekeyTwoFactorSecret RekeyTarget = "users.two_factor_secret"
	RekeyCloudToken      RekeyTarget = "cloud_connections.token_enc"
)

// RekeyTargets lists every encrypted column, in processing order.
func RekeyTargets() []RekeyTarget {
	return []RekeyTarget{RekeyChannelConfig, RekeyCredentialPasswd, RekeyCredentialOptions, RekeyTwoFactorSecret, RekeyCloudToken}
}

// RekeyValue is one stored (still encrypted) value.
type RekeyValue struct {
	ID    string
	Value []byte
}

// RekeyRepository gives raw access to encrypted columns, bypassing the
// decrypting wrappers. Writes are compare-and-swap.
type RekeyRepository interface {
	// ListEncrypted returns up to limit values with id > afterID, ordered by id.
	// Empty/NULL values are returned too; callers skip them.
	ListEncrypted(ctx context.Context, target RekeyTarget, afterID string, limit int) ([]RekeyValue, error)
	// SwapEncrypted sets the column to newValue only if it still equals
	// oldValue; swapped=false means a concurrent change.
	SwapEncrypted(ctx context.Context, target RekeyTarget, id string, oldValue, newValue []byte) (swapped bool, err error)
}

// LocationRepository stores probe locations, their assignment to monitors, the
// per-round results and the work queue probes pull from (spec 099).
type LocationRepository interface {
	// Locations.
	Create(ctx context.Context, l *domain.Location) error
	FindByID(ctx context.Context, id string) (*domain.Location, error)
	// FindActiveByCredentialHash returns the active location owning the hash.
	FindActiveByCredentialHash(ctx context.Context, hash string) (*domain.Location, error)
	List(ctx context.Context) ([]*domain.Location, error)
	Update(ctx context.Context, l *domain.Location) error // name, is_active
	UpdateCredential(ctx context.Context, id, hash, prefix string) error
	Delete(ctx context.Context, id string) error
	// TouchSeen records a poll: last seen, declared capabilities, state=online.
	TouchSeen(ctx context.Context, id string, at time.Time, capabilities []string) error
	UpdateLiveness(ctx context.Context, id, state string, offlineSince *time.Time, alerted bool) error

	// Assignments.
	ListAssignments(ctx context.Context, resourceID string) ([]domain.ResourceLocation, error)
	// ReplaceAssignments swaps a monitor's assignments and its required number
	// (nil removes the rule, meaning a majority) atomically.
	ReplaceAssignments(ctx context.Context, resourceID string, assignments []domain.ResourceLocation, required *int) error
	GetRequired(ctx context.Context, resourceID string) (*int, error)
	ListResourcesForLocation(ctx context.Context, locationID string) ([]string, error)
	// RemoveLocationAssignments deletes every assignment of a location and
	// returns the monitors that had it.
	RemoveLocationAssignments(ctx context.Context, locationID string) ([]string, error)
	HasRemote(ctx context.Context, resourceID string) (bool, error)
	MarkUnsupportedAlerted(ctx context.Context, resourceID, locationID string) error

	// Rounds.
	CreateRound(ctx context.Context, r *domain.CheckRound) error
	CloseRound(ctx context.Context, id string, outcome domain.RoundOutcome, at time.Time) error
	// InsertResult stores one location's result; inserted=false when that
	// (round, location) already has one (duplicate ignored).
	InsertResult(ctx context.Context, r *domain.RoundResult) (inserted bool, err error)
	ListResults(ctx context.Context, roundID string) ([]domain.RoundResult, error)
	// LatestResults returns, for a monitor, each location's most recent result.
	LatestResults(ctx context.Context, resourceID string) ([]domain.RoundResult, error)
	// RoundOf returns the round a request belongs to and whether it is closed.
	FindRound(ctx context.Context, id string) (*domain.CheckRound, error)
	DeleteRoundsBefore(ctx context.Context, before time.Time) error

	// Work queue.
	EnqueueRequest(ctx context.Context, q *domain.LocationRequest) error
	// ClaimPending claims up to limit unexpired, unclaimed requests for a
	// location; each request is claimed exactly once.
	ClaimPending(ctx context.Context, locationID string, now time.Time, limit int) ([]domain.LocationRequest, error)
	FindRequest(ctx context.Context, id string) (*domain.LocationRequest, error)
	DeleteExpiredRequests(ctx context.Context, before time.Time) error
}

// CloudConnectionRepository stores cloud connections (spec 100). Only
// GetToken returns the (still encrypted) token; every other read omits it.
type CloudConnectionRepository interface {
	Create(ctx context.Context, c *domain.CloudConnection) error // ErrDuplicate on name or token fingerprint
	FindByID(ctx context.Context, id string) (*domain.CloudConnection, error)
	List(ctx context.Context) ([]*domain.CloudConnection, error)
	ListByCreator(ctx context.Context, userID string) ([]*domain.CloudConnection, error)
	// GetToken returns the encrypted token envelope.
	GetToken(ctx context.Context, id string) ([]byte, error)
	// FindIDByFingerprint returns the id of the connection holding that token, or ErrNotFound.
	FindIDByFingerprint(ctx context.Context, provider domain.CloudProvider, fingerprint string) (string, error)
	Rename(ctx context.Context, id, name string) error                 // ErrDuplicate on name clash
	ReplaceToken(ctx context.Context, c *domain.CloudConnection) error // token_enc, fingerprint, ro flag, status
	SetStatus(ctx context.Context, c *domain.CloudConnection) error    // status, reason, ro flag, last used
	// Delete removes the connection and clears the connection id on its origins, atomically.
	Delete(ctx context.Context, id string) error
}

// ResourceOriginRepository stores where imported monitors came from (spec 100).
type ResourceOriginRepository interface {
	// Insert returns ErrDuplicate when (provider, key) already belongs to a live monitor.
	// Origins left behind by deleted monitors are freed first.
	Insert(ctx context.Context, o *domain.ResourceOrigin) error
	ListLive(ctx context.Context, provider domain.CloudProvider) ([]*domain.ResourceOrigin, error)
	CountLiveByConnection(ctx context.Context, connectionID string) (int, error)
	// FindByResource returns the origin of one live monitor, or repository.ErrNotFound
	// when the monitor was not imported from a cloud account.
	FindByResource(ctx context.Context, resourceID string) (*domain.ResourceOrigin, error)
}
