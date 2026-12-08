package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/icmp"
	"github.com/denisakp/ogoune/internal/monitoring/strategy"
	"github.com/denisakp/ogoune/pkg/agentwire"
)

// Probe mode (spec 099): the same binary runs checks assigned to a location and
// reports the results. It only ever dials out: long-poll for work, post results.

const (
	probeCredentialPrefix = "lc_live_"
	probeMaxConcurrent    = 8
	probeBackoffMax       = 60 * time.Second
)

// probeConfig is the resolved probe configuration.
type probeConfig struct {
	BaseURL            string
	Token              string
	LogLevel           string
	InsecureSkipVerify bool
	// AllowPrivateTargets mirrors the instance's ALLOW_PRIVATE_TARGETS for this
	// probe: a probe on a LAN checks LAN targets only if its operator says so.
	AllowPrivateTargets bool
}

func loadProbeConfig(getenv func(string) string) (probeConfig, error) {
	c := probeConfig{
		BaseURL:             strings.TrimRight(getenv("OGOUNE_URL"), "/"),
		Token:               getenv("OGOUNE_LOCATION_TOKEN"),
		LogLevel:            getenv("OGOUNE_LOG_LEVEL"),
		AllowPrivateTargets: getenv("OGOUNE_ALLOW_PRIVATE_TARGETS") == "true" || getenv("OGOUNE_ALLOW_PRIVATE_TARGETS") == "1",
		InsecureSkipVerify:  getenv("OGOUNE_INSECURE") == "true" || getenv("OGOUNE_INSECURE") == "1",
	}
	if c.BaseURL == "" {
		return c, errors.New("OGOUNE_URL is required (e.g. https://ogoune.example.com)")
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return c, fmt.Errorf("OGOUNE_URL %q must be an http(s) URL", c.BaseURL)
	}
	if !strings.HasPrefix(c.Token, probeCredentialPrefix) {
		return c, fmt.Errorf("OGOUNE_LOCATION_TOKEN is required and starts with %s", probeCredentialPrefix)
	}
	return c, nil
}

// probeCapabilities lists the check types this probe can run. Declared on every
// poll so the instance learns about a change without a restart. ICMP is declared
// only when this machine can open an ICMP socket: a probe that could not ping
// would report every ICMP monitor as down, a false failure.
func probeCapabilities() []string {
	caps := []string{string(domain.ResourceHTTP), string(domain.ResourceTCP), string(domain.ResourceDNS), string(domain.ResourceKeyword)}
	if r := icmp.Detect(); r.Available {
		caps = append(caps, string(domain.ResourceICMP))
	} else {
		icmpUnavailableOnce.Do(func() {
			slog.Warn("probe: ICMP checks not offered", "reason", r.Reason)
		})
	}
	return caps
}

var icmpUnavailableOnce sync.Once

type prober struct {
	cfg        probeConfig
	client     *http.Client
	strategies map[domain.ResourceType]domain.CheckStrategy
	caps       []string
	sem        chan struct{}
	wg         sync.WaitGroup
}

func newProber(cfg probeConfig, client *http.Client) *prober {
	return &prober{
		cfg:    cfg,
		client: client,
		strategies: map[domain.ResourceType]domain.CheckStrategy{
			domain.ResourceHTTP:    strategy.NewHTTPStrategy(30 * time.Second),
			domain.ResourceTCP:     strategy.NewTCPStrategy(30 * time.Second),
			domain.ResourceDNS:     strategy.NewDNSStrategy(30 * time.Second),
			domain.ResourceICMP:    strategy.NewICMPStrategy(),
			domain.ResourceKeyword: strategy.NewKeywordStrategy(30 * time.Second),
		},
		caps: probeCapabilities(),
		sem:  make(chan struct{}, probeMaxConcurrent),
	}
}

func (p *prober) req(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	r, err := http.NewRequestWithContext(ctx, method, p.cfg.BaseURL+path, body)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+p.cfg.Token)
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	return r, nil
}

// probeLongPollTimeout exceeds the server's 25s long-poll so a normal empty
// poll is never mistaken for a dead connection.
const probeLongPollTimeout = 40 * time.Second

func probeTransport(insecure bool) http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	if insecure {
		t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // opt-in, dev only
	}
	return t
}

var errProbeRevoked = errors.New("credential refused by the instance")

// poll fetches work once. nil work means nothing to do.
func (p *prober) poll(ctx context.Context) (*agentwire.ProbeWork, error) {
	r, err := p.req(ctx, http.MethodGet, "/api/v1/probe/work?types="+strings.Join(p.caps, ","), nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNoContent:
		return nil, nil
	case http.StatusUnauthorized:
		return nil, errProbeRevoked
	case http.StatusOK:
		var w agentwire.ProbeWork
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&w); err != nil {
			return nil, err
		}
		if w.SchemaVersion != agentwire.ProbeSchemaVersion {
			return nil, fmt.Errorf("instance speaks probe schema %d, this probe speaks %d: upgrade the probe", w.SchemaVersion, agentwire.ProbeSchemaVersion)
		}
		return &w, nil
	default:
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
}

// run executes one request and returns what to report. A monitor type this probe
// cannot run is reported as an error to the caller, which skips the result so
// the instance records it as silent rather than as a failure.
func (p *prober) run(ctx context.Context, q agentwire.ProbeRequest) (agentwire.ProbeResult, error) {
	st, ok := p.strategies[domain.ResourceType(q.Monitor.Type)]
	if !ok {
		return agentwire.ProbeResult{}, fmt.Errorf("unsupported check type %q", q.Monitor.Type)
	}
	res := &domain.Resource{
		Name: q.Monitor.Name, Type: domain.ResourceType(q.Monitor.Type), Target: q.Monitor.Target,
		Timeout: q.Monitor.TimeoutSeconds, Keyword: q.Monitor.Keyword, KeywordMode: q.Monitor.KeywordMode,
		ProtocolType: q.Monitor.ProtocolType, ProtocolPort: q.Monitor.ProtocolPort,
	}
	res.ID = q.Monitor.ID
	if q.Credential != nil {
		res.Credential = &domain.ResourceCredential{Username: q.Credential.Username, Password: []byte(q.Credential.Password), Options: []byte(q.Credential.Options)}
	}
	if q.DeadlineMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(q.DeadlineMs)*time.Millisecond)
		defer cancel()
	}
	out := agentwire.ProbeResult{SchemaVersion: agentwire.ProbeSchemaVersion, RequestID: q.ID, Status: "down"}
	start := time.Now()
	cr, err := st.Execute(ctx, res)
	switch {
	case err != nil:
		out.Cause = err.Error()
	case cr.Status == string(domain.StatusUp):
		out.Status = "up"
	default:
		if cr.Cause != nil {
			out.Cause = string(*cr.Cause)
		} else {
			out.Cause = cr.ErrorMessage
		}
	}
	out.ResponseTimeMs = int(cr.ResponseTime.Milliseconds())
	if out.ResponseTimeMs == 0 {
		out.ResponseTimeMs = int(time.Since(start).Milliseconds())
	}
	return out, nil
}

func (p *prober) report(ctx context.Context, res agentwire.ProbeResult) error {
	b, _ := json.Marshal(res)
	r, err := p.req(ctx, http.MethodPost, "/api/v1/probe/results", bytes.NewReader(b))
	if err != nil {
		return err
	}
	resp, err := p.client.Do(r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode == http.StatusUnauthorized {
		return errProbeRevoked
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("result refused with status %d", resp.StatusCode)
	}
	return nil
}

func (p *prober) handle(ctx context.Context, q agentwire.ProbeRequest) {
	defer p.wg.Done()
	defer func() { <-p.sem }()
	res, err := p.run(ctx, q)
	if err != nil {
		slog.Warn("probe: skipped request", "request", q.ID, "error", err)
		return
	}
	// Never log the monitor's credential or target secrets.
	if err := p.report(ctx, res); err != nil {
		slog.Warn("probe: could not report result", "request", q.ID, "error", err)
	}
}

// Run polls until ctx ends. A refused credential backs off to a capped delay
// instead of exiting, so rotating a credential does not need a restart race.
func (p *prober) Run(ctx context.Context) error {
	backoff := time.Second
	for ctx.Err() == nil {
		w, err := p.poll(ctx)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			if errors.Is(err, errProbeRevoked) {
				slog.Error("probe: credential refused (revoked, rotated or location disabled); retrying", "retry_in", backoff.String())
			} else {
				slog.Warn("probe: poll failed", "error", err, "retry_in", backoff.String())
			}
			select {
			case <-ctx.Done():
			case <-time.After(backoff):
			}
			if backoff *= 2; backoff > probeBackoffMax {
				backoff = probeBackoffMax
			}
			continue
		}
		backoff = time.Second
		if w == nil {
			continue
		}
		for _, q := range w.Requests {
			select {
			case p.sem <- struct{}{}:
			case <-ctx.Done():
			}
			if ctx.Err() != nil {
				break
			}
			p.wg.Add(1)
			go p.handle(ctx, q)
		}
	}
	p.wg.Wait()
	return ctx.Err()
}
