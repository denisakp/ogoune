package monitoring

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/pkg/notifier"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pdRecorder is a local PagerDuty: it records every event it accepts.
type pdRecorder struct {
	mu     sync.Mutex
	events []map[string]any
}

func newPDRecorder(t *testing.T) (*pdRecorder, string) {
	t.Helper()
	r := &pdRecorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, _ := io.ReadAll(req.Body)
		var ev map[string]any
		_ = json.Unmarshal(raw, &ev)
		r.mu.Lock()
		r.events = append(r.events, ev)
		r.mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	t.Cleanup(srv.Close)
	return r, srv.URL + "/v2/enqueue"
}

func (r *pdRecorder) all() []map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]map[string]any(nil), r.events...)
}

// pdFixture wires an incident service whose only channel is a PagerDuty one
// aimed at the local recorder.
func pdFixture(t *testing.T) (*IncidentService, *pdRecorder, *domain.Resource) {
	t.Helper()
	service, _, _, _, channelRepo, asynqClient := setupTestService()
	t.Cleanup(func() { asynqClient.Close() })
	rec, endpoint := newPDRecorder(t)
	service.WithPublicBaseURL("https://ogoune.example.com").WithNotifierOptions(notifier.WithEndpoint(endpoint))

	require.NoError(t, channelRepo.Create(context.Background(), &domain.NotificationChannel{
		Base:             domain.Base{ID: "ch-pd"},
		Name:             "PagerDuty",
		Type:             domain.NotificationChannelTypePagerDuty,
		EnabledByDefault: true,
		Config:           []byte(`{"routing_key":"R0UT1NGKEY","severity":"error"}`),
	}))
	return service, rec, downResource()
}

var down = domain.CheckResult{Status: "down", ResponseData: "connection refused"}

func TestIncident_PagerDuty_OpensOneAlertAndResolvesTheSameOne(t *testing.T) {
	service, rec, res := pdFixture(t)
	ctx := context.Background()

	require.NoError(t, service.CreateIncident(ctx, res, down))
	events := rec.all()
	require.Len(t, events, 1, "a confirmed down opens exactly one alert")
	assert.Equal(t, "trigger", events[0]["event_action"])
	key, _ := events[0]["dedup_key"].(string)
	require.NotEmpty(t, key)

	require.NoError(t, service.ResolveIncident(ctx, res, domain.CheckResult{Status: "up"}))
	events = rec.all()
	require.Len(t, events, 2, "recovery sends exactly one resolve")
	assert.Equal(t, "resolve", events[1]["event_action"], "the up dispatch carries a resolved incident (research R4)")
	assert.Equal(t, key, events[1]["dedup_key"], "the resolve closes the alert the trigger opened")
}

func TestIncident_PagerDuty_ASecondDownWhileOpenDoesNotOpenASecondAlert(t *testing.T) {
	service, rec, res := pdFixture(t)
	ctx := context.Background()

	require.NoError(t, service.CreateIncident(ctx, res, down))
	require.NoError(t, service.CreateIncident(ctx, res, down))

	assert.Len(t, rec.all(), 1, "the open incident is reused, so there is nothing new to page")
}

func TestIncident_PagerDuty_DownUpDownIsANewAlertWithANewKey(t *testing.T) {
	service, rec, res := pdFixture(t)
	ctx := context.Background()

	require.NoError(t, service.CreateIncident(ctx, res, down))
	require.NoError(t, service.ResolveIncident(ctx, res, domain.CheckResult{Status: "up"}))
	require.NoError(t, service.CreateIncident(ctx, res, down))

	events := rec.all()
	require.Len(t, events, 3)
	assert.Equal(t, "trigger", events[2]["event_action"])
	assert.NotEqual(t, events[0]["dedup_key"], events[2]["dedup_key"], "a new incident, not a reopening of the resolved alert")
}

func TestIncident_PagerDuty_LinkBackFollowsTheConfiguredPublicURL(t *testing.T) {
	cases := []struct {
		name, base string
		wantLink   bool
	}{
		{"configured", "https://ogoune.example.com", true},
		{"still the localhost default", "http://localhost:5173", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service, _, res := pdFixture(t)
			rec, ep := newPDRecorder(t)
			service.notifierOpts = nil // drop the fixture's URL and endpoint, keep only the case's
			service.WithPublicBaseURL(tc.base).WithNotifierOptions(notifier.WithEndpoint(ep))

			require.NoError(t, service.CreateIncident(context.Background(), res, down))
			events := rec.all()
			require.Len(t, events, 1)
			if tc.wantLink {
				links := events[0]["links"].([]any)
				assert.Contains(t, links[0].(map[string]any)["href"], tc.base+"/incidents/")
			} else {
				assert.NotContains(t, events[0], "links")
			}
		})
	}
}

func TestIncident_PagerDuty_ADisabledChannelReceivesNothingOnOpenOrResolve(t *testing.T) {
	service, rec, res := pdFixture(t)
	ctx := context.Background()

	require.NoError(t, service.CreateIncident(ctx, res, down))
	require.Len(t, rec.all(), 1)

	// Disable it between the open and the recovery: the resolve must not go out either.
	channels, err := service.notificationChannels.FindDefaultChannels(ctx)
	require.NoError(t, err)
	require.Len(t, channels, 1)
	now := time.Now()
	channels[0].DisabledAt = &now
	require.NoError(t, service.notificationChannels.Update(ctx, channels[0]))

	require.NoError(t, service.ResolveIncident(ctx, res, domain.CheckResult{Status: "up"}))
	assert.Len(t, rec.all(), 1, "no resolve for a disabled channel (FR-014)")
}

func TestIncident_PagerDuty_AFailingPagerDutyIsRecordedAndDoesNotBlockOtherChannels(t *testing.T) {
	service, _, _, _, channelRepo, asynqClient := setupTestService()
	defer asynqClient.Close()

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"Event object is invalid"}`))
	}))
	defer failing.Close()
	var otherHits int
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		otherHits++
		w.WriteHeader(http.StatusOK)
	}))
	defer other.Close()
	service.WithNotifierOptions(notifier.WithEndpoint(failing.URL))

	ctx := context.Background()
	require.NoError(t, channelRepo.Create(ctx, &domain.NotificationChannel{
		Base: domain.Base{ID: "a-pd"}, Name: "PagerDuty", Type: domain.NotificationChannelTypePagerDuty,
		EnabledByDefault: true, Config: []byte(`{"routing_key":"BAD"}`),
	}))
	require.NoError(t, channelRepo.Create(ctx, &domain.NotificationChannel{
		Base: domain.Base{ID: "b-hook"}, Name: "Hook", Type: domain.NotificationChannelTypeWebhook,
		EnabledByDefault: true, Config: []byte(`{"url":"` + other.URL + `"}`),
	}))

	require.NoError(t, service.CreateIncident(ctx, downResource(), down), "a failing channel never fails incident handling")
	assert.Equal(t, 1, otherHits, "the other channel still got the alert")

	pd, err := channelRepo.FindByID(ctx, "a-pd")
	require.NoError(t, err)
	assert.Equal(t, 1, pd.Failures24h, "the failure is recorded on the PagerDuty channel")
	assert.NotNil(t, pd.LastFailureAt)
	hook, err := channelRepo.FindByID(ctx, "b-hook")
	require.NoError(t, err)
	assert.Zero(t, hook.Failures24h)
}
