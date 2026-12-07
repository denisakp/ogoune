package crypto

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	vaultTok  = "s.SUPERSECRETTOKEN"
	vaultKeyA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	vaultKeyB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	vaultFP   = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

type fakeVault struct {
	srv      *httptest.Server
	mu       sync.Mutex
	versions map[int]map[string]any
	latest   int
	status   int // forced status when non-zero
	hits     atomic.Int64
}

func newFakeVault(t *testing.T) *fakeVault {
	f := &fakeVault{versions: map[int]map[string]any{1: {"data_key": vaultKeyA, "fingerprint_key": vaultFP}}, latest: 1}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("X-Vault-Token") != vaultTok {
			w.WriteHeader(403)
			return
		}
		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}
		if r.URL.Path != "/v1/secret/data/ogoune" {
			w.WriteHeader(404)
			return
		}
		ver := f.latest
		if q := r.URL.Query().Get("version"); q != "" {
			fmt.Sscan(q, &ver)
		}
		d, ok := f.versions[ver]
		if !ok {
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"data": d, "metadata": map[string]any{"version": ver}}})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeVault) set(status int) { f.mu.Lock(); f.status = status; f.mu.Unlock() }
func (f *fakeVault) rotate(key string) {
	f.mu.Lock()
	f.latest++
	f.versions[f.latest] = map[string]any{"data_key": key}
	f.mu.Unlock()
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func vcfg(f *fakeVault, c *clock) VaultConfig {
	return VaultConfig{Addr: f.srv.URL, Token: vaultTok, Path: "ogoune", CacheTTL: time.Minute, StaleMax: 10 * time.Minute, Timeout: 2 * time.Second, Now: c.now}
}

func captureLogs(t *testing.T) *bytes.Buffer {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func assertNoSecrets(t *testing.T, s string) {
	t.Helper()
	for _, bad := range []string{vaultTok, vaultKeyA, vaultKeyB, vaultFP} {
		if strings.Contains(s, bad) {
			t.Fatalf("secret leaked in %q", s)
		}
	}
}

func TestVaultHappyPathAndRoundTrip(t *testing.T) {
	f := newFakeVault(t)
	c := &clock{time.Unix(1000, 0)}
	vk, err := NewVaultKeyring(vcfg(f, c))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_SECRET_KEY", "")
	SetGlobalKeyring(vk)
	defer SetGlobalKeyring(EnvKeyring())
	enc, err := Encrypt("hello")
	if err != nil || !strings.HasPrefix(enc, "ogv1:v1:") {
		t.Fatalf("%q %v", enc, err)
	}
	if got, err := Decrypt(enc); err != nil || got != "hello" {
		t.Fatalf("%q %v", got, err)
	}
	fp, err := vk.FingerprintKey()
	if err != nil || len(fp) != 32 {
		t.Fatalf("fingerprint key: %v", err)
	}
}

func TestVaultCachesNoPerOperationCall(t *testing.T) {
	f := newFakeVault(t)
	c := &clock{time.Unix(1000, 0)}
	vk, _ := NewVaultKeyring(vcfg(f, c))
	base := f.hits.Load()
	for i := 0; i < 200; i++ {
		if _, _, err := vk.Current(); err != nil {
			t.Fatal(err)
		}
	}
	if f.hits.Load() != base {
		t.Fatalf("Vault called %d extra times within the TTL", f.hits.Load()-base)
	}
	c.t = c.t.Add(2 * time.Minute)
	_, _, _ = vk.Current()
	if f.hits.Load() != base+1 {
		t.Fatalf("expected exactly one refresh after TTL, got %d", f.hits.Load()-base)
	}
}

func TestVaultStartupFailuresNameTheSetting(t *testing.T) {
	f := newFakeVault(t)
	c := &clock{time.Unix(1000, 0)}
	logs := captureLogs(t)
	cases := []struct {
		name   string
		mutate func(*VaultConfig)
		status int
		want   string
	}{
		{"bad token", func(c *VaultConfig) { c.Token = "wrong-token" }, 0, "VAULT_TOKEN"},
		{"missing path", func(c *VaultConfig) { c.Path = "nope" }, 0, "VAULT_KV_PATH"},
		{"no addr", func(c *VaultConfig) { c.Addr = "" }, 0, "VAULT_ADDR"},
		{"http remote", func(c *VaultConfig) { c.Addr = "http://vault.example.com" }, 0, "https"},
		{"unreachable", func(c *VaultConfig) { c.Addr = "http://127.0.0.1:1" }, 0, "VAULT_ADDR unreachable"},
		{"no token", func(c *VaultConfig) { c.Token = "" }, 0, "VAULT_TOKEN"},
		{"server error", func(c *VaultConfig) {}, 500, "HTTP 500"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f.set(tc.status)
			defer f.set(0)
			cfg := vcfg(f, c)
			tc.mutate(&cfg)
			_, err := NewVaultKeyring(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %v", tc.want, err)
			}
			assertNoSecrets(t, err.Error())
		})
	}
	assertNoSecrets(t, logs.String())
}

func TestVaultMalformedKey(t *testing.T) {
	f := newFakeVault(t)
	f.versions[1]["data_key"] = "zz-not-hex-" + vaultKeyA[:10]
	_, err := NewVaultKeyring(vcfg(f, &clock{time.Unix(1, 0)}))
	if err == nil || !strings.Contains(err.Error(), "data_key") {
		t.Fatalf("got %v", err)
	}
	assertNoSecrets(t, err.Error())
	delete(f.versions[1], "data_key")
	if _, err = NewVaultKeyring(vcfg(f, &clock{time.Unix(1, 0)})); err == nil || !strings.Contains(err.Error(), "data_key") {
		t.Fatalf("missing field: %v", err)
	}
}

func TestVaultStartupBoundedBy10s(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(3 * time.Second) }))
	defer slow.Close()
	start := time.Now()
	_, err := NewVaultKeyring(VaultConfig{Addr: slow.URL, Token: vaultTok, Path: "ogoune", Timeout: 300 * time.Millisecond})
	if err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("got %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("startup failure not bounded by the timeout")
	}
	// Default timeout is the documented 10 s ceiling (SC-008).
	if defaultVaultTimeout > 10*time.Second {
		t.Fatal("default timeout above SC-008")
	}
}

func TestVaultOutageServesStaleThenFailsClosed(t *testing.T) {
	f := newFakeVault(t)
	c := &clock{time.Unix(1000, 0)}
	logs := captureLogs(t)
	vk, _ := NewVaultKeyring(vcfg(f, c))
	f.set(503)

	c.t = c.t.Add(2 * time.Minute) // past TTL, inside stale window
	id, key, err := vk.Current()
	if err != nil || id != "v1" || len(key) != 32 {
		t.Fatalf("stale window must keep serving: %v", err)
	}
	if !vk.Degraded() || !strings.Contains(logs.String(), "serving the cached key") {
		t.Fatal("degraded state and WARN expected")
	}

	c.t = c.t.Add(20 * time.Minute) // beyond stale max
	if _, _, err := vk.Current(); err == nil {
		t.Fatal("must fail closed beyond the stale window")
	}
	if _, _, err := vk.Current(); err == nil { // within TTL of the failed refresh
		t.Fatal("must keep failing closed, not serve the stale key again")
	}
	assertNoSecrets(t, logs.String())

	f.set(0) // recovery
	c.t = c.t.Add(2 * time.Minute)
	if _, _, err := vk.Current(); err != nil || vk.Degraded() {
		t.Fatalf("recovery: %v", err)
	}
	if !strings.Contains(logs.String(), "recovered") {
		t.Fatal("recovery must be logged")
	}
}

func TestVaultTokenRevokedMidRun(t *testing.T) {
	f := newFakeVault(t)
	c := &clock{time.Unix(1000, 0)}
	vk, _ := NewVaultKeyring(vcfg(f, c))
	f.set(403)
	c.t = c.t.Add(2 * time.Minute)
	if _, _, err := vk.Current(); err != nil {
		t.Fatalf("cached key still serves after revocation: %v", err)
	}
	c.t = c.t.Add(30 * time.Minute)
	if _, _, err := vk.Current(); err == nil {
		t.Fatal("must fail closed")
	}
}

func TestVaultRotationKeepsOldIDReadable(t *testing.T) {
	f := newFakeVault(t)
	c := &clock{time.Unix(1000, 0)}
	vk, _ := NewVaultKeyring(vcfg(f, c))
	SetGlobalKeyring(vk)
	defer SetGlobalKeyring(EnvKeyring())
	old, _ := Encrypt("under-v1")

	f.rotate(vaultKeyB)
	c.t = c.t.Add(2 * time.Minute)
	id, _, _ := vk.Current()
	if id != "v2" {
		t.Fatalf("current id %q", id)
	}
	nw, _ := Encrypt("under-v2")
	if !strings.HasPrefix(nw, "ogv1:v2:") {
		t.Fatalf("%q", nw)
	}
	// A fresh process only knows v2 in cache; v1 must be fetched by version.
	vk2, _ := NewVaultKeyring(vcfg(f, c))
	SetGlobalKeyring(vk2)
	if got, err := Decrypt(old); err != nil || got != "under-v1" {
		t.Fatalf("old id: %q %v", got, err)
	}
	if got, err := Decrypt(nw); err != nil || got != "under-v2" {
		t.Fatalf("new id: %q %v", got, err)
	}
	if _, err := vk2.ByID("v99"); err == nil {
		t.Fatal("unknown id must fail")
	}
	if _, err := vk2.ByID("bogus"); err == nil {
		t.Fatal("malformed id must fail")
	}
}

func TestVaultTokenFilePreferredAndReread(t *testing.T) {
	f := newFakeVault(t)
	c := &clock{time.Unix(1000, 0)}
	tf := filepath.Join(t.TempDir(), "tok")
	_ = os.WriteFile(tf, []byte(vaultTok+"\n"), 0o600)
	cfg := vcfg(f, c)
	cfg.Token, cfg.TokenFile = "ignored", tf
	vk, err := NewVaultKeyring(cfg)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(tf, []byte("rotated-bad"), 0o600)
	c.t = c.t.Add(2 * time.Minute)
	if _, _, err := vk.Current(); err != nil { // stale window absorbs it, but the file was re-read
		t.Fatal(err)
	}
	if !vk.Degraded() {
		t.Fatal("token file must be re-read per refresh")
	}
	cfg.TokenFile = filepath.Join(t.TempDir(), "missing")
	if _, err := NewVaultKeyring(cfg); err == nil || !strings.Contains(err.Error(), "VAULT_TOKEN_FILE") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadKeyringFromEnv(t *testing.T) {
	f := newFakeVault(t)
	for _, k := range []string{"KEY_PROVIDER", "VAULT_ADDR", "VAULT_TOKEN", "VAULT_TOKEN_FILE", "VAULT_KV_PATH", "VAULT_KV_MOUNT", "VAULT_KEY_CACHE_TTL", "VAULT_KEY_STALE_MAX", "VAULT_TIMEOUT", "APP_SECRET_KEY", "ERASURE_FINGERPRINT_KEY"} {
		t.Setenv(k, "")
	}
	// default env path
	t.Setenv("APP_SECRET_KEY", testKey)
	r, err := LoadKeyringFromEnv()
	if err != nil || r.Source != "env" || len(r.Warnings) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	// vault + env both: vault wins, one warning, env still reads old values
	t.Setenv("VAULT_ADDR", f.srv.URL)
	t.Setenv("VAULT_TOKEN", vaultTok)
	t.Setenv("VAULT_KV_PATH", "ogoune")
	r, err = LoadKeyringFromEnv()
	if err != nil || r.Source != "vault" || len(r.Warnings) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	if id, _, _ := r.Keyring.Current(); id != "v1" {
		t.Fatalf("vault must be current, got %q", id)
	}
	assertNoSecrets(t, strings.Join(r.Warnings, " "))
	// vault alone, no env key
	t.Setenv("APP_SECRET_KEY", "")
	if r, err = LoadKeyringFromEnv(); err != nil || len(r.Warnings) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	// bad settings
	t.Setenv("VAULT_KEY_CACHE_TTL", "soon")
	if _, err = LoadKeyringFromEnv(); err == nil || !strings.Contains(err.Error(), "VAULT_KEY_CACHE_TTL") {
		t.Fatalf("%v", err)
	}
	t.Setenv("VAULT_KEY_CACHE_TTL", "")
	t.Setenv("KEY_PROVIDER", "kms")
	if _, err = LoadKeyringFromEnv(); err == nil || !strings.Contains(err.Error(), "KEY_PROVIDER") {
		t.Fatalf("%v", err)
	}
	// explicit env mode ignores Vault and still validates the env key
	t.Setenv("KEY_PROVIDER", "env")
	if _, err = LoadKeyringFromEnv(); err == nil || !strings.Contains(err.Error(), "APP_SECRET_KEY") {
		t.Fatalf("%v", err)
	}
}
