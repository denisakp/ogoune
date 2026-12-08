package monitoring_test

import (
	"context"
	"testing"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/monitoring"
	"github.com/denisakp/ogoune/internal/repository/fake"
)

type stubExec struct {
	status string
	calls  int
}

func (s *stubExec) ExecuteCheck(*domain.Resource) (domain.CheckResult, error) {
	s.calls++
	return domain.CheckResult{Status: s.status}, nil
}

// probeAnswers simulates probes: every claimed request is answered with status,
// except for locations listed in mute.
func probeAnswers(ctx context.Context, repo *fake.LocationFake, status domain.LocationOutcome, mute map[string]bool) {
	go func() {
		for ctx.Err() == nil {
			for _, l := range []string{"p1", "p2"} {
				if mute[l] {
					continue
				}
				reqs, _ := repo.ClaimPending(ctx, l, time.Now(), 10)
				for _, q := range reqs {
					_, _ = repo.InsertResult(ctx, &domain.RoundResult{RoundID: q.RoundID, LocationID: l, Status: status, ReceivedAt: time.Now()})
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
}

func setup(t *testing.T, required *int) (*fake.LocationFake, *domain.Resource) {
	t.Helper()
	repo := fake.NewLocationFake()
	now := time.Now()
	for _, n := range []string{"p1", "p2"} {
		l := &domain.Location{Name: n, CredentialHash: n, IsActive: true, State: domain.LocationStateOnline, LastSeenAt: &now, Capabilities: []string{"http"}}
		l.ID = n
		if err := repo.Create(context.Background(), l); err != nil {
			t.Fatal(err)
		}
	}
	res := &domain.Resource{Type: domain.ResourceHTTP, Interval: 60, Timeout: 2}
	res.ID = "m1"
	as := []domain.ResourceLocation{{LocationID: domain.MainLocationID}, {LocationID: "p1"}, {LocationID: "p2"}}
	if err := repo.ReplaceAssignments(context.Background(), "m1", as, required); err != nil {
		t.Fatal(err)
	}
	return repo, res
}

func run(t *testing.T, repo *fake.LocationFake, res *domain.Resource, mainStatus string) monitoring.Round {
	t.Helper()
	exec := &stubExec{status: mainStatus}
	rr := monitoring.NewRoundRunner(exec, repo)
	rr.PollEvery = 5 * time.Millisecond
	rr.Grace = 300 * time.Millisecond
	res.Timeout = 1
	out, err := rr.Run(context.Background(), res, monitoring.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRound_TwoOfThreeDown_Fails(t *testing.T) {
	two := 2
	repo, res := setup(t, &two)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probeAnswers(ctx, repo, domain.LocationDown, nil)
	out := run(t, repo, res, "up") // main up, both probes down
	if out.Outcome != domain.RoundFailed || out.Result.Status != string(domain.StatusDown) {
		t.Fatalf("want failed/down, got %v/%v", out.Outcome, out.Result.Status)
	}
	if len(out.Result.Locations) != 3 {
		t.Fatalf("want 3 location views, got %d", len(out.Result.Locations))
	}
}

func TestRound_OneDownOfThree_IsOK(t *testing.T) {
	two := 2
	repo, res := setup(t, &two)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probeAnswers(ctx, repo, domain.LocationUp, nil)
	out := run(t, repo, res, "down") // only main down: local blip
	if out.Outcome != domain.RoundOK || out.Result.Status != string(domain.StatusUp) {
		t.Fatalf("want ok/up, got %v/%v", out.Outcome, out.Result.Status)
	}
}

func TestRound_SilentProbeIsNotAFailure(t *testing.T) {
	two := 2
	repo, res := setup(t, &two)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probeAnswers(ctx, repo, domain.LocationDown, map[string]bool{"p2": true}) // p2 never answers
	out := run(t, repo, res, "up")
	// downs=1 (p1), silent=1: could still reach 2, so undecided, never failed.
	if out.Outcome != domain.RoundUndecided {
		t.Fatalf("want undecided, got %v", out.Outcome)
	}
}

func TestRound_NoRemoteIsPassThrough(t *testing.T) {
	repo := fake.NewLocationFake()
	res := &domain.Resource{Type: domain.ResourceHTTP}
	res.ID = "plain"
	exec := &stubExec{status: string(domain.StatusDown)}
	out, err := monitoring.NewRoundRunner(exec, repo).Run(context.Background(), res, monitoring.RunOptions{})
	if err != nil || exec.calls != 1 || out.Outcome != "" || out.Result.Status != string(domain.StatusDown) || out.Result.Locations != nil {
		t.Fatalf("pass-through broken: %+v calls=%d err=%v", out, exec.calls, err)
	}
}
