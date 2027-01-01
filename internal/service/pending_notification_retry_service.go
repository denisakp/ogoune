package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/notifier"
)

const defaultPendingNotificationRetryLimit = 1000

// PendingNotificationRetrySummary captures one startup retry pass outcome.
type PendingNotificationRetrySummary struct {
	RetriedCount        int
	ExpiredCount        int
	FailedCount         int
	SkippedClaimedCount int
	HandedOverCount     int // recoveries left to the escalation engine
	ScannedCount        int
}

// PendingNotificationRetryService retries pending notification events during startup.
type PendingNotificationRetryService struct {
	notifications port.NotificationRepository
	incidents     port.IncidentRepository
	channels      port.NotificationChannelRepository
	components    port.ComponentRepository
	claimOwner    string
	staleAfter    time.Duration
	now           func() time.Time
	notifierOpts  []notifier.Option
	runs          port.EscalationRunRepository // optional, see leaveToEscalation
}

// WithEscalationRuns leaves the recoveries of escalated incidents to the
// escalation engine (spec 101).
func (s *PendingNotificationRetryService) WithEscalationRuns(runs port.EscalationRunRepository) *PendingNotificationRetryService {
	s.runs = runs
	return s
}

// leaveToEscalation hands the recovery over to the engine, which knows the
// channels that already have it. An event does not name its channel, so sending
// it again here would reach all of them.
func (s *PendingNotificationRetryService) leaveToEscalation(ctx context.Context, incident *domain.Incident) bool {
	if s.runs == nil || incident.ResolvedAt == nil {
		return false
	}
	run, err := s.runs.GetRun(ctx, incident.ID)
	if err != nil || !run.Ran() {
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			slog.Warn("escalation not read, sending the recovery again", "incident_id", incident.ID, "error", err)
		}
		return false
	}
	for _, ch := range s.resolveNotificationChannels(ctx, &incident.Resource) {
		owed := &domain.StepDelivery{IncidentID: incident.ID, Step: domain.RecoveryStep, ChannelID: ch.ID,
			ChannelName: ch.Name, ChannelType: ch.Type, Status: domain.DeliveryPending, UpdatedAt: s.now()}
		if _, err := s.runs.InsertDelivery(ctx, owed); err != nil {
			slog.Warn("recovery not handed over, sending it again", "incident_id", incident.ID, "error", err)
			return false
		}
	}
	return true
}

// WithPublicBaseURL gives notifiers that link back to Ogoune the instance's
// public address (APP_BASE_URL), so a retried alert reads like the first one.
func (s *PendingNotificationRetryService) WithPublicBaseURL(u string) *PendingNotificationRetryService {
	s.notifierOpts = append(s.notifierOpts, notifier.WithPublicBaseURL(u))
	return s
}

// NewPendingNotificationRetryService creates a startup retry service.
func NewPendingNotificationRetryService(
	notifications port.NotificationRepository,
	incidents port.IncidentRepository,
	channels port.NotificationChannelRepository,
	components port.ComponentRepository,
	claimOwner string,
	staleAfter time.Duration,
) *PendingNotificationRetryService {
	if staleAfter <= 0 {
		staleAfter = 24 * time.Hour
	}
	if claimOwner == "" {
		host, err := os.Hostname()
		if err != nil || host == "" {
			host = "unknown-host"
		}
		claimOwner = fmt.Sprintf("%s-%d", host, os.Getpid())
	}

	return &PendingNotificationRetryService{
		notifications: notifications,
		incidents:     incidents,
		channels:      channels,
		components:    components,
		claimOwner:    claimOwner,
		staleAfter:    staleAfter,
		now:           time.Now,
	}
}

// RetryPendingNotifications performs a bounded single-pass retry run.
func (s *PendingNotificationRetryService) RetryPendingNotifications(ctx context.Context, limit int) (PendingNotificationRetrySummary, error) {
	summary := PendingNotificationRetrySummary{}
	if limit <= 0 {
		limit = defaultPendingNotificationRetryLimit
	}

	pendingEvents, err := s.notifications.FindPending(ctx, limit, 0)
	if err != nil {
		return summary, fmt.Errorf("failed to find pending notification events: %w", err)
	}

	summary.ScannedCount = len(pendingEvents)
	if len(pendingEvents) == 0 {
		slog.Info("no pending notifications found")
		return summary, nil
	}

	slog.Info("found pending notifications to evaluate", "count", len(pendingEvents))
	cutoff := s.now().Add(-s.staleAfter)

	for _, event := range pendingEvents {
		if event == nil {
			continue
		}

		claimed, err := s.notifications.ClaimPending(ctx, event.ID, s.claimOwner, s.now())
		if err != nil {
			slog.Warn("failed to claim pending notification", "notification_id", event.ID, "error", err)
			continue
		}
		if !claimed {
			summary.SkippedClaimedCount++
			continue
		}

		if event.CreatedAt.Before(cutoff) {
			reason := fmt.Sprintf("expired stale pending notification event older than %s", s.staleAfter)
			if err := s.notifications.MarkAsExpired(ctx, event.ID, reason, s.now()); err != nil {
				slog.Warn("failed to mark stale notification as expired", "notification_id", event.ID, "error", err)
				continue
			}
			summary.ExpiredCount++
			continue
		}

		if event.Type != domain.NotificationEventTypeDown && event.Type != domain.NotificationEventTypeUp {
			reason := fmt.Sprintf("unsupported pending notification type: %s", event.Type)
			if err := s.notifications.MarkAsFailed(ctx, event.ID, reason, s.now()); err != nil {
				slog.Warn("failed to mark unsupported notification as failed", "notification_id", event.ID, "error", err)
				continue
			}
			summary.FailedCount++
			continue
		}

		incident, err := s.incidents.FindByID(ctx, event.IncidentID)
		if err != nil {
			reason := fmt.Sprintf("incident lookup failed for %s: %v", event.IncidentID, err)
			if markErr := s.notifications.MarkAsFailed(ctx, event.ID, reason, s.now()); markErr != nil {
				slog.Warn("failed to mark notification as failed after incident lookup error", "notification_id", event.ID, "error", markErr)
				continue
			}
			slog.Warn("incident lookup failed", "notification_id", event.ID, "incident_id", event.IncidentID, "error", err)
			summary.FailedCount++
			continue
		}

		if event.Type == domain.NotificationEventTypeUp && s.leaveToEscalation(ctx, incident) {
			if err := s.notifications.MarkAsExpired(ctx, event.ID, "left to the escalation engine", s.now()); err != nil {
				slog.Warn("failed to close a notification left to the escalation engine", "notification_id", event.ID, "error", err)
				continue
			}
			summary.HandedOverCount++
			continue
		}

		resource := &incident.Resource
		channels := s.resolveNotificationChannels(ctx, resource)
		if len(channels) == 0 {
			reason := fmt.Sprintf("no notification channels available for resource %s", resource.ID)
			if err := s.notifications.MarkAsFailed(ctx, event.ID, reason, s.now()); err != nil {
				slog.Warn("failed to mark notification as failed after missing channels", "notification_id", event.ID, "error", err)
				continue
			}
			slog.Warn("no notification channels available", "notification_id", event.ID, "resource_id", resource.ID)
			summary.FailedCount++
			continue
		}

		if err := s.dispatchNotification(ctx, notifier.NotificationPayload{Incident: incident}, channels); err != nil {
			reason := "retry dispatch failed: " + notifier.SafeError(err)
			if markErr := s.notifications.MarkAsFailed(ctx, event.ID, reason, s.now()); markErr != nil {
				slog.Warn("failed to mark notification as failed after retry error", "notification_id", event.ID, "error", markErr)
				continue
			}
			slog.Warn("failed to retry notification dispatch", "notification_id", event.ID, "error", notifier.SafeError(err))
			summary.FailedCount++
			continue
		}

		if err := s.notifications.MarkAsSent(ctx, event.ID, s.now()); err != nil {
			slog.Warn("notification dispatched but failed to mark as sent", "notification_id", event.ID, "error", err)
			continue
		}

		summary.RetriedCount++
	}

	slog.Info("pending notifications retry complete",
		"retried", summary.RetriedCount,
		"expired", summary.ExpiredCount,
		"failed", summary.FailedCount,
		"skipped_claimed", summary.SkippedClaimedCount,
		"handed_over", summary.HandedOverCount,
	)

	return summary, nil
}

func (s *PendingNotificationRetryService) dispatchNotification(ctx context.Context, payload notifier.NotificationPayload, channels []*domain.NotificationChannel) error {
	for _, channel := range channels {
		if channel == nil {
			continue
		}

		n, err := notifier.NewFromChannel(string(channel.Type), channel.Config, s.notifierOpts...)
		if err != nil {
			return err
		}

		if err := n.Send(ctx, payload); err != nil {
			return fmt.Errorf("failed to send notification: %w", err)
		}
	}

	return nil
}

func (s *PendingNotificationRetryService) resolveNotificationChannels(ctx context.Context, r *domain.Resource) []*domain.NotificationChannel {
	var channels []*domain.NotificationChannel

	resourceChannels, err := s.channels.FindByResourceID(ctx, r.ID)
	if err == nil && len(resourceChannels) > 0 {
		return resourceChannels
	}

	if r.ComponentID != nil && s.components != nil {
		component, err := s.components.FindByID(ctx, *r.ComponentID)
		if err == nil && component != nil {
			componentChannels, err := s.channels.FindByComponentID(ctx, component.ID)
			if err == nil && len(componentChannels) > 0 {
				return componentChannels
			}
		}
	}

	defaultChannels, err := s.channels.FindDefaultChannels(ctx)
	if err == nil && len(defaultChannels) > 0 {
		return defaultChannels
	}

	return channels
}
