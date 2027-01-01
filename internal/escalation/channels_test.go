package escalation

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
)

func TestOneChannelFails_TheOthersAndTheNextStepGoOn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"broken", "a"}}, step{10, []string{"b"}})
	r.whenSending("broken", func(w http.ResponseWriter) { w.WriteHeader(http.StatusInternalServerError) })
	id := r.open(r.monitor())
	r.received()
	assert.Equal(t, []string{"broken:step1", "a:step1"}, r.after(due))
	assert.Equal(t, []string{"b:step2"}, r.after(10*minute+time.Second))

	assert.Equal(t, domain.DeliveryFailed, r.deliveries(id)["broken:1"].Status)
	assert.Equal(t, domain.DeliverySent, r.deliveries(id)["a:1"].Status)
	assert.Contains(t, r.timeline(id, domain.IncidentEventStepEscalationStep)[0], "Escalation step 1/2 (Payments) failed via webhook (broken): ")
	ch, err := r.channels.FindByID(context.Background(), r.byName["broken"].ID)
	require.NoError(t, err)
	assert.Equal(t, 1, ch.Failures24h)
}

func TestDisabledOrDeletedChannels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"disabled", "deleted"}}, step{10, []string{"b"}})
	id := r.open(r.monitor())
	r.received()
	_, err := r.fx.Runtime.SQLiteDB().Exec(`UPDATE notification_channels SET disabled_at = CURRENT_TIMESTAMP WHERE id = ?`, r.byName["disabled"].ID)
	require.NoError(t, err)
	require.NoError(t, r.channels.Delete(ctx, r.byName["deleted"].ID))

	assert.Empty(t, r.after(due), "nobody could be reached")
	assert.Equal(t, domain.DeliveryDetailDisabled, r.deliveries(id)["disabled:1"].Detail)
	assert.Equal(t, domain.DeliveryDetailDeleted, r.deliveries(id)["deleted:1"].Detail)
	assert.Equal(t, []string{
		"Escalation step 1/2 (Payments) skipped: webhook (disabled) is disabled",
		"Escalation step 1/2 (Payments) skipped: channel " + r.byName["deleted"].ID + " was deleted",
	}, r.timeline(id, domain.IncidentEventStepEscalationStep))
	assert.Equal(t, []string{"b:step2"}, r.after(10*minute+time.Second), "the next step is still planned")
}

func TestChannelDeletedBeforeTheRecovery(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"a"}})
	m := r.monitor()
	id := r.open(m)
	r.after(due)
	require.NoError(t, r.channels.Delete(context.Background(), r.byName["a"].ID))
	r.resolve(m)
	assert.Equal(t, []string{"usual:UP"}, r.after(time.Hour))
	assert.Equal(t, domain.DeliverySkipped, r.deliveries(id)["a:0"].Status, "settled, not retried for ever")
}

func TestChannelThatNeverAnswers(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"stuck", "a"}})
	release := make(chan struct{})
	defer close(release)
	r.whenSending("stuck", func(http.ResponseWriter) { <-release })
	r.engine.sendTimeout = 100 * time.Millisecond
	id := r.open(r.monitor())
	r.received()
	assert.Equal(t, []string{"a:step1"}, r.after(due))
	assert.Equal(t, domain.DeliveryFailed, r.deliveries(id)["stuck:1"].Status)
}

// A webhook address is a secret: it must appear in no stored text, for a step or
// for a usual alert.
func TestNoSecretIsStored(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"s3cr3t-path"}})
	m := r.monitor()
	r.server.Close() // every channel is now unreachable
	id := r.open(m)
	r.after(due)
	require.Equal(t, domain.DeliveryFailed, r.deliveries(id)["s3cr3t-path:1"].Status)

	var texts []string
	for _, d := range r.deliveries(id) {
		texts = append(texts, d.Detail)
	}
	texts = append(texts, r.timeline(id, domain.IncidentEventStepDownAlert)...)
	for _, s := range r.timeline(id, domain.IncidentEventStepEscalationStep) {
		texts = append(texts, strings.ReplaceAll(s, "(s3cr3t-path)", "")) // the channel's own name
	}
	var stored string
	require.NoError(t, r.fx.Runtime.SQLiteDB().QueryRow(`SELECT COALESCE(GROUP_CONCAT(last_error), '') FROM notification_events`).Scan(&stored))
	texts = append(texts, stored)
	host := strings.TrimPrefix(r.server.URL, "http://")
	require.NotEmpty(t, stored)
	for _, s := range texts {
		assert.NotContains(t, s, "s3cr3t-path")
		assert.NotContains(t, s, host)
		assert.NotContains(t, s, "http://")
	}
}

func TestBusyChannel_DoesNotDelayTheOthers(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.policy("Payments", step{5, []string{"busy", "a"}}, step{5, []string{"b"}})
	id := r.open(r.monitor())
	r.engine.channelWait = time.Millisecond
	turns := make(chan struct{}, perChannel)
	for range perChannel {
		turns <- struct{}{}
	}
	r.engine.turns[r.byName["busy"].ID] = turns

	assert.Equal(t, []string{"usual:DOWN", "a:step1"}, r.after(5*minute+time.Second))
	assert.Equal(t, 1, r.run(id).NextStep, "the step is not finished")

	<-turns
	assert.Equal(t, []string{"busy:step1"}, r.after(0), "sent once its turn comes, and only there")
	assert.Equal(t, 2, r.run(id).NextStep)
}
