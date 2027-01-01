package escalation

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/store"
)

func TestAcknowledge_StopsTheReminders(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	m := r.monitor(func(m *domain.Resource) { m.ReminderIntervalMinutes = 30 })
	id := r.open(m)
	r.received()

	// The last alert is old enough for a reminder.
	remind := func() []string {
		steps := store.NewIncidentEventStepRepositorySQLC(r.fx.Runtime)
		last, err := steps.FindLastByIncidentAndStep(ctx, id, domain.IncidentEventStepDownAlert)
		require.NoError(t, err)
		_, err = r.fx.Runtime.SQLiteDB().ExecContext(ctx, "UPDATE incident_event_steps SET created_at = ? WHERE id = ?", time.Now().UTC().Add(-time.Hour), last.ID)
		require.NoError(t, err)
		require.NoError(t, r.lifecycle.SendReminderIfDue(ctx, m))
		return r.received()
	}
	assert.Len(t, remind(), 1)
	assert.Equal(t, []string{"Reminder notification sent via webhook (usual)"}, r.timeline(id, domain.IncidentEventStepReminder))

	r.whenSending("usual", func(w http.ResponseWriter) { w.WriteHeader(http.StatusBadGateway) })
	remind()
	entries := r.timeline(id, domain.IncidentEventStepReminder)
	require.Len(t, entries, 2)
	assert.Contains(t, entries[1], "Reminder notification failed: ", "a failed reminder is not shown as sent")

	r.acknowledge(id)
	assert.Empty(t, remind())
}

func TestAcknowledge_WithoutAPolicy(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	m := r.monitor()
	id := r.open(m)
	r.scan()
	r.acknowledge(id)
	r.acknowledge(id)
	assert.Equal(t, domain.EscalationNone, r.run(id).State)
	r.received()
	r.resolve(m)
	assert.Equal(t, []string{"usual:UP"}, r.after(0))
}
