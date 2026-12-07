package notifier

import "fmt"

// Option tunes how NewFromChannel builds a notifier.
type Option func(*factoryOptions)

type factoryOptions struct {
	publicBaseURL string
	endpoint      string
}

// WithEndpoint points a PagerDuty notifier at another Events API address. It
// exists for integration tests against a local server; nothing in production
// sets it.
func WithEndpoint(u string) Option {
	return func(o *factoryOptions) { o.endpoint = u }
}

// WithPublicBaseURL gives notifiers that can link back to Ogoune (PagerDuty)
// the instance's public address. Without it, or with a localhost address that
// is useless to a responder, they send no link.
func WithPublicBaseURL(u string) Option {
	return func(o *factoryOptions) { o.publicBaseURL = u }
}

// NewFromChannel builds the Notifier for a stored notification channel. It is
// the single place that maps a channel type to its implementation: every
// dispatch path (incident alerts, startup retry, component and expiry alerts,
// channel tests) goes through it, so a type accepted at save time cannot be
// left without a notifier in one of them.
func NewFromChannel(channelType string, configJSON []byte, opts ...Option) (Notifier, error) {
	switch channelType {
	case "smtp":
		n, err := NewSMTPNotifierFromConfig(string(configJSON))
		if err != nil {
			return nil, fmt.Errorf("failed to build SMTP notifier: %w", err)
		}
		return n, nil
	case "webhook":
		n, err := NewWebhookNotifierFromConfig(string(configJSON))
		if err != nil {
			return nil, fmt.Errorf("failed to build webhook notifier: %w", err)
		}
		return n, nil
	case "slack":
		n, err := NewSlackNotifierFromConfig(string(configJSON))
		if err != nil {
			return nil, fmt.Errorf("failed to build Slack notifier: %w", err)
		}
		return n, nil
	case "pagerduty":
		n, err := NewPagerDutyNotifierFromConfig(string(configJSON), opts...)
		if err != nil {
			return nil, fmt.Errorf("failed to build PagerDuty notifier: %w", err)
		}
		return n, nil
	default:
		return nil, fmt.Errorf("unknown notification channel type: %s", channelType)
	}
}
