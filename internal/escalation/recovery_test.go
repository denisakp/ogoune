package escalation

import (
	"context"
	"errors"
	"slices"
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
	"github.com/denisakp/ogoune/internal/service"
)

// onBoth runs a test on SQLite, and on PostgreSQL when it is available: locks
// and concurrent writes are where the two differ.
func onBoth(t *testing.T, fn func(t *testing.T, r *rig)) {
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) { fn(t, newRigOn(t, fx)) })
}

func TestRestart_BeforeTheStepIsDue(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
		r.open(r.monitor())
		assert.Equal(t, []string{"usual:DOWN", "a:step1"}, r.after(5*minute+time.Second))
		r.start()
		assert.Empty(t, r.after(9*minute))
		r.start()
		assert.Equal(t, []string{"b:step2"}, r.after(minute+time.Second), "at its planned time")
	})
}

func TestRestart_LateStepsAreNeverGrouped(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}}, step{10, []string{"c"}})
		r.open(r.monitor())
		r.received()
		// Stopped while the three steps fell due.
		assert.Equal(t, []string{"a:step1"}, r.after(3*time.Hour))
		assert.Empty(t, r.after(9*minute), "the next delay counts from the real sending")
		assert.Equal(t, []string{"b:step2"}, r.after(minute+time.Second))
		assert.Equal(t, []string{"c:step3"}, r.after(10*minute+time.Second))
	})
}

// A process that stops leaves its lease, and its message as "sending".
func TestRestart_InTheMiddleOfAStep(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		ctx := context.Background()
		r.policy("Payments", step{5, []string{"a", "b", "c"}}, step{10, []string{"d"}})
		id := r.open(r.monitor())
		r.received()

		r.mu.Lock()
		r.offset = 6 * minute
		r.mu.Unlock()
		now := r.now()
		ok, err := r.runs.TakeLease(ctx, id, "dead process", now, now.Add(leaseFor))
		require.NoError(t, err)
		require.True(t, ok)
		_, err = r.runs.InsertDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: r.byName["a"].ID, Status: domain.DeliverySent, AttemptedAt: now})
		require.NoError(t, err)
		ok, err = r.runs.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: r.byName["b"].ID, AttemptedAt: now}, now)
		require.NoError(t, err)
		require.True(t, ok)

		r.start()
		assert.Empty(t, r.after(time.Second), "the other process may still be alive")
		assert.Equal(t, 1, r.run(id).NextStep)
		assert.Equal(t, []string{"b:step1", "c:step1"}, r.after(2*minute+time.Second), "a confirmed it, b did not")
		assert.Equal(t, []string{"d:step2"}, r.after(10*minute+time.Second))
	})
}

func TestTwoProcesses_SendEachMessageOnce(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a"}}, step{5, []string{"b"}})
		monitors := make([]*domain.Resource, 12)
		for i := range monitors {
			monitors[i] = r.monitor()
			r.open(monitors[i])
		}
		r.received()
		other, _ := r.process()
		both := func(want ...string) {
			t.Helper()
			var wg sync.WaitGroup
			for range 3 {
				for _, e := range []*Engine{r.engine, other} {
					wg.Add(1)
					go func() { defer wg.Done(); e.scan(context.Background()) }()
				}
			}
			wg.Wait()
			r.engine.tasks.Wait()
			other.tasks.Wait()
			got := r.received()
			for _, w := range want {
				n := len(slices.DeleteFunc(slices.Clone(got), func(s string) bool { return s != w }))
				assert.Equal(t, len(monitors), n, w)
			}
			assert.Len(t, got, len(monitors)*len(want))
		}
		r.offset = 5*minute + time.Second
		both("a:step1")
		r.offset += 5*minute + time.Second
		both("b:step2")
		for _, m := range monitors {
			r.resolve(m)
		}
		both("usual:UP", "a:UP", "b:UP")
	})
}

func TestClockMovedBackAndForward(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
	id := r.open(r.monitor())
	r.received()
	assert.Equal(t, []string{"a:step1"}, r.after(6*minute))
	assert.Empty(t, r.after(-time.Hour))
	assert.Equal(t, []string{"b:step2"}, r.after(3*time.Hour))
	assert.Empty(t, r.after(-3*time.Hour))
	assert.Empty(t, r.after(6*time.Hour))
	assert.Equal(t, domain.EscalationEndCompleted, r.run(id).EndReason)

	// A lease taken by a clock that was ahead does not block the chain.
	second := r.open(r.monitor())
	r.received()
	ahead := r.now().Add(24 * time.Hour)
	ok, err := r.runs.TakeLease(context.Background(), second, "x", r.now(), ahead)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, []string{"a:step1"}, r.after(6*minute))
}

func TestStartFailed_IsRepairedByTheNextScan(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*domain.Resource){
		"checked monitor":   func(*domain.Resource) {},
		"heartbeat monitor": func(m *domain.Resource) { m.Type = domain.ResourceHeartbeat },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			r.policy("Payments", step{5, []string{"a"}})
			m := r.monitor(change)
			r.runs.insertRun = errBroken
			id := r.open(m)
			assert.Equal(t, []string{"usual:DOWN"}, r.received(), "the alert does not depend on the escalation")
			_, err := r.runs.GetRun(context.Background(), id)
			require.Error(t, err)

			r.runs.insertRun = nil
			assert.Empty(t, r.after(4*minute))
			assert.Equal(t, []string{"a:step1"}, r.after(minute+time.Second), "the delay still counts from the opening")
		})
	}
}

func TestRepair_IgnoresAPolicyWrittenAfterTheIncident(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.runs.insertRun = errBroken
	id := r.open(r.monitor())
	r.runs.insertRun = nil
	r.policy("Late", step{1, []string{"a"}})
	r.received()
	assert.Empty(t, r.after(time.Hour))
	assert.Equal(t, domain.EscalationNone, r.run(id).State)
}

// The server stops between storing the resolution and anything else.
func TestRestart_RightAfterTheResolution(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a", "usual"}}, step{10, []string{"b"}})
	id := r.open(r.monitor())
	r.after(5*minute + time.Second)
	inc, err := r.incidents.FindByID(ctx, id)
	require.NoError(t, err)
	now := r.now()
	inc.ResolvedAt = &now
	require.NoError(t, r.incidents.Update(ctx, inc))

	r.start()
	assert.ElementsMatch(t, []string{"a:UP", "usual:UP"}, r.after(0))
	assert.Equal(t, domain.EscalationEndResolved, r.run(id).EndReason)
	assert.Empty(t, r.after(time.Hour))
}

// The step cut short when the chain ended is never sent, and not shown as
// "sending" for ever.
func TestInterruptedStep_IsClosedWhenTheChainEnded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor()
	id := r.open(m)
	r.received()
	now := r.now()
	_, err := r.runs.InsertDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 0, ChannelID: r.byName["a"].ID, Status: domain.DeliveryPending})
	require.NoError(t, err)
	_, err = r.runs.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: r.byName["a"].ID, AttemptedAt: now}, now)
	require.NoError(t, err)
	r.resolve(m)

	assert.Equal(t, []string{"usual:UP"}, r.after(minute), "the step may still be on its way")
	assert.Equal(t, []string{"a:UP"}, r.after(minute+time.Second), "it may have arrived, so the recovery is due")
	assert.Equal(t, domain.DeliveryDetailInterrupted, r.deliveries(id)["a:1"].Detail)
}

func TestPanic_DoesNotStopTheEngine(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	r.open(r.monitor())
	r.received()
	r.engine.beforeSend = func(domain.StepDelivery) { panic(errors.New("defect")) }
	assert.Empty(t, r.after(5*minute+time.Second))
	r.engine.beforeSend = nil
	assert.Equal(t, []string{"a:step1"}, r.after(2*minute+time.Second))
}

// The process died while it sent the recoveries: "usual" has its own, "second"
// was being sent, "third" was not reached. The startup retry must not send
// again what the engine knows about.
func TestRestart_InTheMiddleOfTheRecoveries(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		ctx := context.Background()
		r.channel("second", true)
		r.channel("third", true)
		r.policy("Payments", step{5, []string{"a"}})
		id := r.open(r.monitor())
		r.after(due)

		inc, err := r.incidents.FindByID(ctx, id)
		require.NoError(t, err)
		now := r.now()
		inc.ResolvedAt = &now
		require.NoError(t, r.incidents.Update(ctx, inc))
		_, err = r.runs.InsertDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: domain.RecoveryStep, ChannelID: r.usual.ID, Status: domain.DeliverySent, AttemptedAt: now})
		require.NoError(t, err)
		_, err = r.runs.ClaimDelivery(ctx, &domain.StepDelivery{IncidentID: id, Step: domain.RecoveryStep, ChannelID: r.byName["second"].ID, AttemptedAt: now}, now)
		require.NoError(t, err)
		events := store.NewNotificationRepositorySQLC(r.fx.Runtime)
		require.NoError(t, events.Create(ctx, &domain.NotificationEvent{IncidentID: id, Type: domain.NotificationEventTypeUp, Status: domain.NotificationEventStatusPending}))

		r.start()
		retry := service.NewPendingNotificationRetryService(events, r.incidents, r.channels, store.NewComponentRepositorySQLC(r.fx.Runtime), "test", 24*time.Hour).WithEscalationRuns(r.runs)
		summary, err := retry.RetryPendingNotifications(ctx, 10)
		require.NoError(t, err)
		assert.Equal(t, 1, summary.HandedOverCount)
		assert.ElementsMatch(t, []string{"a:UP", "third:UP"}, r.after(0))
		assert.Equal(t, []string{"second:UP"}, r.after(2*minute+time.Second), "once its send is known to be cut short")
		assert.Empty(t, r.after(time.Hour))
	})
}

// A step cut short may have arrived, even when the chain ends before it is sent
// again: the channel must learn about the recovery.
func TestInterruptedStep_KeepsItsRecovery(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a"}})
		m := r.monitor()
		id := r.open(m)
		r.received()
		now := r.now()
		_, err := r.runs.ClaimDelivery(context.Background(), &domain.StepDelivery{IncidentID: id, Step: 1, ChannelID: r.byName["a"].ID, AttemptedAt: now}, now)
		require.NoError(t, err)

		r.engine.beforeSend = func(domain.StepDelivery) { r.acknowledge(id) }
		assert.Empty(t, r.after(due))
		assert.Equal(t, domain.DeliveryFailed, r.deliveries(id)["a:1"].Status)
		r.engine.beforeSend = nil
		r.resolve(m)
		assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(0))
	})
}

// stumbling fails the next reads of a channel.
type stumbling struct {
	port.NotificationChannelRepository
	failures atomic.Int32
}

func (s *stumbling) FindByID(ctx context.Context, id string) (*domain.NotificationChannel, error) {
	if s.failures.Add(-1) >= 0 {
		return nil, errBroken
	}
	return s.NotificationChannelRepository.FindByID(ctx, id)
}

func TestChannelReadFailsOnce_NothingIsLost(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor()
	r.open(m)
	r.received()
	channels := &stumbling{NotificationChannelRepository: r.channels}
	r.engine.Channels = channels
	channels.failures.Store(1)
	assert.Equal(t, []string{"a:step1"}, r.after(due))
	r.resolve(m)
	channels.failures.Store(1)
	assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(0))
}
