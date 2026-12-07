package notifier

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testRoutingKey = "R0UT1NGKEY-0123456789"

// fakePagerDuty records every request and answers from a script of statuses
// (the last one repeats).
type fakePagerDuty struct {
	mu       sync.Mutex
	statuses []int
	headers  map[int]http.Header
	bodies   []map[string]any
	raw      [][]byte
	srv      *httptest.Server
}

func newFakePagerDuty(t *testing.T, statuses ...int) *fakePagerDuty {
	t.Helper()
	f := &fakePagerDuty{statuses: statuses, headers: map[int]http.Header{}}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v2/enqueue", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)

		f.mu.Lock()
		idx := len(f.bodies)
		f.bodies = append(f.bodies, body)
		f.raw = append(f.raw, raw)
		status := f.statuses[len(f.statuses)-1]
		if idx < len(f.statuses) {
			status = f.statuses[idx]
		}
		hdr := f.headers[status]
		f.mu.Unlock()

		for k, v := range hdr {
			w.Header()[k] = v
		}
		w.WriteHeader(status)
		if status >= 400 {
			_, _ = w.Write([]byte(`{"status":"invalid event","message":"Event object is invalid","errors":["routing_key is wrong"]}`))
		} else {
			_, _ = w.Write([]byte(`{"status":"success","message":"Event processed"}`))
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakePagerDuty) requests() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.bodies...)
}

// notifier builds a notifier aimed at the fake, with no real waiting.
func (f *fakePagerDuty) notifier(sleeps *[]time.Duration) *PagerDutyNotifier {
	n := NewPagerDutyNotifier(testRoutingKey, "us", "critical", "https://ogoune.example.com")
	n.endpoint = f.srv.URL + "/v2/enqueue"
	n.sleep = func(_ context.Context, d time.Duration) error {
		if sleeps != nil {
			*sleeps = append(*sleeps, d)
		}
		return nil
	}
	return n
}

func openIncident() *domain.Incident {
	return &domain.Incident{
		Base:       domain.Base{ID: "01INCIDENTULID"},
		ResourceID: "res-1",
		Resource:   domain.Resource{Name: "API prod", Type: domain.ResourceHTTP, Target: "https://api.example.com"},
		Cause:      "connection refused",
		StartedAt:  time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
	}
}

// ---- US1: trigger on open, resolve on recovery, same de-duplication key ----

func TestPagerDuty_OpenIncidentSendsOneTrigger(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	require.NoError(t, fake.notifier(nil).Send(context.Background(), NotificationPayload{Incident: openIncident()}))

	reqs := fake.requests()
	require.Len(t, reqs, 1)
	assert.Equal(t, testRoutingKey, reqs[0]["routing_key"])
	assert.Equal(t, "trigger", reqs[0]["event_action"])
	assert.Equal(t, "01INCIDENTULID", reqs[0]["dedup_key"], "the incident ID is the de-duplication key")
	payload := reqs[0]["payload"].(map[string]any)
	assert.Equal(t, "critical", payload["severity"], "default severity")
	assert.NotEmpty(t, payload["summary"])
	assert.NotEmpty(t, payload["source"])
}

func TestPagerDuty_SeverityComesFromTheChannel(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	n := fake.notifier(nil)
	n.severity = "warning"
	require.NoError(t, n.Send(context.Background(), NotificationPayload{Incident: openIncident()}))
	assert.Equal(t, "warning", fake.requests()[0]["payload"].(map[string]any)["severity"])
}

func TestPagerDuty_ResolvedIncidentSendsTheMinimalResolveWithTheSameKey(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	inc := openIncident()
	resolved := inc.StartedAt.Add(5 * time.Minute)
	inc.ResolvedAt = &resolved

	require.NoError(t, fake.notifier(nil).Send(context.Background(), NotificationPayload{Incident: inc}))

	reqs := fake.requests()
	require.Len(t, reqs, 1)
	assert.Equal(t, map[string]any{
		"routing_key":  testRoutingKey,
		"event_action": "resolve",
		"dedup_key":    "01INCIDENTULID",
	}, reqs[0], "a resolve needs nothing but the key and the de-duplication key")
}

func TestPagerDuty_ReminderReTriggersWithTheSameKey(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	// The reminder path passes copies: the monitor lives on Reminder.Resource and
	// Reminder.Incident.Resource may be empty.
	inc := openIncident()
	inc.Resource = domain.Resource{}
	rem := &ReminderNotification{
		Resource:       domain.Resource{Name: "API prod", Type: domain.ResourceHTTP, Target: "https://api.example.com"},
		Incident:       *inc,
		ElapsedMinutes: 30,
	}

	require.NoError(t, fake.notifier(nil).Send(context.Background(), NotificationPayload{Reminder: rem}))

	reqs := fake.requests()
	require.Len(t, reqs, 1)
	assert.Equal(t, "trigger", reqs[0]["event_action"])
	assert.Equal(t, "01INCIDENTULID", reqs[0]["dedup_key"], "same key: no effect while the alert is open")
	assert.Contains(t, reqs[0]["payload"].(map[string]any)["summary"], "API prod", "name comes from Reminder.Resource")
}

func TestPagerDuty_ARegionPicksItsEndpoint(t *testing.T) {
	us := NewPagerDutyNotifier("k", "us", "critical", "")
	eu := NewPagerDutyNotifier("k", "eu", "critical", "")
	assert.Equal(t, "https://events.pagerduty.com/v2/enqueue", us.url())
	assert.Equal(t, "https://events.eu.pagerduty.com/v2/enqueue", eu.url())
}

// ---- US1: retries ----

func TestPagerDuty_ATransientFailureThenSuccessOpensTheAlertOnce(t *testing.T) {
	fake := newFakePagerDuty(t, 503, 202)
	var sleeps []time.Duration
	require.NoError(t, fake.notifier(&sleeps).Send(context.Background(), NotificationPayload{Incident: openIncident()}))

	reqs := fake.requests()
	require.Len(t, reqs, 2, "one retry")
	assert.Equal(t, reqs[0]["dedup_key"], reqs[1]["dedup_key"], "the retry carries the same key, so PagerDuty never opens a second alert")
	assert.Equal(t, []time.Duration{time.Second}, sleeps)
}

func TestPagerDuty_RateLimitHonorsRetryAfterButCapsIt(t *testing.T) {
	fake := newFakePagerDuty(t, 429, 202)
	fake.headers[429] = http.Header{"Retry-After": []string{"120"}}
	var sleeps []time.Duration
	n := fake.notifier(&sleeps)

	require.NoError(t, n.Send(context.Background(), NotificationPayload{Incident: openIncident()}))
	require.Len(t, sleeps, 1)
	assert.Equal(t, n.retryAfterCap, sleeps[0], "120 s asked, never more than the cap waited")
}

func TestPagerDuty_APermanentRejectionIsNotRetriedAndNeverLeaksTheKey(t *testing.T) {
	fake := newFakePagerDuty(t, 400)
	err := fake.notifier(nil).Send(context.Background(), NotificationPayload{Incident: openIncident()})

	require.Error(t, err)
	assert.Len(t, fake.requests(), 1, "a 400 will not get better")
	assert.Contains(t, err.Error(), "400")
	assert.Contains(t, err.Error(), "Event object is invalid", "PagerDuty's reason reaches the operator")
	assert.NotContains(t, err.Error(), testRoutingKey)
}

func TestPagerDuty_GivesUpAfterThreeAttempts(t *testing.T) {
	fake := newFakePagerDuty(t, 503)
	var sleeps []time.Duration
	err := fake.notifier(&sleeps).Send(context.Background(), NotificationPayload{Incident: openIncident()})

	require.Error(t, err)
	assert.Len(t, fake.requests(), 3)
	assert.Equal(t, []time.Duration{time.Second, 2 * time.Second}, sleeps)
	assert.NotContains(t, err.Error(), testRoutingKey)
}

func TestPagerDuty_ACancelledContextAbortsAtOnce(t *testing.T) {
	fake := newFakePagerDuty(t, 503)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := fake.notifier(nil).Send(ctx, NotificationPayload{Incident: openIncident()})
	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled), "got %v", err)
	assert.LessOrEqual(t, len(fake.requests()), 1)
}

func TestPagerDuty_TheWholeSendStaysUnderItsDeadlineEvenWhenPagerDutyHangs(t *testing.T) {
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read the body first: until it is consumed the server does not watch the
		// connection, so a client that gave up would never cancel the context.
		_, _ = io.Copy(io.Discard, r.Body)
		select { // never answers
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	t.Cleanup(hang.Close)

	n := NewPagerDutyNotifier(testRoutingKey, "us", "critical", "")
	n.endpoint = hang.URL + "/v2/enqueue"
	// Production values scaled down 100x: 20 s -> 200 ms, 5 s -> 50 ms.
	n.budget = 200 * time.Millisecond
	n.attemptTimeout = 50 * time.Millisecond
	n.delays = []time.Duration{100 * time.Millisecond, 200 * time.Millisecond}
	n.retryAfterCap = 50 * time.Millisecond

	start := time.Now()
	err := n.Send(context.Background(), NotificationPayload{Incident: openIncident()})
	elapsed := time.Since(start)

	require.Error(t, err)
	assert.Less(t, elapsed, 450*time.Millisecond, "waits and attempts together never exceed the one deadline (plus scheduling slack)")
	assert.NotContains(t, err.Error(), testRoutingKey)
}

func TestPagerDuty_AnUnreachablePagerDutyIsAnErrorWithoutTheKey(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	n := fake.notifier(nil)
	fake.srv.Close() // connection refused
	err := n.Send(context.Background(), NotificationPayload{Incident: openIncident()})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), testRoutingKey)
}

// An empty payload is a programming error, unlike the kinds PagerDuty ignores on purpose.
func TestPagerDuty_AnEmptyPayloadIsAnError(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	require.Error(t, fake.notifier(nil).Send(context.Background(), NotificationPayload{}))
	assert.Empty(t, fake.requests())
}

// ---- US2: what the responder reads on the page ----

func payloadOf(t *testing.T, ev map[string]any) map[string]any {
	t.Helper()
	return ev["payload"].(map[string]any)
}

func TestPagerDuty_TriggerCarriesEverythingNeededToTriage(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	require.NoError(t, fake.notifier(nil).Send(context.Background(), NotificationPayload{Incident: openIncident()}))

	ev := fake.requests()[0]
	p := payloadOf(t, ev)
	assert.Equal(t, "API prod is DOWN: connection refused", p["summary"])
	assert.Equal(t, "https://api.example.com", p["source"])
	assert.Equal(t, "http", p["component"], "the monitor type")
	assert.Equal(t, "2026-12-07T10:00:00Z", p["timestamp"], "when the outage started")
	assert.Equal(t, map[string]any{
		"monitor": "API prod", "type": "http", "target": "https://api.example.com",
		"started_at": "2026-12-07T10:00:00Z", "cause": "connection refused",
	}, p["custom_details"])
	assert.Equal(t, "Ogoune", ev["client"])
	assert.Equal(t, "https://ogoune.example.com", ev["client_url"])
	assert.Equal(t, []any{map[string]any{"href": "https://ogoune.example.com/incidents/01INCIDENTULID", "text": "Open incident in Ogoune"}}, ev["links"])
}

func TestPagerDuty_NoUsableBaseURLMeansNoLinkButStillAnAlert(t *testing.T) {
	for _, base := range []string{"", "http://localhost:5173", "http://127.0.0.1:8080", "not a url", "ftp://x"} {
		t.Run(base, func(t *testing.T) {
			fake := newFakePagerDuty(t, 202)
			n := fake.notifier(nil)
			n.publicBaseURL = base
			require.NoError(t, n.Send(context.Background(), NotificationPayload{Incident: openIncident()}))
			ev := fake.requests()[0]
			assert.NotContains(t, ev, "links")
			assert.NotContains(t, ev, "client_url")
			assert.Equal(t, "trigger", ev["event_action"])
		})
	}
}

func TestPagerDuty_ATrailingSlashOnTheBaseURLDoesNotDoubleUp(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	n := fake.notifier(nil)
	n.publicBaseURL = "https://ogoune.example.com/"
	require.NoError(t, n.Send(context.Background(), NotificationPayload{Incident: openIncident()}))
	links := fake.requests()[0]["links"].([]any)
	assert.Equal(t, "https://ogoune.example.com/incidents/01INCIDENTULID", links[0].(map[string]any)["href"])
}

func TestPagerDuty_AVeryLongOrUnusualNameStillMakesAValidRequest(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	inc := openIncident()
	inc.Resource.Name = strings.Repeat("é世", 800) + "\x00 <script>\"quoted\"</script>"
	inc.Cause = strings.Repeat("x", 5000)
	require.NoError(t, fake.notifier(nil).Send(context.Background(), NotificationPayload{Incident: inc}))

	require.Len(t, fake.requests(), 1, "the body is valid JSON, the server parsed it")
	summary := payloadOf(t, fake.requests()[0])["summary"].(string)
	assert.LessOrEqual(t, utf8.RuneCountInString(summary), 1024)
	assert.True(t, utf8.ValidString(summary), "never cut inside a multi-byte character")
}

func TestPagerDuty_AMissingTargetFallsBackToTheMonitorName(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	inc := openIncident()
	inc.Resource.Target = ""
	require.NoError(t, fake.notifier(nil).Send(context.Background(), NotificationPayload{Incident: inc}))
	assert.Equal(t, "API prod", payloadOf(t, fake.requests()[0])["source"], "source is required by PagerDuty and never empty")
}

// ---- US3: the test button ----

func TestPagerDuty_SendTestOpensThenClosesALabelledAlert(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	n := fake.notifier(nil)
	n.severity = "critical" // the channel's severity must not page anyone for a test

	require.NoError(t, n.SendTest(context.Background()))

	reqs := fake.requests()
	require.Len(t, reqs, 2)
	assert.Equal(t, "trigger", reqs[0]["event_action"])
	assert.Equal(t, "resolve", reqs[1]["event_action"])
	key, _ := reqs[0]["dedup_key"].(string)
	assert.True(t, strings.HasPrefix(key, "ogoune-test-"), key)
	assert.Equal(t, key, reqs[1]["dedup_key"], "the resolve closes the test alert")
	p := payloadOf(t, reqs[0])
	assert.Equal(t, "info", p["severity"], "a test is never critical, whatever the channel says")
	assert.Equal(t, "Ogoune test - safe to ignore", p["summary"])
}

func TestPagerDuty_SendTestUsesAFreshKeyEachTime(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	n := fake.notifier(nil)
	require.NoError(t, n.SendTest(context.Background()))
	require.NoError(t, n.SendTest(context.Background()))
	reqs := fake.requests()
	require.Len(t, reqs, 4)
	assert.NotEqual(t, reqs[0]["dedup_key"], reqs[2]["dedup_key"])
}

func TestPagerDuty_SendTestWithARejectedKeyExplainsWhyAndNeverResolves(t *testing.T) {
	fake := newFakePagerDuty(t, 400)
	err := fake.notifier(nil).SendTest(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Event object is invalid", "PagerDuty's reason reaches the operator")
	assert.NotContains(t, err.Error(), testRoutingKey)
	assert.Len(t, fake.requests(), 1, "nothing was opened, so nothing is closed")
}

func TestPagerDuty_SendTestTellsTheOperatorWhenTheTestAlertCouldNotBeClosed(t *testing.T) {
	fake := newFakePagerDuty(t, 202, 400)
	err := fake.notifier(nil).SendTest(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "could not be closed", "an alert is left open: say so")
}

// ---- US4: quiet for everything that is not an incident ----

func TestPagerDuty_NeverPagesForAnythingButAnIncident(t *testing.T) {
	fake := newFakePagerDuty(t, 202)
	n, err := NewFromChannel("pagerduty", []byte(`{"routing_key":"R0UT1NGKEY"}`), WithEndpoint(fake.srv.URL+"/v2/enqueue"))
	require.NoError(t, err)

	for name, p := range map[string]NotificationPayload{
		"flapping":  {Flapping: &FlappingNotification{}},
		"component": {Component: &ComponentNotification{}},
		"expiry":    {Expiry: &ExpiryNotification{}},
		"report":    {Report: &ReportNotification{}},
		"operator":  {Operator: &OperatorNotification{Title: "t", Body: "b"}},
	} {
		t.Run(name, func(t *testing.T) {
			assert.NoError(t, n.Send(context.Background(), p), "ignored on purpose, not a failure")
		})
	}
	assert.Empty(t, fake.requests(), "no request for any of them")
}
