package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
)

// GetResourceByHeartbeatSlug retrieves a resource by its heartbeat slug.
func (s *ResourceService) GetResourceByHeartbeatSlug(ctx context.Context, slug string) (*domain.Resource, error) {
	resource, err := s.resources.FindByHeartbeatSlug(ctx, slug)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrResourceNotFound
		}
		return nil, err
	}
	return resource, nil
}

// MarkHeartbeatPing records a ping timestamp for the given heartbeat resource.
func (s *ResourceService) MarkHeartbeatPing(ctx context.Context, resourceID string, at time.Time) error {
	if err := s.resources.UpdateLastPingAt(ctx, resourceID, at); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrResourceNotFound
		}
		return err
	}
	return nil
}

// heartbeatIncidentResolver closes the open incident of a monitor and sends the
// recovery alerts. Satisfied by the monitoring incident service.
type heartbeatIncidentResolver interface {
	ResolveIncident(ctx context.Context, r *domain.Resource, result domain.CheckResult) error
}

// heartbeatRecoveries remembers, for this process, which monitors are being
// recovered and which are known to have no incident left open.
type heartbeatRecoveries struct {
	mu      sync.Mutex
	running map[string]bool
	settled map[string]bool
}

// begin claims the recovery of one monitor. It refuses when one is running, so
// two pings arriving together send one recovery alert, and when the monitor is
// already up with nothing left to close.
func (h *heartbeatRecoveries) begin(r *domain.Resource) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.running[r.ID] || (r.Status == domain.StatusUp && h.settled[r.ID]) {
		return false
	}
	if h.running == nil {
		h.running, h.settled = map[string]bool{}, map[string]bool{}
	}
	h.running[r.ID] = true
	return true
}

func (h *heartbeatRecoveries) end(id string, settled bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.running, id)
	h.settled[id] = settled
}

// WithHeartbeatIncidents attaches what closes the incident of a heartbeat
// monitor when it is pinged again.
func (s *ResourceService) WithHeartbeatIncidents(r heartbeatIncidentResolver) *ResourceService {
	s.heartbeatIncidents = r
	return s
}

// HandleHeartbeatRecovery brings a pinged heartbeat monitor back up: it closes
// its open incident, with the same alerts and timeline as any other monitor.
//
// Called on every ping. It does nothing for a monitor that is up, except the
// first time after a start: an older version could leave an incident open on a
// monitor that is up, and this is what closes it.
//
// The work runs in the background. Sending alerts can take seconds, and the
// caller is the operator's own job: a slow Slack must not make a backup fail.
func (s *ResourceService) HandleHeartbeatRecovery(ctx context.Context, resource *domain.Resource) error {
	if s.heartbeatIncidents == nil {
		return errors.New("heartbeat recovery: no incident service attached")
	}
	if !s.recoveries.begin(resource) {
		return nil
	}
	go func() {
		err := s.recoverHeartbeat(context.WithoutCancel(ctx), resource)
		if err != nil {
			slog.Error("heartbeat recovery failed, retrying on the next ping", "resource_id", resource.ID, "error", err)
		}
		s.recoveries.end(resource.ID, err == nil)
	}()
	return nil
}

// recoverHeartbeat closes the incident first. If that fails the monitor stays
// down, which is what makes the next ping try again.
func (s *ResourceService) recoverHeartbeat(ctx context.Context, resource *domain.Resource) error {
	if err := s.heartbeatIncidents.ResolveIncident(ctx, resource, domain.CheckResult{Status: string(domain.StatusUp)}); err != nil {
		return fmt.Errorf("failed to resolve heartbeat incident: %w", err)
	}
	if resource.Status == domain.StatusUp {
		return nil
	}
	now := time.Now()
	status, changed := domain.StatusUp, &now
	if err := s.resources.UpdateMonitoringState(ctx, resource.ID, port.UpdateMonitoringStateRequest{
		Status: &status, LastStatusTransition: &changed,
	}); err != nil {
		return fmt.Errorf("failed to mark heartbeat monitor up: %w", err)
	}
	if s.components != nil && resource.ComponentID != nil {
		if err := s.components.RecalculateAndNotify(ctx, *resource.ComponentID); err != nil {
			slog.Warn("heartbeat: component refresh failed", "component_id", *resource.ComponentID, "error", err)
		}
	}
	return nil
}
