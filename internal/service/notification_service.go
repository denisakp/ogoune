package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/dto"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/notifier"
)

// wrapReason wraps a sentinel error with the reason a check gave.
const wrapReason = "%w: %v"

// NotificationService provides business logic for notification operations.
type NotificationService struct {
	resources port.ResourceRepository
	channels  port.NotificationChannelRepository
	events    port.NotificationRepository
	// notifierOpts tune the notifiers built for test sends (an endpoint override in tests).
	notifierOpts []notifier.Option
}

// SetNotifierOptions adds raw notifier options for test sends; used by tests.
func (s *NotificationService) SetNotifierOptions(opts ...notifier.Option) {
	s.notifierOpts = append(s.notifierOpts, opts...)
}

// NewNotificationService creates a new NotificationService.
func NewNotificationService(
	resources port.ResourceRepository,
	channels port.NotificationChannelRepository,
) *NotificationService {
	return &NotificationService{
		resources: resources,
		channels:  channels,
	}
}

// SetEventsRepo wires the optional notification events repository used
// for the /notifications/stats counters. Kept as an optional setter so
// existing callers don't need to be updated.
func (s *NotificationService) SetEventsRepo(events port.NotificationRepository) {
	s.events = events
}

// NotificationStats aggregates the counts surfaced in the admin dashboard
// notification header.
type NotificationStats struct {
	Sent30d   int `json:"sent_30d"`
	Pending   int `json:"pending"`
	Failed24h int `json:"failed_24h"`
}

// Stats returns aggregated counters over the most recent notification
// events. Uses a generous client-side cap (1000 events) — enough for any
// reasonable single-instance deployment.
func (s *NotificationService) Stats(ctx context.Context) (*NotificationStats, error) {
	out := &NotificationStats{}
	if s.events == nil {
		return out, nil
	}
	events, err := s.events.List(ctx, 1000, 0)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	cutoff30d := now.Add(-30 * 24 * time.Hour)
	cutoff24h := now.Add(-24 * time.Hour)
	for _, e := range events {
		switch e.Status {
		case domain.NotificationEventStatusSent, domain.NotificationEventStatusDelivered:
			ts := e.CreatedAt
			if e.ProcessedAt != nil {
				ts = *e.ProcessedAt
			}
			if ts.After(cutoff30d) {
				out.Sent30d++
			}
		case domain.NotificationEventStatusPending:
			out.Pending++
		case domain.NotificationEventStatusFailed:
			ts := e.CreatedAt
			if e.ProcessedAt != nil {
				ts = *e.ProcessedAt
			}
			if ts.After(cutoff24h) {
				out.Failed24h++
			}
		}
	}
	return out, nil
}

// CreateNotificationChannel creates a new notification channel
func (s *NotificationService) CreateNotificationChannel(ctx context.Context, payload *dto.CreateNotificationChannelPayload) (*domain.NotificationChannel, error) {
	// Validate channel type
	if !payload.Type.IsValid() {
		return nil, fmt.Errorf("%w: invalid channel type: %s", ErrValidationFailed, payload.Type)
	}

	// Validate config based on type
	if err := s.validateChannelConfig(payload.Type, payload.Config); err != nil {
		return nil, fmt.Errorf(wrapReason, ErrValidationFailed, err)
	}

	// Create domain model
	channel := &domain.NotificationChannel{
		Name:             payload.Name,
		Type:             payload.Type,
		Config:           payload.Config,
		EnabledByDefault: payload.EnabledByDefault,
	}

	// Persist to database
	if err := s.channels.Create(ctx, channel); err != nil {
		return nil, fmt.Errorf("failed to create notification channel: %w", err)
	}

	return channel, nil
}

// GetNotificationChannel retrieves a notification channel by ID
func (s *NotificationService) GetNotificationChannel(ctx context.Context, id string) (*domain.NotificationChannel, error) {
	channel, err := s.channels.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: notification channel not found", ErrResourceNotFound)
		}
		return nil, err
	}
	return channel, nil
}

// ListNotificationChannels retrieves all notification channels with pagination
func (s *NotificationService) ListNotificationChannels(ctx context.Context, limit, offset int) ([]*domain.NotificationChannel, error) {
	return s.channels.List(ctx, limit, offset)
}

// UpdateNotificationChannel updates an existing notification channel
func (s *NotificationService) UpdateNotificationChannel(ctx context.Context, id string, payload *dto.UpdateNotificationChannelPayload) (*domain.NotificationChannel, error) {
	// Fetch existing channel
	channel, err := s.channels.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: notification channel not found", ErrResourceNotFound)
		}
		return nil, err
	}

	// Update fields if provided
	if payload.Name != nil {
		channel.Name = *payload.Name
	}

	if payload.Type != nil {
		if !payload.Type.IsValid() {
			return nil, fmt.Errorf("%w: invalid channel type: %s", ErrValidationFailed, *payload.Type)
		}
		channel.Type = *payload.Type
	}

	if payload.Config != nil {
		// Validate config based on type
		if err := s.validateChannelConfig(channel.Type, payload.Config); err != nil {
			return nil, fmt.Errorf(wrapReason, ErrValidationFailed, err)
		}
		channel.Config = payload.Config
	}

	if payload.EnabledByDefault != nil {
		channel.EnabledByDefault = *payload.EnabledByDefault
	}

	// Persist updates
	if err := s.channels.Update(ctx, channel); err != nil {
		return nil, fmt.Errorf("failed to update notification channel: %w", err)
	}

	return channel, nil
}

// DeleteNotificationChannel deletes a notification channel
func (s *NotificationService) DeleteNotificationChannel(ctx context.Context, id string) error {
	// Verify channel exists
	_, err := s.channels.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: notification channel not found", ErrResourceNotFound)
		}
		return err
	}

	// Delete channel
	if err := s.channels.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete notification channel: %w", err)
	}

	return nil
}

// TestNotificationChannel sends a test notification using the specified channel
func (s *NotificationService) TestNotificationChannel(ctx context.Context, id string) error {
	// Fetch channel
	channel, err := s.channels.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: notification channel not found", ErrResourceNotFound)
		}
		return err
	}

	// A disabled channel is never sent to, tests included (spec 095).
	if channel.IsDisabled() {
		return ErrChannelDisabled
	}

	// Slack and webhook channels are tested by posting a plain operator message; PagerDuty by opening and closing a labelled alert.
	if sendsGenericTest(channel.Type) {
		return s.sendGenericTest(ctx, channel.Type, channel.Config)
	}

	if channel.Type != domain.NotificationChannelTypeSMTP {
		return fmt.Errorf("testing a %s channel is not supported", channel.Type)
	}

	// Parse SMTP config
	var smtpConfig dto.SMTPConfig
	if err := json.Unmarshal(channel.Config, &smtpConfig); err != nil {
		return fmt.Errorf("invalid SMTP configuration: %w", err)
	}

	// Create test resource for notification
	testResource := domain.Resource{
		Base: domain.Base{
			ID: "test-resource-id",
		},
		Name:   "Test Resource",
		Type:   domain.ResourceHTTP,
		Target: "https://example.com",
		Status: domain.StatusUp,
	}

	// Create SMTP notifier with channel config
	smtpNotifier := notifier.NewSMTPNotifier(
		smtpConfig.Recipients[0], // Use first recipient for test
		smtpConfig.Sender,
		smtpConfig.Host,
		fmt.Sprintf("%d", smtpConfig.Port),
		smtpConfig.Username,
		smtpConfig.Password,
	)

	// Send test notification
	if err := smtpNotifier.SendTestNotification(ctx, testResource); err != nil {
		return fmt.Errorf("failed to send test notification: %w", err)
	}

	return nil
}

// EnableChannel switches a disabled channel back on (spec 095). It is refused
// while the configuration would not be accepted on save -- for a channel an
// erasure emptied, until it has a recipient again. Enabling an enabled channel
// changes nothing.
func (s *NotificationService) EnableChannel(ctx context.Context, id string) (*domain.NotificationChannel, error) {
	channel, err := s.channels.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: notification channel not found", ErrResourceNotFound)
		}
		return nil, err
	}
	if !channel.IsDisabled() {
		return channel, nil
	}
	if err := ValidateChannelConfig(channel.Type, channel.Config); err != nil {
		return nil, fmt.Errorf(wrapReason, ErrChannelNeedsRecipient, err)
	}
	if err := s.channels.Enable(ctx, id); err != nil {
		return nil, fmt.Errorf("failed to enable notification channel: %w", err)
	}
	channel.DisabledAt = nil
	channel.DisabledReason = ""
	return channel, nil
}

// validateChannelConfig validates the configuration JSON for a given channel type
func (s *NotificationService) validateChannelConfig(channelType domain.NotificationChannelType, configJSON json.RawMessage) error {
	return ValidateChannelConfig(channelType, configJSON)
}

// ValidateChannelConfig is the rule a channel configuration must pass to be
// saved -- and, for spec 095, to be enabled: a channel an erasure leaves
// failing it is disabled.
func ValidateChannelConfig(channelType domain.NotificationChannelType, configJSON json.RawMessage) error {
	switch channelType {
	case domain.NotificationChannelTypeSMTP:
		return validateSMTPConfig(configJSON)
	case domain.NotificationChannelTypeSlack:
		return validateSlackConfig(configJSON)
	case domain.NotificationChannelTypeWebhook:
		return validateWebhookConfig(configJSON)
	case domain.NotificationChannelTypePagerDuty:
		return validatePagerDutyConfig(configJSON)
	default:
		return fmt.Errorf("unsupported channel type: %s", channelType)
	}
}

func validateSMTPConfig(configJSON json.RawMessage) error {
	var config dto.SMTPConfig
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return fmt.Errorf("invalid SMTP config format: %w", err)
	}
	switch {
	case config.Host == "":
		return errors.New("SMTP host is required")
	case config.Port == 0:
		return errors.New("SMTP port is required")
	case config.Sender == "":
		return errors.New("SMTP sender is required")
	case len(config.Recipients) == 0:
		return errors.New("at least one recipient is required")
	}
	return nil
}

func validateSlackConfig(configJSON json.RawMessage) error {
	var config dto.SlackConfig
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return fmt.Errorf("invalid Slack config format: %w", err)
	}
	if config.WebhookURL == "" {
		return errors.New("slack webhook URL is required")
	}
	if err := requireHTTPURL(config.WebhookURL); err != nil {
		return fmt.Errorf("slack webhook URL: %w", err)
	}
	return nil
}

// validatePagerDutyConfig delegates to the notifier's validator so the rules
// exist in exactly one place.
func validatePagerDutyConfig(configJSON json.RawMessage) error {
	var config notifier.PagerDutyConfig
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return fmt.Errorf("invalid PagerDuty config format: %w", err)
	}
	return notifier.ValidatePagerDutyConfig(config)
}

func validateWebhookConfig(configJSON json.RawMessage) error {
	var config dto.WebhookConfig
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return fmt.Errorf("invalid webhook config format: %w", err)
	}
	if config.URL == "" {
		return errors.New("webhook URL is required")
	}
	if err := requireHTTPURL(config.URL); err != nil {
		return fmt.Errorf("webhook URL: %w", err)
	}
	return nil
}

// requireHTTPURL accepts only an absolute http(s) URL with a host, so a typo or
// a file:// value is refused at save time instead of failing at 3 a.m.
func requireHTTPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New("must be an absolute http(s) URL")
	}
	return nil
}

// sendsGenericTest reports whether the type is tested through the shared
// notifier path (a plain operator message) rather than SMTP's own test mail.
func sendsGenericTest(t domain.NotificationChannelType) bool {
	return t == domain.NotificationChannelTypeSlack || t == domain.NotificationChannelTypeWebhook ||
		t == domain.NotificationChannelTypePagerDuty
}

// sendGenericTest delivers a clearly labelled test message through the same
// notifier the channel uses for real alerts.
func (s *NotificationService) sendGenericTest(ctx context.Context, t domain.NotificationChannelType, configJSON []byte) error {
	n, err := notifier.NewFromChannel(string(t), configJSON, s.notifierOpts...)
	if err != nil {
		return fmt.Errorf("invalid %s configuration: %w", t, err)
	}
	// PagerDuty ignores the plain operator message below on purpose (it must
	// never page for anything but an incident), so it has its own test: open a
	// labelled alert, then close it.
	if pd, ok := n.(*notifier.PagerDutyNotifier); ok {
		if err := pd.SendTest(ctx); err != nil {
			return fmt.Errorf("failed to send test notification: %w", err)
		}
		return nil
	}
	if err := n.Send(ctx, notifier.NotificationPayload{Operator: &notifier.OperatorNotification{
		Title: "Ogoune test notification",
		Body:  "This channel is configured correctly. Nothing is wrong.",
	}}); err != nil {
		return fmt.Errorf("failed to send test notification: %w", err)
	}
	return nil
}

// ValidateAndTestChannelConfig validates and tests channel configuration without requiring it to be saved.
// This is useful for testing config before creating a channel.
func (s *NotificationService) ValidateAndTestChannelConfig(ctx context.Context, channelType domain.NotificationChannelType, configJSON json.RawMessage) error {
	// Validate config first
	if err := s.validateChannelConfig(channelType, configJSON); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	if sendsGenericTest(channelType) {
		return s.sendGenericTest(ctx, channelType, configJSON)
	}

	if channelType != domain.NotificationChannelTypeSMTP {
		return nil
	}

	// Parse SMTP config
	var smtpConfig dto.SMTPConfig
	if err := json.Unmarshal(configJSON, &smtpConfig); err != nil {
		return fmt.Errorf("invalid SMTP configuration: %w", err)
	}

	// Create test resource for notification
	testResource := domain.Resource{
		Base: domain.Base{
			ID: "test-resource-id",
		},
		Name:   "Test Resource",
		Type:   domain.ResourceHTTP,
		Target: "https://example.com",
		Status: domain.StatusUp,
	}

	// Create SMTP notifier with channel config
	smtpNotifier := notifier.NewSMTPNotifier(
		smtpConfig.Recipients[0], // Use first recipient for test
		smtpConfig.Sender,
		smtpConfig.Host,
		fmt.Sprintf("%d", smtpConfig.Port),
		smtpConfig.Username,
		smtpConfig.Password,
	)

	// Send test notification
	if err := smtpNotifier.SendTestNotification(ctx, testResource); err != nil {
		return fmt.Errorf("failed to send test notification: %w", err)
	}

	return nil
}
