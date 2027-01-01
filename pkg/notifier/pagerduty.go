package notifier

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/denisakp/ogoune/internal/domain"
)

const (
	pagerDutyUSEndpoint = "https://events.pagerduty.com/v2/enqueue"
	pagerDutyEUEndpoint = "https://events.eu.pagerduty.com/v2/enqueue"

	// PagerDuty documents 1024 characters for a summary. Source is cut shorter on
	// purpose: it is a location (a hostname or URL), never prose.
	pagerDutySummaryMax = 1024
	pagerDutySourceMax  = 255
)

// pdEvent is the Events API v2 request body. Only the fields Ogoune sets.
type pdEvent struct {
	RoutingKey  string     `json:"routing_key"`
	EventAction string     `json:"event_action"`
	DedupKey    string     `json:"dedup_key,omitempty"`
	Client      string     `json:"client,omitempty"`
	ClientURL   string     `json:"client_url,omitempty"`
	Payload     *pdPayload `json:"payload,omitempty"`
	Links       []pdLink   `json:"links,omitempty"`
}

type pdPayload struct {
	Summary       string         `json:"summary"`
	Source        string         `json:"source"`
	Severity      string         `json:"severity"`
	Timestamp     string         `json:"timestamp,omitempty"`
	Component     string         `json:"component,omitempty"`
	CustomDetails map[string]any `json:"custom_details,omitempty"`
}

type pdLink struct {
	Href string `json:"href"`
	Text string `json:"text,omitempty"`
}

// PagerDutyNotifier pages an on-call team through the PagerDuty Events API v2
// (spec 096). It is its own channel type, not a webhook preset: the incident ID
// is the de-duplication key, so a resolve closes the alert a trigger opened.
type PagerDutyNotifier struct {
	client        *http.Client
	routingKey    string
	region        string
	severity      string
	publicBaseURL string

	// Tunables, fields so tests run in milliseconds.
	endpoint       string        // overrides the regional URL (tests)
	budget         time.Duration // one deadline for the whole Send, waits included
	attemptTimeout time.Duration
	delays         []time.Duration // waits between attempts; len+1 = attempts
	retryAfterCap  time.Duration
	sleep          func(ctx context.Context, d time.Duration) error
}

// NewPagerDutyNotifier creates a PagerDutyNotifier. region and severity must
// already be validated (see ValidatePagerDutyConfig).
func NewPagerDutyNotifier(routingKey, region, severity, publicBaseURL string) *PagerDutyNotifier {
	return &PagerDutyNotifier{
		client:         &http.Client{},
		routingKey:     routingKey,
		region:         region,
		severity:       severity,
		publicBaseURL:  publicBaseURL,
		budget:         20 * time.Second,
		attemptTimeout: 5 * time.Second,
		delays:         []time.Duration{1 * time.Second, 2 * time.Second},
		retryAfterCap:  5 * time.Second,
		sleep:          sleepCtx,
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// url is where events go: the override used by tests, else the region's endpoint.
func (n *PagerDutyNotifier) url() string {
	if n.endpoint != "" {
		return n.endpoint
	}
	if n.region == pagerDutyRegionEU {
		return pagerDutyEUEndpoint
	}
	return pagerDutyUSEndpoint
}

// Send opens an alert for an open incident or a due reminder, and resolves it
// when the incident resolves. The incident ID is the de-duplication key, so
// every one of those lands on the same alert. Everything else Ogoune dispatches
// (flapping, expiry, component, report, operator messages) is ignored: it must
// never page anybody, and ignoring it is not a failure.
func (n *PagerDutyNotifier) Send(ctx context.Context, payload NotificationPayload) error {
	switch {
	case payload.Incident != nil:
		inc := payload.Incident
		if inc.ID == "" {
			return fmt.Errorf("pagerduty: incident has no ID to de-duplicate on")
		}
		if inc.ResolvedAt != nil {
			return n.post(ctx, n.resolveEvent(inc.ID))
		}
		ev := n.triggerEvent(*inc, inc.Resource)
		// Same action and dedup key: an escalation updates the alert already open.
		if payload.Escalation != nil {
			ev.Payload.CustomDetails["escalation"] = escalationBody(payload.Escalation)
		}
		return n.post(ctx, ev)
	case payload.Reminder != nil:
		rem := payload.Reminder
		if rem.Incident.ID == "" {
			return fmt.Errorf("pagerduty: reminder has no incident ID to de-duplicate on")
		}
		return n.post(ctx, n.triggerEvent(rem.Incident, rem.Resource))
	case payload.Flapping != nil, payload.Component != nil, payload.Expiry != nil,
		payload.Report != nil, payload.Operator != nil:
		return nil
	default:
		return fmt.Errorf("pagerduty: notification payload missing incident")
	}
}

func (n *PagerDutyNotifier) resolveEvent(incidentID string) pdEvent {
	return pdEvent{RoutingKey: n.routingKey, EventAction: "resolve", DedupKey: incidentID}
}

// triggerEvent builds the open event. res is the monitor as the caller knows it;
// the reminder path passes copies, so the incident's own copy is the fallback.
func (n *PagerDutyNotifier) triggerEvent(inc domain.Incident, res domain.Resource) pdEvent {
	if res.Name == "" {
		res = inc.Resource
	}
	name := res.Name
	if name == "" {
		name = "monitor " + inc.ResourceID
	}
	summary := name + " is DOWN"
	if inc.Cause != "" {
		summary += ": " + inc.Cause
	}
	source := res.Target
	if source == "" {
		source = name
	}
	ev := pdEvent{
		RoutingKey:  n.routingKey,
		EventAction: "trigger",
		DedupKey:    inc.ID,
		Client:      "Ogoune",
		Payload: &pdPayload{
			Summary:   truncateRunes(summary, pagerDutySummaryMax),
			Source:    truncateRunes(source, pagerDutySourceMax),
			Severity:  n.severity,
			Timestamp: inc.StartedAt.UTC().Format(time.RFC3339),
			Component: string(res.Type),
			CustomDetails: map[string]any{
				"monitor":    name,
				"type":       string(res.Type),
				"target":     res.Target,
				"started_at": inc.StartedAt.UTC().Format(time.RFC3339),
				"cause":      truncateRunes(inc.Cause, 1024),
			},
		},
	}
	if base := usableBaseURL(n.publicBaseURL); base != "" {
		ev.ClientURL = base
		ev.Links = []pdLink{{Href: base + "/incidents/" + inc.ID, Text: "Open incident in Ogoune"}}
	}
	return ev
}

// usableBaseURL returns the instance address without a trailing slash, or ""
// when it is empty, malformed, not http(s), or still the localhost default
// (APP_BASE_URL always has a value): a link to the responder's own machine is
// worse than no link.
func usableBaseURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	switch strings.ToLower(u.Hostname()) {
	case "localhost", "127.0.0.1", "::1", "0.0.0.0":
		return ""
	}
	return strings.TrimRight(u.String(), "/")
}

// truncateRunes cuts s to at most max characters, never inside a multi-byte one.
func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max-1]) + "…"
}

// post sends one event. Transient failures (network, 5xx, 429) are retried
// within one deadline for the whole call, waits included, so that a hanging
// PagerDuty can delay the other channels attached to the same incident by at
// most that deadline, whatever Retry-After says. A permanent rejection is not
// retried.
func (n *PagerDutyNotifier) post(ctx context.Context, ev pdEvent) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("failed to marshal PagerDuty event: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, n.budget)
	defer cancel()

	var lastErr error
	var retryAfter time.Duration
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			wait := n.delays[attempt-1]
			if retryAfter > 0 {
				wait = retryAfter
			}
			if err := n.sleep(ctx, wait); err != nil {
				return fmt.Errorf("pagerduty: stopped before retrying (%w); last error: %v", err, lastErr)
			}
		}
		res := n.attempt(ctx, body)
		if res.err == nil {
			return nil
		}
		lastErr = res.err
		if !res.retryable || attempt >= len(n.delays) {
			return lastErr
		}
		retryAfter = res.retryAfter
	}
}

type attemptResult struct {
	err        error
	retryable  bool
	retryAfter time.Duration
}

func (n *PagerDutyNotifier) attempt(ctx context.Context, body []byte) attemptResult {
	actx, cancel := context.WithTimeout(ctx, n.attemptTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(actx, http.MethodPost, n.url(), bytes.NewReader(body))
	if err != nil {
		return attemptResult{err: fmt.Errorf("failed to create PagerDuty request: %w", err)}
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		if ctx.Err() != nil { // cancelled, or the overall deadline is spent: stop
			return attemptResult{err: fmt.Errorf("pagerduty request aborted: %w", ctx.Err())}
		}
		return attemptResult{err: fmt.Errorf("failed to send PagerDuty event: %w", err), retryable: true}
	}
	defer resp.Body.Close()
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return attemptResult{}
	}
	out := attemptResult{
		err:       fmt.Errorf("PagerDuty returned status %d: %s", resp.StatusCode, pagerDutyReason(detail)),
		retryable: resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		out.retryAfter = n.parseRetryAfter(resp.Header.Get("Retry-After"))
	}
	return out
}

// parseRetryAfter reads the delay in seconds and caps it: PagerDuty may ask for
// far longer than a synchronous alert path can wait.
func (n *PagerDutyNotifier) parseRetryAfter(v string) time.Duration {
	secs, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || secs <= 0 {
		return 0
	}
	d := time.Duration(secs) * time.Second
	if d > n.retryAfterCap {
		d = n.retryAfterCap
	}
	return d
}

// pagerDutyReason extracts PagerDuty's own explanation from an error body, so an
// operator reads "routing_key is wrong" rather than a bare status.
func pagerDutyReason(body []byte) string {
	var e struct {
		Message string   `json:"message"`
		Errors  []string `json:"errors"`
	}
	if json.Unmarshal(body, &e) != nil || (e.Message == "" && len(e.Errors) == 0) {
		return truncateRunes(strings.TrimSpace(string(body)), 200)
	}
	reason := e.Message
	if len(e.Errors) > 0 {
		reason += " (" + strings.Join(e.Errors, "; ") + ")"
	}
	return truncateRunes(reason, 300)
}

// SendTest opens a clearly labelled, low-severity alert and closes it at once,
// so an operator can check the key and region end to end without paging
// anybody for long. It cannot go through Send: Send ignores the plain Operator
// message the other channels are tested with. If the alert opens but cannot be
// closed the error says so, because it would otherwise be left open.
func (n *PagerDutyNotifier) SendTest(ctx context.Context) error {
	key := "ogoune-test-" + randomHex(8)
	open := pdEvent{
		RoutingKey:  n.routingKey,
		EventAction: "trigger",
		DedupKey:    key,
		Client:      "Ogoune",
		Payload: &pdPayload{
			Summary:  "Ogoune test - safe to ignore",
			Source:   "ogoune",
			Severity: "info",
		},
	}
	if err := n.post(ctx, open); err != nil {
		return err
	}
	if err := n.post(ctx, n.resolveEvent(key)); err != nil {
		return fmt.Errorf("the test alert was opened but could not be closed, resolve it in PagerDuty: %w", err)
	}
	return nil
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}
