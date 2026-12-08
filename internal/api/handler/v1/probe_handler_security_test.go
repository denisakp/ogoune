package v1_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1 "github.com/denisakp/ogoune/internal/api/handler/v1"
	"github.com/denisakp/ogoune/internal/api/middleware"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/agentwire"
)

type probeRig struct {
	locs   *fake.LocationFake
	res    *fake.ResourceFake
	svc    *service.LocationService
	router *chi.Mux
}

func newProbeRig(t *testing.T) *probeRig {
	t.Helper()
	locs := fake.NewLocationFake()
	res := fake.NewResourceFake()
	svc := service.NewLocationService(locs, res)
	ph := v1.NewProbeHandler(locs, res)
	ph.SetTiming(60*time.Millisecond, 10*time.Millisecond)
	r := chi.NewRouter()
	r.Route("/probe", func(r chi.Router) {
		r.Use(middleware.LocationCredentialAuth(svc))
		r.Get("/work", ph.Work)
		r.Post("/results", ph.Results)
	})
	return &probeRig{locs: locs, res: res, svc: svc, router: r}
}

func (p *probeRig) do(method, path, token string, body any) *httptest.ResponseRecorder {
	var b bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&b).Encode(body)
	}
	req := httptest.NewRequest(method, path, &b)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	p.router.ServeHTTP(w, req)
	return w
}

func TestProbe_RefusesMissingInvalidAndRevokedCredentials(t *testing.T) {
	p := newProbeRig(t)
	ctx := context.Background()
	loc, raw, err := p.svc.Create(ctx, "eu")
	require.NoError(t, err)

	assert.Equal(t, 401, p.do("GET", "/probe/work", "", nil).Code)
	assert.Equal(t, 401, p.do("GET", "/probe/work", "lc_live_nope", nil).Code)
	assert.Equal(t, 401, p.do("GET", "/probe/work", "ag_live_hostcred", nil).Code, "a host credential is not a probe credential")
	assert.Equal(t, 401, p.do("POST", "/probe/results", "", agentwire.ProbeResult{SchemaVersion: 1}).Code)
	assert.Equal(t, 204, p.do("GET", "/probe/work", raw, nil).Code)

	// Disabled: refused on the very next request.
	off := false
	_, err = p.svc.Update(ctx, loc.ID, nil, &off)
	require.NoError(t, err)
	assert.Equal(t, 401, p.do("GET", "/probe/work", raw, nil).Code)

	// Re-enabled, then rotated: the old credential stops working at once.
	on := true
	_, err = p.svc.Update(ctx, loc.ID, nil, &on)
	require.NoError(t, err)
	_, fresh, err := p.svc.RotateCredential(ctx, loc.ID)
	require.NoError(t, err)
	assert.Equal(t, 401, p.do("GET", "/probe/work", raw, nil).Code)
	assert.Equal(t, 204, p.do("GET", "/probe/work", fresh, nil).Code)
}

func TestProbe_ResultsAreScopedAndIdempotent(t *testing.T) {
	p := newProbeRig(t)
	ctx := context.Background()
	_, tokA, _ := p.svc.Create(ctx, "a")
	b, tokB, _ := p.svc.Create(ctx, "b")
	_ = b

	round := &domain.CheckRound{ID: "r1", ResourceID: "m1", StartedAt: time.Now(), Required: 1, Total: 2}
	require.NoError(t, p.locs.CreateRound(ctx, round))
	la, _ := p.svc.List(ctx)
	var aID string
	for _, l := range la {
		if l.Name == "a" {
			aID = l.ID
		}
	}
	req := &domain.LocationRequest{ID: "q1", RoundID: "r1", ResourceID: "m1", LocationID: aID, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute)}
	require.NoError(t, p.locs.EnqueueRequest(ctx, req))

	body := agentwire.ProbeResult{SchemaVersion: 1, RequestID: "q1", Status: "down", ResponseTimeMs: 10, Cause: "timeout"}
	// Another location cannot answer for a: indistinguishable from unknown.
	assert.Equal(t, 404, p.do("POST", "/probe/results", tokB, body).Code)
	assert.Equal(t, 200, p.do("POST", "/probe/results", tokA, body).Code)
	dup := p.do("POST", "/probe/results", tokA, body)
	assert.Equal(t, 200, dup.Code)
	assert.Contains(t, dup.Body.String(), `"duplicate":true`)

	rs, _ := p.locs.ListResults(ctx, "r1")
	assert.Len(t, rs, 1)

	// Wrong schema version and bad status are rejected, nothing stored.
	assert.Equal(t, 400, p.do("POST", "/probe/results", tokA, agentwire.ProbeResult{SchemaVersion: 99, RequestID: "q1", Status: "up"}).Code)
	assert.Equal(t, 400, p.do("POST", "/probe/results", tokA, agentwire.ProbeResult{SchemaVersion: 1, RequestID: "q1", Status: "maybe"}).Code)
}

// A probe is sent a monitor's stored credential only where the operator allowed
// it for that exact monitor and location.
func TestProbe_CredentialOnlyWhenAllowed(t *testing.T) {
	for _, allow := range []bool{false, true} {
		p := newProbeRig(t)
		ctx := context.Background()
		loc, raw, _ := p.svc.Create(ctx, "eu")
		res := &domain.Resource{Name: "db", Type: domain.ResourceHTTP, Target: "https://x", IsActive: true, Timeout: 5,
			Credential: &domain.ResourceCredential{Username: "u", Password: []byte("topsecret")}}
		created, err := p.res.Create(ctx, res)
		require.NoError(t, err)
		created.Credential = res.Credential
		require.NoError(t, p.locs.ReplaceAssignments(ctx, created.ID, []domain.ResourceLocation{{LocationID: loc.ID, AllowCredentials: allow}}, nil))
		require.NoError(t, p.locs.CreateRound(ctx, &domain.CheckRound{ID: "r", ResourceID: created.ID, StartedAt: time.Now(), Required: 1, Total: 1}))
		require.NoError(t, p.locs.EnqueueRequest(ctx, &domain.LocationRequest{ID: "q", RoundID: "r", ResourceID: created.ID, LocationID: loc.ID, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute)}))

		w := p.do("GET", "/probe/work", raw, nil)
		require.Equal(t, 200, w.Code)
		var work agentwire.ProbeWork
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &work))
		require.Len(t, work.Requests, 1)
		if allow {
			assert.NotNil(t, work.Requests[0].Credential)
		} else {
			assert.Nil(t, work.Requests[0].Credential)
			assert.NotContains(t, w.Body.String(), "topsecret")
		}
	}
}

// A probe disabled while its long-poll is open is refused without waiting for
// the poll to time out (T037).
func TestProbe_DisabledDuringLongPollIsRefused(t *testing.T) {
	p := newProbeRig(t)
	ph := v1.NewProbeHandler(p.locs, p.res)
	ph.SetTiming(2*time.Second, 10*time.Millisecond)
	r := chi.NewRouter()
	r.Route("/probe", func(r chi.Router) {
		r.Use(middleware.LocationCredentialAuth(p.svc))
		r.Get("/work", ph.Work)
	})
	ctx := context.Background()
	loc, raw, _ := p.svc.Create(ctx, "eu")

	go func() {
		time.Sleep(60 * time.Millisecond)
		off := false
		_, _ = p.svc.Update(ctx, loc.ID, nil, &off)
	}()
	req := httptest.NewRequest("GET", "/probe/work", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	w := httptest.NewRecorder()
	start := time.Now()
	r.ServeHTTP(w, req)
	assert.Equal(t, 401, w.Code)
	assert.Less(t, time.Since(start), time.Second)
}

// Two processes using one cloned credential never both run the same request:
// the claim is taken once (T038).
func TestProbe_ClonedProbeClaimsOnce(t *testing.T) {
	p := newProbeRig(t)
	ctx := context.Background()
	loc, raw, _ := p.svc.Create(ctx, "eu")
	res, err := p.res.Create(ctx, &domain.Resource{Name: "m", Type: domain.ResourceHTTP, Target: "https://x", IsActive: true, Timeout: 5})
	require.NoError(t, err)
	require.NoError(t, p.locs.ReplaceAssignments(ctx, res.ID, []domain.ResourceLocation{{LocationID: loc.ID}}, nil))
	require.NoError(t, p.locs.CreateRound(ctx, &domain.CheckRound{ID: "r", ResourceID: res.ID, StartedAt: time.Now(), Required: 1, Total: 1}))
	require.NoError(t, p.locs.EnqueueRequest(ctx, &domain.LocationRequest{ID: "q", RoundID: "r", ResourceID: res.ID, LocationID: loc.ID, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute)}))

	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() { codes <- p.do("GET", "/probe/work", raw, nil).Code }()
	}
	a, b := <-codes, <-codes
	assert.ElementsMatch(t, []int{200, 204}, []int{a, b})
}

// The instance times a result itself, and a result after the round closed is
// kept as late without changing the decision (T038, FR-014).
func TestProbe_ServerClockAndLateResults(t *testing.T) {
	p := newProbeRig(t)
	ctx := context.Background()
	loc, raw, _ := p.svc.Create(ctx, "eu")
	require.NoError(t, p.locs.CreateRound(ctx, &domain.CheckRound{ID: "r", ResourceID: "m", StartedAt: time.Now().Add(-time.Hour), Required: 1, Total: 1}))
	require.NoError(t, p.locs.EnqueueRequest(ctx, &domain.LocationRequest{ID: "q", RoundID: "r", ResourceID: "m", LocationID: loc.ID, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute)}))
	require.NoError(t, p.locs.CloseRound(ctx, "r", domain.RoundOK, time.Now()))

	// The wire format has no probe timestamp at all: nothing to skew.
	body := map[string]any{"schema_version": 1, "request_id": "q", "status": "down", "response_time_ms": 1, "received_at": "1999-01-01T00:00:00Z"}
	require.Equal(t, 200, p.do("POST", "/probe/results", raw, body).Code)

	rs, _ := p.locs.ListResults(ctx, "r")
	require.Len(t, rs, 1)
	assert.True(t, rs[0].Late)
	assert.WithinDuration(t, time.Now(), rs[0].ReceivedAt, 2*time.Second)
	round, _ := p.locs.FindRound(ctx, "r")
	assert.Equal(t, domain.RoundOK, round.Outcome, "a late result never changes the decision")
}

// No credential, token or monitor secret reaches the logs (T036).
func TestProbe_LogsNeverContainSecrets(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)

	p := newProbeRig(t)
	ctx := context.Background()
	loc, raw, _ := p.svc.Create(ctx, "eu")
	res, _ := p.res.Create(ctx, &domain.Resource{Name: "m", Type: domain.ResourceHTTP, Target: "https://x", IsActive: true, Timeout: 5,
		Credential: &domain.ResourceCredential{Username: "u", Password: []byte("monitor-secret-pw")}})
	require.NoError(t, p.locs.ReplaceAssignments(ctx, res.ID, []domain.ResourceLocation{{LocationID: loc.ID, AllowCredentials: true}}, nil))
	require.NoError(t, p.locs.CreateRound(ctx, &domain.CheckRound{ID: "r", ResourceID: res.ID, StartedAt: time.Now(), Required: 1, Total: 1}))
	require.NoError(t, p.locs.EnqueueRequest(ctx, &domain.LocationRequest{ID: "q", RoundID: "r", ResourceID: res.ID, LocationID: loc.ID, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute)}))

	p.do("GET", "/probe/work", raw, nil)
	p.do("POST", "/probe/results", raw, agentwire.ProbeResult{SchemaVersion: 1, RequestID: "q", Status: "down", Cause: "boom"})
	bad := raw[:len(raw)-4] + "xxxx"
	p.do("GET", "/probe/work", bad, nil) // refused: must log the prefix only

	logs := buf.String()
	assert.NotContains(t, logs, raw)
	assert.NotContains(t, logs, bad)
	assert.NotContains(t, logs, "monitor-secret-pw")
	assert.Contains(t, logs, "probe request refused")
}

// The server's write timeout is shorter than the long-poll: an empty poll must
// still be answered (found by running a real probe; recorders hide it).
func TestProbe_LongPollOutlivesServerWriteTimeout(t *testing.T) {
	p := newProbeRig(t)
	ph := v1.NewProbeHandler(p.locs, p.res)
	ph.SetTiming(400*time.Millisecond, 20*time.Millisecond)
	_, raw, _ := p.svc.Create(context.Background(), "eu")
	r := chi.NewRouter()
	r.Route("/probe", func(r chi.Router) {
		r.Use(middleware.LocationCredentialAuth(p.svc))
		r.Get("/work", ph.Work)
	})
	srv := httptest.NewUnstartedServer(r)
	srv.Config.WriteTimeout = 150 * time.Millisecond
	srv.Start()
	defer srv.Close()

	req, _ := http.NewRequest("GET", srv.URL+"/probe/work", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	resp, err := srv.Client().Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, 204, resp.StatusCode)
}
