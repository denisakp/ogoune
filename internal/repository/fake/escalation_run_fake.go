package fake

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
)

var (
	_ port.EscalationRunRepository   = (*EscalationRunFake)(nil)
	_ port.AcknowledgementRepository = (*EscalationRunFake)(nil)
)

// EscalationRunFake is an in-memory port.EscalationRunRepository and
// port.AcknowledgementRepository. It knows nothing about incidents: set
// OpenIncidents, Resolved and Inactive to drive the lists.
type EscalationRunFake struct {
	mu         sync.Mutex
	runs       map[string]*domain.EscalationRun
	deliveries map[deliveryKey]*domain.StepDelivery
	acks       map[string]domain.IncidentAcknowledgement

	OpenIncidents []string
	Resolved      map[string]bool
	Inactive      map[string]bool // by incident
}

type deliveryKey struct {
	incident string
	step     int
	channel  string
}

func NewEscalationRunFake() *EscalationRunFake {
	return &EscalationRunFake{
		runs: map[string]*domain.EscalationRun{}, deliveries: map[deliveryKey]*domain.StepDelivery{},
		acks: map[string]domain.IncidentAcknowledgement{}, Resolved: map[string]bool{}, Inactive: map[string]bool{},
	}
}

func keyOf(d *domain.StepDelivery) deliveryKey { return deliveryKey{d.IncidentID, d.Step, d.ChannelID} }

func (f *EscalationRunFake) InsertRun(_ context.Context, r *domain.EscalationRun) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.runs[r.IncidentID]; ok {
		return false, nil
	}
	cp := *r
	f.runs[r.IncidentID] = &cp
	return true, nil
}

func (f *EscalationRunFake) GetRun(_ context.Context, id string) (*domain.EscalationRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.runs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *r
	return &cp, nil
}

func (f *EscalationRunFake) ListIncidentsWithoutRun(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []string{}
	for _, id := range f.OpenIncidents {
		if _, ok := f.runs[id]; !ok && !f.Resolved[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

func (f *EscalationRunFake) ListRunsToHandle(_ context.Context, now time.Time) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []string{}
	for id, r := range f.runs {
		_, acked := f.acks[id]
		if r.IsLive() && !r.LeaseUntil.After(now) && (!r.NextDueAt.After(now) || f.Resolved[id] || f.Inactive[id] || acked) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, nil
}

// update runs fn on a live chain, held by owner when one is given.
func (f *EscalationRunFake) update(id, owner string, fn func(*domain.EscalationRun)) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.runs[id]
	if !ok || !r.IsLive() || (owner != "" && r.LeaseOwner != owner) {
		return false, nil
	}
	fn(r)
	return true, nil
}

func (f *EscalationRunFake) TakeLease(_ context.Context, id, owner string, now, until time.Time) (bool, error) {
	taken := false
	_, err := f.update(id, "", func(r *domain.EscalationRun) {
		if !r.LeaseUntil.After(now) {
			r.LeaseOwner, r.LeaseUntil, taken = owner, until, true
		}
	})
	return taken, err
}

func (f *EscalationRunFake) RenewLease(_ context.Context, id, owner string, until time.Time) (bool, error) {
	return f.update(id, owner, func(r *domain.EscalationRun) { r.LeaseUntil = until })
}

func (f *EscalationRunFake) ReleaseLease(_ context.Context, id, owner string) error {
	_, err := f.update(id, owner, releaseLease)
	return err
}

func releaseLease(r *domain.EscalationRun) { r.LeaseOwner, r.LeaseUntil = "", time.Time{} }

func (f *EscalationRunFake) Advance(_ context.Context, id, owner string, next int, due, now time.Time) (bool, error) {
	return f.update(id, owner, func(r *domain.EscalationRun) {
		r.State, r.NextStep, r.NextDueAt, r.UpdatedAt = domain.EscalationWaiting, next, due, now
		r.HoldReason, r.HoldSeenAt = "", time.Time{}
		releaseLease(r)
	})
}

func (f *EscalationRunFake) Hold(_ context.Context, id, owner string, reason domain.EscalationHoldReason, now time.Time) (bool, error) {
	return f.update(id, owner, func(r *domain.EscalationRun) {
		r.State, r.HoldReason, r.HoldSeenAt, r.UpdatedAt = domain.EscalationHeld, reason, now, now
		releaseLease(r)
	})
}

func (f *EscalationRunFake) End(_ context.Context, id string, reason domain.EscalationEndReason, now time.Time) (bool, error) {
	return f.update(id, "", func(r *domain.EscalationRun) {
		r.State, r.EndReason, r.EndedAt, r.UpdatedAt = domain.EscalationEnded, reason, now, now
		r.HoldReason, r.NextDueAt = "", time.Time{}
		releaseLease(r)
	})
}

func (f *EscalationRunFake) InsertDelivery(_ context.Context, d *domain.StepDelivery) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.deliveries[keyOf(d)]; ok {
		return false, nil
	}
	cp := *d
	f.deliveries[keyOf(d)] = &cp
	return true, nil
}

func (f *EscalationRunFake) ClaimDelivery(_ context.Context, d *domain.StepDelivery, stale time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if cur, ok := f.deliveries[keyOf(d)]; ok && cur.Status != domain.DeliveryPending &&
		(cur.Status != domain.DeliverySending || cur.AttemptedAt.After(stale)) {
		return false, nil
	}
	_, d.Retaken = f.deliveries[keyOf(d)]
	cp := *d
	cp.Status, cp.Detail, cp.UpdatedAt = domain.DeliverySending, "", d.AttemptedAt
	f.deliveries[keyOf(d)] = &cp
	return true, nil
}

func (f *EscalationRunFake) FinishDelivery(_ context.Context, d *domain.StepDelivery) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if cur, ok := f.deliveries[keyOf(d)]; ok && cur.Status == domain.DeliverySending && cur.AttemptedAt.Equal(d.AttemptedAt) {
		cur.Status, cur.Detail, cur.UpdatedAt = d.Status, d.Detail, d.UpdatedAt
	}
	return nil
}

func (f *EscalationRunFake) ListDeliveries(_ context.Context, id string) ([]domain.StepDelivery, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []domain.StepDelivery{}
	for _, d := range f.deliveries {
		if d.IncidentID == id {
			out = append(out, *d)
		}
	}
	slices.SortFunc(out, func(a, b domain.StepDelivery) int {
		return cmp.Or(a.Step-b.Step, a.AttemptedAt.Compare(b.AttemptedAt), cmp.Compare(a.ChannelID, b.ChannelID))
	})
	return out, nil
}

func (f *EscalationRunFake) ListRecoveriesDue(_ context.Context, stale time.Time) ([]domain.StepDelivery, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []domain.StepDelivery{}
	for _, d := range f.deliveries {
		if d.Step == domain.RecoveryStep && f.Resolved[d.IncidentID] &&
			(d.Status == domain.DeliveryPending || (d.Status == domain.DeliverySending && !d.AttemptedAt.After(stale))) {
			out = append(out, domain.StepDelivery{IncidentID: d.IncidentID, ChannelID: d.ChannelID})
		}
	}
	return out, nil
}

func (f *EscalationRunFake) FailInterrupted(_ context.Context, stale, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.deliveries {
		run := f.runs[d.IncidentID]
		if d.Step > 0 && d.Status == domain.DeliverySending && !d.AttemptedAt.After(stale) && run != nil && run.State == domain.EscalationEnded {
			d.Status, d.Detail, d.UpdatedAt = domain.DeliveryFailed, domain.DeliveryDetailInterrupted, now
		}
	}
	return nil
}

func (f *EscalationRunFake) Figures(_ context.Context, since time.Time) (domain.EscalationFigures, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out domain.EscalationFigures
	var total, n int64
	for id, r := range f.runs {
		if r.StartedAt.Before(since) {
			continue
		}
		for _, d := range f.deliveries {
			if d.IncidentID == id && d.Step > 0 && (d.Status == domain.DeliverySent || d.Status == domain.DeliveryFailed) {
				out.Escalated++
				break
			}
		}
		if a, ok := f.acks[id]; ok {
			total += max(a.At.Sub(r.StartedAt).Milliseconds(), 0)
			n++
		}
	}
	if n > 0 {
		avg := total / n / 1000
		out.AvgAckSeconds = &avg
	}
	return out, nil
}

func (f *EscalationRunFake) Acknowledge(_ context.Context, a *domain.IncidentAcknowledgement) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.acks[a.IncidentID]; ok {
		return false, nil
	}
	f.acks[a.IncidentID] = *a
	return true, nil
}

func (f *EscalationRunFake) GetAcknowledgement(_ context.Context, id string) (*domain.IncidentAcknowledgement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.acks[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &a, nil
}

func (f *EscalationRunFake) ListAcknowledgementsByUser(_ context.Context, userID string) ([]domain.IncidentAcknowledgement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []domain.IncidentAcknowledgement{}
	for _, a := range f.acks {
		if a.UserID == userID {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b domain.IncidentAcknowledgement) int { return a.At.Compare(b.At) })
	return out, nil
}
