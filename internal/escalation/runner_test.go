package escalation

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/service"
)

func TestSteps_AreSentInOrderThenStop(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b", "c"}})
	m := r.monitor()
	id := r.open(m)
	assert.Equal(t, []string{"usual:DOWN"}, r.received(), "the usual alert is unchanged")

	assert.Empty(t, r.after(4*minute))
	assert.Equal(t, []string{"a:step1"}, r.after(minute))
	assert.Empty(t, r.after(9*minute))
	assert.Equal(t, []string{"b:step2", "c:step2"}, r.after(minute+time.Second))
	run := r.run(id)
	assert.Equal(t, domain.EscalationEnded, run.State)
	assert.Equal(t, domain.EscalationEndCompleted, run.EndReason)
	assert.Empty(t, r.after(24*time.Hour), "nothing after the last step")

	r.resolve(m)
	assert.Equal(t, []string{"usual:UP"}, r.received(), "the usual recovery does not wait for a scan")
	assert.ElementsMatch(t, []string{"a:UP", "b:UP", "c:UP"}, r.after(0))
	assert.Empty(t, r.after(time.Hour), "one recovery per channel")

	assert.Equal(t, []string{
		"Escalation step 1/2 (Payments) sent via webhook (a)",
		"Escalation step 2/2 (Payments) sent via webhook (b)",
		"Escalation step 2/2 (Payments) sent via webhook (c)",
	}, r.timeline(id, domain.IncidentEventStepEscalationStep))
	assert.Equal(t, []string{"Escalation ended: all steps handled"}, r.timeline(id, domain.IncidentEventStepEscalationEnded))
	assert.Len(t, r.timeline(id, domain.IncidentEventStepUpAlert), 4)
}

func TestSteps_StopAtResolution(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
	m := r.monitor()

	first := r.open(m)
	r.resolve(m)
	assert.Equal(t, []string{"usual:DOWN", "usual:UP"}, r.received())
	assert.Empty(t, r.after(time.Hour), "resolved before step 1: nobody else hears of it")
	assert.Equal(t, domain.EscalationEndResolved, r.run(first).EndReason)

	r.offset = 0 // the incident opens at the real time
	r.status(m, domain.StatusDown)
	second := r.open(m)
	assert.Equal(t, []string{"usual:DOWN"}, r.after(0))
	assert.Equal(t, []string{"a:step1"}, r.after(5*minute+time.Second), "the next incident has its own chain")
	r.resolve(m)
	assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(time.Hour))
	assert.Equal(t, domain.EscalationEndResolved, r.run(second).EndReason)
}

func TestNoPolicy_ChangesNothing(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	m := r.monitor()
	id := r.open(m)
	assert.Equal(t, []string{"usual:DOWN"}, r.after(24*time.Hour))
	r.resolve(m)
	assert.Equal(t, []string{"usual:UP"}, r.after(time.Hour))
	assert.Equal(t, domain.EscalationNone, r.run(id).State)
	assert.Empty(t, r.deliveries(id))
	assert.Empty(t, r.timeline(id, domain.IncidentEventStepEscalationEnded))
}

func TestAcknowledge_StopsTheChainNotTheRecovery(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
	m, other := r.monitor(), r.monitor()
	id, otherID := r.open(m), r.open(other)
	assert.Equal(t, []string{"usual:DOWN", "usual:DOWN", "a:step1", "a:step1"}, r.after(5*minute+time.Second), "one chain per incident")

	r.acknowledge(id)
	assert.Equal(t, []string{"b:step2"}, r.after(time.Hour), "the other incident goes on")
	assert.Equal(t, domain.EscalationEndAcknowledged, r.run(id).EndReason)
	assert.Equal(t, domain.EscalationEndCompleted, r.run(otherID).EndReason)
	inc, err := r.incidents.FindByID(context.Background(), id)
	require.NoError(t, err)
	assert.Nil(t, inc.ResolvedAt, "the incident stays open")

	r.resolve(m)
	assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(0))
}

func TestPolicyChanges_DoNotTouchOpenIncidents(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	p := r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
	r.channel("new", false)
	edited, deleted := r.monitor(), r.monitor()
	editedID := r.open(edited)

	p.Name, p.Steps = "Renamed", []domain.EscalationStep{{StepOrder: 1, DelayMinutes: 1, ChannelIDs: []string{r.byName["new"].ID}}}
	require.NoError(t, r.policies.Update(ctx, p))
	deletedID := r.open(deleted)
	require.NoError(t, r.policies.Delete(ctx, p.ID))
	r.received()

	assert.Equal(t, []string{"new:step1"}, r.after(minute+time.Second), "the new version, even once deleted")
	assert.Equal(t, []string{"a:step1"}, r.after(4*minute))
	assert.Equal(t, []string{"b:step2"}, r.after(10*minute+time.Second), "the version of the opening")
	assert.Equal(t, "Payments", r.run(editedID).PolicyName)
	assert.Equal(t, "Renamed", r.run(deletedID).PolicyName)

	again := r.monitor()
	assert.Equal(t, domain.EscalationNone, r.run(r.open(again)).State)
}

func TestFirstPolicyAppliesAlone(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("First", step{5, []string{"a"}})
	r.policy("Second", step{5, []string{"b"}})
	r.open(r.monitor())
	r.received()
	assert.Equal(t, []string{"a:step1"}, r.after(time.Hour))
}

func TestSameChannelTwice_GetsOneRecovery(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"usual", "a", "a"}}, step{10, []string{"a"}})
	m := r.monitor()
	r.open(m)
	assert.Equal(t, []string{"usual:DOWN", "usual:step1", "a:step1"}, r.after(5*minute+time.Second))
	assert.Equal(t, []string{"a:step2"}, r.after(10*minute+time.Second))
	r.resolve(m)
	assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(time.Hour))
}

func TestPausedMonitor_EndsTheChain(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
	m := r.monitor()
	id := r.open(m)
	r.after(5*minute + time.Second)
	require.NoError(t, r.resources.Delete(context.Background(), m.ID))
	assert.Empty(t, r.after(0))
	assert.Equal(t, domain.EscalationEndMonitorPaused, r.run(id).EndReason, "without waiting for the next step")
	assert.Empty(t, r.after(time.Hour))
}

// Deleting a monitor closes its incident, but its service did not come back.
func TestDeletedMonitor_IsNotARecovery(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
	m := r.monitor()
	id := r.open(m)
	r.after(due)
	resources := service.NewResourceService(r.resources, r.incidents, nil, r.channels, noSchedule{}, nil, nil, nil)
	require.NoError(t, resources.DeleteResource(ctx, m.ID))

	assert.Empty(t, r.after(time.Hour))
	assert.Equal(t, domain.EscalationEndMonitorPaused, r.run(id).EndReason)
	assert.Equal(t, domain.DeliverySkipped, r.deliveries(id)["a:0"].Status)
}

type noSchedule struct{}

func (noSchedule) Schedule(context.Context, *domain.Resource) error { return nil }
func (noSchedule) Unschedule(context.Context, string) error         { return nil }

// Paused once its service is back: the recovery is still owed.
func TestPausedAfterTheRecovery_StillTellsTheChannel(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor()
	r.open(m)
	r.after(due)
	r.resolve(m)
	require.NoError(t, r.resources.Delete(context.Background(), m.ID))
	assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(0))
}

func TestStartAndStop(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	r.open(r.monitor())
	r.received()
	r.mu.Lock()
	r.offset = 6 * minute
	r.mu.Unlock()

	sending, release := make(chan struct{}), make(chan struct{})
	r.engine.beforeSend = func(domain.StepDelivery) { close(sending); <-release }
	r.engine.Start(time.Hour) // the first scan does not wait for the interval
	<-sending

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	assert.ErrorIs(t, r.engine.Stop(ctx), context.DeadlineExceeded, "a message is being sent")
	close(release)
	require.NoError(t, r.engine.Stop(context.Background()))
	assert.Equal(t, []string{"a:step1"}, r.received(), "and it was not cut short")
}

func TestNew_RefusesAMissingDependency(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	deps := r.engine.Deps
	deps.Maintenances = nil
	_, err := New(deps)
	assert.Error(t, err)
}
