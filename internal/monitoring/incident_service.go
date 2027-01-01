package monitoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/denisakp/ogoune/internal/correlation"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/notifier"
	"github.com/hibiken/asynq"
)

// IncidentUpdateSeeder is the minimal surface the incident lifecycle needs
// to seed user-facing status updates. Defined inline to
// avoid pulling internal/service into the monitoring package.
type IncidentUpdateSeeder interface {
	AutoSeedOnDetect(ctx context.Context, incidentID, message string)
	AutoSeedOnResolve(ctx context.Context, incidentID, message string)
}

// IncidentService manages incident creation and resolution with dynamic notification dispatch.
// It creates incidents only after 3 consecutive failures and tracks the full lifecycle.
// Notifications are sent via user-configured notification channels (SMTP, Webhook, etc.).
type IncidentService struct {
	incidents            port.IncidentRepository
	eventSteps           port.IncidentEventStepRepository
	notifications        port.NotificationRepository
	notificationChannels port.NotificationChannelRepository
	diagnostics          port.IncidentDiagnosticsRepository
	components           port.ComponentRepository
	updates              IncidentUpdateSeeder
	notificationEmitter  NotificationEmitter
	client               *asynq.Client
	// correlator attaches the causal narrative to down notifications
	// (spec 091). Optional: nil means alerts read exactly as they did before,
	// and no query is spent finding that out.
	correlator *correlation.Correlator
	// hosts is read once per incident creation to freeze the host's capability
	// declaration onto the incident (spec 093). Optional: nil means every
	// incident records "not known", which is also what a lookup failure yields.
	hosts port.HostRepository
	// notifierOpts tune every notifier this service builds: the public base URL
	// (so PagerDuty can link back to the incident, spec 096) and, in tests, an
	// endpoint override.
	notifierOpts []notifier.Option
	// escalation runs the policies (spec 101). Optional: nil means incidents
	// behave as if no policy existed.
	escalation Escalation
}

// Escalation is what the incident lifecycle asks of the escalation engine. None
// of it returns an error: a failing escalation never blocks an incident.
type Escalation interface {
	// EnsureStarted gives a new incident its chain.
	EnsureStarted(ctx context.Context, incident *domain.Incident)
	// Resolved ends the chain. True means a policy ran: each recovery message
	// must then be reserved with TakeRecovery.
	Resolved(ctx context.Context, incidentID string) bool
	// TakeRecovery returns false when the engine sends the message itself.
	TakeRecovery(ctx context.Context, incidentID string, ch *domain.NotificationChannel) (take bool, done func(error))
	IsAcknowledged(ctx context.Context, incidentID string) bool
	// Wake sends what the engine owes now rather than at its next scan.
	Wake()
}

// WithEscalation attaches the escalation engine.
func (s *IncidentService) WithEscalation(e Escalation) *IncidentService {
	s.escalation = e
	return s
}

// SendToChannel sends one message and records nothing. Used by the escalation
// engine, which keeps its own records.
func (s *IncidentService) SendToChannel(ctx context.Context, ch *domain.NotificationChannel, p notifier.NotificationPayload) error {
	return s.dispatchNotification(ctx, p, ch)
}

// Explain returns the cause found on the host of the monitor, or nil.
func (s *IncidentService) Explain(ctx context.Context, incident *domain.Incident) *domain.IncidentExplanation {
	return s.explainIncident(ctx, incident)
}

// UsualChannels returns the channels alerted without any policy. With an error,
// the list may come from a later level than it should.
func (s *IncidentService) UsualChannels(ctx context.Context, r *domain.Resource) ([]*domain.NotificationChannel, error) {
	return s.findUsualChannels(ctx, r)
}

// NotificationEmitter is the optional in-app notification-feed producer.
// Implemented by *service.NotificationFeedService. Emission is fire-and-forget.
type NotificationEmitter interface {
	Emit(ctx context.Context, n domain.EmittedNotification) error
}

// NewIncidentService creates a new incident service with the given dependencies.
func NewIncidentService(
	incidents port.IncidentRepository,
	eventSteps port.IncidentEventStepRepository,
	notifications port.NotificationRepository,
	notificationChannels port.NotificationChannelRepository,
	diagnostics port.IncidentDiagnosticsRepository,
	client *asynq.Client,
) *IncidentService {
	return &IncidentService{
		incidents:            incidents,
		eventSteps:           eventSteps,
		notifications:        notifications,
		notificationChannels: notificationChannels,
		diagnostics:          diagnostics,
		client:               client,
	}
}

// WithPublicBaseURL gives notifiers that link back to Ogoune the instance's
// public address (APP_BASE_URL).
func (s *IncidentService) WithPublicBaseURL(u string) *IncidentService {
	s.notifierOpts = append(s.notifierOpts, notifier.WithPublicBaseURL(u))
	return s
}

// WithNotifierOptions adds raw notifier options; used by tests.
func (s *IncidentService) WithNotifierOptions(opts ...notifier.Option) *IncidentService {
	s.notifierOpts = append(s.notifierOpts, opts...)
	return s
}

// WithCorrelator wires the optional causal-narrative correlator (spec 091).
// Attached rather than passed in, so both existing constructor call sites keep
// their signatures.
func (s *IncidentService) WithCorrelator(c *correlation.Correlator) *IncidentService {
	s.correlator = c
	return s
}

// WithHosts wires the host lookup that lets an incident freeze what the host's
// agent could observe when the incident opened (spec 093). Attached rather
// than passed in, for the same reason as WithCorrelator.
func (s *IncidentService) WithHosts(h port.HostRepository) *IncidentService {
	s.hosts = h
	return s
}

// freezeHostCapabilities decides what the incident remembers about the host's
// observation capabilities, per the four-state table in spec 093:
//
//	no machine on the monitor            -> no_machine
//	host found, declaration present      -> declared, with a copy
//	host found, connected, no declaration -> not_reported
//	host found, never connected           -> not_known
//	lookup failed, or no lookup wired    -> not_known
//
// Recording cannot block creation: a failed lookup is logged and the incident
// is created with "not known", which is the truth about what was recorded.
func (s *IncidentService) freezeHostCapabilities(ctx context.Context, inc *domain.Incident) {
	state := domain.HostCapabilitiesNotKnown
	defer func() { inc.HostCapabilitiesState = &state }()

	if inc.HostID == nil {
		state = domain.HostCapabilitiesNoMachine
		return
	}
	if s.hosts == nil {
		return
	}
	host, err := s.hosts.FindByID(ctx, *inc.HostID)
	if err != nil {
		slog.Warn("incident: host lookup failed while freezing capabilities, recording as not known",
			"resource_id", inc.ResourceID, "host_id", *inc.HostID, "error", err)
		return
	}
	state = host.CapabilitiesState()
	if state == domain.HostCapabilitiesDeclared && host.Capabilities != nil {
		cp := *host.Capabilities
		inc.HostCapabilities = &cp
	}
}

// explainIncident resolves the causal narrative for a down alert, once.
//
// Called once per incident rather than once per channel: the answer does not
// depend on the channel, and paying for it per channel would multiply the cost
// by a number the operator controls.
//
// It never waits for a correlating event and never schedules a follow-up. An
// event that happened before the failure can still reach the backend after this
// alert goes out, because the agent pushes on its own interval; when that
// happens the incident page carries the explanation and the alert does not, and
// that divergence is the designed outcome (FR-011a-c). Delaying every down
// notification -- including the majority whose monitor has no host at all -- to
// close a gap the confirmation window already makes narrow would be a worse
// trade.
func (s *IncidentService) explainIncident(ctx context.Context, incident *domain.Incident) *domain.IncidentExplanation {
	if s.correlator == nil {
		return nil
	}
	return s.correlator.ForIncident(ctx, incident).Explanation
}

// SetUpdateSeeder wires the optional incident-update auto-seeder. When nil,
// the lifecycle silently skips public status updates.
func (s *IncidentService) SetUpdateSeeder(seeder IncidentUpdateSeeder) {
	s.updates = seeder
}

// SetComponentRepository sets the component repository for notification resolution
func (s *IncidentService) SetComponentRepository(repo port.ComponentRepository) {
	s.components = repo
}

// SetNotificationEmitter wires the optional in-app notification-feed producer.
// When nil, no feed notifications are emitted.
func (s *IncidentService) SetNotificationEmitter(e NotificationEmitter) {
	s.notificationEmitter = e
}

// emitFeedNotification publishes an incident feed notification fire-and-forget:
// it never blocks or fails incident handling; errors are logged only (SC-004).
func (s *IncidentService) emitFeedNotification(incident *domain.Incident, severity, title string) {
	if s.notificationEmitter == nil {
		return
	}
	deepLink := "/incidents/" + incident.ID
	payload, _ := json.Marshal(map[string]string{"incident_id": incident.ID, "resource_id": incident.ResourceID})
	n := domain.EmittedNotification{
		Category:   domain.NotificationCategoryIncident,
		Severity:   severity,
		Title:      title,
		DeepLink:   &deepLink,
		Payload:    payload,
		OccurredAt: time.Now(),
	}
	emitter := s.notificationEmitter
	go func() {
		if err := emitter.Emit(context.Background(), n); err != nil {
			slog.Warn("failed to emit incident feed notification", "incident_id", incident.ID, "error", err)
		}
	}()
}

// recordDetection persists what the incident opened with: the diagnostics
// (supplementary -- a failure is logged, never fatal) and the "detected"
// event step.
func (s *IncidentService) recordDetection(ctx context.Context, incident *domain.Incident, r *domain.Resource, result domain.CheckResult) {
	diag := s.buildIncidentDiagnostics(incident.ID, result, r)
	if _, err := s.diagnostics.Create(ctx, diag); err != nil {
		slog.Warn("failed to persist incident diagnostics", "incident_id", incident.ID, "error", err)
	} else {
		slog.Debug("persisted incident diagnostics", "incident_id", incident.ID)
	}

	detectedStep := &domain.IncidentEventStep{
		IncidentID: incident.ID,
		Step:       domain.IncidentEventStepDetected,
		Message:    stringPtr(fmt.Sprintf("Incident detected: %s", humanizeCause(incident.Cause)) + locationsSummary(result.Locations)),
	}
	if _, err := s.eventSteps.Create(ctx, detectedStep); err != nil {
		slog.Warn("failed to create detected event step", "incident_id", incident.ID, "error", err)
	}
}

// locationsSummary says, in the timeline, which locations failed, passed or did
// not report when the decision was taken (spec 099, FR-010). Empty for a monitor
// that checks from one place, so its timeline reads exactly as before.
func locationsSummary(views []domain.LocationOutcomeView) string {
	if len(views) == 0 {
		return ""
	}
	groups := map[domain.LocationOutcome][]string{}
	for _, v := range views {
		groups[v.Status] = append(groups[v.Status], v.Name)
	}
	var parts []string
	for _, k := range []struct {
		st    domain.LocationOutcome
		label string
	}{{domain.LocationDown, "failing"}, {domain.LocationUp, "passing"}, {domain.LocationSilent, "not reporting"}} {
		if n := groups[k.st]; len(n) > 0 {
			parts = append(parts, k.label+": "+strings.Join(n, ", "))
		}
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

const errFindIncidents = "failed to find incidents: %w"

// alertKind is what differs between a down alert and an up alert once the
// dispatch loop is written once: the notification event type, the event step
// recorded for the attempt, and the two words in its messages.
type alertKind struct {
	eventType domain.NotificationEventType
	step      domain.IncidentEventStepType
	label     string // "Down" / "Up"
	warn      string // log line when the channel rejects it
}

var (
	downAlert = alertKind{
		eventType: domain.NotificationEventTypeDown,
		step:      domain.IncidentEventStepDownAlert,
		label:     "Down",
		warn:      "failed to dispatch down notification",
	}
	upAlert = alertKind{
		eventType: domain.NotificationEventTypeUp,
		step:      domain.IncidentEventStepUpAlert,
		label:     "Up",
		warn:      "failed to dispatch resolution notification",
	}
)

// dispatchAlert sends one payload to one channel and records everything
// about the attempt: a pending notification event beforehand, an event step
// whatever the outcome, and the event and channel counters afterwards.
// The send error is returned for information only: an alert that could not be
// sent is a recorded fact about the incident, not a reason to abort the others.
func (s *IncidentService) dispatchAlert(ctx context.Context, incident *domain.Incident, channel *domain.NotificationChannel, kind alertKind, payload notifier.NotificationPayload) error {
	notificationEvent := &domain.NotificationEvent{
		IncidentID: incident.ID,
		Type:       kind.eventType,
		Status:     domain.NotificationEventStatusPending,
	}
	eventCreated := false
	if err := s.notifications.Create(ctx, notificationEvent); err != nil {
		slog.Warn("failed to create pending notification event", "incident_id", incident.ID, "error", err)
	} else {
		eventCreated = true
	}

	err := s.dispatchNotification(ctx, payload, channel)

	// Create event step for notification attempt (regardless of success/failure)
	statusMsg := "sent"
	if err != nil {
		statusMsg = "failed: " + notifier.SafeError(err) // the raw error holds the URL of the channel
		slog.Warn(kind.warn, "channel_id", channel.ID, "channel_type", channel.Type, "incident_id", incident.ID, "error", notifier.SafeError(err))
	}
	alertStep := &domain.IncidentEventStep{
		IncidentID: incident.ID,
		Step:       kind.step,
		Message:    stringPtr(fmt.Sprintf("%s notification %s via %s (%s): %s", kind.label, statusMsg, channel.Type, channel.Name, humanizeCause(incident.Cause))),
	}
	if _, stepErr := s.eventSteps.Create(ctx, alertStep); stepErr != nil {
		slog.Warn("failed to create alert event step", "incident_id", incident.ID, "error", stepErr)
	}

	if eventCreated {
		s.recordNotificationOutcome(ctx, notificationEvent.ID, channel.ID, err)
	}
	return err
}

// recordNotificationOutcome marks the notification event and bumps the
// channel's counters according to whether the dispatch succeeded.
func (s *IncidentService) recordNotificationOutcome(ctx context.Context, eventID, channelID string, dispatchErr error) {
	processedAt := time.Now()
	if dispatchErr != nil {
		if markErr := s.notifications.MarkAsFailed(ctx, eventID, notifier.SafeError(dispatchErr), processedAt); markErr != nil {
			slog.Warn("failed to mark notification event as failed", "notification_id", eventID, "error", markErr)
		}
		if markErr := s.notificationChannels.MarkFailure(ctx, channelID, processedAt); markErr != nil {
			slog.Warn("failed to bump channel failure counter", "channel_id", channelID, "error", markErr)
		}
		return
	}
	if markErr := s.notifications.MarkAsSent(ctx, eventID, processedAt); markErr != nil {
		slog.Warn("failed to mark notification event as sent", "notification_id", eventID, "error", markErr)
	}
	if markErr := s.notificationChannels.MarkSent(ctx, channelID, processedAt); markErr != nil {
		slog.Warn("failed to bump channel last_sent_at", "channel_id", channelID, "error", markErr)
	}
}

// CreateIncident creates a new incident when a resource reaches 3 consecutive failures.
// It checks for existing active incidents, creates event steps, and dispatches notifications
// to all configured notification channels associated with the resource.
func (s *IncidentService) CreateIncident(ctx context.Context, r *domain.Resource, result domain.CheckResult) error {
	if r == nil {
		return fmt.Errorf("resource cannot be nil")
	}

	// An active incident (ResolvedAt nil) means this is a reconciliation, not
	// a new failure; creating a second one would double every alert.
	active, err := s.findActiveIncident(ctx, r.ID, 1)
	if err != nil {
		return fmt.Errorf("failed to check for existing incidents: %w", err)
	}
	if active != nil {
		slog.Info("active incident already exists, skipping creation",
			"incident_id", active.ID, "resource_id", r.ID, "started_at", active.StartedAt.Format(time.RFC3339))
		return nil
	}

	slog.Info("creating new incident", "resource_id", r.ID, "failure_count", r.FailureCount)

	// Extract cause from result - this is the structured failure reason
	cause := extractCause(result)

	// Create new incident
	incident := &domain.Incident{
		ResourceID: r.ID,
		Resource:   *r,
		Cause:      cause,
		ResolvedAt: nil, // nil means active
		StartedAt:  time.Now(),
		Details:    []byte(result.ResponseData),
		// The machine as it is RIGHT NOW, frozen onto the incident (spec 092).
		// Resolved through the monitor at read time, this was rewritten every
		// time a monitor moved -- a postmortem describing a machine that was
		// never involved. HostLinkRecorded is set unconditionally: "we looked
		// and there was none" is a fact too, and it is the one that must never
		// fall back to whatever the monitor points at later.
		HostID:           r.HostID,
		HostLinkRecorded: true,
	}
	// What that machine's agent could observe, frozen alongside it (spec 093):
	// the difference, in a postmortem, between "no kernel events" as evidence
	// and as a blind spot. Never updated afterwards.
	s.freezeHostCapabilities(ctx, incident)

	if _, err := s.incidents.Create(ctx, incident); err != nil {
		return fmt.Errorf("failed to create incident: %w", err)
	}

	slog.Info("incident created", "incident_id", incident.ID, "resource_id", r.ID, "cause", cause)

	// Before the usual alerts, which can take long: a crash meanwhile must not
	// lose the chain. It only writes to the database.
	if s.escalation != nil {
		s.escalation.EnsureStarted(ctx, incident)
	}

	// Spec 072: surface in the in-app feed (fire-and-forget, never blocks).
	s.emitFeedNotification(incident, domain.NotificationSeverityError, fmt.Sprintf("%s is down", r.Name))

	s.recordDetection(ctx, incident, r, result)

	// Seed the first public-facing status update (US7).
	if s.updates != nil {
		s.updates.AutoSeedOnDetect(ctx, incident.ID, "")
	}

	if _, err := s.eventSteps.FindLastByIncidentAndStep(ctx, incident.ID, domain.IncidentEventStepDownAlert); err == nil {
		slog.Info("down alert already exists, skipping duplicate dispatch", "incident_id", incident.ID)
		return nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("failed to verify prior down alert event step: %w", err)
	}

	// Fetch notification channels associated with this resource using the resolution hierarchy
	channels := s.resolveNotificationChannels(ctx, r)
	if len(channels) == 0 {
		slog.Warn("incident created but no notification channels configured", "incident_id", incident.ID, "resource_id", r.ID)
		return nil
	}

	// Resolved after the channel check above, so an incident nobody is notified
	// about costs nothing, and before the loop, so it is resolved once.
	explanation := s.explainIncident(ctx, incident)

	// Dispatch notifications to all configured channels
	for _, channel := range channels {
		_ = s.dispatchAlert(ctx, incident, channel, downAlert, notifier.NotificationPayload{
			Incident:    incident,
			Explanation: explanation,
		})
	}

	return nil
}

func (s *IncidentService) NotifyFlapping(ctx context.Context, r *domain.Resource, transitionCount, windowSeconds, maxDurationMinutes int) error {
	if r == nil {
		return fmt.Errorf("resource cannot be nil")
	}
	channels := s.resolveNotificationChannels(ctx, r)
	for _, channel := range channels {
		if err := s.dispatchNotification(ctx, notifier.NotificationPayload{Flapping: &notifier.FlappingNotification{
			Resource:           *r,
			TransitionCount:    transitionCount,
			WindowSeconds:      windowSeconds,
			MaxDurationMinutes: maxDurationMinutes,
			FlapStartedAt:      r.FlapStartedAt,
			TriggeredAt:        time.Now(),
		}}, channel); err != nil {
			slog.Warn("failed to dispatch flapping notification", "channel_id", channel.ID, "channel_type", channel.Type, "resource_id", r.ID, "error", notifier.SafeError(err))
		}
	}
	return nil
}

func (s *IncidentService) NotifyStabilized(ctx context.Context, r *domain.Resource, finalStatus domain.ResourceStatus) error {
	if r == nil {
		return fmt.Errorf("resource cannot be nil")
	}
	channels := s.resolveNotificationChannels(ctx, r)
	for _, channel := range channels {
		if err := s.dispatchNotification(ctx, notifier.NotificationPayload{Flapping: &notifier.FlappingNotification{
			Resource:    *r,
			Stabilized:  true,
			FinalStatus: finalStatus,
			TriggeredAt: time.Now(),
		}}, channel); err != nil {
			slog.Warn("failed to dispatch stabilization notification", "channel_id", channel.ID, "channel_type", channel.Type, "resource_id", r.ID, "error", notifier.SafeError(err))
		}
	}
	return nil
}

// noteReminder writes what really happened on one channel to the timeline.
func (s *IncidentService) noteReminder(ctx context.Context, incidentID string, ch *domain.NotificationChannel, sendErr error) {
	status := "sent"
	if sendErr != nil {
		status = "failed: " + notifier.SafeError(sendErr)
	}
	if _, err := s.eventSteps.Create(ctx, &domain.IncidentEventStep{
		IncidentID: incidentID, Step: domain.IncidentEventStepReminder,
		Message: stringPtr(fmt.Sprintf("Reminder notification %s via %s (%s)", status, ch.Type, ch.Name)),
	}); err != nil {
		slog.Warn("failed to create reminder event step", "incident_id", incidentID, "error", err)
	}
}

func (s *IncidentService) SendReminderIfDue(ctx context.Context, r *domain.Resource) error {
	if r == nil || r.ReminderIntervalMinutes <= 0 {
		return nil
	}
	activeIncident, err := s.findActiveIncident(ctx, r.ID, 10)
	if err != nil {
		return fmt.Errorf(errFindIncidents, err)
	}
	if activeIncident == nil || activeIncident.ResolvedAt != nil {
		return nil
	}
	lastStep, err := s.eventSteps.FindLastByIncidentAndStep(ctx, activeIncident.ID, domain.IncidentEventStepDownAlert)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("failed to fetch last down alert step: %w", err)
	}
	elapsed := int(time.Since(lastStep.CreatedAt).Minutes())
	if elapsed < r.ReminderIntervalMinutes {
		return nil
	}
	if s.escalation != nil && s.escalation.IsAcknowledged(ctx, activeIncident.ID) {
		return nil // someone is on it
	}
	channels := s.resolveNotificationChannels(ctx, r)
	for _, channel := range channels {
		notificationEvent := &domain.NotificationEvent{
			IncidentID: activeIncident.ID,
			Type:       domain.NotificationEventTypeReminder,
			Status:     domain.NotificationEventStatusPending,
		}
		eventCreated := false
		if err := s.notifications.Create(ctx, notificationEvent); err != nil {
			slog.Warn("failed to create reminder notification event", "incident_id", activeIncident.ID, "error", err)
		} else {
			eventCreated = true
		}

		err := s.dispatchNotification(ctx, notifier.NotificationPayload{Reminder: &notifier.ReminderNotification{
			Resource:       *r,
			Incident:       *activeIncident,
			ElapsedMinutes: elapsed,
			TriggeredAt:    time.Now(),
		}}, channel)
		s.noteReminder(ctx, activeIncident.ID, channel, err)
		if err != nil {
			slog.Warn("failed to dispatch reminder notification", "channel_id", channel.ID, "channel_type", channel.Type, "incident_id", activeIncident.ID, "error", notifier.SafeError(err))
			if eventCreated {
				now := time.Now()
				if markErr := s.notifications.MarkAsFailed(ctx, notificationEvent.ID, notifier.SafeError(err), now); markErr != nil {
					slog.Warn("failed to mark reminder notification event as failed", "notification_id", notificationEvent.ID, "error", markErr)
				}
				if markErr := s.notificationChannels.MarkFailure(ctx, channel.ID, now); markErr != nil {
					slog.Warn("failed to bump channel failure counter", "channel_id", channel.ID, "error", markErr)
				}
			}
		} else if eventCreated {
			now := time.Now()
			if markErr := s.notifications.MarkAsSent(ctx, notificationEvent.ID, now); markErr != nil {
				slog.Warn("failed to mark reminder notification event as sent", "notification_id", notificationEvent.ID, "error", markErr)
			}
			if markErr := s.notificationChannels.MarkSent(ctx, channel.ID, now); markErr != nil {
				slog.Warn("failed to bump channel last_sent_at", "channel_id", channel.ID, "error", markErr)
			}
		}
	}
	anchorMessage := "Reminder anchor written"
	if _, err := s.eventSteps.Create(ctx, &domain.IncidentEventStep{IncidentID: activeIncident.ID, Step: domain.IncidentEventStepDownAlert, Message: &anchorMessage}); err != nil {
		slog.Warn("failed to create reminder down-alert anchor", "incident_id", activeIncident.ID, "error", err)
	}
	return nil
}

// findActiveIncident returns the most recent unresolved incident among the
// last `limit` for the resource, or nil. The limit is the caller's: creation
// looks at the latest only, resolution and reminders at the last ten. The
// repository error is returned as is for the caller to wrap.
func (s *IncidentService) findActiveIncident(ctx context.Context, resourceID string, limit int) (*domain.Incident, error) {
	incidents, err := s.incidents.FindByResource(ctx, resourceID, limit, 0)
	if err != nil {
		return nil, err
	}
	var activeIncident *domain.Incident
	for _, incident := range incidents {
		if incident.ResolvedAt == nil && (activeIncident == nil || incident.StartedAt.After(activeIncident.StartedAt)) {
			activeIncident = incident
		}
	}
	return activeIncident, nil
}

// FindLatestIncidentForResource returns the latest incident (resolved or active) for a resource.
func (s *IncidentService) FindLatestIncidentForResource(ctx context.Context, resourceID string) (*domain.Incident, error) {
	incidents, err := s.incidents.FindByResource(ctx, resourceID, 1, 0)
	if err != nil {
		return nil, fmt.Errorf(errFindIncidents, err)
	}
	if len(incidents) == 0 {
		return nil, repository.ErrNotFound
	}
	return incidents[0], nil
}

// ResolveIncident resolves an active incident when a resource recovers.
// It updates the incident, creates event steps, and triggers recovery notifications.
// Notifications are sent via SMTP and webhook (if configured).
func (s *IncidentService) ResolveIncident(ctx context.Context, r *domain.Resource, result domain.CheckResult) error {
	if r == nil {
		return fmt.Errorf("resource cannot be nil")
	}

	// The most recent unresolved incident, if any.
	activeIncident, err := s.findActiveIncident(ctx, r.ID, 10)
	if err != nil {
		return fmt.Errorf(errFindIncidents, err)
	}

	// No active incident to resolve
	if activeIncident == nil {
		slog.Debug("no active incident found for resource, recovery without prior incident", "resource_id", r.ID)
		return nil
	}

	duration := time.Since(activeIncident.StartedAt)
	slog.Info("resolving incident", "incident_id", activeIncident.ID, "resource_id", r.ID, "duration", duration)

	// Resolve the incident by setting ResolvedAt timestamp
	now := time.Now()
	activeIncident.ResolvedAt = &now

	if err := s.incidents.Update(ctx, activeIncident); err != nil {
		return fmt.Errorf("failed to resolve incident: %w", err)
	}

	// Seed the public "resolved" status update (US7).
	if s.updates != nil {
		s.updates.AutoSeedOnResolve(ctx, activeIncident.ID, "")
	}

	slog.Info("incident resolved", "incident_id", activeIncident.ID, "resource_id", r.ID)

	// Spec 072: surface recovery in the in-app feed (fire-and-forget).
	s.emitFeedNotification(activeIncident, domain.NotificationSeveritySuccess, fmt.Sprintf("%s recovered", r.Name))

	// Step 1: Create "resolved" event step
	resolvedStep := &domain.IncidentEventStep{
		IncidentID: activeIncident.ID,
		Step:       domain.IncidentEventStepResolved,
		Message:    stringPtr("Incident resolved: resource is back up" + locationsSummary(result.Locations)),
	}

	if _, err := s.eventSteps.Create(ctx, resolvedStep); err != nil {
		slog.Warn("failed to create resolved event step", "incident_id", activeIncident.ID, "error", err)
	}

	// After the incident is stored as resolved: that order is what lets a step
	// being sent and this recovery see each other.
	escalated := s.escalation != nil && s.escalation.Resolved(ctx, activeIncident.ID)
	if escalated {
		defer s.escalation.Wake() // for the channels only a step alerted
	}

	// Fetch notification channels associated with this resource using the resolution hierarchy
	channels := s.resolveNotificationChannels(ctx, r)
	if len(channels) == 0 {
		slog.Info("no notification channels resolved for resource", "resource_id", r.ID)
		return nil
	}

	// Dispatch resolution notifications to all configured channels
	for _, channel := range channels {
		done := func(error) {}
		if escalated {
			var take bool
			if take, done = s.escalation.TakeRecovery(ctx, activeIncident.ID, channel); !take {
				continue
			}
		}
		done(s.dispatchAlert(ctx, activeIncident, channel, upAlert, notifier.NotificationPayload{Incident: activeIncident}))
	}

	return nil
}

// extractCause extracts a structured cause from the monitoring result.
// This provides consistent failure categorization.
func extractCause(result domain.CheckResult) string {
	if result.Cause != nil {
		return string(*result.Cause) // DNSResolutionFailed, ConnectionTimeOut, etc...
	}

	if result.Status == "down" && len(result.ResponseData) > 0 {
		data := strings.ToLower(result.ResponseData)

		if contains(data, "timeout") {
			return "connection_timeout"
		}
		if contains(data, "refused") {
			return "connection_refused"
		}
		if contains(data, "dns") || contains(data, "resolve") || contains(data, "no such host") {
			return "dns_resolution_failure"
		}
		if contains(data, "ssl") || contains(data, "tls") || contains(data, "certificate") {
			return "ssl_certificate_error"
		}
		if contains(data, "status") || contains(data, "code") {
			return "invalid_status_code"
		}

	}

	// Fallback
	// Map status to structured causes
	switch result.Status {
	case "down":
		return "health_check_failed"
	case "error":
		return "check_execution_error"
	default:
		return "unknown_failure"
	}
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > len(substr) &&
			(findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// dispatchNotification sends notifications via the given notification channel.
// It unmarshals the channel config and instantiates the appropriate notifier.
func (s *IncidentService) dispatchNotification(ctx context.Context, payload notifier.NotificationPayload, channel *domain.NotificationChannel) error {
	n, err := notifier.NewFromChannel(string(channel.Type), channel.Config, s.notifierOpts...)
	if err != nil {
		return err
	}

	// Send the notification
	if err := n.Send(ctx, payload); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	slog.Info("notification sent", "channel_type", channel.Type, "channel_id", channel.ID)
	return nil
}

// resolveNotificationChannels implements the notification channel resolution hierarchy:
// 1. Resource-specific channels (highest priority)
// 2. Component-level channels (if resource belongs to a component)
// 3. Global default channels (lowest priority, fallback)
func (s *IncidentService) resolveNotificationChannels(ctx context.Context, r *domain.Resource) []*domain.NotificationChannel {
	channels, _ := s.findUsualChannels(ctx, r) // alert whoever was found
	return channels
}

func (s *IncidentService) findUsualChannels(ctx context.Context, r *domain.Resource) ([]*domain.NotificationChannel, error) {
	var failed error

	// Step 1: Try resource-specific channels
	resourceChannels, err := s.notificationChannels.FindByResourceID(ctx, r.ID)
	failed = errors.Join(failed, err)
	if err == nil && len(resourceChannels) > 0 {
		slog.Debug("resolved notification channels from resource", "count", len(resourceChannels), "resource_id", r.ID)
		return resourceChannels, nil
	}

	// Step 2: If resource belongs to a component, try component-level channels
	if r.ComponentID != nil && s.components != nil {
		component, err := s.components.FindByID(ctx, *r.ComponentID)
		if !errors.Is(err, repository.ErrNotFound) {
			failed = errors.Join(failed, err)
		}
		if err == nil && component != nil {
			componentChannels, err := s.notificationChannels.FindByComponentID(ctx, component.ID)
			failed = errors.Join(failed, err)
			if err == nil && len(componentChannels) > 0 {
				slog.Debug("resolved notification channels from component", "count", len(componentChannels), "component_id", component.ID)
				return componentChannels, failed
			}
		}
	}

	// Step 3: Fall back to default/global channels
	defaultChannels, err := s.notificationChannels.FindDefaultChannels(ctx)
	failed = errors.Join(failed, err)
	if err == nil && len(defaultChannels) > 0 {
		slog.Debug("resolved global default notification channels", "count", len(defaultChannels))
		return defaultChannels, failed
	}

	slog.Debug("no notification channels found for resource", "resource_id", r.ID)
	return nil, failed
}

// stringPtr is a helper to create string pointers.
func stringPtr(s string) *string {
	return &s
}

// buildIncidentDiagnostics constructs an IncidentDiagnostics record from a CheckResult.
// This captures rich diagnostic information to help users debug issues.
// Note: This mirrors the logic in worker/diagnostics_builder.go but is kept here for convenience.
func (s *IncidentService) buildIncidentDiagnostics(incidentID string, result domain.CheckResult, resource *domain.Resource) *domain.IncidentDiagnostics {
	diag := &domain.IncidentDiagnostics{
		IncidentID:        incidentID,
		RequestMethod:     result.RequestMethod,
		RequestURL:        result.RequestURL,
		RequestHeaders:    sanitizeRequestHeaders(result.RequestHeaders),
		RequestTimeout:    resource.Timeout,
		HTTPStatusCode:    result.HTTPStatusCode,
		ResponseHeaders:   result.ResponseHeaders,
		TotalDuration:     int(result.ResponseTime.Milliseconds()),
		DNSDuration:       int(result.DNSDuration.Milliseconds()),
		TLSDuration:       int(result.TLSDuration.Milliseconds()),
		FirstByteDuration: int(result.FirstByteDuration.Milliseconds()),
	}

	// Set error context if available
	if result.Cause != nil {
		diag.FailureType = string(*result.Cause)
	}

	if result.ErrorMessage != "" {
		diag.ErrorMessage = result.ErrorMessage
	}

	// Store response data for context (response body is captured separately)
	if result.ResponseBody != "" {
		diag.ResponseBody = result.ResponseBody
		diag.ResponseSize = len(result.ResponseBody)
	}

	return diag
}

func humanizeCause(cause string) string {
	known := map[string]string{
		"connection_timeout":                 "Connection timeout",
		"connection_refused":                 "Connection refused",
		"invalid_status_code":                "Invalid HTTP status code",
		"dns_resolution_failure":             "DNS resolution failed",
		"ssl_certificate_error":              "SSL certificate error",
		"health_check_failed":                "Health check failed",
		"check_execution_error":              "Check execution error",
		"unknown_failure":                    "Unknown failure",
		string(domain.ConnectionTimeout):     "Connection timeout",
		string(domain.ConnectionRefused):     "Connection refused",
		string(domain.DNSResolutionFailed):   "DNS resolution failed",
		string(domain.HTTPInvalidStatusCode): "Invalid HTTP status code",
		string(domain.HTTPRequestFailed):     "HTTP request failed",
		string(domain.HTTPSSLError):          "HTTPS handshake error",
		string(domain.InvalidTarget):         "Invalid target",
		string(domain.MissedHeartbeat):       "No ping received within the expected interval + grace period",
	}

	if msg, ok := known[cause]; ok {
		return msg
	}

	if strings.TrimSpace(cause) == "" {
		return "Health check failed"
	}

	return "Health check failed"
}

func sanitizeRequestHeaders(headers map[string]string) map[string]string {
	if headers == nil {
		return map[string]string{}
	}

	clean := make(map[string]string, len(headers))
	for k, v := range headers {
		if strings.EqualFold(k, "Authorization") {
			continue
		}
		clean[k] = v
	}

	return clean
}
