package escalation

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/denisakp/ogoune/internal/domain"
)

func TestMaintenance_HoldsThenResumesOnANewFailure(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}}, step{10, []string{"c"}})
	m := r.monitor()
	id := r.open(m)
	r.after(due)
	r.window(m, time.Hour)

	assert.Empty(t, r.after(10*minute+time.Second))
	assert.Empty(t, r.after(20*minute))
	run := r.run(id)
	assert.Equal(t, domain.EscalationHeld, run.State)
	assert.Equal(t, domain.EscalationHoldMaintenance, run.HoldReason)
	assert.Equal(t, []string{"Escalation step 2/3 on hold: maintenance window in progress"},
		r.timeline(id, domain.IncidentEventStepEscalationHeld), "said once")

	assert.Empty(t, r.after(31*minute), "the window is over, but nothing proves the monitor is still down")
	r.status(m, domain.StatusDown)
	assert.Equal(t, []string{"b:step2"}, r.after(time.Second))
	assert.Empty(t, r.after(9*minute))
	assert.Equal(t, []string{"c:step3"}, r.after(minute+time.Second), "the next delay counts from there")
}

func TestMaintenance_TheMonitorComesBack(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
	m := r.monitor()
	id := r.open(m)
	r.after(due)
	r.window(m, time.Hour)
	assert.Empty(t, r.after(30*minute))
	r.after(31 * minute)
	r.resolve(m)
	assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(time.Hour))
	assert.Equal(t, domain.EscalationEndResolved, r.run(id).EndReason)
}

func TestFlapping_Holds(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor()
	id := r.open(m)
	r.received()
	r.status(m, domain.StatusFlapping)
	assert.Empty(t, r.after(due))
	assert.Equal(t, domain.EscalationHoldFlapping, r.run(id).HoldReason)
	r.status(m, domain.StatusDown)
	assert.Equal(t, []string{"a:step1"}, r.after(time.Second))
}

func TestTwoHoldsInARow(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor()
	id := r.open(m)
	r.received()
	r.status(m, domain.StatusFlapping)
	assert.Empty(t, r.after(due))
	r.window(m, 10*minute)
	assert.Empty(t, r.after(minute))
	assert.Equal(t, domain.EscalationHoldMaintenance, r.run(id).HoldReason)
	r.status(m, domain.StatusDown) // before the second hold is last seen
	assert.Empty(t, r.after(8*minute))
	assert.Empty(t, r.after(2*minute), "the check was made before the window ended")
	r.status(m, domain.StatusDown)
	assert.Equal(t, []string{"a:step1"}, r.after(time.Second))
	assert.Len(t, r.timeline(id, domain.IncidentEventStepEscalationHeld), 1)
}

// A heartbeat monitor is never checked: it is given one detection cycle.
func TestHeartbeat_IsReleasedAfterOneCycle(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor(func(m *domain.Resource) { m.Type = domain.ResourceHeartbeat })
	r.open(m)
	r.received()
	r.window(m, 10*minute)
	assert.Empty(t, r.after(due))
	assert.Empty(t, r.after(4*minute+50*time.Second))
	assert.Empty(t, r.after(20*time.Second), "the window has just ended")
	assert.Equal(t, []string{"a:step1"}, r.after(minute))
}

func TestMaintenanceUnreadable_TheStepWaits(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	r.open(r.monitor())
	r.received()
	r.windows.err = errBroken
	assert.Empty(t, r.after(due))
	r.windows.err = nil
	assert.Equal(t, []string{"a:step1"}, r.after(time.Second))
}

// Its resolution failed and is being retried: nobody must be paged for it.
func TestMonitorUpWithAnOpenIncident_IsNotPaged(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor()
	r.open(m)
	r.received()
	r.status(m, domain.StatusUp)
	assert.Empty(t, r.after(due))
}

// The window began and ended between two steps: nothing was due during it, so
// only the time of the last check tells that the monitor may be back.
func TestMaintenance_EndedBeforeTheStepWasDue(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
		m := r.monitor()
		id := r.open(m)
		r.after(due)
		r.window(m, 5*minute)
		assert.Empty(t, r.after(10*minute+time.Second), "no check since the window")
		assert.Equal(t, domain.EscalationHeld, r.run(id).State)
		assert.Empty(t, r.after(10*minute))
		r.status(m, domain.StatusDown)
		assert.Equal(t, []string{"b:step2"}, r.after(time.Second))
	})
}

func TestMaintenance_CheckedSinceTheWindow(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a"}}, step{10, []string{"b"}})
		m := r.monitor()
		r.open(m)
		r.after(due)
		r.window(m, 5*minute)
		r.after(6 * minute)
		r.status(m, domain.StatusDown)
		assert.Equal(t, []string{"b:step2"}, r.after(4*minute+time.Second), "nothing to wait for")
	})
}
