package notifier

import "fmt"

// NewFromChannel builds the Notifier for a stored notification channel. It is
// the single place that maps a channel type to its implementation: every
// dispatch path (incident alerts, startup retry, component and expiry alerts,
// channel tests) goes through it, so a type accepted at save time cannot be
// left without a notifier in one of them.
func NewFromChannel(channelType string, configJSON []byte) (Notifier, error) {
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
	default:
		return nil, fmt.Errorf("unknown notification channel type: %s", channelType)
	}
}
