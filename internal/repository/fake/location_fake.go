package fake

import (
	"context"
	"sort"
	"sync"
	"time"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
)

// LocationFake is an in-memory port.LocationRepository (spec 099).
type LocationFake struct {
	mu          sync.Mutex
	locations   map[string]*domain.Location
	assignments map[string][]domain.ResourceLocation
	rules       map[string]int
	rounds      map[string]*domain.CheckRound
	results     map[string]map[string]domain.RoundResult // round -> location -> result
	requests    map[string]*domain.LocationRequest
}

var _ port.LocationRepository = (*LocationFake)(nil)

func NewLocationFake() *LocationFake {
	return &LocationFake{
		locations:   map[string]*domain.Location{},
		assignments: map[string][]domain.ResourceLocation{},
		rules:       map[string]int{},
		rounds:      map[string]*domain.CheckRound{},
		results:     map[string]map[string]domain.RoundResult{},
		requests:    map[string]*domain.LocationRequest{},
	}
}

func cloneLocation(l *domain.Location) *domain.Location {
	cp := *l
	cp.Capabilities = append([]string{}, l.Capabilities...)
	return &cp
}

func (f *LocationFake) Create(_ context.Context, l *domain.Location) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.locations {
		if o.Name == l.Name || o.CredentialHash == l.CredentialHash {
			return repository.ErrDuplicate
		}
	}
	l.EnsureID()
	now := time.Now()
	if l.CreatedAt.IsZero() {
		l.CreatedAt = now
	}
	l.UpdatedAt = now
	if l.State == "" {
		l.State = domain.LocationStateNever
	}
	if l.Capabilities == nil {
		l.Capabilities = []string{}
	}
	f.locations[l.ID] = cloneLocation(l)
	return nil
}

func (f *LocationFake) FindByID(_ context.Context, id string) (*domain.Location, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.locations[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return cloneLocation(l), nil
}

func (f *LocationFake) FindActiveByCredentialHash(_ context.Context, hash string) (*domain.Location, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, l := range f.locations {
		if l.CredentialHash == hash && l.IsActive {
			return cloneLocation(l), nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *LocationFake) List(_ context.Context) ([]*domain.Location, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*domain.Location, 0, len(f.locations))
	for _, l := range f.locations {
		out = append(out, cloneLocation(l))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (f *LocationFake) Update(_ context.Context, l *domain.Location) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.locations[l.ID]
	if !ok {
		return repository.ErrNotFound
	}
	for id, o := range f.locations {
		if id != l.ID && o.Name == l.Name {
			return repository.ErrDuplicate
		}
	}
	cur.Name, cur.IsActive, cur.UpdatedAt = l.Name, l.IsActive, time.Now()
	l.UpdatedAt = cur.UpdatedAt
	return nil
}

func (f *LocationFake) UpdateCredential(_ context.Context, id, hash, prefix string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.locations[id]
	if !ok {
		return repository.ErrNotFound
	}
	for oid, o := range f.locations {
		if oid != id && o.CredentialHash == hash {
			return repository.ErrDuplicate
		}
	}
	cur.CredentialHash, cur.CredentialPrefix, cur.UpdatedAt = hash, prefix, time.Now()
	return nil
}

func (f *LocationFake) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.locations[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.locations, id)
	return nil
}

func (f *LocationFake) TouchSeen(_ context.Context, id string, at time.Time, capabilities []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.locations[id]
	if !ok {
		return repository.ErrNotFound
	}
	t := at
	cur.LastSeenAt, cur.CapabilitiesAt = &t, &t
	cur.Capabilities = append([]string{}, capabilities...)
	cur.State, cur.OfflineSince, cur.UpdatedAt = domain.LocationStateOnline, nil, at
	return nil
}

func (f *LocationFake) UpdateLiveness(_ context.Context, id, state string, offlineSince *time.Time, alerted bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.locations[id]
	if !ok {
		return repository.ErrNotFound
	}
	cur.State, cur.Alerted, cur.UpdatedAt = state, alerted, time.Now()
	if offlineSince != nil {
		t := *offlineSince
		cur.OfflineSince = &t
	} else {
		cur.OfflineSince = nil
	}
	return nil
}

func (f *LocationFake) ListAssignments(_ context.Context, resourceID string) ([]domain.ResourceLocation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := append([]domain.ResourceLocation{}, f.assignments[resourceID]...)
	sort.Slice(out, func(i, j int) bool { return out[i].LocationID < out[j].LocationID })
	return out, nil
}

func (f *LocationFake) ReplaceAssignments(_ context.Context, resourceID string, assignments []domain.ResourceLocation, required *int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	seen := map[string]bool{}
	next := make([]domain.ResourceLocation, 0, len(assignments))
	for _, a := range assignments {
		if seen[a.LocationID] {
			return repository.ErrDuplicate
		}
		seen[a.LocationID] = true
		a.ResourceID = resourceID
		next = append(next, a)
	}
	if len(next) == 0 {
		delete(f.assignments, resourceID)
	} else {
		f.assignments[resourceID] = next
	}
	if required == nil {
		delete(f.rules, resourceID)
	} else {
		f.rules[resourceID] = *required
	}
	return nil
}

func (f *LocationFake) GetRequired(_ context.Context, resourceID string) (*int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.rules[resourceID]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

func (f *LocationFake) ListResourcesForLocation(_ context.Context, locationID string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.resourcesForLocationLocked(locationID), nil
}

func (f *LocationFake) resourcesForLocationLocked(locationID string) []string {
	out := []string{}
	for rid, as := range f.assignments {
		for _, a := range as {
			if a.LocationID == locationID {
				out = append(out, rid)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func (f *LocationFake) RemoveLocationAssignments(_ context.Context, locationID string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := f.resourcesForLocationLocked(locationID)
	for _, rid := range ids {
		kept := f.assignments[rid][:0:0]
		for _, a := range f.assignments[rid] {
			if a.LocationID != locationID {
				kept = append(kept, a)
			}
		}
		if len(kept) == 0 {
			delete(f.assignments, rid)
		} else {
			f.assignments[rid] = kept
		}
	}
	return ids, nil
}

func (f *LocationFake) HasRemote(_ context.Context, resourceID string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, a := range f.assignments[resourceID] {
		if a.LocationID != domain.MainLocationID {
			return true, nil
		}
	}
	return false, nil
}

func (f *LocationFake) MarkUnsupportedAlerted(_ context.Context, resourceID, locationID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	as := f.assignments[resourceID]
	for i := range as {
		if as[i].LocationID == locationID {
			as[i].UnsupportedAlerted = true
		}
	}
	return nil
}

func (f *LocationFake) CreateRound(_ context.Context, r *domain.CheckRound) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.rounds[r.ID]; ok {
		return repository.ErrDuplicate
	}
	if r.StartedAt.IsZero() {
		r.StartedAt = time.Now()
	}
	cp := *r
	f.rounds[r.ID] = &cp
	return nil
}

func (f *LocationFake) CloseRound(_ context.Context, id string, outcome domain.RoundOutcome, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.rounds[id]
	if !ok {
		return repository.ErrNotFound
	}
	t := at
	r.ClosedAt, r.Outcome = &t, outcome
	return nil
}

func (f *LocationFake) InsertResult(_ context.Context, r *domain.RoundResult) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	byLoc := f.results[r.RoundID]
	if byLoc == nil {
		byLoc = map[string]domain.RoundResult{}
		f.results[r.RoundID] = byLoc
	}
	if _, ok := byLoc[r.LocationID]; ok {
		return false, nil
	}
	if r.ReceivedAt.IsZero() {
		r.ReceivedAt = time.Now()
	}
	byLoc[r.LocationID] = *r
	return true, nil
}

func (f *LocationFake) ListResults(_ context.Context, roundID string) ([]domain.RoundResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.RoundResult, 0, len(f.results[roundID]))
	for _, r := range f.results[roundID] {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LocationID < out[j].LocationID })
	return out, nil
}

func (f *LocationFake) LatestResults(_ context.Context, resourceID string) ([]domain.RoundResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	best := map[string]domain.RoundResult{}
	for roundID, byLoc := range f.results {
		round, ok := f.rounds[roundID]
		if !ok || round.ResourceID != resourceID {
			continue
		}
		for loc, r := range byLoc {
			cur, has := best[loc]
			ms, cms := r.ReceivedAt.UnixMilli(), cur.ReceivedAt.UnixMilli()
			if !has || ms > cms || (ms == cms && r.RoundID > cur.RoundID) {
				best[loc] = r
			}
		}
	}
	out := make([]domain.RoundResult, 0, len(best))
	for _, r := range best {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LocationID < out[j].LocationID })
	return out, nil
}

func (f *LocationFake) FindRound(_ context.Context, id string) (*domain.CheckRound, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.rounds[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *r
	return &cp, nil
}

func (f *LocationFake) DeleteRoundsBefore(_ context.Context, before time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, r := range f.rounds {
		if r.StartedAt.UnixMilli() < before.UnixMilli() {
			delete(f.rounds, id)
			delete(f.results, id)
		}
	}
	return nil
}

func (f *LocationFake) EnqueueRequest(_ context.Context, q *domain.LocationRequest) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if q.ID == "" {
		b := domain.Base{}
		b.EnsureID()
		q.ID = b.ID
	}
	if _, ok := f.requests[q.ID]; ok {
		return repository.ErrDuplicate
	}
	if q.CreatedAt.IsZero() {
		q.CreatedAt = time.Now()
	}
	cp := *q
	f.requests[q.ID] = &cp
	return nil
}

func (f *LocationFake) ClaimPending(_ context.Context, locationID string, now time.Time, limit int) ([]domain.LocationRequest, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cands := []*domain.LocationRequest{}
	for _, q := range f.requests {
		if q.LocationID == locationID && q.ClaimedAt == nil && q.ExpiresAt.UnixMilli() > now.UnixMilli() {
			cands = append(cands, q)
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		a, b := cands[i].CreatedAt.UnixMilli(), cands[j].CreatedAt.UnixMilli()
		if a != b {
			return a < b
		}
		return cands[i].ID < cands[j].ID
	})
	out := []domain.LocationRequest{}
	for _, q := range cands {
		if len(out) >= limit {
			break
		}
		t := now
		q.ClaimedAt = &t
		out = append(out, *q)
	}
	return out, nil
}

func (f *LocationFake) FindRequest(_ context.Context, id string) (*domain.LocationRequest, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	q, ok := f.requests[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *q
	return &cp, nil
}

func (f *LocationFake) DeleteExpiredRequests(_ context.Context, before time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, q := range f.requests {
		if q.ExpiresAt.UnixMilli() < before.UnixMilli() {
			delete(f.requests, id)
		}
	}
	return nil
}
