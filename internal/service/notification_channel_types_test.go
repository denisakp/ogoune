package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/pkg/notifier"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateChannelConfig_WebhookAndSlack(t *testing.T) {
	cases := []struct {
		name    string
		typ     domain.NotificationChannelType
		cfg     string
		wantErr string
	}{
		{"webhook ok", domain.NotificationChannelTypeWebhook, `{"url":"https://example.com/h"}`, ""},
		{"webhook missing url", domain.NotificationChannelTypeWebhook, `{}`, "webhook URL is required"},
		{"webhook not http", domain.NotificationChannelTypeWebhook, `{"url":"file:///etc/passwd"}`, "absolute http(s) URL"},
		{"webhook no host", domain.NotificationChannelTypeWebhook, `{"url":"https://"}`, "absolute http(s) URL"},
		{"slack ok", domain.NotificationChannelTypeSlack, `{"webhook_url":"https://hooks.slack.com/services/T/B/X"}`, ""},
		{"slack missing url", domain.NotificationChannelTypeSlack, `{}`, "slack webhook URL is required"},
		{"slack not a url", domain.NotificationChannelTypeSlack, `{"webhook_url":"hooks.slack.com/x"}`, "absolute http(s) URL"},
		{"pagerduty ok, defaults applied", domain.NotificationChannelTypePagerDuty, `{"routing_key":"R0UT1NGKEY"}`, ""},
		{"pagerduty ok, eu and warning", domain.NotificationChannelTypePagerDuty, `{"routing_key":"k","region":"eu","severity":"warning"}`, ""},
		{"pagerduty region and severity are case-insensitive", domain.NotificationChannelTypePagerDuty, `{"routing_key":"k","region":"EU","severity":"Error"}`, ""},
		{"pagerduty missing key", domain.NotificationChannelTypePagerDuty, `{}`, "routing key is required"},
		{"pagerduty blank key", domain.NotificationChannelTypePagerDuty, `{"routing_key":"   "}`, "routing key is required"},
		{"pagerduty bad region", domain.NotificationChannelTypePagerDuty, `{"routing_key":"k","region":"asia"}`, "region must be"},
		{"pagerduty bad severity", domain.NotificationChannelTypePagerDuty, `{"routing_key":"k","severity":"urgent"}`, "severity must be one of"},
		{"pagerduty not json", domain.NotificationChannelTypePagerDuty, `nope`, "invalid PagerDuty config format"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateChannelConfig(c.typ, json.RawMessage(c.cfg))
			if c.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestChannelTypeIsValid_WebhookAccepted(t *testing.T) {
	assert.True(t, domain.NotificationChannelType("webhook").IsValid(), "the UI offers it and every dispatch path handles it")
	assert.True(t, domain.NotificationChannelType("pagerduty").IsValid())
	assert.False(t, domain.NotificationChannelType("carrier-pigeon").IsValid())
}

// A Slack/webhook channel's test button must really post, not just validate.
func TestValidateAndTestChannelConfig_SlackAndWebhookReallySend(t *testing.T) {
	for _, tc := range []struct {
		typ  domain.NotificationChannelType
		cfgF string
	}{
		{domain.NotificationChannelTypeSlack, `{"webhook_url":"%s"}`},
		{domain.NotificationChannelTypeWebhook, `{"url":"%s"}`},
	} {
		t.Run(string(tc.typ), func(t *testing.T) {
			var hits int
			var body []byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				body, _ = io.ReadAll(r.Body)
				w.WriteHeader(200)
			}))
			defer srv.Close()

			svc := &NotificationService{}
			cfg := json.RawMessage(fmt.Sprintf(tc.cfgF, srv.URL))
			require.NoError(t, svc.ValidateAndTestChannelConfig(context.Background(), tc.typ, cfg))
			assert.Equal(t, 1, hits)
			assert.Contains(t, string(body), "Ogoune test notification")
		})
	}
}

func TestValidateAndTestChannelConfig_SlackRefusalIsReported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte("no_service"))
	}))
	defer srv.Close()

	err := (&NotificationService{}).ValidateAndTestChannelConfig(context.Background(),
		domain.NotificationChannelTypeSlack, json.RawMessage(fmt.Sprintf(`{"webhook_url":"%s"}`, srv.URL)))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no_service")
}

// spec 096: the PagerDuty test button opens then closes a labelled alert. It is
// not the plain operator message Slack and webhook use, which PagerDuty ignores.
func TestValidateAndTestChannelConfig_PagerDutyOpensAndClosesATestAlert(t *testing.T) {
	var actions []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var ev map[string]any
		_ = json.Unmarshal(raw, &ev)
		actions = append(actions, fmt.Sprint(ev["event_action"]))
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	svc := &NotificationService{}
	svc.SetNotifierOptions(notifier.WithEndpoint(srv.URL))
	require.NoError(t, svc.ValidateAndTestChannelConfig(context.Background(),
		domain.NotificationChannelTypePagerDuty, json.RawMessage(`{"routing_key":"R0UT1NGKEY"}`)))
	assert.Equal(t, []string{"trigger", "resolve"}, actions)
}

func TestValidateAndTestChannelConfig_PagerDutyRefusalIsReportedWithItsReason(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"invalid event","message":"Event object is invalid","errors":["Routing key is invalid"]}`))
	}))
	defer srv.Close()

	svc := &NotificationService{}
	svc.SetNotifierOptions(notifier.WithEndpoint(srv.URL))
	err := svc.ValidateAndTestChannelConfig(context.Background(),
		domain.NotificationChannelTypePagerDuty, json.RawMessage(`{"routing_key":"WRONG"}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Routing key is invalid")
	assert.NotContains(t, err.Error(), "WRONG")
}

func TestTestNotificationChannel_PagerDutySendsButADisabledChannelDoesNot(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	repo := fake.NewNotificationChannelFake()
	require.NoError(t, repo.Create(context.Background(), &domain.NotificationChannel{
		Base: domain.Base{ID: "pd-on"}, Type: domain.NotificationChannelTypePagerDuty,
		Config: []byte(`{"routing_key":"R0UT1NGKEY"}`),
	}))
	now := time.Now()
	require.NoError(t, repo.Create(context.Background(), &domain.NotificationChannel{
		Base: domain.Base{ID: "pd-off"}, Type: domain.NotificationChannelTypePagerDuty,
		Config: []byte(`{"routing_key":"R0UT1NGKEY"}`), DisabledAt: &now,
	}))
	svc := NewNotificationService(nil, repo)
	svc.SetNotifierOptions(notifier.WithEndpoint(srv.URL))

	require.NoError(t, svc.TestNotificationChannel(context.Background(), "pd-on"))
	assert.Equal(t, 2, hits, "trigger then resolve")

	hits = 0
	assert.ErrorIs(t, svc.TestNotificationChannel(context.Background(), "pd-off"), ErrChannelDisabled)
	assert.Equal(t, 0, hits, "a disabled channel is never sent to, tests included")
}
