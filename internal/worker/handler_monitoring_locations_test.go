package worker

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/monitoring"
	"github.com/denisakp/ogoune/internal/repository/fake"
)

func locResource(name string) *domain.Resource {
	return &domain.Resource{
		Name: name, Type: domain.ResourceHTTP, Target: "https://example.com", Interval: 60, Timeout: 1,
		Status: domain.StatusUp, IsActive: true, ConfirmationChecks: 2, ConfirmationInterval: 10,
	}
}

func attachRounds(t *testing.T, h *MonitoringTaskHandler, locs *fake.LocationFake) {
	t.Helper()
	rr := monitoring.NewRoundRunner(h.executor, locs)
	rr.PollEvery = 5 * time.Millisecond
	rr.Grace = 300 * time.Millisecond
	h.WithRounds(rr)
}

func seedProbes(t *testing.T, locs *fake.LocationFake, resourceID string, required int) {
	t.Helper()
	now := time.Now()
	for _, n := range []string{"p1", "p2"} {
		l := &domain.Location{Name: n, CredentialHash: n, IsActive: true, State: domain.LocationStateOnline, LastSeenAt: &now, Capabilities: []string{"http"}}
		l.ID = n
		require.NoError(t, locs.Create(context.Background(), l))
	}
	as := []domain.ResourceLocation{{LocationID: domain.MainLocationID}, {LocationID: "p1"}, {LocationID: "p2"}}
	require.NoError(t, locs.ReplaceAssignments(context.Background(), resourceID, as, &required))
}

func probesAnswer(ctx context.Context, locs *fake.LocationFake, st domain.LocationOutcome) {
	go func() {
		for ctx.Err() == nil {
			for _, l := range []string{"p1", "p2"} {
				reqs, _ := locs.ClaimPending(ctx, l, time.Now(), 10)
				for _, q := range reqs {
					_, _ = locs.InsertResult(ctx, &domain.RoundResult{RoundID: q.RoundID, LocationID: l, Status: st, ReceivedAt: time.Now()})
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
}

// A monitor with the runner attached but no remote location behaves exactly as
// without it: same failure count, same incident at the same threshold.
func TestLocations_NoRemoteLocationUnchanged(t *testing.T) {
	h, repo, incidents, _, _ := setupMonitoringHandlerForConfirmationTests(t, locResource("plain"), &mutableStrategy{status: domain.StatusDown})
	attachRounds(t, h, fake.NewLocationFake())
	rs, _ := repo.List(context.Background(), 1, 0)

	processMonitoringTask(t, h, rs[0].ID)
	got, _ := repo.FindByID(context.Background(), rs[0].ID)
	assert.Equal(t, 1, got.FailureCount)
	processMonitoringTask(t, h, rs[0].ID)
	list, _ := incidents.List(context.Background(), 10, 0)
	assert.Len(t, list, 1)
}

// Main sees a local blip but both probes see the service up: no failure.
func TestLocations_LocalBlipDoesNotCount(t *testing.T) {
	h, repo, incidents, _, _ := setupMonitoringHandlerForConfirmationTests(t, locResource("blip"), &mutableStrategy{status: domain.StatusDown})
	locs := fake.NewLocationFake()
	attachRounds(t, h, locs)
	rs, _ := repo.List(context.Background(), 1, 0)
	seedProbes(t, locs, rs[0].ID, 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probesAnswer(ctx, locs, domain.LocationUp)

	for i := 0; i < 3; i++ {
		processMonitoringTask(t, h, rs[0].ID)
	}
	got, _ := repo.FindByID(context.Background(), rs[0].ID)
	assert.Equal(t, 0, got.FailureCount)
	list, _ := incidents.List(context.Background(), 10, 0)
	assert.Empty(t, list)
}

// Two of three locations failing counts, and the confirmation window then
// applies unchanged: one incident at the threshold, not one per location.
func TestLocations_QuorumFailureOpensOneIncident(t *testing.T) {
	h, repo, incidents, _, _ := setupMonitoringHandlerForConfirmationTests(t, locResource("outage"), &mutableStrategy{status: domain.StatusDown})
	locs := fake.NewLocationFake()
	attachRounds(t, h, locs)
	rs, _ := repo.List(context.Background(), 1, 0)
	seedProbes(t, locs, rs[0].ID, 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probesAnswer(ctx, locs, domain.LocationDown)

	processMonitoringTask(t, h, rs[0].ID)
	got, _ := repo.FindByID(context.Background(), rs[0].ID)
	assert.Equal(t, 1, got.FailureCount)
	list, _ := incidents.List(context.Background(), 10, 0)
	assert.Empty(t, list)

	processMonitoringTask(t, h, rs[0].ID)
	processMonitoringTask(t, h, rs[0].ID)
	list, _ = incidents.List(context.Background(), 10, 0)
	assert.Len(t, list, 1)
}

// A silent probe never counts as a failure and never completes a quorum:
// undecided leaves the failure count untouched and opens nothing.
func TestLocations_UndecidedRoundChangesNothing(t *testing.T) {
	h, repo, incidents, _, _ := setupMonitoringHandlerForConfirmationTests(t, locResource("silent"), &mutableStrategy{status: domain.StatusDown})
	locs := fake.NewLocationFake()
	attachRounds(t, h, locs)
	rs, _ := repo.List(context.Background(), 1, 0)
	seedProbes(t, locs, rs[0].ID, 3) // all three must fail; nobody answers
	for i := 0; i < 3; i++ {
		processMonitoringTask(t, h, rs[0].ID)
	}
	got, _ := repo.FindByID(context.Background(), rs[0].ID)
	assert.Equal(t, 0, got.FailureCount)
	list, _ := incidents.List(context.Background(), 10, 0)
	assert.Empty(t, list)
}
