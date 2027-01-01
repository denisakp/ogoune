package maintenance

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository"
)

// memoryRepo returns copies, as a database does.
type memoryRepo struct {
	mu      sync.Mutex
	rows    map[string]domain.Maintenance
	updates int
}

func newMemoryRepo(ms ...domain.Maintenance) *memoryRepo {
	r := &memoryRepo{rows: map[string]domain.Maintenance{}}
	for _, m := range ms {
		r.rows[m.ID] = m
	}
	return r
}

func (r *memoryRepo) get(id string) domain.Maintenance {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rows[id]
}

func (r *memoryRepo) Create(_ context.Context, m *domain.Maintenance) (*domain.Maintenance, error) {
	return m, r.Update(context.Background(), m)
}

func (r *memoryRepo) FindByID(_ context.Context, id string) (*domain.Maintenance, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.rows[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &m, nil
}

func (r *memoryRepo) List(_ context.Context, _ string, _, _ int) ([]*domain.Maintenance, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domain.Maintenance
	for _, m := range r.rows {
		out = append(out, &m)
	}
	return out, nil
}

func (r *memoryRepo) Update(_ context.Context, m *domain.Maintenance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[m.ID] = *m
	r.updates++
	return nil
}

func (r *memoryRepo) Delete(context.Context, string) error { return nil }

func (*memoryRepo) HasEndedForResource(context.Context, string, time.Time, time.Time) (bool, error) {
	return false, nil
}

func (r *memoryRepo) FindActiveForResource(context.Context, string, time.Time) ([]*domain.Maintenance, error) {
	return nil, nil
}

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func ptr[T any](v T) *T { return &v }

func recurring(expr string, minutes int, edit func(*domain.Maintenance)) domain.Maintenance {
	m := domain.Maintenance{
		Base:          domain.Base{ID: "m1", CreatedAt: at("2027-01-01T00:00:00Z")},
		Strategy:      domain.Cron,
		Status:        statusScheduled,
		CronExpr:      &expr,
		WindowMinutes: &minutes,
	}
	if edit != nil {
		edit(&m)
	}
	return m
}

func TestTransition(t *testing.T) {
	daily := "0 2 * * *"
	tests := []struct {
		name       string
		m          domain.Maintenance
		now        string
		wantStatus string
		wantNext   string // empty: no further transition
		wantErr    bool
	}{
		{"before the slot", recurring(daily, 60, nil), "2027-01-10T01:59:59Z", statusScheduled, "2027-01-10T02:00:00Z", false},
		{"at the start", recurring(daily, 60, nil), "2027-01-10T02:00:00Z", statusActive, "2027-01-10T03:00:00Z", false},
		{"created or restarted mid-slot", recurring(daily, 60, nil), "2027-01-10T02:30:00.5Z", statusActive, "2027-01-10T03:00:00Z", false},
		{"at the end", recurring(daily, 60, func(m *domain.Maintenance) {
			m.Status, m.StartedAt = statusActive, ptr(at("2027-01-10T02:00:00Z"))
		}), "2027-01-10T03:00:00Z", statusScheduled, "2027-01-11T02:00:00Z", false},
		{"left open while the server was down", recurring(daily, 60, func(m *domain.Maintenance) {
			m.Status, m.StartedAt = statusActive, ptr(at("2027-01-08T02:00:00Z"))
		}), "2027-01-10T12:00:00Z", statusScheduled, "2027-01-11T02:00:00Z", false},
		{"finished by hand stays finished for this slot", recurring(daily, 60, func(m *domain.Maintenance) {
			m.Status, m.EndedAt = statusFinished, ptr(at("2027-01-10T02:10:00Z"))
		}), "2027-01-10T02:20:00Z", statusFinished, "2027-01-10T03:00:00Z", false},
		{"finished by hand reopens at the next slot", recurring(daily, 60, func(m *domain.Maintenance) {
			m.Status, m.EndedAt = statusFinished, ptr(at("2027-01-09T02:10:00Z"))
		}), "2027-01-10T02:00:00Z", statusActive, "2027-01-10T03:00:00Z", false},
		{"cancelled never opens", recurring(daily, 60, func(m *domain.Maintenance) { m.Status = statusCancelled }),
			"2027-01-10T02:30:00Z", statusCancelled, "", false},
		{"slot crossing midnight", recurring("30 23 * * *", 60, nil), "2027-01-11T00:10:00Z", statusActive, "2027-01-11T00:30:00Z", false},
		{"weekday", recurring("0 2 * * 0", 60, nil), "2027-01-09T02:30:00Z", statusScheduled, "2027-01-10T02:00:00Z", false},
		{"slots longer than the period stay open", recurring("*/5 * * * *", 10, nil), "2027-01-10T02:07:00Z", statusActive, "2027-01-10T02:10:00Z", false},

		{"timezone, winter", recurring(daily, 60, func(m *domain.Maintenance) { m.Timezone = ptr("Europe/Paris") }),
			"2027-01-10T01:30:00Z", statusActive, "2027-01-10T02:00:00Z", false},
		{"timezone, summer", recurring(daily, 60, func(m *domain.Maintenance) { m.Timezone = ptr("Europe/Paris") }),
			"2027-07-10T00:30:00Z", statusActive, "2027-07-10T01:00:00Z", false},
		{"timezone, outside the local slot", recurring(daily, 60, func(m *domain.Maintenance) { m.Timezone = ptr("Europe/Paris") }),
			"2027-01-10T02:30:00Z", statusScheduled, "2027-01-11T01:00:00Z", false},

		{"before effective_from", recurring(daily, 60, func(m *domain.Maintenance) { m.EffectiveFrom = ptr(at("2027-02-01T00:00:00Z")) }),
			"2027-01-10T02:30:00Z", statusScheduled, "2027-02-01T02:00:00Z", false},
		{"starting exactly at effective_from", recurring(daily, 60, func(m *domain.Maintenance) { m.EffectiveFrom = ptr(at("2027-01-10T02:00:00Z")) }),
			"2027-01-10T02:30:00Z", statusActive, "2027-01-10T03:00:00Z", false},
		{"after effective_until", recurring(daily, 60, func(m *domain.Maintenance) { m.EffectiveUntil = ptr(at("2027-01-09T23:59:59Z")) }),
			"2027-01-10T02:30:00Z", statusFinished, "", false},
		{"last slot runs to its end", recurring(daily, 60, func(m *domain.Maintenance) { m.EffectiveUntil = ptr(at("2027-01-10T02:10:00Z")) }),
			"2027-01-10T02:30:00Z", statusActive, "2027-01-10T03:00:00Z", false},

		{"@every is anchored on creation", recurring("@every 6h", 30, nil), "2027-01-10T06:10:00Z", statusActive, "2027-01-10T06:30:00Z", false},
		{"@every outside its slot", recurring("@every 6h", 30, nil), "2027-01-10T07:00:00Z", statusScheduled, "2027-01-10T12:00:00Z", false},
		{"@daily", recurring("@daily", 30, nil), "2027-01-10T00:10:00Z", statusActive, "2027-01-10T00:30:00Z", false},

		{"invalid cron", recurring("every sunday", 60, nil), "2027-01-10T02:30:00Z", statusScheduled, "", true},
		{"invalid timezone", recurring(daily, 60, func(m *domain.Maintenance) { m.Timezone = ptr("Mars/Base") }),
			"2027-01-10T02:30:00Z", statusScheduled, "", true},
		{"no duration", recurring(daily, 0, nil), "2027-01-10T02:00:00Z", statusScheduled, "", true},
		{"made invalid while open does not silence alerts for ever", recurring("nope", 60, func(m *domain.Maintenance) {
			m.Status, m.StartedAt = statusActive, ptr(at("2027-01-10T02:00:00Z"))
		}), "2027-01-10T02:30:00Z", statusScheduled, "", true},

		{"one-time window is left to its dates", domain.Maintenance{
			Strategy: domain.OneTime, Status: statusScheduled,
			StartAt: ptr(at("2027-01-10T02:00:00Z")), EndAt: ptr(at("2027-01-10T03:00:00Z")),
		}, "2027-01-10T02:30:00Z", statusScheduled, "", false},
		{"recurring edited into one-time while open", domain.Maintenance{
			Strategy: domain.OneTime, Status: statusActive,
			StartAt: ptr(at("2027-02-10T02:00:00Z")), EndAt: ptr(at("2027-02-10T03:00:00Z")),
		}, "2027-01-10T02:30:00Z", statusScheduled, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.m
			before := m.Status
			changed, next, err := transition(&m, at(tt.now))
			assert.Equal(t, tt.wantErr, err != nil, "error: %v", err)
			assert.Equal(t, tt.wantStatus, m.Status)
			assert.Equal(t, before != m.Status, changed)
			if tt.wantNext == "" {
				assert.True(t, next.IsZero(), "next = %v", next)
			} else {
				assert.Equal(t, at(tt.wantNext), next.UTC())
			}
			// A second pass at the same time changes nothing.
			changed, _, _ = transition(&m, at(tt.now))
			assert.False(t, changed, "not idempotent")
		})
	}
}

func TestInProcessScheduler_EnsureScheduledOpensAtOnceAndWritesOnlyChanges(t *testing.T) {
	repo := newMemoryRepo(recurring("0 2 * * *", 60, nil))
	s := NewInProcessScheduler(repo)
	s.now = func() time.Time { return at("2027-01-10T02:30:00Z") }

	require.NoError(t, s.EnsureScheduled(context.Background()))
	require.NoError(t, s.EnsureScheduled(context.Background()))

	assert.Equal(t, statusActive, repo.get("m1").Status)
	assert.Equal(t, 1, repo.updates)
}

// The loop must follow the boundaries themselves, not its one-minute ceiling.
func TestInProcessScheduler_LoopFollowsBoundaries(t *testing.T) {
	repo := newMemoryRepo(recurring("0 2 * * *", 60, func(m *domain.Maintenance) {
		m.Status, m.StartedAt = statusActive, ptr(at("2027-01-10T02:00:00Z"))
	}))
	s := NewInProcessScheduler(repo)
	began := time.Now()
	base := at("2027-01-10T02:59:59.8Z")
	s.now = func() time.Time { return base.Add(time.Since(began)) }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Start(ctx)

	assert.Equal(t, statusActive, repo.get("m1").Status)
	require.Eventually(t, func() bool { return repo.get("m1").Status == statusScheduled }, 5*time.Second, 10*time.Millisecond)
	require.NotNil(t, repo.get("m1").EndedAt)
	assert.False(t, repo.get("m1").EndedAt.Before(at("2027-01-10T03:00:00Z")))
}
