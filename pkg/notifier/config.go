package notifier

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type stringOrNumber string

func (s *stringOrNumber) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*s = ""
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		*s = stringOrNumber(asString)
		return nil
	}

	var asInt int
	if err := json.Unmarshal(data, &asInt); err == nil {
		*s = stringOrNumber(strconv.Itoa(asInt))
		return nil
	}

	var asFloat float64
	if err := json.Unmarshal(data, &asFloat); err == nil {
		*s = stringOrNumber(strconv.FormatInt(int64(asFloat), 10))
		return nil
	}

	return fmt.Errorf("expected string or number")
}

// SMTPConfig represents the JSON configuration for an SMTP notification channel.
type SMTPConfig struct {
	Recipient  string         `json:"recipient"`
	Recipients []string       `json:"recipients,omitempty"`
	Sender     string         `json:"sender"`
	Host       string         `json:"host"`
	Port       stringOrNumber `json:"port"`
	User       string         `json:"user"`
	Username   string         `json:"username"`
	Password   string         `json:"password"`
}

// NewSMTPNotifierFromConfig deserializes a JSON config string and creates an SMTP notifier.
func NewSMTPNotifierFromConfig(configJSON string) (*SMTPNotifier, error) {
	var cfg SMTPConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal SMTP config: %w", err)
	}

	recipient := cfg.Recipient
	if recipient == "" && len(cfg.Recipients) > 0 {
		recipient = cfg.Recipients[0]
	}

	user := cfg.User
	if user == "" {
		user = cfg.Username
	}

	port := string(cfg.Port)

	// Validate required fields
	if recipient == "" {
		return nil, fmt.Errorf("SMTP config missing recipient")
	}
	if cfg.Sender == "" {
		return nil, fmt.Errorf("SMTP config missing sender")
	}
	if cfg.Host == "" {
		return nil, fmt.Errorf("SMTP config missing host")
	}
	if port == "" {
		return nil, fmt.Errorf("SMTP config missing port")
	}
	if user == "" {
		return nil, fmt.Errorf("SMTP config missing user")
	}
	if cfg.Password == "" {
		return nil, fmt.Errorf("SMTP config missing password")
	}

	return NewSMTPNotifier(recipient, cfg.Sender, cfg.Host, port, user, cfg.Password), nil
}

// WebhookConfig represents the JSON configuration for a Webhook notification channel.
type WebhookConfig struct {
	URL    string `json:"url"`
	Secret string `json:"secret,omitempty"`
}

// NewWebhookNotifierFromConfig deserializes a JSON config string and creates a webhook notifier.
func NewWebhookNotifierFromConfig(configJSON string) (*WebHookNotifier, error) {
	var cfg WebhookConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal webhook config: %w", err)
	}

	// Validate required fields
	if cfg.URL == "" {
		return nil, fmt.Errorf("webhook config missing URL")
	}

	var secret *string
	if cfg.Secret != "" {
		secret = &cfg.Secret
	}

	return NewWebHookNotifier(cfg.URL, secret), nil
}

// SlackConfig represents the JSON configuration for a Slack notification channel.
// The web form sends display_name, the API DTO documents username; both are read.
type SlackConfig struct {
	WebhookURL  string `json:"webhook_url"`
	Channel     string `json:"channel,omitempty"`
	Username    string `json:"username,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
}

// NewSlackNotifierFromConfig deserializes a JSON config string and creates a Slack notifier.
func NewSlackNotifierFromConfig(configJSON string) (*SlackNotifier, error) {
	var cfg SlackConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Slack config: %w", err)
	}
	if cfg.WebhookURL == "" {
		return nil, fmt.Errorf("slack config missing webhook_url")
	}
	username := cfg.Username
	if username == "" {
		username = cfg.DisplayName
	}
	return NewSlackNotifier(cfg.WebhookURL, cfg.Channel, username), nil
}

// PagerDutyConfig represents the JSON configuration for a PagerDuty channel.
type PagerDutyConfig struct {
	RoutingKey string `json:"routing_key"`
	Region     string `json:"region,omitempty"`
	Severity   string `json:"severity,omitempty"`
}

// PagerDuty service regions and the event severities the Events API accepts.
const (
	pagerDutyRegionUS = "us"
	pagerDutyRegionEU = "eu"
)

var pagerDutySeverities = []string{"critical", "error", "warning", "info"}

// normalizePagerDutyConfig trims and lower-cases the free-form fields and
// applies the defaults (region us, severity critical).
func normalizePagerDutyConfig(cfg PagerDutyConfig) PagerDutyConfig {
	cfg.RoutingKey = strings.TrimSpace(cfg.RoutingKey)
	cfg.Region = strings.ToLower(strings.TrimSpace(cfg.Region))
	cfg.Severity = strings.ToLower(strings.TrimSpace(cfg.Severity))
	if cfg.Region == "" {
		cfg.Region = pagerDutyRegionUS
	}
	if cfg.Severity == "" {
		cfg.Severity = "critical"
	}
	return cfg
}

// ValidatePagerDutyConfig is the one place the PagerDuty channel rules live;
// the notifier constructor and the service-level save validation both call it.
// No format is enforced on the key: PagerDuty's own answer at test time is what
// tells an operator the key is wrong.
func ValidatePagerDutyConfig(cfg PagerDutyConfig) error {
	cfg = normalizePagerDutyConfig(cfg)
	if cfg.RoutingKey == "" {
		return fmt.Errorf("PagerDuty routing key is required")
	}
	if cfg.Region != pagerDutyRegionUS && cfg.Region != pagerDutyRegionEU {
		return fmt.Errorf("PagerDuty region must be %q or %q", pagerDutyRegionUS, pagerDutyRegionEU)
	}
	for _, s := range pagerDutySeverities {
		if cfg.Severity == s {
			return nil
		}
	}
	return fmt.Errorf("PagerDuty severity must be one of %s", strings.Join(pagerDutySeverities, ", "))
}

// NewPagerDutyNotifierFromConfig deserializes a JSON config string and creates a PagerDuty notifier.
func NewPagerDutyNotifierFromConfig(configJSON string, opts ...Option) (*PagerDutyNotifier, error) {
	var cfg PagerDutyConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal PagerDuty config: %w", err)
	}
	if err := ValidatePagerDutyConfig(cfg); err != nil {
		return nil, err
	}
	cfg = normalizePagerDutyConfig(cfg)

	var o factoryOptions
	for _, opt := range opts {
		opt(&o)
	}
	n := NewPagerDutyNotifier(cfg.RoutingKey, cfg.Region, cfg.Severity, o.publicBaseURL)
	n.endpoint = o.endpoint
	return n, nil
}
