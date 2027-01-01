package store_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
)

type escalationRunRepo interface {
	port.EscalationRunRepository
	port.AcknowledgementRepository
}

// escalationWorld is what the contract needs around the repository.
type escalationWorld struct {
	repo        escalationRunRepo
	newIncident func(t *testing.T) string
	resolve     func(t *testing.T, incidentID string)
	deactivate  func(t *testing.T, incidentID string)
}

func TestEscalationRunRepository_Contract(t *testing.T) {
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		ctx := context.Background()
		resources := store.NewResourceRepositorySQLC(fx.Runtime)
		incidents := store.NewIncidentRepositorySQLC(fx.Runtime)
		repo := store.NewEscalationRunRepositorySQLC(fx.Runtime)
		w := escalationWorld{repo: repo}
		w.newIncident = func(t *testing.T) string {
			r, err := resources.Create(ctx, &domain.Resource{Name: "m", Type: domain.ResourceHTTP,
				Target: fmt.Sprintf("https://example.invalid/%d", time.Now().UnixNano()), IsActive: true, Interval: 60, Timeout: 10})
			require.NoError(t, err)
			inc, err := incidents.Create(ctx, &domain.Incident{ResourceID: r.ID, Cause: "connection_timeout", StartedAt: time.Now()})
			require.NoError(t, err)
			return inc.ID
		}
		w.resolve = func(t *testing.T, id string) {
			inc, err := incidents.FindByID(ctx, id)
			require.NoError(t, err)
			now := time.Now()
			inc.ResolvedAt = &now
			require.NoError(t, incidents.Update(ctx, inc))
		}
		w.deactivate = func(t *testing.T, id string) {
			inc, err := incidents.FindByID(ctx, id)
			require.NoError(t, err)
			require.NoError(t, resources.Delete(ctx, inc.ResourceID))
		}
		runEscalationRunContract(t, w)

		t.Run("rows are deleted with their incident", func(t *testing.T) {
			now := time.Now()
			id := w.newIncident(t)
			insertWaiting(t, repo, id, now)
			claimed, err := repo.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c", AttemptedAt: now}, now)
			require.NoError(t, err)
			require.True(t, claimed)
			_, err = repo.Acknowledge(ctx, &domain.IncidentAcknowledgement{IncidentID: id, UserID: "u", Via: domain.AcknowledgedViaSession, At: now})
			require.NoError(t, err)

			require.NoError(t, incidents.Delete(ctx, id))
			_, err = repo.GetRun(ctx, id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
			_, err = repo.GetAcknowledgement(ctx, id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
			ds, err := repo.ListDeliveries(ctx, id)
			require.NoError(t, err)
			assert.Empty(t, ds)
		})
	})
}

// The fake must behave the same, or the service tests built on it prove nothing.
func TestEscalationRunFake_Contract(t *testing.T) {
	f := fake.NewEscalationRunFake()
	seq := 0
	runEscalationRunContract(t, escalationWorld{
		repo: f,
		newIncident: func(*testing.T) string {
			seq++
			id := fmt.Sprintf("inc-%03d", seq)
			f.OpenIncidents = append(f.OpenIncidents, id)
			return id
		},
		resolve:    func(_ *testing.T, id string) { f.Resolved[id] = true },
		deactivate: func(_ *testing.T, id string) { f.Inactive[id] = true },
	})
}

func insertWaiting(t *testing.T, repo port.EscalationRunRepository, id string, due time.Time) {
	t.Helper()
	ok, err := repo.InsertRun(context.Background(), &domain.EscalationRun{
		IncidentID: id, PolicyID: "pol", PolicyName: "Payments",
		Steps: []domain.EscalationRunStep{{Order: 1, DelayMinutes: 5, ChannelIDs: []string{"c1", "c2"}}, {Order: 2, DelayMinutes: 10, ChannelIDs: []string{"c3"}}},
		State: domain.EscalationWaiting, NextStep: 1, NextDueAt: due, StartedAt: due.Add(-5 * time.Minute), UpdatedAt: due,
	})
	require.NoError(t, err)
	require.True(t, ok)
}

func runEscalationRunContract(t *testing.T, w escalationWorld) {
	ctx := context.Background()
	repo := w.repo
	now := time.Now().UTC().Truncate(time.Millisecond)
	lease := now.Add(2 * time.Minute)

	t.Run("one run per incident, read back as written", func(t *testing.T) {
		id := w.newIncident(t)
		_, err := repo.GetRun(ctx, id)
		require.ErrorIs(t, err, repository.ErrNotFound)
		missing, err := repo.ListIncidentsWithoutRun(ctx)
		require.NoError(t, err)
		require.Contains(t, missing, id)

		insertWaiting(t, repo, id, now)
		again, err := repo.InsertRun(ctx, &domain.EscalationRun{IncidentID: id, State: domain.EscalationNone})
		require.NoError(t, err)
		assert.False(t, again)

		got, err := repo.GetRun(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, "Payments", got.PolicyName)
		assert.Equal(t, domain.EscalationWaiting, got.State)
		assert.Equal(t, []string{"c1", "c2"}, got.Steps[0].ChannelIDs)
		assert.Equal(t, 10*time.Minute, got.Steps[1].Delay())
		assert.True(t, got.NextDueAt.Equal(now))
		assert.True(t, got.EndedAt.IsZero())
		missing, err = repo.ListIncidentsWithoutRun(ctx)
		require.NoError(t, err)
		assert.NotContains(t, missing, id)
	})

	t.Run("lists what is due or has to end", func(t *testing.T) {
		due, later, resolved, paused, acked, none := w.newIncident(t), w.newIncident(t), w.newIncident(t), w.newIncident(t), w.newIncident(t), w.newIncident(t)
		insertWaiting(t, repo, due, now)
		for _, id := range []string{later, resolved, paused, acked} {
			insertWaiting(t, repo, id, now.Add(time.Hour))
		}
		_, err := repo.InsertRun(ctx, &domain.EscalationRun{IncidentID: none, State: domain.EscalationNone})
		require.NoError(t, err)
		w.resolve(t, resolved)
		w.deactivate(t, paused)
		_, err = repo.Acknowledge(ctx, &domain.IncidentAcknowledgement{IncidentID: acked, Via: domain.AcknowledgedViaSession, At: now})
		require.NoError(t, err)

		ids, err := repo.ListRunsToHandle(ctx, now)
		require.NoError(t, err)
		assert.Subset(t, ids, []string{due, resolved, paused, acked})
		assert.NotContains(t, ids, later)
		assert.NotContains(t, ids, none)

		ok, err := repo.TakeLease(ctx, due, "a", now, lease)
		require.NoError(t, err)
		require.True(t, ok)
		ids, err = repo.ListRunsToHandle(ctx, now)
		require.NoError(t, err)
		assert.NotContains(t, ids, due, "leased")
		ids, err = repo.ListRunsToHandle(ctx, lease)
		require.NoError(t, err)
		assert.Contains(t, ids, due, "the lease has expired")
	})

	t.Run("one lease among concurrent takers", func(t *testing.T) {
		id := w.newIncident(t)
		insertWaiting(t, repo, id, now)
		var won atomic.Int32
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ok, err := repo.TakeLease(ctx, id, fmt.Sprintf("owner-%d", i), now, lease)
				if assert.NoError(t, err) && ok {
					won.Add(1)
				}
			}()
		}
		wg.Wait()
		assert.EqualValues(t, 1, won.Load())
	})

	t.Run("an expired lease is taken again and its first owner can no longer write", func(t *testing.T) {
		id := w.newIncident(t)
		insertWaiting(t, repo, id, now)
		ok, err := repo.TakeLease(ctx, id, "a", now, lease)
		require.NoError(t, err)
		require.True(t, ok)
		ok, err = repo.TakeLease(ctx, id, "b", lease, lease.Add(2*time.Minute))
		require.NoError(t, err)
		require.True(t, ok)

		ok, err = repo.RenewLease(ctx, id, "a", lease.Add(time.Hour))
		require.NoError(t, err)
		assert.False(t, ok)
		ok, err = repo.Advance(ctx, id, "a", 2, lease, lease)
		require.NoError(t, err)
		assert.False(t, ok)
		ok, err = repo.Advance(ctx, id, "b", 2, lease.Add(10*time.Minute), lease)
		require.NoError(t, err)
		assert.True(t, ok)
		got, err := repo.GetRun(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, 2, got.NextStep)
		assert.Empty(t, got.LeaseOwner)
	})

	t.Run("hold, then end, then nothing moves", func(t *testing.T) {
		id := w.newIncident(t)
		insertWaiting(t, repo, id, now)
		_, err := repo.TakeLease(ctx, id, "a", now, lease)
		require.NoError(t, err)
		ok, err := repo.Hold(ctx, id, "a", domain.EscalationHoldMaintenance, now)
		require.NoError(t, err)
		require.True(t, ok)
		got, err := repo.GetRun(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, domain.EscalationHeld, got.State)
		assert.Equal(t, domain.EscalationHoldMaintenance, got.HoldReason)
		assert.True(t, got.HoldSeenAt.Equal(now))

		_, err = repo.TakeLease(ctx, id, "a", now, lease)
		require.NoError(t, err)
		ok, err = repo.End(ctx, id, domain.EscalationEndAcknowledged, now)
		require.NoError(t, err)
		require.True(t, ok)
		ok, err = repo.End(ctx, id, domain.EscalationEndResolved, now)
		require.NoError(t, err)
		assert.False(t, ok, "the first reason stays")
		ok, err = repo.Advance(ctx, id, "a", 2, now, now)
		require.NoError(t, err)
		assert.False(t, ok)
		got, err = repo.GetRun(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, domain.EscalationEndAcknowledged, got.EndReason)
		assert.Empty(t, got.HoldReason)
	})

	t.Run("one claim per incident, step and channel", func(t *testing.T) {
		id := w.newIncident(t)
		var won atomic.Int32
		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ok, err := repo.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c1", AttemptedAt: now}, now.Add(-2*time.Minute))
				if assert.NoError(t, err) && ok {
					won.Add(1)
				}
			}()
		}
		wg.Wait()
		require.EqualValues(t, 1, won.Load())

		// Left "sending" for too long: taken again. The late result of the first
		// attempt is then ignored.
		later := now.Add(3 * time.Minute)
		ok, err := repo.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c1", AttemptedAt: later}, now)
		require.NoError(t, err)
		require.True(t, ok)
		require.NoError(t, repo.FinishDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c1", AttemptedAt: now, Status: domain.DeliveryFailed, Detail: "late", UpdatedAt: later}))
		require.NoError(t, repo.FinishDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c1", AttemptedAt: later, Status: domain.DeliverySent, UpdatedAt: later}))
		ok, err = repo.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c1", AttemptedAt: later.Add(time.Hour)}, later.Add(time.Hour))
		require.NoError(t, err)
		assert.False(t, ok, "a confirmed message is never sent again")
		ds, err := repo.ListDeliveries(ctx, id)
		require.NoError(t, err)
		require.Len(t, ds, 1)
		assert.Equal(t, domain.DeliverySent, ds[0].Status)
	})

	t.Run("recoveries are due once the incident is resolved", func(t *testing.T) {
		id := w.newIncident(t)
		has := func() bool {
			due, err := repo.ListRecoveriesDue(ctx, now.Add(-2*time.Minute))
			require.NoError(t, err)
			for _, d := range due {
				if d.IncidentID == id && d.ChannelID == "c1" {
					return true
				}
			}
			return false
		}
		_, err := repo.InsertDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: domain.RecoveryStep, ChannelID: "c1", Status: domain.DeliveryPending, UpdatedAt: now})
		require.NoError(t, err)
		assert.False(t, has(), "still open")
		w.resolve(t, id)
		assert.True(t, has())
		ok, err := repo.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, ChannelID: "c1", AttemptedAt: now}, now.Add(-2*time.Minute))
		require.NoError(t, err)
		require.True(t, ok)
		assert.False(t, has(), "being sent")
	})

	t.Run("interrupted steps are closed only on ended chains", func(t *testing.T) {
		live, ended := w.newIncident(t), w.newIncident(t)
		for _, id := range []string{live, ended} {
			insertWaiting(t, repo, id, now)
			_, err := repo.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c1", AttemptedAt: now}, now)
			require.NoError(t, err)
		}
		_, err := repo.End(ctx, ended, domain.EscalationEndAcknowledged, now)
		require.NoError(t, err)
		require.NoError(t, repo.FailInterrupted(ctx, now, now))
		for id, want := range map[string]domain.StepDeliveryStatus{live: domain.DeliverySending, ended: domain.DeliveryFailed} {
			ds, err := repo.ListDeliveries(ctx, id)
			require.NoError(t, err)
			assert.Equal(t, want, ds[0].Status)
		}
	})

	t.Run("the first acknowledgement stays", func(t *testing.T) {
		id := w.newIncident(t)
		_, err := repo.GetAcknowledgement(ctx, id)
		require.ErrorIs(t, err, repository.ErrNotFound)
		ok, err := repo.Acknowledge(ctx, &domain.IncidentAcknowledgement{IncidentID: id, UserID: "ada", Via: domain.AcknowledgedViaSession, At: now})
		require.NoError(t, err)
		require.True(t, ok)
		ok, err = repo.Acknowledge(ctx, &domain.IncidentAcknowledgement{IncidentID: id, UserID: "bob", Via: domain.AcknowledgedViaAPIKey, At: now.Add(time.Minute)})
		require.NoError(t, err)
		assert.False(t, ok)
		got, err := repo.GetAcknowledgement(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, "ada", got.UserID)
		assert.True(t, got.At.Equal(now))
		mine, err := repo.ListAcknowledgementsByUser(ctx, "ada")
		require.NoError(t, err)
		assert.Len(t, mine, 1)
	})

	t.Run("figures", func(t *testing.T) {
		since := now.Add(1000 * time.Hour) // after everything above
		f, err := repo.Figures(ctx, since)
		require.NoError(t, err)
		assert.Zero(t, f.Escalated)
		assert.Nil(t, f.AvgAckSeconds)

		for i, ack := range []time.Duration{2 * time.Minute, 4 * time.Minute, 0} {
			id := w.newIncident(t)
			start := since.Add(time.Duration(i+1) * time.Hour)
			insertWaiting(t, repo, id, start.Add(5*time.Minute))
			if ack > 0 {
				_, err := repo.Acknowledge(ctx, &domain.IncidentAcknowledgement{IncidentID: id, Via: domain.AcknowledgedViaSession, At: start.Add(ack)})
				require.NoError(t, err)
			}
			status := domain.DeliverySkipped
			if i == 0 {
				status = domain.DeliverySent
			}
			_, err := repo.InsertDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: "c1", Status: status})
			require.NoError(t, err)
		}
		f, err = repo.Figures(ctx, since)
		require.NoError(t, err)
		assert.Equal(t, 1, f.Escalated, "a step that reached nobody does not count")
		require.NotNil(t, f.AvgAckSeconds)
		assert.EqualValues(t, 180, *f.AvgAckSeconds)
	})
}
