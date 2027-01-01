package escalation

import (
	"context"
	"fmt"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
)

var holdLabels = map[domain.EscalationHoldReason]string{
	domain.EscalationHoldMaintenance: "maintenance window in progress",
	domain.EscalationHoldFlapping:    "the monitor is flapping",
}

// mustWait says whether a due step has to wait. A held step is released once a
// check made after the hold still finds the monitor down.
func (e *Engine) mustWait(ctx context.Context, run *domain.EscalationRun, incident *domain.Incident, owner string, now time.Time) (bool, error) {
	monitor := &incident.Resource
	windows, err := e.Maintenances.FindActiveForResource(ctx, monitor.ID, now)
	if err != nil {
		// Unlike a first alert, a step can wait for the next scan.
		return true, fmt.Errorf("read maintenance windows: %w", err)
	}
	var reason domain.EscalationHoldReason
	switch {
	case len(windows) > 0:
		reason = domain.EscalationHoldMaintenance
	case monitor.Status == domain.StatusFlapping:
		reason = domain.EscalationHoldFlapping
	}
	if reason != "" {
		held, err := e.Runs.Hold(ctx, run.IncidentID, owner, reason, now)
		if err == nil && held && run.State != domain.EscalationHeld {
			e.note(ctx, run.IncidentID, domain.IncidentEventStepEscalationHeld,
				fmt.Sprintf("Escalation step %d/%d on hold: %s", run.NextStep, len(run.Steps), holdLabels[reason]))
		}
		return true, err
	}
	if run.State == domain.EscalationHeld {
		return !stillDownAfter(run.HoldSeenAt, monitor, now), nil
	}
	// A window that began and ended between two scans, or while the server was
	// stopped: the monitor has not been checked since.
	ended, err := e.Maintenances.HasEndedForResource(ctx, monitor.ID, lastKnownDown(run, monitor, now), now)
	if err != nil {
		return true, fmt.Errorf("read past maintenance windows: %w", err)
	}
	if ended {
		held, err := e.Runs.Hold(ctx, run.IncidentID, owner, domain.EscalationHoldMaintenance, now)
		if err == nil && held {
			e.note(ctx, run.IncidentID, domain.IncidentEventStepEscalationHeld,
				fmt.Sprintf("Escalation step %d/%d on hold: waiting for a check after the maintenance window", run.NextStep, len(run.Steps)))
		}
		return true, err
	}
	// Up with an open incident: its resolution failed and is being retried.
	return monitor.Status == domain.StatusUp, nil
}

// lastKnownDown is the last moment the monitor was seen down. A heartbeat monitor
// is never checked: see stillDownAfter.
func lastKnownDown(run *domain.EscalationRun, monitor *domain.Resource, now time.Time) time.Time {
	switch {
	case monitor.Type == domain.ResourceHeartbeat:
		return now.Add(-heartbeatSettle)
	case monitor.LastChecked != nil:
		return *monitor.LastChecked
	}
	return run.StartedAt
}

// stillDownAfter relies on last_checked not moving during maintenance: a later
// value is a real check. A heartbeat monitor is never checked; it gets the time
// of one detection cycle instead.
func stillDownAfter(held time.Time, monitor *domain.Resource, now time.Time) bool {
	if monitor.Status != domain.StatusDown && monitor.Status != domain.StatusError {
		return false
	}
	if monitor.Type == domain.ResourceHeartbeat {
		return now.Sub(held) >= heartbeatSettle
	}
	return monitor.LastChecked != nil && monitor.LastChecked.After(held)
}
