package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/denisakp/ogoune/internal/domain"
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
