package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
)

// escalationFiguresPeriod is the period of the figures on the Escalation page.
const escalationFiguresPeriod = 30 * 24 * time.Hour

// EscalationOverviewService says what the saved policies really cover and
// whether they can reach someone (spec 101).
type EscalationOverviewService struct {
	policies   port.EscalationRepository
	resources  port.ResourceRepository
	components port.ComponentRepository
	tags       port.TagsRepository
	channels   port.NotificationChannelRepository
	runs       port.EscalationRunRepository
	now        func() time.Time
}

// EscalationOverviewRepositories is everything the overview reads.
type EscalationOverviewRepositories struct {
	Policies   port.EscalationRepository
	Resources  port.ResourceRepository
	Components port.ComponentRepository
	Tags       port.TagsRepository
	Channels   port.NotificationChannelRepository
	Runs       port.EscalationRunRepository
}

func NewEscalationOverviewService(r EscalationOverviewRepositories) *EscalationOverviewService {
	return &EscalationOverviewService{
		policies: r.Policies, resources: r.Resources, components: r.Components, tags: r.Tags,
		channels: r.Channels, runs: r.Runs, now: time.Now,
	}
}

// Overview reads everything once and decides with the function the engine uses.
func (s *EscalationOverviewService) Overview(ctx context.Context) (*domain.EscalationOverview, error) {
	policies, err := s.policies.List(ctx) // in priority order, as the engine reads them
	if err != nil {
		return nil, fmt.Errorf("escalation overview: policies: %w", err)
	}
	monitors, err := s.resources.FindActive(ctx, math.MaxInt32, 0)
	if err != nil {
		return nil, fmt.Errorf("escalation overview: monitors: %w", err)
	}
	scopes, err := s.scopeNames(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.channels.ListForScan(ctx) // one unreadable channel must not hide the page
	if err != nil {
		return nil, fmt.Errorf("escalation overview: channels: %w", err)
	}
	usable := map[string]bool{}
	for _, row := range rows {
		usable[row.Channel.ID] = row.DecryptErr == nil && !row.Channel.IsDisabled()
	}
	figures, err := s.runs.Figures(ctx, s.now().Add(-escalationFiguresPeriod))
	if err != nil {
		return nil, fmt.Errorf("escalation overview: figures: %w", err)
	}

	out := &domain.EscalationOverview{EscalationFigures: figures, Policies: []domain.EscalationPolicyOverview{}}
	covered := map[string]int{}
	for _, m := range monitors {
		if p := domain.FirstMatchingPolicy(policies, m); p != nil {
			covered[p.ID]++
			out.CoveredMonitors++
		}
	}
	for _, p := range policies {
		o := domain.EscalationPolicyOverview{PolicyID: p.ID, ScopeLabel: p.Scope.Value, CoveredMonitors: covered[p.ID]}
		name, known := scopes[p.Scope]
		if known {
			o.ScopeLabel = name
		}
		switch {
		case !known:
			o.Problems = append(o.Problems, domain.EscalationProblem{Kind: domain.EscalationProblemScopeMissing})
		case p.IsActive && o.CoveredMonitors == 0:
			o.Problems = append(o.Problems, domain.EscalationProblem{Kind: domain.EscalationProblemNoMonitor})
		}
		for i, step := range p.Steps {
			if !anyUsable(step.ChannelIDs, usable) {
				o.Problems = append(o.Problems, domain.EscalationProblem{Kind: domain.EscalationProblemStepUnreachable, Step: i + 1})
			}
		}
		out.Policies = append(out.Policies, o)
	}
	return out, nil
}

func anyUsable(ids []string, usable map[string]bool) bool {
	for _, id := range ids {
		if usable[id] {
			return true
		}
	}
	return false
}

// scopeNames gives the name of every scope a policy can point at. A tag answers
// to its identifier and to its name, like in EscalationPolicyMatches.
func (s *EscalationOverviewService) scopeNames(ctx context.Context) (map[domain.EscalationScope]string, error) {
	components, err := s.components.List(ctx, math.MaxInt32, 0)
	if err != nil {
		return nil, fmt.Errorf("escalation overview: components: %w", err)
	}
	tags, err := s.tags.List(ctx, math.MaxInt32, 0)
	if err != nil {
		return nil, fmt.Errorf("escalation overview: tags: %w", err)
	}
	out := map[domain.EscalationScope]string{}
	for _, c := range components {
		out[domain.EscalationScope{Kind: domain.EscalationScopeComponent, Value: c.ID}] = c.Name
	}
	for _, t := range tags {
		out[domain.EscalationScope{Kind: domain.EscalationScopeTag, Value: t.Name}] = t.Name
		out[domain.EscalationScope{Kind: domain.EscalationScopeTag, Value: t.ID}] = t.Name
	}
	return out, nil
}
