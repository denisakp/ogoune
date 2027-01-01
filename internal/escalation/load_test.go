package escalation

import (
	"context"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
)

// The load checks are run by hand, each with its own process, so that they can
// run side by side:
//
//	ESCALATION_LOAD=1 go test -v -run TestLoad_DeadChannel/sqlite ./internal/escalation
//
// 200 chains are due at the same moment. SC-001: each message leaves within 30
// seconds. SC-008: checks are not slowed down by more than 5%.
const loadChains = 200

func TestLoad_Checks(t *testing.T) {
	onLoad(t, func(r *rig) {
		r.openChains([]string{"ok"}, loadChains)
		probe := r.monitor()
		before := checkRate(t, r, probe)
		late := r.startLate()
		during := checkRate(t, r, probe)
		report(t, late(), 10*time.Second)
		t.Logf("checks per second: %.0f alone, %.0f during", before, during)
		assert.Greater(t, during, before*0.95)
	})
}

// Half of the chains use a channel that never answers, before the good one.
func TestLoad_DeadChannel(t *testing.T) {
	onLoad(t, func(r *rig) {
		release := make(chan struct{})
		defer close(release)
		r.channel("dead", false)
		r.whenSending("dead", func(http.ResponseWriter) { <-release })
		r.openChains([]string{"ok"}, loadChains/2)
		r.openChains([]string{"dead", "ok"}, loadChains/2)
		report(t, r.startLate()(), 30*time.Second)
	})
}

func onLoad(t *testing.T, fn func(r *rig)) {
	if os.Getenv("ESCALATION_LOAD") == "" {
		t.Skip("set ESCALATION_LOAD=1 to run")
	}
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		r := newRigOn(t, fx)
		r.channel("ok", false)
		fn(r)
	})
}

// openChains opens incidents on a new component with its own policy.
func (r *rig) openChains(channels []string, n int) {
	c, err := store.NewComponentRepositorySQLC(r.fx.Runtime).Create(context.Background(), &domain.Component{Name: strings.Join(channels, "+")})
	require.NoError(r.t, err)
	r.component = c
	r.policy(c.Name, step{5, channels})
	for range n {
		r.open(r.monitor())
	}
}

// startLate makes every step due and starts the engine. The result waits for the
// messages of the good channel and returns how late each one was.
func (r *rig) startLate() func() []time.Duration {
	late := make(chan time.Duration, loadChains)
	start := time.Now()
	r.whenSending("ok", func(http.ResponseWriter) {
		time.Sleep(200 * time.Millisecond)
		late <- time.Since(start)
	})
	r.mu.Lock()
	r.offset = 5*minute + time.Second
	r.mu.Unlock()
	r.engine.Start(ScanInterval)
	return func() []time.Duration {
		out := []time.Duration{}
		timeout := time.After(time.Until(start.Add(35 * time.Second)))
		for len(out) < loadChains {
			select {
			case d := <-late:
				out = append(out, d)
			case <-timeout:
				return out
			}
		}
		return out
	}
}

func report(t *testing.T, late []time.Duration, limit time.Duration) {
	require.NotEmpty(t, late)
	sort.Slice(late, func(i, j int) bool { return late[i] < late[j] })
	t.Logf("%d of %d messages, median %s, last %s", len(late), loadChains,
		late[len(late)/2].Round(time.Millisecond), late[len(late)-1].Round(time.Millisecond))
	require.Len(t, late, loadChains)
	assert.Less(t, late[loadChains*99/100-1], limit)
}

// checkRate runs checks for five seconds: 50 ms of network, then the result is stored.
func checkRate(t *testing.T, r *rig, m *domain.Resource) float64 {
	var done atomic.Int64
	var wg sync.WaitGroup
	const length = 5 * time.Second
	end := time.Now().Add(length)
	for range 20 {
		wg.Go(func() {
			for time.Now().Before(end) {
				time.Sleep(50 * time.Millisecond)
				up, now := domain.StatusUp, time.Now()
				at := &now
				if err := r.resources.UpdateMonitoringState(context.Background(), m.ID, port.UpdateMonitoringStateRequest{Status: &up, LastChecked: &at}); err != nil {
					t.Error(err)
					return
				}
				done.Add(1)
			}
		})
	}
	wg.Wait()
	return float64(done.Load()) / length.Seconds()
}
