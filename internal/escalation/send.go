package escalation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/notifier"
)

// sendStep sends the current step to each of its channels, one after another.
// It returns false when the chain must not move on: it has ended, the lease was
// lost, the server is stopping, a channel is too busy, or a message may still be
// on its way.
func (e *Engine) sendStep(ctx context.Context, run *domain.EscalationRun, incident *domain.Incident, owner string) (bool, error) {
	step := run.Steps[run.NextStep-1]
	explanation := e.Sender.Explain(ctx, incident)
	seen := map[string]bool{}
	complete := true
	for _, channelID := range step.ChannelIDs {
		if seen[channelID] {
			continue
		}
		seen[channelID] = true
		if e.isStopping() {
			return false, nil
		}
		if ok, err := e.Runs.RenewLease(ctx, run.IncidentID, owner, e.now().Add(leaseFor)); err != nil || !ok {
			return false, err
		}
		release, ok := e.takeTurn(channelID)
		if !ok {
			complete = false // the other channels do not wait for this one
			continue
		}
		next, err := func() (bool, error) {
			defer release()
			return e.sendStepTo(ctx, run, channelID, explanation)
		}()
		if err != nil || !next {
			return false, err
		}
	}
	return complete, nil
}

// sendStepTo handles one channel of a step. The order of the writes matters:
//
//  1. the recovery is recorded as owed, so it cannot be lost;
//  2. the message is claimed ("sending"), so nobody else sends it;
//  3. the incident is read again. Resolving writes the incident first and reads
//     the claims after, so one of the two always sees the other and the
//     recovery cannot arrive before the step.
func (e *Engine) sendStepTo(ctx context.Context, run *domain.EscalationRun, channelID string, explanation *domain.IncidentExplanation) (bool, error) {
	label := fmt.Sprintf("Escalation step %d/%d (%s)", run.NextStep, len(run.Steps), run.PolicyName)
	now := e.now()
	d := domain.StepDelivery{IncidentID: run.IncidentID, Step: run.NextStep, ChannelID: channelID, AttemptedAt: now, UpdatedAt: now}

	ch, unusable := e.usableChannel(ctx, channelID)
	if ch != nil {
		d.ChannelName, d.ChannelType = ch.Name, ch.Type
	}
	if unusable != nil {
		d.Status, d.Detail = unusable.status, unusable.detail
		inserted, err := e.Runs.InsertDelivery(ctx, &d)
		if err == nil && inserted {
			e.note(ctx, run.IncidentID, domain.IncidentEventStepEscalationStep,
				fmt.Sprintf("%s %s: %s %s", label, d.Status, describeChannel(d), unusable.text))
		}
		return err == nil, err
	}

	owed := domain.StepDelivery{IncidentID: run.IncidentID, Step: domain.RecoveryStep, ChannelID: channelID,
		ChannelName: ch.Name, ChannelType: ch.Type, Status: domain.DeliveryPending, UpdatedAt: now}
	if _, err := e.Runs.InsertDelivery(ctx, &owed); err != nil {
		return false, err
	}
	claimed, err := e.Runs.ClaimDelivery(ctx, &d, now.Add(-staleAfter))
	if err != nil {
		return false, err
	}
	if !claimed {
		// Handled before a restart, unless a claim is still open: then wait for
		// its result, or for it to go stale and be taken again.
		open, err := e.isSending(ctx, d)
		return err == nil && !open, err
	}
	if e.beforeSend != nil {
		e.beforeSend(d)
	}

	incident, reason, err := e.readIncident(ctx, run.IncidentID)
	if err != nil {
		return false, err
	}
	if reason != "" {
		status, detail := domain.DeliverySkipped, string(reason)
		if d.Retaken { // the earlier attempt may have arrived: its recovery is due
			status, detail = domain.DeliveryFailed, domain.DeliveryDetailInterrupted
		}
		if err := e.finish(ctx, d, status, detail); err != nil {
			return false, err
		}
		return false, e.End(ctx, run.IncidentID, reason)
	}

	sendErr := e.send(ctx, ch, notifier.NotificationPayload{
		Incident: incident, Explanation: explanation,
		Escalation: &notifier.EscalationNotification{
			PolicyName: run.PolicyName, Step: run.NextStep, TotalSteps: len(run.Steps),
			OpenMinutes: int(now.Sub(incident.StartedAt).Minutes()),
		},
	})
	status, cause := e.recordResult(ctx, d, sendErr)
	e.note(ctx, run.IncidentID, domain.IncidentEventStepEscalationStep,
		fmt.Sprintf("%s %s via %s%s", label, status, describeChannel(d), cause))
	return true, nil
}

// readRetries gives a database that stumbled the time to answer again.
var readRetries = []time.Duration{200 * time.Millisecond, time.Second}

// unusableChannel says why a channel cannot be sent to.
type unusableChannel struct {
	status       domain.StepDeliveryStatus
	detail, text string
}

func (e *Engine) usableChannel(ctx context.Context, id string) (*domain.NotificationChannel, *unusableChannel) {
	ch, err := e.Channels.FindByID(ctx, id)
	for _, pause := range readRetries {
		if err == nil || errors.Is(err, repository.ErrNotFound) {
			break
		}
		e.outsidePool(func() { time.Sleep(pause) })
		ch, err = e.Channels.FindByID(ctx, id)
	}
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, &unusableChannel{domain.DeliverySkipped, domain.DeliveryDetailDeleted, "was deleted"}
	case err != nil:
		// Recorded, not retried: a channel that can never be read, because its
		// key is gone for instance, must not block the next steps for ever.
		slog.Error("escalation: channel cannot be read", "channel_id", id, "error", err)
		return nil, &unusableChannel{domain.DeliveryFailed, "channel cannot be read", "cannot be read"}
	case ch.IsDisabled():
		return ch, &unusableChannel{domain.DeliverySkipped, domain.DeliveryDetailDisabled, "is disabled"}
	}
	return ch, nil
}

func describeChannel(d domain.StepDelivery) string {
	if d.ChannelName == "" {
		return "channel " + d.ChannelID
	}
	return fmt.Sprintf("%s (%s)", d.ChannelType, d.ChannelName)
}

func (e *Engine) isSending(ctx context.Context, want domain.StepDelivery) (bool, error) {
	all, err := e.Runs.ListDeliveries(ctx, want.IncidentID)
	if err != nil {
		return false, err
	}
	for _, d := range all {
		if d.Step == want.Step && d.ChannelID == want.ChannelID {
			return d.Status == domain.DeliverySending, nil
		}
	}
	return false, nil
}

// send gives up after sendTimeout, even on a notifier that ignores its context.
func (e *Engine) send(ctx context.Context, ch *domain.NotificationChannel, p notifier.NotificationPayload) error {
	ctx, cancel := context.WithTimeout(ctx, e.sendTimeout)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				result <- fmt.Errorf("unexpected failure: %v", r)
			}
		}()
		result <- e.Sender.SendToChannel(ctx, ch, p)
	}()
	err := errSendTimeout
	e.outsidePool(func() {
		select {
		case err = <-result:
		case <-ctx.Done():
		}
	})
	return err
}

// recordResult stores the outcome of a message and updates the counters of the
// channel. It returns the status and the text to add to the timeline.
func (e *Engine) recordResult(ctx context.Context, d domain.StepDelivery, sendErr error) (domain.StepDeliveryStatus, string) {
	status, detail, suffix := domain.DeliverySent, "", ""
	count := e.Channels.MarkSent
	if sendErr != nil {
		status, detail, count = domain.DeliveryFailed, notifier.SafeError(sendErr), e.Channels.MarkFailure
		suffix = ": " + detail
		slog.Warn("escalation: message not sent", "incident_id", d.IncidentID, "step", d.Step, "channel_id", d.ChannelID, "error", detail)
	}
	if err := e.finish(ctx, d, status, detail); err != nil {
		// The message stays "sending": it may be sent a second time, rather
		// than not at all.
		slog.Error("escalation: result not recorded", "incident_id", d.IncidentID, "channel_id", d.ChannelID, "error", err)
	}
	if err := count(ctx, d.ChannelID, e.now()); err != nil {
		slog.Warn("escalation: channel counters not updated", "channel_id", d.ChannelID, "error", err)
	}
	return status, suffix
}

func (e *Engine) finish(ctx context.Context, d domain.StepDelivery, status domain.StepDeliveryStatus, detail string) error {
	d.Status, d.Detail, d.UpdatedAt = status, detail, e.now()
	return e.Runs.FinishDelivery(ctx, &d)
}
