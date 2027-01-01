package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/config"
	"github.com/denisakp/ogoune/internal/domain"
	icmppkg "github.com/denisakp/ogoune/internal/icmp"
	"github.com/denisakp/ogoune/internal/monitoring"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/hibiken/asynq"
)

const (
	defaultConfirmationInterval = 30
)

func normalizeConfirmationChecks(value int) int {
	if value <= 0 {
		return 1
	}
	return value
}

// monitoringStateFromResource builds the partial-update request the worker
// writes after every check. Mirrors the pre-pointer-port column set: Status,
// FailureCount, LastChecked, LastStatusTransition, FlapStartedAt.
func monitoringStateFromResource(r *domain.Resource) port.UpdateMonitoringStateRequest {
	return port.UpdateMonitoringStateRequest{
		Status:               &r.Status,
		FailureCount:         &r.FailureCount,
		LastChecked:          &r.LastChecked,
		LastStatusTransition: &r.LastStatusTransition,
		FlapStartedAt:        &r.FlapStartedAt,
	}
}

// incidentManager is satisfied by port.MonitoringIncidentProcessor.
type incidentManager interface {
	CreateIncident(ctx context.Context, r *domain.Resource, result domain.CheckResult) error
	ResolveIncident(ctx context.Context, r *domain.Resource, result domain.CheckResult) error
	NotifyFlapping(ctx context.Context, r *domain.Resource, transitionCount, windowSeconds, maxDurationMinutes int) error
	NotifyStabilized(ctx context.Context, r *domain.Resource, finalStatus domain.ResourceStatus) error
	SendReminderIfDue(ctx context.Context, r *domain.Resource) error
	FindLatestIncidentForResource(ctx context.Context, resourceID string) (*domain.Incident, error)
}

// MonitoringTaskHandler processes monitoring tasks from the Asynq queue.
// It executes health checks and handles status changes with direct service calls.
type MonitoringTaskHandler struct {
	resources    port.ResourceRepository
	activities   port.MonitoringActivityRepository
	maintenances port.MaintenanceRepository
	diagnostics  port.IncidentDiagnosticsRepository
	executor     *domain.CheckExecutor
	incidents    incidentManager
	components   *service.ComponentService
	scheduler    port.ConfirmationRescheduler

	// rounds runs a monitor across its locations (spec 099). Nil keeps the
	// plain single-location path.
	rounds *monitoring.RoundRunner

	// resourceHealth stores the latest database health per monitor (spec 088).
	// Optional: a nil repository simply skips persistence, so no existing caller
	// is forced to supply one.
	resourceHealth port.ResourceHealthRepository

	lockMu        sync.Mutex
	resourceLocks map[string]*sync.Mutex
	// settled holds the monitors seen up by this process with no incident left
	// open. Guarded by lockMu.
	settled map[string]bool
}

// WithRounds attaches the multi-location round runner (spec 099).
func (h *MonitoringTaskHandler) WithRounds(r *monitoring.RoundRunner) *MonitoringTaskHandler {
	h.rounds = r
	return h
}

// WithResourceHealth attaches the database-health store. Separate from the
// constructor to keep the wiring optional and every existing call site working
// unchanged.
func (h *MonitoringTaskHandler) WithResourceHealth(repo port.ResourceHealthRepository) *MonitoringTaskHandler {
	h.resourceHealth = repo
	return h
}

// persistResourceHealth records what the check learned about a database, or
// clears the record when it learned nothing.
//
// Clearing matters as much as writing: a check that collects nothing must leave
// no figures on display rather than yesterday's, which would look current and be
// wrong (spec 088, FR-026). Failures here are logged and swallowed -- health is
// diagnostic context, and losing it must never disturb the check that produced it.
func (h *MonitoringTaskHandler) persistResourceHealth(ctx context.Context, resourceID string, health *domain.DatabaseHealth) {
	if h.resourceHealth == nil {
		return
	}

	if health == nil {
		if err := h.resourceHealth.DeleteByResourceID(ctx, resourceID); err != nil {
			slog.Debug("db health: clear failed", "resource_id", resourceID, "error", err)
		}
		return
	}

	err := h.resourceHealth.Upsert(ctx, &domain.ResourceHealth{
		ResourceID:            resourceID,
		CollectedAt:           time.Now().UTC(),
		ConnectionsActive:     health.ConnectionsActive,
		ConnectionsMax:        health.ConnectionsMax,
		LongestQuerySeconds:   health.LongestQuerySeconds,
		ReplicationLagSeconds: health.ReplicationLagSeconds,
		PrivilegeLimited:      health.PrivilegeLimited,
		UnsupportedVersion:    health.UnsupportedVersion,
	})
	if err != nil {
		slog.Debug("db health: upsert failed", "resource_id", resourceID, "error", err)
	}
}

// NewMonitoringTaskHandler creates a new monitoring task handler.
func NewMonitoringTaskHandler(
	resources port.ResourceRepository,
	activities port.MonitoringActivityRepository,
	maintenances port.MaintenanceRepository,
	diagnostics port.IncidentDiagnosticsRepository,
	executor *domain.CheckExecutor,
	incidents incidentManager,
	components *service.ComponentService,
	scheduler port.ConfirmationRescheduler,
) *MonitoringTaskHandler {
	return &MonitoringTaskHandler{
		resources:     resources,
		activities:    activities,
		maintenances:  maintenances,
		diagnostics:   diagnostics,
		executor:      executor,
		incidents:     incidents,
		components:    components,
		scheduler:     scheduler,
		resourceLocks: map[string]*sync.Mutex{},
		settled:       map[string]bool{},
	}
}

func (h *MonitoringTaskHandler) isSettled(resourceID string) bool {
	h.lockMu.Lock()
	defer h.lockMu.Unlock()
	return h.settled[resourceID]
}

func (h *MonitoringTaskHandler) setSettled(resourceID string, settled bool) {
	h.lockMu.Lock()
	defer h.lockMu.Unlock()
	h.settled[resourceID] = settled
}

func (h *MonitoringTaskHandler) lockForResource(resourceID string) *sync.Mutex {
	h.lockMu.Lock()
	defer h.lockMu.Unlock()

	if lock, exists := h.resourceLocks[resourceID]; exists {
		return lock
	}

	lock := &sync.Mutex{}
	h.resourceLocks[resourceID] = lock
	return lock
}

// ProcessTask processes a monitoring task from the queue.
func (h *MonitoringTaskHandler) ProcessTask(ctx context.Context, task *asynq.Task) error {
	// Parse the task payload
	var payload struct {
		ResourceID string `json:"resource_id"`
		Type       string `json:"type"`
		Target     string `json:"target"`
		Timeout    int    `json:"timeout"`
	}

	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal task payload: %w", err)
	}

	resourceLock := h.lockForResource(payload.ResourceID)
	resourceLock.Lock()
	defer resourceLock.Unlock()

	// Get the current resource from the database
	resource, err := h.resources.FindByID(ctx, payload.ResourceID)
	if err != nil {
		return fmt.Errorf("failed to find resource %s: %w", payload.ResourceID, err)
	}

	// Skip monitoring if the resource is no longer active
	if !resource.IsActive {
		return nil
	}

	// Store the previous status for state transitions
	previousStatus := resource.Status

	// Execute the health check. A monitor with remote locations runs as a round
	// (spec 099); every other monitor takes the unchanged single-check path.
	var (
		result             domain.CheckResult
		activeMaintenances []*domain.Maintenance
		maintenanceFetched bool
		undecided          bool
	)
	if h.rounds != nil && h.rounds.HasRemote(ctx, resource.ID) {
		// Under maintenance no probe is asked to check anything (FR-019).
		activeMaintenances, _ = h.maintenances.FindActiveForResource(ctx, resource.ID, time.Now())
		maintenanceFetched = true
		round, rerr := h.rounds.Run(ctx, resource, monitoring.RunOptions{LocalOnly: len(activeMaintenances) > 0})
		if rerr != nil {
			return fmt.Errorf("failed to execute check for resource %s: %w", resource.ID, rerr)
		}
		result = round.Result
		undecided = round.Outcome == domain.RoundUndecided
	} else {
		var execErr error
		result, execErr = h.executor.ExecuteCheck(resource)
		if execErr != nil {
			return fmt.Errorf("failed to execute check for resource %s: %w", resource.ID, execErr)
		}
	}

	if undecided {
		// Too few locations answered to decide: neither a failure nor a success.
		// No activity row (flap detection counts them) and the failure count is
		// untouched; an in-progress confirmation keeps its cadence (D6).
		if resource.FailureCount > 0 {
			interval := resource.ConfirmationInterval
			if interval <= 0 {
				interval = defaultConfirmationInterval
			}
			h.reschedule(ctx, resource, interval)
		}
		return nil
	}

	activity := activityFromResult(resource, result)
	// Maintenance override: if resource under maintenance, mark activity and skip business transitions
	if !maintenanceFetched {
		activeMaintenances, _ = h.maintenances.FindActiveForResource(ctx, resource.ID, time.Now())
	}
	if len(activeMaintenances) > 0 {
		activity.IsMaintenance = true
		if err := h.activities.Create(ctx, activity); err != nil {
			fmt.Printf("Warning: failed to persist monitoring activity (maintenance): %v\n", err)
		}
		// Do not update resource status, failure counts, or incidents during maintenance
		return nil
	}
	if err := h.activities.Create(ctx, activity); err != nil {
		// Log error but continue processing - we don't want to block incident logic
		fmt.Printf("Warning: failed to persist monitoring activity: %v\n", err)
	}

	// Latest database health for this monitor (spec 088). Nil clears the record.
	h.persistResourceHealth(ctx, resource.ID, result.DatabaseHealth)

	currentResultStatus := domain.ResourceStatus(result.Status)
	now := time.Now()
	resource.LastChecked = &now
	confirmationChecks := normalizeConfirmationChecks(resource.ConfirmationChecks)
	confirmationInterval := resource.ConfirmationInterval
	if confirmationInterval <= 0 {
		confirmationInterval = defaultConfirmationInterval
	}

	if resource.Status != currentResultStatus && currentResultStatus != domain.StatusFlapping {
		resource.LastStatusTransition = &now
	}

	if handled, err := h.handleFlapping(ctx, resource, previousStatus, currentResultStatus, now, confirmationChecks); err != nil {
		return err
	} else if handled {
		return nil
	}

	switch currentResultStatus {
	case domain.StatusUp:
		if err := h.handleUp(ctx, resource, previousStatus, result); err != nil {
			return err
		}
	case domain.StatusDown:
		h.handleDown(ctx, resource, previousStatus, result, confirmationChecks, confirmationInterval)
	default:
		// Handle other statuses (error, unknown, etc.)
		resource.Status = currentResultStatus
		if err := h.resources.UpdateMonitoringState(ctx, resource.ID, monitoringStateFromResource(resource)); err != nil {
			return fmt.Errorf("failed to update resource status: %w", err)
		}
	}

	// Notify component state changes (best-effort)
	if h.components != nil && resource.ComponentID != nil {
		_ = h.components.RecalculateAndNotify(ctx, *resource.ComponentID)
	}

	return nil
}

// activityFromResult is the monitoring_activities row for one check result.
func activityFromResult(resource *domain.Resource, result domain.CheckResult) *domain.MonitoringActivity {
	responseTimeMs := 0
	if result.ResponseTime > 0 {
		// Round up to preserve very fast checks (<1ms) as 1ms instead of 0ms.
		responseTimeMs = int((result.ResponseTime + time.Millisecond - 1) / time.Millisecond)
	}
	return &domain.MonitoringActivity{
		ResourceID:   resource.ID,
		Message:      fmt.Sprintf("Check %s - Status: %s", resource.Type, result.Status),
		Success:      result.Status == string(domain.StatusUp),
		ResponseTime: responseTimeMs,
		ResponseData: []byte(result.ResponseData),
		// ID will be auto-generated by Base.BeforeCreate with unique ULID
	}
}

// reschedule asks the scheduler, when there is one, for the next check in
// the given number of seconds. Scheduler failures never block monitoring.
func (h *MonitoringTaskHandler) reschedule(ctx context.Context, resource *domain.Resource, seconds int) {
	if h.scheduler != nil {
		_ = h.scheduler.ScheduleWithInterval(ctx, resource, time.Duration(seconds)*time.Second)
	}
}

// handleUp: a recovery resolves the incident; either way the failure count
// resets and the next check is at the normal interval. A failed status write
// is the one error that aborts the cycle.
//
// The incident is looked for whenever the monitor was anything but up, not only
// down: one that opened before the monitor started flapping, or before a check
// could not run, would otherwise stay open for ever. It is also looked for on
// the first "up" after a start, and again after a failed attempt, which closes
// the incidents an older version left open.
func (h *MonitoringTaskHandler) handleUp(ctx context.Context, resource *domain.Resource, previousStatus domain.ResourceStatus, result domain.CheckResult) error {
	if previousStatus == domain.StatusDown {
		// This is a RECOVERY - resource was down, now it's up
		fmt.Printf("[RECOVERY] Resource %s recovered from DOWN to UP (failure_count was: %d)\n", resource.ID, resource.FailureCount)
	}
	if previousStatus != domain.StatusUp || !h.isSettled(resource.ID) {
		err := h.incidents.ResolveIncident(ctx, resource, result)
		if err != nil {
			fmt.Printf("Warning: failed to resolve incident, retrying on the next check: %v\n", err)
		}
		h.setSettled(resource.ID, err == nil)
	}

	// Reset failure count and update status to UP
	resource.FailureCount = 0
	resource.Status = domain.StatusUp
	if err := h.resources.UpdateMonitoringState(ctx, resource.ID, monitoringStateFromResource(resource)); err != nil {
		return fmt.Errorf("failed to update resource status: %w", err)
	}
	h.reschedule(ctx, resource, resource.Interval)
	return nil
}

// handleDown increments the failure count and walks the confirmation window:
// fast retries below the threshold, an incident at or above it (the incident
// service deduplicates), reminders while it lasts. Nothing here aborts the
// cycle -- a persistence failure defers to the next confirmation retry.
func (h *MonitoringTaskHandler) handleDown(ctx context.Context, resource *domain.Resource, previousStatus domain.ResourceStatus, result domain.CheckResult, confirmationChecks, confirmationInterval int) {
	previousFailureCount := resource.FailureCount
	resource.FailureCount++
	fmt.Printf("[FAILURE] Resource %s failed (failure_count: %d, previous_status: %s)\n", resource.ID, resource.FailureCount, previousStatus)
	resource.Status = domain.StatusDown
	if err := h.resources.UpdateMonitoringState(ctx, resource.ID, monitoringStateFromResource(resource)); err != nil {
		fmt.Printf("[WARNING] failed to persist failure progression for resource %s; skipping incident creation this cycle and retrying later: %v\n", resource.ID, err)
		h.reschedule(ctx, resource, confirmationInterval)
		return
	}

	// While below threshold, run fast confirmation retries.
	if resource.FailureCount < confirmationChecks {
		h.reschedule(ctx, resource, confirmationInterval)
		return
	}

	// Confirmation is satisfied: create the incident (the service prevents duplicates).
	if previousFailureCount < confirmationChecks {
		fmt.Printf("[INCIDENT_TRIGGER] Resource %s reached confirmation threshold (%d failures), attempting incident creation\n", resource.ID, confirmationChecks)
	} else {
		fmt.Printf("[INCIDENT_RECONCILE] Resource %s already above threshold (%d failures), ensuring incident exists\n", resource.ID, confirmationChecks)
	}
	if err := h.incidents.CreateIncident(ctx, resource, result); err != nil {
		fmt.Printf("Warning: failed to create incident at threshold crossing: %v\n", err)
	} else if config.Load().EnableICMP {
		// Enrich diagnostics with ICMP probe results for failed checks.
		h.enrichIncidentDiagnostics(ctx, resource.ID, resource.Type, resource.Target, result)
	}

	if err := h.incidents.SendReminderIfDue(ctx, resource); err != nil {
		fmt.Printf("Warning: failed to send reminder notification: %v\n", err)
	}
	h.reschedule(ctx, resource, resource.Interval)
}

func (h *MonitoringTaskHandler) handleFlapping(ctx context.Context, resource *domain.Resource, previousStatus, currentResultStatus domain.ResourceStatus, now time.Time, confirmationChecks int) (bool, error) {
	if currentResultStatus != domain.StatusUp && currentResultStatus != domain.StatusDown {
		return false, nil
	}

	cfg := config.Load()
	flapEnabled := resource.FlapDetectionEnabled
	if !flapEnabled && resource.FlapThreshold == 0 && resource.FlapWindowSeconds == 0 && resource.FlapMaxDurationMinutes == 0 {
		flapEnabled = cfg.FlapDetectionEnabled
	}
	flapThreshold := resource.FlapThreshold
	if flapThreshold <= 0 {
		flapThreshold = cfg.FlapThreshold
	}
	flapWindowSeconds := resource.FlapWindowSeconds
	if flapWindowSeconds <= 0 {
		flapWindowSeconds = cfg.FlapWindowSeconds
	}
	flapMaxDurationMinutes := resource.FlapMaxDurationMinutes
	if flapMaxDurationMinutes <= 0 {
		flapMaxDurationMinutes = cfg.FlapMaxDurationMinutes
	}

	detector := monitoring.NewFlapDetector(h.activities, monitoring.FlapConfig{
		Enabled:            flapEnabled,
		Threshold:          flapThreshold,
		WindowSeconds:      flapWindowSeconds,
		MaxDurationMinutes: flapMaxDurationMinutes,
	})
	transitions, err := detector.Evaluate(ctx, resource.ID, now.Add(-time.Duration(flapWindowSeconds)*time.Second))
	if err != nil {
		return false, fmt.Errorf("failed to evaluate flapping state: %w", err)
	}

	if transitions >= flapThreshold {
		if previousStatus == domain.StatusFlapping {
			if detector.ShouldForceIncident(resource.FlapStartedAt) {
				resource.FlapStartedAt = nil
				resource.Status = currentResultStatus
				resource.LastStatusTransition = &now
				if currentResultStatus == domain.StatusDown {
					resource.FailureCount = confirmationChecks - 1
				}
				return false, nil
			}

			resource.Status = domain.StatusFlapping
			resource.FailureCount = 0
			if err := h.resources.UpdateMonitoringState(ctx, resource.ID, monitoringStateFromResource(resource)); err != nil {
				return true, fmt.Errorf("failed to persist flapping resource state: %w", err)
			}
			if h.scheduler != nil {
				_ = h.scheduler.ScheduleWithInterval(ctx, resource, time.Duration(resource.Interval)*time.Second)
			}
			return true, nil
		}

		resource.Status = domain.StatusFlapping
		resource.FlapStartedAt = &now
		resource.FailureCount = 0
		if err := h.resources.UpdateMonitoringState(ctx, resource.ID, monitoringStateFromResource(resource)); err != nil {
			return true, fmt.Errorf("failed to persist flapping entry state: %w", err)
		}
		if err := h.incidents.NotifyFlapping(ctx, resource, transitions, flapWindowSeconds, flapMaxDurationMinutes); err != nil {
			fmt.Printf("Warning: failed to dispatch flapping notification: %v\n", err)
		}
		if h.scheduler != nil {
			_ = h.scheduler.ScheduleWithInterval(ctx, resource, time.Duration(resource.Interval)*time.Second)
		}
		return true, nil
	}

	if previousStatus == domain.StatusFlapping {
		resource.FlapStartedAt = nil
		resource.Status = currentResultStatus
		resource.LastStatusTransition = &now
		if currentResultStatus == domain.StatusDown {
			resource.FailureCount = confirmationChecks - 1
		} else {
			resource.FailureCount = 0
		}
		if err := h.incidents.NotifyStabilized(ctx, resource, currentResultStatus); err != nil {
			fmt.Printf("Warning: failed to dispatch stabilization notification: %v\n", err)
		}
	}

	return false, nil
}

// persistIncidentDiagnostics builds and stores diagnostic information for an incident.
// It captures rich context about what failed to help users debug issues.
// If diagnostics fail to persist, it logs the error but doesn't fail the incident creation.
func (h *MonitoringTaskHandler) persistIncidentDiagnostics(ctx context.Context, resource *domain.Resource, resourceRecord *domain.Resource, result domain.CheckResult) error {
	// Fetch the most recent active incident for this resource
	incidents, err := h.resources.FindByID(ctx, resource.ID)
	if err != nil {
		return fmt.Errorf("failed to fetch resource for incident lookup: %w", err)
	}

	if len(incidents.Incidents) == 0 {
		return fmt.Errorf("no incidents found for resource %s", resource.ID)
	}

	// Get the most recent incident (should be the one just created)
	latestIncident := incidents.Incidents[len(incidents.Incidents)-1]
	if latestIncident.ResolvedAt != nil {
		// Skip if already resolved (shouldn't happen, but guard anyway)
		return nil
	}

	// Build diagnostics from check result
	diag := BuildIncidentDiagnostics(latestIncident.ID, result, resourceRecord)

	// Persist to database
	if _, err := h.diagnostics.Create(ctx, diag); err != nil {
		return fmt.Errorf("failed to create incident diagnostics: %w", err)
	}

	fmt.Printf("Persisted diagnostics for incident %s\n", latestIncident.ID)
	return nil
}

// enrichIncidentDiagnostics enriches incident diagnostics with ICMP probe results.
// This runs immediately after incident creation for a DOWN check.
// For non-ICMP monitors, it runs one active probe with fixed 2s timeout.
// For ICMP monitors, it reuses the existing check result and never probes again.
func (h *MonitoringTaskHandler) enrichIncidentDiagnostics(ctx context.Context, resourceID string, resourceType domain.ResourceType, target string, result domain.CheckResult) {
	// Use a bounded context for enrichment work.
	enrichCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	latestIncident, err := h.incidents.FindLatestIncidentForResource(enrichCtx, resourceID)
	if err != nil {
		fmt.Printf("[ENRICHMENT] Failed to fetch latest incident for resource %s: %v\n", resourceID, err)
		return
	}

	if latestIncident.ResolvedAt != nil {
		// Skip if already resolved
		return
	}

	// Query diagnostics for this incident
	diag, err := h.diagnostics.FindByIncidentID(enrichCtx, latestIncident.ID)
	if err != nil {
		fmt.Printf("[ENRICHMENT] Failed to fetch diagnostics for incident %s: %v\n", latestIncident.ID, err)
		return
	}

	if diag == nil {
		fmt.Printf("[ENRICHMENT] No diagnostics found for incident %s\n", latestIncident.ID)
		return
	}

	// Call enricher (fixed 2s timeout for active probes)
	enrichment := icmppkg.Enrich(resourceType, target, result)

	// Merge enrichment results into diagnostics
	diag.WithICMP(enrichment.ICMPAvailable, enrichment.ICMPReachable, enrichment.ICMPRTTMs, enrichment.RootCauseHint)

	// Persist enriched diagnostics
	if err := h.diagnostics.Update(enrichCtx, diag); err != nil {
		fmt.Printf("[ENRICHMENT] Failed to update diagnostics for incident %s: %v\n", latestIncident.ID, err)
		return
	}

	fmt.Printf("[ENRICHMENT] Enriched diagnostics for incident %s (hint: %s)\n", latestIncident.ID, enrichment.RootCauseHint)
}
