package escalation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/notifier"
)

// detailNotAlerted marks a recovery nobody was waiting for: the step was
// stopped at the last moment.
const detailNotAlerted = "not_alerted"

// Resolved is called once the incident is stored as resolved. It ends the chain
// and reports whether a policy ran: if so, each recovery message must go through
// TakeRecovery, which is what keeps it to one per channel.
func (e *Engine) Resolved(ctx context.Context, incidentID string) (ran bool) {
	e.safely("resolve", func() {
		run, err := e.Runs.GetRun(ctx, incidentID)
		if err != nil {
			if !errors.Is(err, repository.ErrNotFound) {
				slog.Error("escalation: chain not read at resolution", "incident_id", incidentID, "error", err)
			}
			return
		}
		ran = run.Ran()
		if err := e.End(ctx, incidentID, domain.EscalationEndResolved); err != nil {
			slog.Error("escalation: chain not ended at resolution, retrying", "incident_id", incidentID, "error", err)
		}
	})
	return ran
}

// TakeRecovery reserves the recovery message of a usual channel. When it returns
// false the message is, or will be, sent by the engine. Otherwise the caller
// sends it and reports the result to done.
//
// When the database cannot answer the caller sends: twice is better than never.
func (e *Engine) TakeRecovery(ctx context.Context, incidentID string, ch *domain.NotificationChannel) (take bool, done func(error)) {
	now := e.now()
	d := domain.StepDelivery{IncidentID: incidentID, Step: domain.RecoveryStep, ChannelID: ch.ID,
		ChannelName: ch.Name, ChannelType: ch.Type, AttemptedAt: now, UpdatedAt: now}
	nothing := func(error) {}

	state, err := e.channelState(ctx, incidentID, ch.ID)
	if err == nil && state.sending {
		owed := d
		owed.Status = domain.DeliveryPending
		if _, err = e.Runs.InsertDelivery(ctx, &owed); err == nil {
			return false, nothing
		}
	}
	claimed := false
	if err == nil {
		claimed, err = e.Runs.ClaimDelivery(ctx, &d, now.Add(-staleAfter))
	}
	if err != nil {
		slog.Error("escalation: recovery not reserved, sending it anyway", "incident_id", incidentID, "channel_id", ch.ID, "error", err)
		return true, nothing
	}
	return claimed, func(sendErr error) {
		status, detail := domain.DeliverySent, ""
		if sendErr != nil {
			status, detail = domain.DeliveryFailed, notifier.SafeError(sendErr)
		}
		if err := e.finish(ctx, d, status, detail); err != nil {
			slog.Error("escalation: recovery result not recorded", "incident_id", incidentID, "channel_id", ch.ID, "error", err)
		}
	}
}

// IsAcknowledged reports whether someone took charge of the incident. When that
// cannot be read the answer is no: a reminder too many is the lesser harm.
func (e *Engine) IsAcknowledged(ctx context.Context, incidentID string) bool {
	_, err := e.Acks.GetAcknowledgement(ctx, incidentID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		slog.Warn("escalation: acknowledgement not read", "incident_id", incidentID, "error", err)
	}
	return err == nil
}

// channelState is what the steps did with one channel.
type channelState struct {
	sending bool // a step is on its way right now
	alerted bool // a step reached it, or may have: a failed send can still arrive
}

func (e *Engine) channelState(ctx context.Context, incidentID, channelID string) (channelState, error) {
	var out channelState
	all, err := e.Runs.ListDeliveries(ctx, incidentID)
	if err != nil {
		return out, err
	}
	stale := e.now().Add(-staleAfter)
	for _, d := range all {
		if d.Step == domain.RecoveryStep || d.ChannelID != channelID || d.Status == domain.DeliverySkipped {
			continue
		}
		out.alerted = true
		if d.Status == domain.DeliverySending && d.AttemptedAt.After(stale) {
			out.sending = true
		}
	}
	return out, nil
}

// sendRecovery sends the recovery owed to one channel, after the step being
// sent to it if there is one.
func (e *Engine) sendRecovery(ctx context.Context, incidentID, channelID string) {
	if err := e.trySendRecovery(ctx, incidentID, channelID); err != nil {
		slog.Error("escalation: recovery not sent, retrying", "incident_id", incidentID, "channel_id", channelID, "error", err)
	}
}

func (e *Engine) trySendRecovery(ctx context.Context, incidentID, channelID string) error {
	release, ok := e.takeTurn(channelID)
	if !ok {
		return nil // still owed: the next scan tries again
	}
	defer release()
	state, err := e.channelState(ctx, incidentID, channelID)
	if err != nil || state.sending {
		return err
	}
	incident, err := e.Incidents.FindByID(ctx, incidentID)
	if err != nil {
		return err
	}
	deleted, err := e.closedByDeletion(ctx, incident)
	if err != nil {
		return err
	}
	wanted := state.alerted
	if !wanted {
		if wanted, err = e.isUsual(ctx, &incident.Resource, channelID); err != nil {
			return err
		}
	}
	ch, unusable := e.usableChannel(ctx, channelID)
	now := e.now()
	d := domain.StepDelivery{IncidentID: incidentID, Step: domain.RecoveryStep, ChannelID: channelID, AttemptedAt: now, UpdatedAt: now}
	if ch != nil {
		d.ChannelName, d.ChannelType = ch.Name, ch.Type
	}
	claimed, err := e.Runs.ClaimDelivery(ctx, &d, now.Add(-staleAfter))
	if err != nil || !claimed {
		return err
	}
	if unusable != nil {
		return e.finish(ctx, d, unusable.status, unusable.detail)
	}
	// Nothing came back: the monitor was deleted. PagerDuty still needs its alert
	// closed, and shows no text for it.
	if deleted && ch.Type != domain.NotificationChannelTypePagerDuty {
		return e.finish(ctx, d, domain.DeliverySkipped, string(domain.EscalationEndMonitorPaused))
	}
	if !wanted {
		return e.finish(ctx, d, domain.DeliverySkipped, detailNotAlerted)
	}
	status, cause := e.recordResult(ctx, d, e.send(ctx, ch, notifier.NotificationPayload{Incident: incident}))
	e.note(ctx, incidentID, domain.IncidentEventStepUpAlert, fmt.Sprintf("Up notification %s via %s%s", status, describeChannel(d), cause))
	return nil
}

func (e *Engine) isUsual(ctx context.Context, r *domain.Resource, channelID string) (bool, error) {
	usual, err := e.Sender.UsualChannels(ctx, r)
	for _, ch := range usual {
		if ch.ID == channelID {
			return true, nil
		}
	}
	return false, err
}
