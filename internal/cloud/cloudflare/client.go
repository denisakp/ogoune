// Package cloudflare implements cloud.Provider for Cloudflare (spec 100, R1-R5).
package cloudflare

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/pkg/safenet"
)

const (
	baseURL        = "https://api.cloudflare.com/client/v4"
	requestTimeout = 10 * time.Second
	maxBodyBytes   = 4 << 20
)

// Provider talks to the Cloudflare API with a read-only token.
type Provider struct {
	client  *http.Client
	baseURL string
}

// Option customises a Provider. Both options exist only for tests.
type Option func(*Provider)

// WithHTTPClient replaces the HTTP client (tests only).
func WithHTTPClient(c *http.Client) Option { return func(p *Provider) { p.client = c } }

// WithBaseURL replaces the API base URL (tests only).
func WithBaseURL(u string) Option { return func(p *Provider) { p.baseURL = strings.TrimRight(u, "/") } }

// New builds a Provider using the SSRF-safe transport and the fixed base URL.
func New(opts ...Option) *Provider {
	p := &Provider{
		client: &http.Client{
			Transport: safenet.NewSafeTransport(),
			Timeout:   requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		baseURL: baseURL,
	}
	for _, o := range opts {
		o(p)
	}
	return p
}

var _ cloud.Provider = (*Provider)(nil)

func (*Provider) ID() domain.CloudProvider { return domain.CloudProviderCloudflare }
func (*Provider) Label() string            { return "Cloudflare" }
func (*Provider) Permissions() string {
	return "Zone > Zone > Read and Zone > DNS > Read on the zones to cover. " +
		"Optional: User > API Tokens > Read so Ogoune can confirm the token is read-only."
}

type envelope struct {
	Success    bool            `json:"success"`
	Result     json.RawMessage `json:"result"`
	ResultInfo struct {
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

func perr(k cloud.ErrorKind) *cloud.ProviderError { return &cloud.ProviderError{Kind: k} }

// get performs one authenticated GET. It returns the HTTP status (0 when no
// response) and a typed error; response bodies never reach an error.
func (p *Provider) get(ctx context.Context, token cloud.Secret, path string, q url.Values) (envelope, int, error) {
	var env envelope
	u := p.baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return env, 0, perr(cloud.KindUnexpectedResponse)
	}
	req.Header.Set("Authorization", "Bearer "+token.Reveal())
	req.Header.Set("Accept", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return env, 0, perr(cloud.KindUnreachable)
	}
	defer func() { _ = resp.Body.Close() }()

	st := resp.StatusCode
	switch {
	case st == http.StatusUnauthorized:
		return env, st, perr(cloud.KindInvalidToken)
	case st == http.StatusForbidden:
		return env, st, perr(cloud.KindInsufficientPermission)
	case st == http.StatusTooManyRequests:
		e := perr(cloud.KindRateLimited)
		if n, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && n > 0 {
			e.RetryAfter = time.Duration(n) * time.Second
		}
		return env, st, e
	case st >= 500:
		return env, st, perr(cloud.KindUnreachable)
	case st < 200 || st > 299:
		return env, st, perr(cloud.KindUnexpectedResponse)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return env, st, perr(cloud.KindUnreachable)
	}
	if len(body) > maxBodyBytes {
		return env, st, perr(cloud.KindUnexpectedResponse)
	}
	if err := json.Unmarshal(body, &env); err != nil || !env.Success {
		return envelope{}, st, perr(cloud.KindUnexpectedResponse)
	}
	return env, st, nil
}
