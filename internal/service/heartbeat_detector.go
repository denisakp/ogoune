package service

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
)

const (
	detectorBackoffBase   = 1 * time.Minute
	detectorBackoffMax    = 60 * time.Minute
	detectorBackoffFactor = 2.0
	detectorQueryLimit    = 1000
)

// heartbeatStore is the monitor repository subset the detector requires.
type heartbeatStore interface {
	FindMissedHeartbeats(ctx context.Context, now time.Time, limit int) ([]*domain.Resource, error)
	UpdateMonitoringState(ctx context.Context, id string, req port.UpdateMonitoringStateRequest) error
}

// heartbeatMaintenance tells whether a monitor is in a maintenance window.
type heartbeatMaintenance interface {
	FindActiveForResource(ctx context.Context, resourceID string, now time.Time) ([]*domain.Maintenance, error)
}

// componentRecalculator refreshes the status of the component a monitor belongs to.
type componentRecalculator interface {
	RecalculateAndNotify(ctx context.Context, componentID string) error
}

// heartbeatIncidentManager is the subset of the incident service used by the detector.
type heartbeatIncidentManager interface {
	CreateIncident(ctx context.Context, r *domain.Resource, result domain.CheckResult) error
}

// HeartbeatDetectorService queries for missed heartbeat monitors every detection cycle
// and triggers incident creation using fire-and-forget semantics (H2).
//
// No check ever runs for a heartbeat monitor, so this is the only place that
// can mark one down. Without it the next ping cannot tell there is something
// to recover from, and the incident stays open for ever.
type HeartbeatDetectorService struct {
	resources    heartbeatStore
	maintenances heartbeatMaintenance
	incidents    heartbeatIncidentManager
	components   componentRecalculator // optional
	now          func() time.Time
	wg           sync.WaitGroup
}

// NewHeartbeatDetectorService creates a new HeartbeatDetectorService.
func NewHeartbeatDetectorService(
	resources heartbeatStore,
	maintenances heartbeatMaintenance,
	incidents heartbeatIncidentManager,
) *HeartbeatDetectorService {
	return &HeartbeatDetectorService{
		resources:    resources,
		maintenances: maintenances,
		incidents:    incidents,
		now:          time.Now,
	}
}

// WithComponents refreshes the component of a monitor that goes down.
func (d *HeartbeatDetectorService) WithComponents(c componentRecalculator) *HeartbeatDetectorService {
	d.components = c
	return d
}

// inMaintenance reports whether the monitor is in a window. When that cannot be
// read the miss is still reported: silence would hide a real failure.
func (d *HeartbeatDetectorService) inMaintenance(ctx context.Context, resourceID string, now time.Time) bool {
	active, err := d.maintenances.FindActiveForResource(ctx, resourceID, now)
	if err != nil {
		slog.Warn("heartbeat: maintenance lookup failed, reporting the miss", "resource_id", resourceID, "error", err)
		return false
	}
	return len(active) > 0
}

// markDown records the monitor as down. Called after the incident exists: a
// monitor marked down is no longer returned by FindMissedHeartbeats, so the
// reverse order would lose the alert if creating the incident failed.
func (d *HeartbeatDetectorService) markDown(ctx context.Context, r *domain.Resource, now time.Time) {
	status, changed := domain.StatusDown, &now
	if err := d.resources.UpdateMonitoringState(ctx, r.ID, port.UpdateMonitoringStateRequest{
		Status: &status, LastStatusTransition: &changed,
	}); err != nil {
		slog.Error("heartbeat: failed to mark the monitor down, retrying next cycle", "resource_id", r.ID, "error", err)
		return
	}
	if d.components != nil && r.ComponentID != nil {
		if err := d.components.RecalculateAndNotify(ctx, *r.ComponentID); err != nil {
			slog.Warn("heartbeat: component refresh failed", "component_id", *r.ComponentID, "error", err)
		}
	}
}

// CalculateBackoffDelay returns the exponential backoff delay for a given retry attempt.
// Attempt 0 → 1m, attempt 1 → 2m, attempt 2 → 4m, attempt 3+ → 60m.
func (d *HeartbeatDetectorService) CalculateBackoffDelay(attempt int) time.Duration {
	delay := time.Duration(float64(detectorBackoffBase) * math.Pow(detectorBackoffFactor, float64(attempt)))
	if delay > detectorBackoffMax {
		return detectorBackoffMax
	}
	return delay
}

// Detect runs one detection cycle: queries for missed heartbeat monitors, synthesizes
// a CheckResult for each, and calls CreateIncident. Failures are logged and skipped
// (fire-and-forget) so the pipeline continues for all remaining monitors.
func (d *HeartbeatDetectorService) Detect(ctx context.Context) error {
	now := d.now()

	missed, err := d.resources.FindMissedHeartbeats(ctx, now, detectorQueryLimit)
	if err != nil {
		slog.Error("heartbeat detection query failed", "error", err)
		return err
	}

	if len(missed) == 0 {
		slog.Info("heartbeat detection run complete", "missed", 0)
		return nil
	}

	cause := domain.MissedHeartbeat
	var succeeded, failed, held int

	for _, resource := range missed {
		if d.inMaintenance(ctx, resource.ID, now) {
			held++
			continue
		}
		result := domain.CheckResult{
			Status:       string(domain.StatusDown),
			Cause:        &cause,
			ErrorMessage: "No ping received within the expected interval + grace period.",
		}

		if err := d.incidents.CreateIncident(ctx, resource, result); err != nil {
			slog.Error("heartbeat incident creation failed",
				"resource_id", resource.ID, "resource_name", resource.Name,
				"error", err, "retry_after", d.CalculateBackoffDelay(0))
			failed++
		} else {
			slog.Info("heartbeat incident created", "resource_id", resource.ID, "resource_name", resource.Name)
			succeeded++
			d.markDown(ctx, resource, now)
		}
	}

	slog.Info("heartbeat detection run complete",
		"missed", len(missed), "incidents_created", succeeded, "failures", failed, "in_maintenance", held)
	return nil
}

// Start launches the detector as a recurring goroutine on the given interval.
// It blocks until ctx is cancelled. The first detection cycle runs after one interval.
// Returns an error immediately if ctx is already cancelled, ensuring fail-fast startup detection.
func (d *HeartbeatDetectorService) Start(ctx context.Context, interval time.Duration) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// A missing dependency would only show at the first missed ping, as a panic
	// that stops the whole server.
	if d.resources == nil || d.maintenances == nil || d.incidents == nil {
		return errors.New("heartbeat detector: missing dependency")
	}

	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				slog.Info("heartbeat detector stopped")
				return
			case <-ticker.C:
				if err := d.Detect(ctx); err != nil {
					slog.Error("heartbeat detection cycle error", "error", err)
				}
			}
		}
	}()

	slog.Info("heartbeat detector started", "interval", interval)
	return nil
}

// Wait blocks until the background goroutine started by Start has fully exited.
// Useful in tests to ensure the goroutine has stopped writing to the logger.
func (d *HeartbeatDetectorService) Wait() {
	d.wg.Wait()
}
