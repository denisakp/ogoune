package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/pkg/notifier"
)

// minLocationOffline is the shortest silence that makes a probe offline.
const minLocationOffline = 60 * time.Second

// LocationLivenessService tells the operator, once per transition, when a probe
// stops reporting and when it comes back, and once when a probe can no longer
// run a monitor's check type (spec 099, FR-009, FR-004a). It never opens an
// incident: a location outage alone is not a monitor failure.
type LocationLivenessService struct {
	locs      port.LocationRepository
	resources locationResources
	feed      feedEmitter
	channels  port.NotificationChannelRepository
	external  bool
	now       func() time.Time
	wg        sync.WaitGroup
}

func NewLocationLivenessService(locs port.LocationRepository, resources locationResources, feed feedEmitter) *LocationLivenessService {
	return &LocationLivenessService{locs: locs, resources: resources, feed: feed, now: func() time.Time { return time.Now().UTC() }}
}

// WithExternalDelivery also sends offline and recovery notices to the oldest
// SMTP channel, like host liveness (AGENT_DOWN_EXTERNAL_DELIVERY). Off by
// default: the in-app feed is always written.
func (s *LocationLivenessService) WithExternalDelivery(channels port.NotificationChannelRepository, enabled bool) *LocationLivenessService {
	s.channels, s.external = channels, enabled
	return s
}

// SetNow overrides the clock. Tests only.
func (s *LocationLivenessService) SetNow(fn func() time.Time) { s.now = fn }

// offlineAfter is how long a location may stay silent: twice the longest check
// interval of the monitors it serves, never less than a minute (SC-003).
func (s *LocationLivenessService) offlineAfter(ctx context.Context, locationID string) time.Duration {
	window := minLocationOffline
	ids, err := s.locs.ListResourcesForLocation(ctx, locationID)
	if err != nil {
		return window
	}
	for _, id := range ids {
		r, err := s.resources.FindByID(ctx, id)
		if err != nil {
			continue
		}
		if d := 2 * time.Duration(r.Interval) * time.Second; d > window {
			window = d
		}
	}
	return window
}

// locationRetention is how long rounds, their per-location results and spent
// probe requests are kept. Monitors with a single location write none.
const locationRetention = 30 * 24 * time.Hour

// Purge deletes round history and expired requests past retention.
func (s *LocationLivenessService) Purge(ctx context.Context) error {
	now := s.now()
	if err := s.locs.DeleteRoundsBefore(ctx, now.Add(-locationRetention)); err != nil {
		return err
	}
	return s.locs.DeleteExpiredRequests(ctx, now.Add(-24*time.Hour))
}

// Detect runs one scan.
func (s *LocationLivenessService) Detect(ctx context.Context) error {
	locs, err := s.locs.List(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	for _, l := range locs {
		if !l.IsActive || l.State == domain.LocationStateNever || l.LastSeenAt == nil {
			continue
		}
		stale := now.Sub(*l.LastSeenAt) > s.offlineAfter(ctx, l.ID)
		switch {
		case stale && l.State == domain.LocationStateOnline:
			since := *l.LastSeenAt
			_ = s.locs.UpdateLiveness(ctx, l.ID, domain.LocationStateOffline, &since, false)
			s.emit(ctx, l, domain.NotificationSeverityError, fmt.Sprintf("Location %s is offline", l.Name),
				"It stopped reporting. Monitors keep running from their other locations; its silence is not counted as a failure.", &since)
			_ = s.locs.UpdateLiveness(ctx, l.ID, domain.LocationStateOffline, &since, true)
		case stale && l.State == domain.LocationStateOffline && !l.Alerted:
			s.emit(ctx, l, domain.NotificationSeverityError, fmt.Sprintf("Location %s is offline", l.Name),
				"It stopped reporting. Monitors keep running from their other locations; its silence is not counted as a failure.", l.OfflineSince)
			_ = s.locs.UpdateLiveness(ctx, l.ID, domain.LocationStateOffline, l.OfflineSince, true)
		case !stale && l.State == domain.LocationStateOnline && l.Alerted:
			s.emit(ctx, l, domain.NotificationSeveritySuccess, fmt.Sprintf("Location %s is back online", l.Name), "It resumed reporting.", nil)
			_ = s.locs.UpdateLiveness(ctx, l.ID, domain.LocationStateOnline, nil, false)
		}
	}
	return nil
}

// OnUnsupported tells the operator, once per assignment, that a probe stopped
// declaring a monitor's check type.
func (s *LocationLivenessService) OnUnsupported(ctx context.Context, resource *domain.Resource, loc *domain.Location) {
	as, err := s.locs.ListAssignments(ctx, resource.ID)
	if err != nil {
		return
	}
	for _, a := range as {
		if a.LocationID != loc.ID || a.UnsupportedAlerted {
			continue
		}
		if err := s.locs.MarkUnsupportedAlerted(ctx, resource.ID, loc.ID); err != nil {
			return
		}
		s.emit(ctx, loc, domain.NotificationSeverityWarning,
			fmt.Sprintf("Location %s can no longer run %s checks for %s", loc.Name, resource.Type, resource.Name),
			"It is treated as silent for this monitor until it declares the capability again.", nil)
	}
}

func (s *LocationLivenessService) emit(ctx context.Context, l *domain.Location, severity, title, body string, since *time.Time) {
	link := "/settings/locations"
	payload := map[string]any{"location_id": l.ID}
	if since != nil {
		payload["offline_since"] = since.UTC().Format(time.RFC3339)
	}
	raw, _ := json.Marshal(payload)
	desc := body
	if err := s.feed.Emit(ctx, domain.EmittedNotification{
		Category: domain.NotificationCategoryLocation, Severity: severity, Title: title,
		Description: &desc, DeepLink: &link, Payload: raw, OccurredAt: s.now(),
	}); err != nil {
		slog.Error("location liveness: feed emit failed", "location_id", l.ID, "error", err)
	}
	if !s.external || s.channels == nil {
		return
	}
	if err := deliverOperatorSMTP(ctx, s.channels, notifier.OperatorNotification{Title: title, Body: body}); err != nil && !errors.Is(err, ErrNoSMTPChannel) {
		slog.Error("location liveness: smtp delivery failed", "location_id", l.ID, "error", err)
	}
}

// Start runs Detect on an interval until ctx is cancelled.
func (s *LocationLivenessService) Start(ctx context.Context, interval time.Duration) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.wg.Go(func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		purge := time.NewTicker(24 * time.Hour)
		defer purge.Stop()
		if err := s.Purge(ctx); err != nil { // startup catch-up
			slog.Error("location retention purge error", "error", err)
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-purge.C:
				if err := s.Purge(ctx); err != nil {
					slog.Error("location retention purge error", "error", err)
				}
			case <-t.C:
				if err := s.Detect(ctx); err != nil {
					slog.Error("location liveness scan error", "error", err)
				}
			}
		}
	})
	slog.Info("location liveness scanner started", "interval", interval)
	return nil
}

// Wait blocks until the scanner goroutine exits (tests).
func (s *LocationLivenessService) Wait() { s.wg.Wait() }
