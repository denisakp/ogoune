package cloudflare

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
)

const sentinel = "SENTINEL-TOKEN-xyz123"

func tok() cloud.Secret { return cloud.NewSecret(sentinel) }

func newP(srv *httptest.Server) *Provider {
	return New(WithHTTPClient(srv.Client()), WithBaseURL(srv.URL))
}

func write(w http.ResponseWriter, result any, totalPages int) {
	b, _ := json.Marshal(map[string]any{
		"success": true, "result": result,
		"result_info": map[string]any{"total_pages": totalPages},
	})
	_, _ = w.Write(b)
}

type rec map[string]string

// zonesServer: zone z1 (2 pages of records for A), z2.
func zonesServer(t *testing.T, count *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(count, 1)
		if r.Header.Get("Authorization") != "Bearer "+sentinel {
			w.WriteHeader(401)
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		typ := r.URL.Query().Get("type")
		switch {
		case r.URL.Path == "/zones":
			if page == 1 {
				write(w, []rec{{"id": "z1"}}, 2)
			} else {
				write(w, []rec{{"id": "z2"}}, 2)
			}
		case r.URL.Path == "/zones/z1/dns_records":
			switch {
			case typ == "A" && page == 1:
				write(w, []rec{{"name": "WWW.a.com."}, {"name": "*.a.com"}}, 2)
			case typ == "A" && page == 2:
				write(w, []rec{{"name": " api.a.com "}, {"name": "*.a.com"}}, 2)
			case typ == "AAAA":
				write(w, []rec{{"name": "www.a.com"}}, 1)
			default:
				write(w, []rec{{"name": "blog.a.com"}, {"name": "*.b.a.com"}}, 1)
			}
		case r.URL.Path == "/zones/z2/dns_records":
			if typ == "A" {
				write(w, []rec{{"name": "b.com"}}, 1)
			} else {
				write(w, []rec{}, 1)
			}
		default:
			w.WriteHeader(404)
		}
	}))
}

func TestDiscoverPagesWildcardsDedup(t *testing.T) {
	var n int32
	srv := zonesServer(t, &n)
	defer srv.Close()
	d, err := newP(srv).Discover(context.Background(), tok(), cloud.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, it := range d.Items {
		keys = append(keys, it.Key)
		if it.State != domain.DiscoveryNew || len(it.ProposedTypes) != 2 {
			t.Fatalf("bad item %+v", it)
		}
	}
	want := "cloudflare:z1:api.a.com,cloudflare:z1:blog.a.com,cloudflare:z1:www.a.com,cloudflare:z2:b.com"
	if strings.Join(keys, ",") != want {
		t.Fatalf("keys = %v", keys)
	}
	if d.SkippedWildcards != 2 || d.Truncated {
		t.Fatalf("wild=%d trunc=%v", d.SkippedWildcards, d.Truncated)
	}
}

func TestDiscoverTruncatedByItems(t *testing.T) {
	var n int32
	srv := zonesServer(t, &n)
	defer srv.Close()
	d, err := newP(srv).Discover(context.Background(), tok(), cloud.Limits{MaxRequests: 200, MaxItems: 2})
	if err != nil || !d.Truncated || len(d.Items) != 2 {
		t.Fatalf("err=%v trunc=%v items=%d", err, d.Truncated, len(d.Items))
	}
}

func TestDiscoverTruncatedByRequests(t *testing.T) {
	var n int32
	srv := zonesServer(t, &n)
	defer srv.Close()
	d, err := newP(srv).Discover(context.Background(), tok(), cloud.Limits{MaxRequests: 4, MaxItems: 100})
	if err != nil || !d.Truncated {
		t.Fatalf("err=%v trunc=%v", err, d.Truncated)
	}
	if got := atomic.LoadInt32(&n); got != 4 {
		t.Fatalf("requests = %d, want 4", got)
	}
}

func TestDiscoverMidRunErrorNoPartial(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zones" {
			write(w, []rec{{"id": "z1"}}, 1)
			return
		}
		w.WriteHeader(500)
	}))
	defer srv.Close()
	d, err := newP(srv).Discover(context.Background(), tok(), cloud.DefaultLimits)
	if k, _ := cloud.KindOf(err); k != cloud.KindUnreachable || len(d.Items) != 0 {
		t.Fatalf("err=%v items=%d", err, len(d.Items))
	}
}

func verifyServer(policyStatus int, status string, groups []string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user/tokens/verify":
			write(w, map[string]string{"id": "tid", "status": status}, 0)
		case "/user/tokens/tid":
			if policyStatus != 200 {
				w.WriteHeader(policyStatus)
				return
			}
			gs := []rec{}
			for _, g := range groups {
				gs = append(gs, rec{"name": g})
			}
			write(w, map[string]any{"policies": []any{map[string]any{"permission_groups": gs}}}, 0)
		default:
			w.WriteHeader(404)
		}
	}))
}

func TestVerify(t *testing.T) {
	cases := []struct {
		name     string
		policy   int
		status   string
		groups   []string
		wantKind cloud.ErrorKind
		wantRO   bool
		wantWG   []string
	}{
		{"read only", 200, "active", []string{"Zone Read", "DNS Read"}, "", true, nil},
		{"write", 200, "active", []string{"Zone Read", "DNS Write", "DNS Write", "Zone Settings Edit"}, cloud.KindWriteAccess, false, []string{"DNS Write", "Zone Settings Edit"}},
		{"policy 403", 403, "active", nil, "", false, nil},
		{"policy 404", 404, "active", nil, "", false, nil},
		{"policy 500", 500, "active", nil, cloud.KindUnreachable, false, nil},
		{"expired", 200, "expired", nil, cloud.KindInvalidToken, false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := verifyServer(c.policy, c.status, c.groups)
			defer srv.Close()
			res, err := newP(srv).Verify(context.Background(), tok())
			if c.wantKind == "" {
				if err != nil || res.ReadOnlyVerified != c.wantRO {
					t.Fatalf("res=%+v err=%v", res, err)
				}
				return
			}
			k, ok := cloud.KindOf(err)
			if !ok || k != c.wantKind {
				t.Fatalf("err=%v", err)
			}
			if c.wantWG != nil {
				var pe *cloud.ProviderError
				_ = asPE(err, &pe)
				if strings.Join(pe.WriteGroups, "|") != strings.Join(c.wantWG, "|") {
					t.Fatalf("groups=%v", pe.WriteGroups)
				}
			}
		})
	}
}

func asPE(err error, pe **cloud.ProviderError) bool {
	p, ok := err.(*cloud.ProviderError)
	*pe = p
	return ok
}

func TestStatusMapping(t *testing.T) {
	cases := []struct {
		name  string
		h     func(w http.ResponseWriter, r *http.Request)
		kind  cloud.ErrorKind
		retry time.Duration
	}{
		{"401", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }, cloud.KindInvalidToken, 0},
		{"403", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }, cloud.KindInsufficientPermission, 0},
		{"429 retry", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Retry-After", "7"); w.WriteHeader(429) }, cloud.KindRateLimited, 7 * time.Second},
		{"429 none", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }, cloud.KindRateLimited, 0},
		{"429 bad", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "soon")
			w.WriteHeader(429)
		}, cloud.KindRateLimited, 0},
		{"500", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }, cloud.KindUnreachable, 0},
		{"418", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(418) }, cloud.KindUnexpectedResponse, 0},
		{"malformed", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("{not json " + sentinel)) }, cloud.KindUnexpectedResponse, 0},
		{"success false", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"success":false,"errors":[{"message":"` + sentinel + `"}],"result":[]}`))
		}, cloud.KindUnexpectedResponse, 0},
		{"oversize", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"success":true,"result":[],"pad":"`))
			_, _ = w.Write([]byte(strings.Repeat("a", 4<<20+10)))
			_, _ = w.Write([]byte(`"}`))
		}, cloud.KindUnexpectedResponse, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(c.h))
			defer srv.Close()
			p := newP(srv)
			for _, call := range []func() error{
				func() error { _, e := p.Verify(context.Background(), tok()); return e },
				func() error { _, e := p.Discover(context.Background(), tok(), cloud.DefaultLimits); return e },
			} {
				err := call()
				k, ok := cloud.KindOf(err)
				if !ok || k != c.kind {
					t.Fatalf("err=%v", err)
				}
				pe := err.(*cloud.ProviderError)
				if pe.RetryAfter != c.retry {
					t.Fatalf("retry=%v", pe.RetryAfter)
				}
				if strings.Contains(err.Error(), sentinel) || strings.Contains(fmt.Sprintf("%v %+v", err, err), sentinel) {
					t.Fatal("token leaked in error")
				}
			}
		})
	}
}

func TestRedirectNotFollowed(t *testing.T) {
	var hits int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		write(w, []rec{}, 1)
	}))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/zones", http.StatusFound)
	}))
	defer srv.Close()
	p := New(WithBaseURL(srv.URL), WithHTTPClient(&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}))
	_, err := p.Discover(context.Background(), tok(), cloud.DefaultLimits)
	if k, _ := cloud.KindOf(err); k != cloud.KindUnexpectedResponse {
		t.Fatalf("err=%v", err)
	}
	if atomic.LoadInt32(&hits) != 0 {
		t.Fatal("redirect was followed")
	}
	// The default client must also refuse redirects.
	if New().client.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("default client follows redirects")
	}
}

func TestContextTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()
	_, err := newP(srv).Discover(context.Background(), tok(), cloud.Limits{MaxRequests: 5, MaxItems: 5, Timeout: 50 * time.Millisecond})
	if k, _ := cloud.KindOf(err); k != cloud.KindUnreachable {
		t.Fatalf("err=%v", err)
	}
}

func TestMeta(t *testing.T) {
	p := New()
	if p.ID() != domain.CloudProviderCloudflare || p.Label() != "Cloudflare" || !strings.Contains(p.Permissions(), "API Tokens > Read") {
		t.Fatal("meta")
	}
}
