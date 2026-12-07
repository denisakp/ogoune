package notifier

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func slackServer(t *testing.T, status int, reply string) (*httptest.Server, *map[string]string) {
	t.Helper()
	got := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		raw, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(raw, &got))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func downIncident() *domain.Incident {
	return &domain.Incident{
		ResourceID: "res-1",
		Resource:   domain.Resource{Name: "API prod", Target: "https://api.example.com"},
		Cause:      "connection refused",
		StartedAt:  time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
	}
}

func TestSlackNotifier_IncidentDown(t *testing.T) {
	srv, got := slackServer(t, 200, "ok")
	n := NewSlackNotifier(srv.URL, "", "")

	require.NoError(t, n.Send(context.Background(), NotificationPayload{Incident: downIncident()}))

	text := (*got)["text"]
	assert.Contains(t, text, "*API prod* is DOWN")
	assert.Contains(t, text, "connection refused")
	assert.Contains(t, text, "https://api.example.com")
	assert.NotContains(t, *got, "channel", "channel and username are omitted when unset")
	assert.NotContains(t, *got, "username")
}

func TestSlackNotifier_IncidentResolvedShowsDuration(t *testing.T) {
	srv, got := slackServer(t, 200, "ok")
	inc := downIncident()
	resolved := inc.StartedAt.Add(90 * time.Second)
	inc.ResolvedAt = &resolved

	require.NoError(t, NewSlackNotifier(srv.URL, "", "").Send(context.Background(), NotificationPayload{Incident: inc}))

	assert.Contains(t, (*got)["text"], "*API prod* is back UP")
	assert.Contains(t, (*got)["text"], "Down for 1m30s")
}

func TestSlackNotifier_SendsChannelAndUsernameWhenSet(t *testing.T) {
	srv, got := slackServer(t, 200, "ok")
	require.NoError(t, NewSlackNotifier(srv.URL, "#oncall", "Ogoune").Send(context.Background(), NotificationPayload{Incident: downIncident()}))
	assert.Equal(t, "#oncall", (*got)["channel"])
	assert.Equal(t, "Ogoune", (*got)["username"])
}

func TestSlackNotifier_EscapesMrkdwnControlCharacters(t *testing.T) {
	srv, got := slackServer(t, 200, "ok")
	inc := downIncident()
	inc.Resource.Name = "<!channel> a&b"

	require.NoError(t, NewSlackNotifier(srv.URL, "", "").Send(context.Background(), NotificationPayload{Incident: inc}))

	assert.NotContains(t, (*got)["text"], "<!channel>", "a monitor name must not be able to ping the channel")
	assert.Contains(t, (*got)["text"], "&lt;!channel&gt; a&amp;b")
}

func TestSlackNotifier_OtherPayloadKinds(t *testing.T) {
	res := domain.Resource{Name: "DB", Target: "10.0.0.1:5432"}
	cases := map[string]NotificationPayload{
		"reminder": {Reminder: &ReminderNotification{Resource: res, ElapsedMinutes: 30}},
		"flapping": {Flapping: &FlappingNotification{Resource: res, TransitionCount: 6, WindowSeconds: 300}},
		"expiry":   {Expiry: &ExpiryNotification{Resource: res, ExpiryType: "ssl", DaysRemaining: 7, ExpiresAt: time.Now()}},
		"operator": {Operator: &OperatorNotification{Title: "Agent down", Body: "host-1", Items: []string{"a", "b"}}},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			srv, got := slackServer(t, 200, "ok")
			require.NoError(t, NewSlackNotifier(srv.URL, "", "").Send(context.Background(), p))
			assert.NotEmpty(t, (*got)["text"])
		})
	}
}

func TestSlackNotifier_NonSuccessIsAnErrorWithoutLeakingTheURL(t *testing.T) {
	srv, _ := slackServer(t, 404, "no_service")
	err := NewSlackNotifier(srv.URL, "", "").Send(context.Background(), NotificationPayload{Incident: downIncident()})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "404")
	assert.Contains(t, err.Error(), "no_service")
	assert.NotContains(t, err.Error(), srv.URL, "the webhook URL is a secret")
}

func TestSlackNotifier_EmptyURLAndUnrenderablePayload(t *testing.T) {
	require.Error(t, NewSlackNotifier("", "", "").Send(context.Background(), NotificationPayload{Incident: downIncident()}))
	srv, _ := slackServer(t, 200, "ok")
	require.Error(t, NewSlackNotifier(srv.URL, "", "").Send(context.Background(), NotificationPayload{}))
}

func TestNewSlackNotifierFromConfig(t *testing.T) {
	n, err := NewSlackNotifierFromConfig(`{"webhook_url":"https://hooks.slack.com/x","channel":"#a","display_name":"Ogoune"}`)
	require.NoError(t, err)
	assert.Equal(t, "Ogoune", n.username, "the web form sends display_name")

	n, err = NewSlackNotifierFromConfig(`{"webhook_url":"https://hooks.slack.com/x","username":"API"}`)
	require.NoError(t, err)
	assert.Equal(t, "API", n.username)

	_, err = NewSlackNotifierFromConfig(`{"channel":"#a"}`)
	require.Error(t, err)
}

// TestNewFromChannel_EverySavableTypeHasANotifier is the guard for the bug this
// factory fixes: a type accepted at save time with no notifier behind it, so
// alerts silently never went out.
func TestNewFromChannel_EverySavableTypeHasANotifier(t *testing.T) {
	valid := map[domain.NotificationChannelType]string{
		domain.NotificationChannelTypeSMTP:    `{"recipient":"a@b.c","sender":"s@b.c","host":"h","port":"25","user":"u","password":"p"}`,
		domain.NotificationChannelTypeSlack:   `{"webhook_url":"https://hooks.slack.com/x"}`,
		domain.NotificationChannelTypeWebhook: `{"url":"https://example.com/hook"}`,
	}
	// SMS is accepted by the API but has no notifier yet. Listed here on purpose:
	// removing it from this map when it gets one is the point of the test.
	knownWithoutNotifier := map[domain.NotificationChannelType]bool{domain.NotificationChannelTypeSMS: true}

	for _, typ := range domain.NotificationChannelTypes() {
		t.Run(string(typ), func(t *testing.T) {
			cfg, ok := valid[typ]
			if knownWithoutNotifier[typ] {
				_, err := NewFromChannel(string(typ), []byte(`{}`))
				require.Error(t, err)
				assert.True(t, strings.Contains(err.Error(), "unknown notification channel type"))
				return
			}
			require.True(t, ok, "add a minimal valid config for the new type %q", typ)
			n, err := NewFromChannel(string(typ), []byte(cfg))
			require.NoError(t, err)
			assert.NotNil(t, n)
		})
	}

	_, err := NewFromChannel("carrier-pigeon", []byte(`{}`))
	assert.ErrorContains(t, err, "unknown notification channel type")
}
