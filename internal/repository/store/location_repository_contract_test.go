package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
)

func TestLocationRepository_Contract(t *testing.T) {
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		runLocationContract(t, store.NewLocationRepositorySQLC(fx.Runtime))
	})
}

// The fake must honour the same behaviours so service tests can rely on it.
func TestLocationFake_Contract(t *testing.T) {
	runLocationContract(t, fake.NewLocationFake())
}

func runLocationContract(t *testing.T, repo port.LocationRepository) {
	ctx := context.Background()
	base := time.Date(2026, 8, 2, 10, 0, 0, 0, time.UTC)

	mk := func(name, hash string) *domain.Location {
		l := &domain.Location{Name: name, CredentialHash: hash, CredentialPrefix: hash[:3], IsActive: true}
		require.NoError(t, repo.Create(ctx, l))
		require.NotEmpty(t, l.ID)
		return l
	}

	paris := mk("paris", "hash-paris")
	tokyo := mk("tokyo", "hash-tokyo")

	t.Run("crud", func(t *testing.T) {
		got, err := repo.FindByID(ctx, paris.ID)
		require.NoError(t, err)
		assert.Equal(t, "paris", got.Name)
		assert.Equal(t, domain.LocationStateNever, got.State)
		assert.True(t, got.IsActive)
		assert.Empty(t, got.Capabilities)
		assert.Nil(t, got.LastSeenAt)

		_, err = repo.FindByID(ctx, "nope")
		require.ErrorIs(t, err, repository.ErrNotFound)

		list, err := repo.List(ctx)
		require.NoError(t, err)
		require.Len(t, list, 2)

		got.Name = "paris-2"
		require.NoError(t, repo.Update(ctx, got))
		again, _ := repo.FindByID(ctx, paris.ID)
		assert.Equal(t, "paris-2", again.Name)
		got.Name = "paris"
		require.NoError(t, repo.Update(ctx, got))

		ghost := &domain.Location{Name: "ghost"}
		ghost.ID = "ghost"
		require.ErrorIs(t, repo.Update(ctx, ghost), repository.ErrNotFound)

		tmp := mk("tmp", "hash-tmp")
		require.NoError(t, repo.Delete(ctx, tmp.ID))
		require.ErrorIs(t, repo.Delete(ctx, tmp.ID), repository.ErrNotFound)
	})

	t.Run("unique_name_and_hash", func(t *testing.T) {
		err := repo.Create(ctx, &domain.Location{Name: "paris", CredentialHash: "other", CredentialPrefix: "oth", IsActive: true})
		require.ErrorIs(t, err, repository.ErrDuplicate)
		err = repo.Create(ctx, &domain.Location{Name: "other", CredentialHash: "hash-paris", CredentialPrefix: "has", IsActive: true})
		require.ErrorIs(t, err, repository.ErrDuplicate)
	})

	t.Run("credential_lookup_only_active", func(t *testing.T) {
		got, err := repo.FindActiveByCredentialHash(ctx, "hash-tokyo")
		require.NoError(t, err)
		assert.Equal(t, tokyo.ID, got.ID)

		tokyo.IsActive = false
		require.NoError(t, repo.Update(ctx, tokyo))
		_, err = repo.FindActiveByCredentialHash(ctx, "hash-tokyo")
		require.ErrorIs(t, err, repository.ErrNotFound)
		tokyo.IsActive = true
		require.NoError(t, repo.Update(ctx, tokyo))

		require.NoError(t, repo.UpdateCredential(ctx, tokyo.ID, "hash-tokyo-2", "has"))
		_, err = repo.FindActiveByCredentialHash(ctx, "hash-tokyo")
		require.ErrorIs(t, err, repository.ErrNotFound)
		_, err = repo.FindActiveByCredentialHash(ctx, "hash-tokyo-2")
		require.NoError(t, err)
		require.ErrorIs(t, repo.UpdateCredential(ctx, "nope", "x", "x"), repository.ErrNotFound)
	})

	t.Run("touch_seen_and_liveness", func(t *testing.T) {
		require.NoError(t, repo.TouchSeen(ctx, paris.ID, base, []string{"http", "tcp"}))
		got, err := repo.FindByID(ctx, paris.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.LocationStateOnline, got.State)
		assert.Equal(t, []string{"http", "tcp"}, got.Capabilities)
		require.NotNil(t, got.LastSeenAt)
		assert.True(t, got.LastSeenAt.Equal(base))
		require.NotNil(t, got.CapabilitiesAt)
		assert.True(t, got.CanRun("http"))
		assert.False(t, got.CanRun("dns"))

		off := base.Add(time.Minute)
		require.NoError(t, repo.UpdateLiveness(ctx, paris.ID, domain.LocationStateOffline, &off, true))
		got, _ = repo.FindByID(ctx, paris.ID)
		assert.Equal(t, domain.LocationStateOffline, got.State)
		assert.True(t, got.Alerted)
		require.NotNil(t, got.OfflineSince)
		assert.True(t, got.OfflineSince.Equal(off))

		require.NoError(t, repo.TouchSeen(ctx, paris.ID, base.Add(2*time.Minute), nil))
		got, _ = repo.FindByID(ctx, paris.ID)
		assert.Equal(t, domain.LocationStateOnline, got.State)
		assert.Nil(t, got.OfflineSince)
		assert.Empty(t, got.Capabilities)
		require.ErrorIs(t, repo.TouchSeen(ctx, "nope", base, nil), repository.ErrNotFound)
	})

	t.Run("assignments", func(t *testing.T) {
		const res = "res-1"
		got, err := repo.ListAssignments(ctx, res)
		require.NoError(t, err)
		assert.Empty(t, got)
		req, err := repo.GetRequired(ctx, res)
		require.NoError(t, err)
		assert.Nil(t, req)
		has, err := repo.HasRemote(ctx, res)
		require.NoError(t, err)
		assert.False(t, has)

		two := 2
		require.NoError(t, repo.ReplaceAssignments(ctx, res, []domain.ResourceLocation{
			{LocationID: domain.MainLocationID},
			{LocationID: paris.ID, AllowCredentials: true},
		}, &two))
		got, err = repo.ListAssignments(ctx, res)
		require.NoError(t, err)
		require.Len(t, got, 2)
		byLoc := map[string]domain.ResourceLocation{}
		for _, a := range got {
			byLoc[a.LocationID] = a
			assert.Equal(t, res, a.ResourceID)
		}
		assert.True(t, byLoc[paris.ID].AllowCredentials)
		assert.False(t, byLoc[domain.MainLocationID].AllowCredentials)
		req, _ = repo.GetRequired(ctx, res)
		require.NotNil(t, req)
		assert.Equal(t, 2, *req)
		has, _ = repo.HasRemote(ctx, res)
		assert.True(t, has)

		require.NoError(t, repo.MarkUnsupportedAlerted(ctx, res, paris.ID))
		got, _ = repo.ListAssignments(ctx, res)
		for _, a := range got {
			assert.Equal(t, a.LocationID == paris.ID, a.UnsupportedAlerted)
		}

		// Replace: new set, rule removed (nil = majority).
		require.NoError(t, repo.ReplaceAssignments(ctx, res, []domain.ResourceLocation{{LocationID: tokyo.ID}}, nil))
		got, _ = repo.ListAssignments(ctx, res)
		require.Len(t, got, 1)
		assert.Equal(t, tokyo.ID, got[0].LocationID)
		req, _ = repo.GetRequired(ctx, res)
		assert.Nil(t, req)

		// Main only is not remote.
		require.NoError(t, repo.ReplaceAssignments(ctx, "res-2", []domain.ResourceLocation{{LocationID: domain.MainLocationID}}, nil))
		has, _ = repo.HasRemote(ctx, "res-2")
		assert.False(t, has)

		require.NoError(t, repo.ReplaceAssignments(ctx, "res-3", []domain.ResourceLocation{{LocationID: tokyo.ID}, {LocationID: paris.ID}}, nil))
		ids, err := repo.ListResourcesForLocation(ctx, tokyo.ID)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{res, "res-3"}, ids)

		removed, err := repo.RemoveLocationAssignments(ctx, tokyo.ID)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{res, "res-3"}, removed)
		ids, _ = repo.ListResourcesForLocation(ctx, tokyo.ID)
		assert.Empty(t, ids)
		got, _ = repo.ListAssignments(ctx, "res-3")
		require.Len(t, got, 1)
		assert.Equal(t, paris.ID, got[0].LocationID)
		removed, err = repo.RemoveLocationAssignments(ctx, tokyo.ID)
		require.NoError(t, err)
		assert.Empty(t, removed)
	})

	t.Run("rounds_and_results", func(t *testing.T) {
		const res = "res-rounds"
		r1 := &domain.CheckRound{ID: "round-1", ResourceID: res, StartedAt: base, Required: 1, Total: 2}
		r2 := &domain.CheckRound{ID: "round-2", ResourceID: res, StartedAt: base.Add(time.Minute), Required: 1, Total: 2}
		require.NoError(t, repo.CreateRound(ctx, r1))
		require.NoError(t, repo.CreateRound(ctx, r2))

		open, err := repo.FindRound(ctx, "round-1")
		require.NoError(t, err)
		assert.Nil(t, open.ClosedAt)
		assert.Equal(t, 2, open.Total)
		_, err = repo.FindRound(ctx, "nope")
		require.ErrorIs(t, err, repository.ErrNotFound)

		ins, err := repo.InsertResult(ctx, &domain.RoundResult{RoundID: "round-1", LocationID: paris.ID, Status: domain.LocationDown, ResponseTimeMs: 12, Cause: "timeout", ReceivedAt: base.Add(time.Second)})
		require.NoError(t, err)
		assert.True(t, ins)
		ins, err = repo.InsertResult(ctx, &domain.RoundResult{RoundID: "round-1", LocationID: paris.ID, Status: domain.LocationUp, ReceivedAt: base.Add(2 * time.Second)})
		require.NoError(t, err)
		assert.False(t, ins, "duplicate (round, location) is ignored")
		_, err = repo.InsertResult(ctx, &domain.RoundResult{RoundID: "round-1", LocationID: domain.MainLocationID, Status: domain.LocationUp, ReceivedAt: base.Add(3 * time.Second)})
		require.NoError(t, err)

		res1, err := repo.ListResults(ctx, "round-1")
		require.NoError(t, err)
		require.Len(t, res1, 2)
		for _, r := range res1 {
			if r.LocationID == paris.ID {
				assert.Equal(t, domain.LocationDown, r.Status, "first result wins")
				assert.Equal(t, 12, r.ResponseTimeMs)
				assert.Equal(t, "timeout", r.Cause)
				assert.True(t, r.ReceivedAt.Equal(base.Add(time.Second)))
				assert.False(t, r.Late)
			}
		}

		// Newer round: paris answers up late; main has no result in round 2.
		_, err = repo.InsertResult(ctx, &domain.RoundResult{RoundID: "round-2", LocationID: paris.ID, Status: domain.LocationUp, Late: true, ReceivedAt: base.Add(time.Minute + time.Second)})
		require.NoError(t, err)

		latest, err := repo.LatestResults(ctx, res)
		require.NoError(t, err)
		require.Len(t, latest, 2)
		m := map[string]domain.RoundResult{}
		for _, r := range latest {
			m[r.LocationID] = r
		}
		assert.Equal(t, "round-2", m[paris.ID].RoundID)
		assert.Equal(t, domain.LocationUp, m[paris.ID].Status)
		assert.True(t, m[paris.ID].Late)
		assert.Equal(t, "round-1", m[domain.MainLocationID].RoundID)

		other, err := repo.LatestResults(ctx, "unrelated")
		require.NoError(t, err)
		assert.Empty(t, other)

		closeAt := base.Add(5 * time.Second)
		require.NoError(t, repo.CloseRound(ctx, "round-1", domain.RoundFailed, closeAt))
		closed, _ := repo.FindRound(ctx, "round-1")
		require.NotNil(t, closed.ClosedAt)
		assert.True(t, closed.ClosedAt.Equal(closeAt))
		assert.Equal(t, domain.RoundFailed, closed.Outcome)
		require.ErrorIs(t, repo.CloseRound(ctx, "nope", domain.RoundOK, closeAt), repository.ErrNotFound)

		// Retention: drop round-1 only.
		require.NoError(t, repo.DeleteRoundsBefore(ctx, base.Add(30*time.Second)))
		_, err = repo.FindRound(ctx, "round-1")
		require.ErrorIs(t, err, repository.ErrNotFound)
		gone, _ := repo.ListResults(ctx, "round-1")
		assert.Empty(t, gone)
		_, err = repo.FindRound(ctx, "round-2")
		require.NoError(t, err)
		kept, _ := repo.ListResults(ctx, "round-2")
		assert.Len(t, kept, 1)
	})

	t.Run("work_queue", func(t *testing.T) {
		now := base.Add(time.Hour)
		enq := func(id, loc string, created time.Time, ttl time.Duration) {
			require.NoError(t, repo.EnqueueRequest(ctx, &domain.LocationRequest{
				ID: id, RoundID: "r", ResourceID: "res-q", LocationID: loc, CreatedAt: created, ExpiresAt: now.Add(ttl),
			}))
		}
		enq("q-b", paris.ID, now.Add(-2*time.Second), time.Minute)
		enq("q-a", paris.ID, now.Add(-3*time.Second), time.Minute)
		enq("q-expired", paris.ID, now.Add(-4*time.Second), -time.Second)
		enq("q-tokyo", tokyo.ID, now.Add(-time.Second), time.Minute)

		q, err := repo.FindRequest(ctx, "q-a")
		require.NoError(t, err)
		assert.Nil(t, q.ClaimedAt)
		assert.Equal(t, paris.ID, q.LocationID)
		_, err = repo.FindRequest(ctx, "nope")
		require.ErrorIs(t, err, repository.ErrNotFound)

		first, err := repo.ClaimPending(ctx, paris.ID, now, 1)
		require.NoError(t, err)
		require.Len(t, first, 1)
		assert.Equal(t, "q-a", first[0].ID, "oldest first")
		require.NotNil(t, first[0].ClaimedAt)

		rest, err := repo.ClaimPending(ctx, paris.ID, now, 10)
		require.NoError(t, err)
		require.Len(t, rest, 1)
		assert.Equal(t, "q-b", rest[0].ID, "claimed and expired are skipped")

		again, err := repo.ClaimPending(ctx, paris.ID, now, 10)
		require.NoError(t, err)
		assert.Empty(t, again)

		claimed, _ := repo.FindRequest(ctx, "q-a")
		require.NotNil(t, claimed.ClaimedAt)

		tk, err := repo.ClaimPending(ctx, tokyo.ID, now, 10)
		require.NoError(t, err)
		require.Len(t, tk, 1)

		require.NoError(t, repo.DeleteExpiredRequests(ctx, now))
		_, err = repo.FindRequest(ctx, "q-expired")
		require.ErrorIs(t, err, repository.ErrNotFound)
		_, err = repo.FindRequest(ctx, "q-a")
		require.NoError(t, err)
	})

	t.Run("claim_exactly_once_concurrently", func(t *testing.T) {
		now := base.Add(2 * time.Hour)
		const n = 20
		for i := 0; i < n; i++ {
			require.NoError(t, repo.EnqueueRequest(ctx, &domain.LocationRequest{
				RoundID: "rc", ResourceID: "res-c", LocationID: paris.ID,
				CreatedAt: now.Add(-time.Duration(i) * time.Millisecond), ExpiresAt: now.Add(time.Minute),
			}))
		}
		var (
			mu   sync.Mutex
			seen = map[string]int{}
			wg   sync.WaitGroup
		)
		for g := 0; g < 6; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for k := 0; k < 5; k++ {
					got, err := repo.ClaimPending(ctx, paris.ID, now, 4)
					if err != nil {
						continue // transient lock contention; rows stay claimable
					}
					mu.Lock()
					for _, r := range got {
						seen[r.ID]++
					}
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		for id, c := range seen {
			assert.Equal(t, 1, c, "request %s claimed more than once", id)
		}
		// Whatever the contention left behind is claimable exactly once more.
		left, err := repo.ClaimPending(ctx, paris.ID, now, n)
		require.NoError(t, err)
		for _, r := range left {
			assert.Zero(t, seen[r.ID], "request %s claimed twice", r.ID)
			seen[r.ID]++
		}
		assert.Len(t, seen, n)
	})
}
