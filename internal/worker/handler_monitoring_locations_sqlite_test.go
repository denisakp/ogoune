package worker

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/monitoring"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
)

func realLocations(t *testing.T) port.LocationRepository {
	t.Helper()
	return store.NewLocationRepositorySQLC(internaltest.SetupSQLite(t).Runtime)
}

func seedRealProbes(t *testing.T, repo port.LocationRepository, resourceID string, required int) {
	t.Helper()
	ctx := context.Background()
	for _, n := range []string{"p1", "p2"} {
		l := &domain.Location{Name: n, CredentialHash: "h-" + n, CredentialPrefix: "lc_live_", IsActive: true}
		require.NoError(t, repo.Create(ctx, l))
		require.NoError(t, repo.TouchSeen(ctx, l.ID, time.Now(), []string{"http"}))
	}
	all, err := repo.List(ctx)
	require.NoError(t, err)
	as := []domain.ResourceLocation{{LocationID: domain.MainLocationID}}
	for _, l := range all {
		as = append(as, domain.ResourceLocation{LocationID: l.ID})
	}
	require.NoError(t, repo.ReplaceAssignments(ctx, resourceID, as, &required))
}

func realProbesAnswer(ctx context.Context, repo port.LocationRepository, st domain.LocationOutcome) {
	go func() {
		for ctx.Err() == nil {
			locs, _ := repo.List(ctx)
			for _, l := range locs {
				reqs, _ := repo.ClaimPending(ctx, l.ID, time.Now(), 10)
				for _, q := range reqs {
					_, _ = repo.InsertResult(ctx, &domain.RoundResult{RoundID: q.RoundID, LocationID: l.ID, Status: st, ReceivedAt: time.Now()})
				}
			}
			time.Sleep(3 * time.Millisecond)
		}
	}()
}

func attachReal(t *testing.T, h *MonitoringTaskHandler, repo port.LocationRepository) {
	t.Helper()
	rr := monitoring.NewRoundRunner(h.executor, repo)
	rr.PollEvery = 3 * time.Millisecond
	rr.Grace = 500 * time.Millisecond
	h.WithRounds(rr)
}

// With real repositories, a monitor whose only failing location is the main
// instance (2-of-3) never fails, over many rounds, and opens no incident.
func TestLocationsSQLite_SingleFailingLocationNeverOpensIncident(t *testing.T) {
	h, repo, incidents, _, _ := setupMonitoringHandlerForConfirmationTests(t, locResource("steady"), &mutableStrategy{status: domain.StatusDown})
	locs := realLocations(t)
	attachReal(t, h, locs)
	rs, _ := repo.List(context.Background(), 1, 0)
	seedRealProbes(t, locs, rs[0].ID, 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	realProbesAnswer(ctx, locs, domain.LocationUp)

	rounds := 150
	if testing.Short() {
		rounds = 20
	}
	for i := 0; i < rounds; i++ {
		processMonitoringTask(t, h, rs[0].ID)
	}
	got, _ := repo.FindByID(context.Background(), rs[0].ID)
	assert.Equal(t, 0, got.FailureCount)
	list, _ := incidents.List(context.Background(), 10, 0)
	assert.Empty(t, list)
}

// Real repositories, quorum reached: one incident at the confirmation
// threshold, resolved once the locations agree it is back up.
func TestLocationsSQLite_OutageThenRecovery(t *testing.T) {
	strategy := &mutableStrategy{status: domain.StatusDown}
	h, repo, incidents, _, _ := setupMonitoringHandlerForConfirmationTests(t, locResource("outage"), strategy)
	locs := realLocations(t)
	attachReal(t, h, locs)
	rs, _ := repo.List(context.Background(), 1, 0)
	seedRealProbes(t, locs, rs[0].ID, 2)

	ctxDown, cancelDown := context.WithCancel(context.Background())
	realProbesAnswer(ctxDown, locs, domain.LocationDown)
	processMonitoringTask(t, h, rs[0].ID)
	processMonitoringTask(t, h, rs[0].ID)
	cancelDown()
	list, _ := incidents.List(context.Background(), 10, 0)
	require.Len(t, list, 1)
	assert.Nil(t, list[0].ResolvedAt)

	strategy.SetStatus(domain.StatusUp)
	ctxUp, cancelUp := context.WithCancel(context.Background())
	defer cancelUp()
	realProbesAnswer(ctxUp, locs, domain.LocationUp)
	processMonitoringTask(t, h, rs[0].ID)
	list, _ = incidents.List(context.Background(), 10, 0)
	require.Len(t, list, 1, "recovery must not open a second incident")
	assert.NotNil(t, list[0].ResolvedAt)
}

// Rolling back to a build without the runner (rounds == nil) leaves a database
// whose location tables are populated fully usable: the monitor is checked from
// the main instance alone, as before the feature (FR-021).
func TestLocationsSQLite_RollbackIgnoresPopulatedTables(t *testing.T) {
	h, repo, incidents, _, _ := setupMonitoringHandlerForConfirmationTests(t, locResource("rollback"), &mutableStrategy{status: domain.StatusDown})
	locs := realLocations(t)
	rs, _ := repo.List(context.Background(), 1, 0)
	seedRealProbes(t, locs, rs[0].ID, 2)
	require.NoError(t, locs.CreateRound(context.Background(), &domain.CheckRound{ID: "old", ResourceID: rs[0].ID, StartedAt: time.Now(), Required: 2, Total: 3}))
	// no WithRounds: the previous build.

	processMonitoringTask(t, h, rs[0].ID)
	processMonitoringTask(t, h, rs[0].ID)
	list, _ := incidents.List(context.Background(), 10, 0)
	assert.Len(t, list, 1, "main-only behaviour, confirmation window unchanged")
}
