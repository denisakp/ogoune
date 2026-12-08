package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/denisakp/ogoune/pkg/agentwire"
)

func TestLoadProbeConfig(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if _, err := loadProbeConfig(env(map[string]string{})); err == nil {
		t.Fatal("missing url must fail")
	}
	if _, err := loadProbeConfig(env(map[string]string{"OGOUNE_URL": "https://x", "OGOUNE_LOCATION_TOKEN": "ag_live_x"})); err == nil {
		t.Fatal("host credential must be refused")
	}
	if _, err := loadProbeConfig(env(map[string]string{"OGOUNE_URL": "https://x/", "OGOUNE_LOCATION_TOKEN": "lc_live_abc"})); err != nil {
		t.Fatal(err)
	}
}

func TestProbeRunsRequestAndReports(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	defer target.Close()

	var mu sync.Mutex
	var got []agentwire.ProbeResult
	served := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer lc_live_test" {
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/api/v1/probe/work":
			mu.Lock()
			first := !served
			served = true
			mu.Unlock()
			if !first {
				time.Sleep(50 * time.Millisecond)
				w.WriteHeader(204)
				return
			}
			_ = json.NewEncoder(w).Encode(agentwire.ProbeWork{SchemaVersion: 1, Requests: []agentwire.ProbeRequest{
				{ID: "r1", RoundID: "x", DeadlineMs: 5000, Monitor: agentwire.ProbeMonitor{ID: "m", Type: "tcp", Target: "127.0.0.1:1", TimeoutSeconds: 2}},
			}})
		case "/api/v1/probe/results":
			var res agentwire.ProbeResult
			_ = json.NewDecoder(r.Body).Decode(&res)
			mu.Lock()
			got = append(got, res)
			mu.Unlock()
		}
	}))
	defer srv.Close()

	p := newProber(probeConfig{BaseURL: srv.URL, Token: "lc_live_test"}, srv.Client())
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	go func() {
		for {
			mu.Lock()
			n := len(got)
			mu.Unlock()
			if n > 0 {
				cancel()
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	_ = p.Run(ctx)
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 || got[0].RequestID != "r1" || got[0].Status != "down" {
		t.Fatalf("unexpected results: %+v", got)
	}
}

func TestProbeUnsupportedTypeIsNotReported(t *testing.T) {
	p := newProber(probeConfig{}, http.DefaultClient)
	if _, err := p.run(context.Background(), agentwire.ProbeRequest{Monitor: agentwire.ProbeMonitor{Type: "protocol"}}); err == nil {
		t.Fatal("unsupported type must not produce a result")
	}
}
