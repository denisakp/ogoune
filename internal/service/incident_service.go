package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/denisakp/ogoune/internal/correlation"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/dto"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/internal/repository/sqlc/dynquery"
)

// IncidentService provides business logic for incident management operations.
//
// The correlation window used below now lives in the domain as
// domain.HostContextWindowBefore / After: spec 091 needs the same window from a
// different package, and FR-004 forbids a second definition of "around the same
// time".

type IncidentService struct {
	incidents   port.IncidentRepository
	eventSteps  port.IncidentEventStepRepository
	hostMetrics port.HostMetricsRepository
	hosts       port.HostRepository
	// rawWindow is the configured full-resolution retention window. It decides
	// the resolution marker and nothing else; the correlation window above is
	// independent of it.
	rawWindow time.Duration
	now       func() time.Time
	// hostMetricsObs counts why a context came back empty. Optional: a nil
	// recorder simply records nothing, so no call site is forced to supply one.
	hostCtxObs port.HostContextMetrics
	// correlator turns the incident and its host's kernel events into one
	// sentence (spec 091). Optional, like the recorder above: nil means the
	// detail response carries no explanation and costs no extra query.
	correlator *correlation.Correlator
	// Optional (spec 101): nil means the detail says nothing about escalation.
	runs  port.EscalationRunRepository
	acks  port.AcknowledgementRepository
	users port.UserRepository
}

// WithEscalation adds the acknowledgement and the escalation to the detail of an
// incident.
func (s *IncidentService) WithEscalation(runs port.EscalationRunRepository, acks port.AcknowledgementRepository, users port.UserRepository) *IncidentService {
	s.runs, s.acks, s.users = runs, acks, users
	return s
}

// WithCorrelator attaches the causal-narrative correlator. Separate from the
// constructor, following WithHostContextMetrics, so no existing caller or test
// signature changes.
func (s *IncidentService) WithCorrelator(c *correlation.Correlator) *IncidentService {
	s.correlator = c
	return s
}

// WithHostContextMetrics attaches the absence counter. Separate from the
// constructor so the observability wiring stays optional and every existing
// caller keeps working unchanged.
func (s *IncidentService) WithHostContextMetrics(m port.HostContextMetrics) *IncidentService {
	s.hostCtxObs = m
	return s
}

// recordAbsence counts one absence reason. no_host_attached is never passed here:
// it is the normal state of most monitors, not a signal (spec 089, FR-013a).
func (s *IncidentService) recordAbsence(reason string) {
	if s.hostCtxObs != nil {
		s.hostCtxObs.RecordHostContextAbsent(reason)
	}
}

// NewIncidentService creates a new IncidentService with the given repository dependencies.
func NewIncidentService(
	incidents port.IncidentRepository,
	eventSteps port.IncidentEventStepRepository,
	hostMetrics port.HostMetricsRepository,
	hosts port.HostRepository,
	rawWindow time.Duration,
) *IncidentService {
	return &IncidentService{
		incidents:   incidents,
		eventSteps:  eventSteps,
		hostMetrics: hostMetrics,
		hosts:       hosts,
		rawWindow:   rawWindow,
		now:         time.Now,
	}
}

// ListAll retrieves all incidents with pagination.
// Limit defaults to 25 if not provided or invalid.
// Offset defaults to 0 if negative.
func (s *IncidentService) ListAll(ctx context.Context, limit, offset int) ([]*domain.Incident, error) {
	if limit <= 0 {
		limit = 25
	}

	if offset < 0 {
		offset = 0
	}

	incidents, err := s.incidents.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list incidents: %w", err)
	}

	return incidents, nil
}

// ListByFilter passes the dynamic filter through to the repo.
func (s *IncidentService) ListByFilter(ctx context.Context, f dynquery.IncidentFilter, page, perPage int) ([]*domain.Incident, int, error) {
	return s.incidents.ListIncidentsByFilter(ctx, f, page, perPage)
}

// ListUnresolved retrieves all unresolved incidents with pagination.
func (s *IncidentService) ListUnresolved(ctx context.Context, limit, offset int) ([]*domain.Incident, error) {
	if limit <= 0 {
		limit = 25
	}

	if offset < 0 {
		offset = 0
	}

	incidents, err := s.incidents.FindUnresolved(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list unresolved incidents: %w", err)
	}

	return incidents, nil
}

// GetIncidentByID retrieves a single incident by its ID with all related event steps.
func (s *IncidentService) GetIncidentByID(ctx context.Context, id string) (*domain.Incident, error) {
	incident, err := s.incidents.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: incident not found", ErrResourceNotFound)
		}
		return nil, fmt.Errorf("failed to get incident: %w", err)
	}

	s.attachEscalation(ctx, incident)

	// The detail is still useful without its timeline.
	steps, err := s.GetEventStepsForIncident(ctx, incident.ID)
	if err != nil {
		return incident, nil
	}
	incident.EventStep = steps

	// One host lookup for the whole read (spec 092): it decides whether the
	// recorded machine still exists, and it is handed to the context builder so
	// that builder does not look the same host up again.
	host := s.resolveHostLink(ctx, incident)
	incident.HostContext = s.buildHostContext(ctx, incident, host)
	s.attachExplanation(ctx, incident)

	return incident, nil
}

// resolveHostLink answers "which machine, and how do we know" for the read path
// (spec 092, FR-008a), sets it on the incident, and returns the host row so the
// caller can reuse the lookup.
//
// A recorded machine that no longer exists stays recorded -- Exists: false,
// Source unchanged. Falling back would put the incident on a machine that was
// never involved, which is the defect this exists to remove. Nothing is set when
// there is no machine to describe: absence is absence, not a zero-filled object.
func (s *IncidentService) resolveHostLink(ctx context.Context, incident *domain.Incident) *domain.Host {
	hostID, source := incident.ResolveHost()
	if source == domain.HostLinkSourceNone {
		return nil
	}
	link := &domain.HostLink{HostID: hostID, Source: source}
	if s.hosts != nil {
		if host, err := s.hosts.FindByID(ctx, hostID); err == nil && host != nil {
			link.Exists = true
			incident.HostLink = link
			return host
		}
	}
	incident.HostLink = link
	return nil
}

// attachExplanation adds the causal narrative and the events behind it
// (spec 091).
//
// One lookup serves both: the sentence names an event and the list makes it
// checkable, and paying two queries for one answer would be waste. Best-effort
// by contract -- the correlator returns an empty result on every failure path,
// so an incident detail is never lost to its own enrichment.
//
// Deliberately independent of buildHostContext above rather than nested inside
// it: that one returns nil as soon as the window holds no metric samples, and
// metrics purge long before events do (ADR 0011). Nesting would drop the
// explanation for exactly the incidents where an event is the only evidence
// left, which is every incident older than about a week (FR-006, SC-007).
func (s *IncidentService) attachExplanation(ctx context.Context, incident *domain.Incident) {
	if s.correlator == nil {
		return
	}
	res := s.correlator.ForIncident(ctx, incident)
	incident.Explanation = res.Explanation
	incident.HostEvents = res.Events
}

// GetIncidentsByResource retrieves all incidents for a specific resource with pagination.
func (s *IncidentService) GetIncidentsByResource(ctx context.Context, resourceID string, limit, offset int) ([]*domain.Incident, error) {
	if limit <= 0 {
		limit = 25
	}

	if offset < 0 {
		offset = 0
	}

	incidents, err := s.incidents.FindByResource(ctx, resourceID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents for resource: %w", err)
	}

	return incidents, nil
}

// GetEventStepsForIncident retrieves all event steps for a specific incident.
func (s *IncidentService) GetEventStepsForIncident(ctx context.Context, incidentID string) ([]domain.IncidentEventStep, error) {
	steps, err := s.eventSteps.ListByIncident(ctx, incidentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get event steps: %w", err)
	}
	var result []domain.IncidentEventStep
	for _, step := range steps {
		result = append(result, *step)
	}
	return result, nil
}

// attachEscalation reads who took charge of the incident and what its escalation
// did. A part that cannot be read is left out: the rest of the page matters more.
func (s *IncidentService) attachEscalation(ctx context.Context, incident *domain.Incident) {
	if s.runs == nil || s.acks == nil {
		return
	}
	if ack, err := s.acks.GetAcknowledgement(ctx, incident.ID); err == nil {
		detail := &domain.AcknowledgementDetail{IncidentAcknowledgement: *ack}
		if ack.UserID != "" && s.users != nil {
			if user, err := s.users.FindByID(ctx, ack.UserID); err == nil {
				detail.UserName = user.Name
			}
		}
		incident.Acknowledgement = detail
	} else if !errors.Is(err, repository.ErrNotFound) {
		slog.WarnContext(ctx, "incident detail: acknowledgement not read", "incident_id", incident.ID, "error", err)
	}

	run, err := s.runs.GetRun(ctx, incident.ID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			slog.WarnContext(ctx, "incident detail: escalation not read", "incident_id", incident.ID, "error", err)
		}
		return
	}
	if !run.Ran() {
		return
	}
	deliveries, err := s.runs.ListDeliveries(ctx, incident.ID)
	if err != nil {
		slog.WarnContext(ctx, "incident detail: escalation messages not read", "incident_id", incident.ID, "error", err)
		return
	}
	incident.Escalation = &domain.EscalationDetail{Run: *run, Deliveries: deliveries}
}

// GetActiveIncident returns the most recent unresolved incident for a resource.
// When no active incident exists, it returns (nil, nil).
func (s *IncidentService) GetActiveIncident(ctx context.Context, resourceID string) (*dto.LiveActiveIncident, error) {
	if resourceID == "" {
		return nil, fmt.Errorf("resource_id is required")
	}

	incident, err := s.incidents.FindActiveByResourceID(ctx, resourceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get active incident for resource %s: %w", resourceID, err)
	}

	return &dto.LiveActiveIncident{
		ID:        incident.ID,
		StartedAt: incident.StartedAt,
		Cause:     incident.Cause,
	}, nil
}

// buildHostContext aggregates what the monitor's host was doing around the
// incident start. It is best-effort by contract: every failure path returns nil
// so the incident detail response is never lost to its own enrichment
// (spec 089, FR-012).
//
// The machine is the one recorded when the incident opened (spec 092). Only an
// incident that predates recording falls back to the monitor's current host,
// and every surface showing that fallback marks it as inferred.
func (s *IncidentService) buildHostContext(ctx context.Context, incident *domain.Incident, host *domain.Host) *domain.HostContext {
	if s.hostMetrics == nil || s.hosts == nil {
		return nil
	}
	// The machine as it was when the incident opened, not as the monitor points
	// at today (spec 092). One rule, on the domain type, shared with the
	// correlation package so the two surfaces cannot disagree.
	hostID, source := incident.ResolveHost()
	if source == domain.HostLinkSourceNone {
		// The normal state of most monitors, not a signal. Not logged, not counted.
		return nil
	}

	from := incident.StartedAt.Add(-domain.HostContextWindowBefore)
	to := incident.StartedAt.Add(domain.HostContextWindowAfter)
	// The window may still be elapsing when the operator opens a fresh incident;
	// aggregate over what exists rather than waiting for it (FR-004).
	if now := s.now(); to.After(now) {
		to = now
	}
	if !to.After(from) {
		return nil
	}

	agg, err := s.hostMetrics.AggregateWindow(ctx, hostID, from, to)
	if err != nil {
		slog.Debug("incident host context: aggregate failed",
			"incident_id", incident.ID, "host_id", hostID, "error", err)
		s.recordAbsence("lookup_error")
		return nil
	}
	if agg == nil || agg.SampleCount == 0 {
		// Either the host never reported in this window, or retention has since
		// purged it. The window's age tells them apart.
		if s.rawWindow > 0 && from.Before(s.now().Add(-s.rawWindow)) {
			s.recordAbsence("out_of_retention")
		} else {
			s.recordAbsence("no_samples")
		}
		return nil
	}

	// The host was looked up once by the caller. Nil here means it no longer
	// exists: the record stands on the incident's HostLink, but there is no
	// name to show and, since retention cascades with the host, no metrics --
	// so no context. Counted the way it always was.
	if host == nil {
		slog.Debug("incident host context: recorded host no longer exists",
			"incident_id", incident.ID, "host_id", hostID)
		s.recordAbsence("lookup_error")
		return nil
	}

	return &domain.HostContext{
		HostID:      hostID,
		HostName:    host.Name,
		PeakCPUPct:  agg.PeakCPUPct,
		PeakMemPct:  agg.PeakMemPct,
		WorstDisk:   worstDisk(agg.Disks),
		SampleCount: agg.SampleCount,
		Resolution:  s.resolutionFor(from),
		WindowFrom:  from,
		WindowTo:    to,
	}
}

// resolutionFor reports whether the window is entirely inside the configured
// full-resolution retention window. It takes the window's *start*, not its end:
// a window that straddles the threshold has thinned samples in it, so judging it
// by its most recent edge would call a partly-degraded aggregate exact.
//
// It errs toward reduced -- the thinning job runs periodically, so samples just
// past the threshold may still be at full resolution, and understating confidence
// is harmless where overstating it is not (spec 089, FR-007b). It never inspects
// the samples themselves: the agent's reporting interval is configurable, so a
// host natively reporting once a minute would otherwise be mislabelled as
// degraded while its data is intact (FR-007a).
func (s *IncidentService) resolutionFor(windowStart time.Time) domain.HostContextResolution {
	if s.rawWindow <= 0 {
		return domain.HostContextReduced
	}
	if windowStart.After(s.now().Add(-s.rawWindow)) {
		return domain.HostContextFull
	}
	return domain.HostContextReduced
}

// worstDisk returns the highest-utilisation mount seen anywhere in the window,
// or nil when no sample reported one. A host with no disks still gets its CPU and
// memory peaks: one missing signal must not suppress the others.
func worstDisk(docs [][]domain.DiskUsage) *domain.DiskUsage {
	var worst *domain.DiskUsage
	for _, doc := range docs {
		for i := range doc {
			if worst == nil || doc[i].UsedPct > worst.UsedPct {
				d := doc[i]
				worst = &d
			}
		}
	}
	return worst
}
