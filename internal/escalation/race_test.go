package escalation

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/denisakp/ogoune/internal/domain"
)

const due = 5*minute + time.Second

// Resolved between the claim and the last look at the incident.
func TestResolvedJustBeforeTheSend(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a", "b"}})
		m := r.monitor()
		id := r.open(m)
		r.received()
		r.engine.beforeSend = func(domain.StepDelivery) { r.resolve(m) }
		assert.Equal(t, []string{"usual:UP"}, r.after(due), "no step, and no recovery for a channel that heard nothing")
		assert.Equal(t, domain.DeliverySkipped, r.deliveries(id)["a:1"].Status)
		assert.Equal(t, domain.DeliveryDetailResolved, r.deliveries(id)["a:1"].Detail)
		assert.Empty(t, r.after(time.Hour))
	})
}

// The same, on a channel that had the usual alert: it must get its recovery.
func TestResolvedJustBeforeTheSend_UsualChannel(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"usual"}})
		m := r.monitor()
		r.open(m)
		r.received()
		r.engine.beforeSend = func(domain.StepDelivery) { r.resolve(m) }
		assert.Equal(t, []string{"usual:UP"}, r.after(due))
		assert.Empty(t, r.after(time.Hour))
	})
}

// Resolved while the message is on the wire: the recovery comes after it, once.
func TestResolvedDuringTheSend(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a", "usual", "b"}})
		m := r.monitor()
		id := r.open(m)
		r.received()
		r.whenSending("usual", func(http.ResponseWriter) {
			r.whenSending("usual", nil)
			r.resolve(m)
		})
		got := r.after(due)
		assert.Equal(t, []string{"a:step1", "usual:step1"}, got[:2])
		assert.ElementsMatch(t, []string{"a:UP", "usual:UP"}, got[2:], "b was never alerted")
		assert.Empty(t, r.after(time.Hour))
		assert.Equal(t, domain.EscalationEndResolved, r.run(id).EndReason)
	})
}

func TestAcknowledgedAroundTheSend(t *testing.T) {
	onBoth(t, func(t *testing.T, r *rig) {
		r.policy("Payments", step{5, []string{"a", "b"}}, step{5, []string{"c"}})
		before, during := r.monitor(), r.monitor()

		id := r.open(before)
		r.received()
		r.engine.beforeSend = func(domain.StepDelivery) { r.acknowledge(id) }
		assert.Empty(t, r.after(due))
		assert.Equal(t, domain.DeliveryDetailAcknowledged, r.deliveries(id)["a:1"].Detail)

		r.engine.beforeSend = nil
		id = r.open(during)
		r.received()
		r.whenSending("a", func(http.ResponseWriter) {
			r.whenSending("a", nil)
			r.acknowledge(id)
		})
		assert.Equal(t, []string{"a:step1"}, r.after(due), "that message may still arrive, none after it")
		assert.Empty(t, r.after(time.Hour))
		r.resolve(during)
		assert.Equal(t, []string{"usual:UP", "a:UP"}, r.after(0))
	})
}

// brokenLookup cannot tell the usual channels.
type brokenLookup struct {
	Sender
	err error
}

func (b *brokenLookup) UsualChannels(ctx context.Context, m *domain.Resource) ([]*domain.NotificationChannel, error) {
	if b.err != nil {
		return nil, b.err
	}
	return b.Sender.UsualChannels(ctx, m)
}

func TestUsualChannelsUnreadable_TheRecoveryWaits(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"usual"}})
	m := r.monitor()
	r.open(m)
	r.received()
	lookup := &brokenLookup{Sender: r.engine.Sender, err: errBroken}
	r.engine.Sender = lookup
	r.engine.beforeSend = func(domain.StepDelivery) { r.resolve(m) }
	assert.Empty(t, r.after(due))
	lookup.err = nil
	assert.Equal(t, []string{"usual:UP"}, r.after(time.Second))
}
