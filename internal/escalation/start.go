package escalation

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
)

// startTimeout bounds what starting a chain can add to the opening of an
// incident. A chain that could not start is started by the next scan.
const startTimeout = 5 * time.Second

// EnsureStarted gives the incident its chain, once. An error is logged and
// nothing else: the incident and its usual alerts matter more.
func (e *Engine) EnsureStarted(ctx context.Context, incident *domain.Incident) {
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	e.safely("start", func() {
		if err := e.start(ctx, incident); err != nil {
			slog.Error("escalation: not started, retrying at the next scan", "incident_id", incident.ID, "error", err)
		}
	})
}

// startMissing repairs the incidents whose chain could not be started when they
// opened. A heartbeat monitor reports a miss only once, so nothing else would.
func (e *Engine) startMissing(ctx context.Context) {
	ids, err := e.Runs.ListIncidentsWithoutRun(ctx)
	if err != nil {
		slog.Error("escalation: reading incidents to evaluate failed", "error", err)
		return
	}
	for _, id := range ids {
		incident, err := e.Incidents.FindByID(ctx, id)
		if err != nil {
			slog.Error("escalation: reading incident failed", "incident_id", id, "error", err)
			continue
		}
		e.EnsureStarted(ctx, incident)
	}
}

func (e *Engine) start(ctx context.Context, incident *domain.Incident) error {
	resource, err := e.Resources.FindByID(ctx, incident.ResourceID)
	if err != nil {
		return fmt.Errorf("read monitor: %w", err)
	}
	all, err := e.Policies.List(ctx) // in priority order
	if err != nil {
		return fmt.Errorf("read policies: %w", err)
	}
	// A policy written after the incident opened does not apply to it. It can
	// only be met here when the start is a repair.
	policies := make([]*domain.EscalationPolicy, 0, len(all))
	for _, p := range all {
		if !p.CreatedAt.After(incident.StartedAt) {
			policies = append(policies, p)
		}
	}

	run := &domain.EscalationRun{
		IncidentID: incident.ID, State: domain.EscalationNone, StartedAt: incident.StartedAt, UpdatedAt: e.now(),
	}
	if p := domain.FirstMatchingPolicy(policies, resource); p != nil && len(p.Steps) > 0 {
		run.PolicyID, run.PolicyName, run.State, run.NextStep = p.ID, p.Name, domain.EscalationWaiting, 1
		for i, s := range p.Steps {
			run.Steps = append(run.Steps, domain.EscalationRunStep{Order: i + 1, DelayMinutes: s.DelayMinutes, ChannelIDs: s.ChannelIDs})
		}
		run.NextDueAt = incident.StartedAt.Add(run.Steps[0].Delay())
	}
	_, err = e.Runs.InsertRun(ctx, run)
	return err
}
