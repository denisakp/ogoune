package monitoring

import (
	"testing"

	"github.com/denisakp/ogoune/internal/domain"
)

const (
	up = domain.LocationUp
	dn = domain.LocationDown
	sl = domain.LocationSilent
)

func outcomes(u, d, s int) []domain.LocationOutcome {
	var o []domain.LocationOutcome
	for i := 0; i < u; i++ {
		o = append(o, up)
	}
	for i := 0; i < d; i++ {
		o = append(o, dn)
	}
	for i := 0; i < s; i++ {
		o = append(o, sl)
	}
	return o
}

// Every row of contracts/quorum.md.
func TestDecideTable(t *testing.T) {
	cases := []struct {
		n       int
		u, d, s int
		want    domain.RoundOutcome
	}{
		{1, 1, 0, 0, domain.RoundOK},
		{1, 0, 1, 0, domain.RoundFailed},
		{2, 2, 1, 0, domain.RoundOK},
		{2, 1, 2, 0, domain.RoundFailed},
		{2, 1, 1, 1, domain.RoundUndecided},
		{2, 2, 0, 1, domain.RoundOK},
		{2, 0, 1, 2, domain.RoundUndecided},
		{1, 2, 0, 1, domain.RoundUndecided},
		{3, 2, 0, 1, domain.RoundOK},
		{1, 0, 0, 1, domain.RoundUndecided}, // single silent location: undecided, never counted
	}
	for _, c := range cases {
		if got := Decide(c.n, outcomes(c.u, c.d, c.s)); got != c.want {
			t.Errorf("N=%d up=%d down=%d silent=%d: got %s want %s", c.n, c.u, c.d, c.s, got, c.want)
		}
	}
}

// Exhaustive properties up to M=6 locations.
func TestDecideProperties(t *testing.T) {
	for m := 1; m <= 6; m++ {
		for n := 1; n <= m; n++ {
			for d := 0; d <= m; d++ {
				for s := 0; d+s <= m; s++ {
					u := m - d - s
					got := Decide(n, outcomes(u, d, s))

					// Order independence: reverse.
					o := outcomes(u, d, s)
					for i, j := 0, len(o)-1; i < j; i, j = i+1, j-1 {
						o[i], o[j] = o[j], o[i]
					}
					if Decide(n, o) != got {
						t.Fatalf("order matters N=%d u=%d d=%d s=%d", n, u, d, s)
					}
					// No silent location: never undecided.
					if s == 0 && got == domain.RoundUndecided {
						t.Fatalf("undecided without silence N=%d u=%d d=%d", n, u, d)
					}
					// Another down never turns failed into ok.
					if got == domain.RoundFailed && u > 0 {
						if Decide(n, outcomes(u-1, d+1, s)) != domain.RoundFailed {
							t.Fatalf("extra down un-failed N=%d u=%d d=%d s=%d", n, u, d, s)
						}
					}
					// A silent location replacing an up never turns ok into failed.
					if got == domain.RoundOK && u > 0 {
						if Decide(n, outcomes(u-1, d, s+1)) == domain.RoundFailed {
							t.Fatalf("silence produced a failure N=%d u=%d d=%d s=%d", n, u, d, s)
						}
					}
					// A silent location replacing a down never produces ok -> failed.
					if got == domain.RoundFailed && d > 0 && Decide(n, outcomes(u, d-1, s+1)) == domain.RoundOK && n <= d-1+s+1 {
						t.Fatalf("silence turned failed into ok while quorum reachable")
					}
				}
			}
		}
	}
	// M=1,N=1 equals the plain result.
	if Decide(1, []domain.LocationOutcome{up}) != domain.RoundOK || Decide(1, []domain.LocationOutcome{dn}) != domain.RoundFailed {
		t.Fatal("single location must equal the plain check result")
	}
}

func TestRequiredHelpers(t *testing.T) {
	for total, want := range map[int]int{1: 1, 2: 2, 3: 2, 4: 3, 5: 3, 0: 1} {
		if got := DefaultRequired(total); got != want {
			t.Errorf("DefaultRequired(%d)=%d want %d", total, got, want)
		}
	}
	if ClampRequired(0, 3) != 1 || ClampRequired(9, 3) != 3 || ClampRequired(2, 3) != 2 {
		t.Fatal("ClampRequired")
	}
}

func TestLocationsSummary(t *testing.T) {
	if got := locationsSummary(nil); got != "" {
		t.Fatalf("single location must add nothing, got %q", got)
	}
	got := locationsSummary([]domain.LocationOutcomeView{
		{Name: "main", Status: up}, {Name: "eu", Status: dn}, {Name: "us", Status: dn}, {Name: "asia", Status: sl},
	})
	want := " (failing: eu, us; passing: main; not reporting: asia)"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
