package monitoring

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
)

// Executor runs one check from the instance itself.
type Executor interface {
	ExecuteCheck(resource *domain.Resource) (domain.CheckResult, error)
}

// Round is what the runner hands back to the worker.
type Round struct {
	// Result is the single result the existing confirmation window and flap
	// detection consume. For one location it is the plain check result.
	Result domain.CheckResult
	// Outcome is empty for a single location (no round happened); otherwise the
	// decided outcome. Undecided means: neither a failure nor a success.
	Outcome domain.RoundOutcome
}

// RunOptions tunes one run.
type RunOptions struct {
	// LocalOnly skips remote locations (a monitor under maintenance never asks a
	// probe to check anything).
	LocalOnly bool
}

// RoundRunner runs one round of a monitor across its locations (spec 099,
// research D1/D3). With no remote location it is a plain pass-through to the
// executor, so existing monitors behave exactly as before.
type RoundRunner struct {
	exec Executor
	locs port.LocationRepository // nil: pass-through only

	// OnUnsupported is called once per (monitor, location) when a probe has
	// stopped declaring the monitor's check type (FR-004a). Optional.
	OnUnsupported func(ctx context.Context, resource *domain.Resource, loc *domain.Location)

	Now       func() time.Time
	PollEvery time.Duration // how often to look for probe results
	Grace     time.Duration // added to the check timeout before the round closes

	mu     sync.Mutex
	remote map[string]remoteEntry
}

type remoteEntry struct {
	has bool
	at  time.Time
}

const remoteCacheTTL = 10 * time.Second

func NewRoundRunner(exec Executor, locs port.LocationRepository) *RoundRunner {
	return &RoundRunner{
		exec:      exec,
		locs:      locs,
		Now:       time.Now,
		PollEvery: 300 * time.Millisecond,
		Grace:     5 * time.Second,
		remote:    map[string]remoteEntry{},
	}
}

// Invalidate forgets what is cached about a monitor's locations; the next run
// reads them again (FR-017: a change takes effect from the next round).
func (r *RoundRunner) Invalidate(resourceID string) {
	r.mu.Lock()
	delete(r.remote, resourceID)
	r.mu.Unlock()
}

func (r *RoundRunner) hasRemote(ctx context.Context, resourceID string) bool {
	if r.locs == nil {
		return false
	}
	now := r.Now()
	r.mu.Lock()
	e, ok := r.remote[resourceID]
	r.mu.Unlock()
	if ok && now.Sub(e.at) < remoteCacheTTL {
		return e.has
	}
	has, err := r.locs.HasRemote(ctx, resourceID)
	if err != nil {
		// Never turn a storage hiccup into a missed check: fall back to the
		// plain local path and look again next time.
		return false
	}
	r.mu.Lock()
	r.remote[resourceID] = remoteEntry{has: has, at: now}
	r.mu.Unlock()
	return has
}

// HasRemote reports whether a monitor is checked from any remote location.
func (r *RoundRunner) HasRemote(ctx context.Context, resourceID string) bool {
	return r.hasRemote(ctx, resourceID)
}

// Run executes the round for a monitor.
func (r *RoundRunner) Run(ctx context.Context, resource *domain.Resource, opts RunOptions) (Round, error) {
	if !r.hasRemote(ctx, resource.ID) {
		res, err := r.exec.ExecuteCheck(resource)
		return Round{Result: res}, err
	}
	return r.runMulti(ctx, resource, opts)
}

type participant struct {
	id    string
	name  string
	local bool
	loc   *domain.Location
}

func (r *RoundRunner) runMulti(ctx context.Context, resource *domain.Resource, opts RunOptions) (Round, error) {
	assignments, err := r.locs.ListAssignments(ctx, resource.ID)
	if err != nil || len(assignments) == 0 {
		res, execErr := r.exec.ExecuteCheck(resource)
		return Round{Result: res}, execErr
	}
	all, err := r.locs.List(ctx)
	if err != nil {
		res, execErr := r.exec.ExecuteCheck(resource)
		return Round{Result: res}, execErr
	}
	byID := make(map[string]*domain.Location, len(all))
	for _, l := range all {
		byID[l.ID] = l
	}

	var parts []participant
	for _, a := range assignments {
		if a.LocationID == domain.MainLocationID {
			parts = append(parts, participant{id: domain.MainLocationID, name: "main", local: true})
			continue
		}
		l, ok := byID[a.LocationID]
		if !ok || !l.IsActive { // disabled locations are not part of M (FR-004c)
			continue
		}
		parts = append(parts, participant{id: l.ID, name: l.Name, loc: l})
	}
	if len(parts) == 0 {
		res, execErr := r.exec.ExecuteCheck(resource)
		return Round{Result: res}, execErr
	}
	if opts.LocalOnly {
		res, execErr := r.exec.ExecuteCheck(resource)
		return Round{Result: res}, execErr
	}
	// Main first, then by name: a deterministic order for picking the result.
	sort.SliceStable(parts, func(i, j int) bool {
		if parts[i].local != parts[j].local {
			return parts[i].local
		}
		return parts[i].name < parts[j].name
	})

	total := len(parts)
	required := DefaultRequired(total)
	if v, err := r.locs.GetRequired(ctx, resource.ID); err == nil && v != nil {
		required = ClampRequired(*v, total)
	}

	started := r.Now()
	timeout := time.Duration(resource.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	wait := timeout + r.Grace
	round := &domain.CheckRound{ID: ulid.Make().String(), ResourceID: resource.ID, StartedAt: started, Required: required, Total: total}
	if err := r.locs.CreateRound(ctx, round); err != nil {
		res, execErr := r.exec.ExecuteCheck(resource)
		return Round{Result: res}, execErr
	}

	liveWindow := time.Duration(resource.Interval) * time.Second * 2
	liveWindow = max(liveWindow, 60*time.Second)

	statuses := map[string]domain.LocationOutcome{}
	views := map[string]domain.CheckResult{}
	var expected []string // remote locations we are waiting for

	for _, p := range parts {
		if p.local {
			continue
		}
		l := p.loc
		seen := l.LastSeenAt != nil && started.Sub(*l.LastSeenAt) <= liveWindow
		if !seen || l.State == domain.LocationStateNever {
			statuses[p.id] = domain.LocationSilent
			continue
		}
		if !l.CanRun(resource.Type) {
			statuses[p.id] = domain.LocationSilent
			if r.OnUnsupported != nil {
				r.OnUnsupported(ctx, resource, l)
			}
			continue
		}
		req := &domain.LocationRequest{
			ID: ulid.Make().String(), RoundID: round.ID, ResourceID: resource.ID, LocationID: p.id,
			CreatedAt: started, ExpiresAt: started.Add(wait),
		}
		if err := r.locs.EnqueueRequest(ctx, req); err != nil {
			statuses[p.id] = domain.LocationSilent
			continue
		}
		expected = append(expected, p.id)
	}

	// The local check runs concurrently with the probes.
	var (
		localRes  domain.CheckResult
		localErr  error
		localDone = make(chan struct{})
		hasLocal  bool
	)
	for _, p := range parts {
		if p.local {
			hasLocal = true
		}
	}
	if hasLocal {
		go func() {
			defer close(localDone)
			localRes, localErr = r.exec.ExecuteCheck(resource)
		}()
	} else {
		close(localDone)
	}

	deadline := started.Add(wait)
	ticker := time.NewTicker(r.PollEvery)
	defer ticker.Stop()
	remoteAnswered := map[string]domain.RoundResult{}
	localFinished := !hasLocal
loop:
	for {
		if !localFinished {
			select {
			case <-localDone:
				localFinished = true
			default:
			}
		}
		if len(expected) > len(remoteAnswered) {
			if results, err := r.locs.ListResults(ctx, round.ID); err == nil {
				for _, rr := range results {
					if rr.LocationID == domain.MainLocationID {
						continue
					}
					remoteAnswered[rr.LocationID] = rr
				}
			}
		}
		if localFinished && len(remoteAnswered) >= len(expected) {
			break
		}
		if !r.Now().Before(deadline) {
			break
		}
		select {
		case <-ctx.Done():
			break loop
		case <-ticker.C:
		case <-localDone:
			localFinished = true
		}
	}

	if hasLocal {
		if !localFinished {
			// Never wait beyond the deadline for a stuck local check.
			statuses[domain.MainLocationID] = domain.LocationSilent
		} else if localErr != nil {
			statuses[domain.MainLocationID] = domain.LocationSilent
		} else {
			if localRes.Status == string(domain.StatusUp) {
				statuses[domain.MainLocationID] = domain.LocationUp
			} else {
				statuses[domain.MainLocationID] = domain.LocationDown
			}
			views[domain.MainLocationID] = localRes
		}
	}
	remoteMs := map[string]int{}
	remoteCause := map[string]string{}
	for _, id := range expected {
		rr, ok := remoteAnswered[id]
		if !ok {
			statuses[id] = domain.LocationSilent
			continue
		}
		statuses[id] = rr.Status
		remoteMs[id] = rr.ResponseTimeMs
		remoteCause[id] = rr.Cause
	}

	closedAt := r.Now()
	// Close first: anything a probe sends from now on is stored as late and
	// cannot change this decision (FR-014).
	outcomesOrdered := make([]domain.LocationOutcome, 0, total)
	for _, p := range parts {
		outcomesOrdered = append(outcomesOrdered, statuses[p.id])
	}
	decision := Decide(required, outcomesOrdered)
	_ = r.locs.CloseRound(ctx, round.ID, decision, closedAt)

	var locViews []domain.LocationOutcomeView
	for _, p := range parts {
		st := statuses[p.id]
		ms := remoteMs[p.id]
		if p.local {
			ms = int(localRes.ResponseTime / time.Millisecond)
			_, _ = r.locs.InsertResult(ctx, &domain.RoundResult{RoundID: round.ID, LocationID: p.id, Status: st, ResponseTimeMs: ms, ReceivedAt: closedAt})
		} else if _, answered := remoteAnswered[p.id]; !answered {
			_, _ = r.locs.InsertResult(ctx, &domain.RoundResult{RoundID: round.ID, LocationID: p.id, Status: domain.LocationSilent, ReceivedAt: closedAt})
		}
		locViews = append(locViews, domain.LocationOutcomeView{LocationID: p.id, Name: p.name, Status: st, ResponseTimeMs: ms})
	}

	out := Round{Outcome: decision}
	switch decision {
	case domain.RoundFailed:
		out.Result = pickResult(parts, statuses, views, remoteMs, remoteCause, domain.LocationDown)
		out.Result.Status = string(domain.StatusDown)
	case domain.RoundOK:
		out.Result = pickResult(parts, statuses, views, remoteMs, remoteCause, domain.LocationUp)
		out.Result.Status = string(domain.StatusUp)
	default:
		out.Result = domain.CheckResult{Status: string(domain.StatusUnknown)}
	}
	out.Result.Locations = locViews
	return out, nil
}

// pickResult returns the first location of the deciding class, main first, then
// by name: the full result of the main instance when it is one of them, a
// minimal result built from the probe's report otherwise.
func pickResult(parts []participant, statuses map[string]domain.LocationOutcome, views map[string]domain.CheckResult, ms map[string]int, cause map[string]string, want domain.LocationOutcome) domain.CheckResult {
	for _, p := range parts {
		if statuses[p.id] != want {
			continue
		}
		if v, ok := views[p.id]; ok {
			return v
		}
		return domain.CheckResult{
			ResponseTime: time.Duration(ms[p.id]) * time.Millisecond,
			ErrorMessage: cause[p.id],
		}
	}
	return domain.CheckResult{}
}
