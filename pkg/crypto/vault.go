package crypto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// VaultConfig configures the HashiCorp Vault KV v2 key source.
type VaultConfig struct {
	Addr      string // VAULT_ADDR
	Token     string // VAULT_TOKEN
	TokenFile string // VAULT_TOKEN_FILE (wins over Token; re-read per request)
	Namespace string // VAULT_NAMESPACE (optional)
	Mount     string // VAULT_KV_MOUNT (default "secret")
	Path      string // VAULT_KV_PATH
	CacheTTL  time.Duration
	StaleMax  time.Duration
	Timeout   time.Duration

	// Test seams.
	HTTPClient *http.Client
	Now        func() time.Time
}

// VaultKeyring serves the data key stored in a Vault KV v2 secret
// (fields data_key, optional fingerprint_key). The key id is "v<KV version>".
// Keys are cached; during an outage the cached key keeps serving until
// StaleMax, then operations fail closed.
type VaultKeyring struct {
	cfg VaultConfig

	mu          sync.Mutex
	curID       string
	curKey      []byte
	fpKey       []byte
	lastRefresh time.Time // last attempt that was due
	lastSuccess time.Time
	degraded    bool
	byVersion   map[string][]byte // immutable per KV version
}

const (
	defaultVaultMount    = "secret"
	defaultVaultCacheTTL = 5 * time.Minute
	defaultVaultStaleMax = time.Hour
	defaultVaultTimeout  = 10 * time.Second
)

// NewVaultKeyring validates the configuration and performs the startup fetch.
// Any error names the faulty setting and never contains secret material.
func NewVaultKeyring(cfg VaultConfig) (*VaultKeyring, error) {
	if cfg.Mount == "" {
		cfg.Mount = defaultVaultMount
	}
	if cfg.CacheTTL <= 0 {
		cfg.CacheTTL = defaultVaultCacheTTL
	}
	if cfg.StaleMax <= 0 {
		cfg.StaleMax = defaultVaultStaleMax
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultVaultTimeout
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{}
	}
	if err := validateVaultAddr(cfg.Addr); err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.Path) == "" {
		return nil, errors.New("VAULT_KV_PATH is required when Vault is the key source")
	}
	if cfg.Token == "" && cfg.TokenFile == "" {
		return nil, errors.New("VAULT_TOKEN or VAULT_TOKEN_FILE is required when Vault is the key source")
	}
	v := &VaultKeyring{cfg: cfg, byVersion: map[string][]byte{}}
	if err := v.refreshLocked(); err != nil {
		return nil, err
	}
	return v, nil
}

func validateVaultAddr(addr string) error {
	u, err := url.Parse(addr)
	if addr == "" || err != nil || u.Host == "" {
		return errors.New("VAULT_ADDR must be an absolute URL such as https://vault.example:8200")
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		h := u.Hostname()
		if h == "localhost" || net.ParseIP(h).IsLoopback() {
			return nil
		}
		return errors.New("VAULT_ADDR must use https (http is only allowed for loopback)")
	}
	return errors.New("VAULT_ADDR must use https")
}

func (v *VaultKeyring) token() (string, error) {
	if v.cfg.TokenFile != "" {
		b, err := os.ReadFile(v.cfg.TokenFile)
		if err != nil {
			return "", errors.New("VAULT_TOKEN_FILE cannot be read")
		}
		t := strings.TrimSpace(string(b))
		if t == "" {
			return "", errors.New("VAULT_TOKEN_FILE is empty")
		}
		return t, nil
	}
	return v.cfg.Token, nil
}

type kvResponse struct {
	Data struct {
		Data     map[string]any `json:"data"`
		Metadata struct {
			Version int `json:"version"`
		} `json:"metadata"`
	} `json:"data"`
}

// fetch reads the secret (latest when version == 0).
func (v *VaultKeyring) fetch(version int) (kvResponse, error) {
	var out kvResponse
	tok, err := v.token()
	if err != nil {
		return out, err
	}
	u := strings.TrimRight(v.cfg.Addr, "/") + "/v1/" + strings.Trim(v.cfg.Mount, "/") + "/data/" + strings.Trim(v.cfg.Path, "/")
	if version > 0 {
		u += "?version=" + strconv.Itoa(version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), v.cfg.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return out, errors.New("VAULT_ADDR / VAULT_KV_PATH produce an invalid request")
	}
	req.Header.Set("X-Vault-Token", tok)
	if v.cfg.Namespace != "" {
		req.Header.Set("X-Vault-Namespace", v.cfg.Namespace)
	}
	resp, err := v.cfg.HTTPClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return out, errors.New("VAULT_ADDR unreachable: timeout")
		}
		return out, errors.New("VAULT_ADDR unreachable")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusOK:
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return out, fmt.Errorf("VAULT_TOKEN rejected by Vault (HTTP %d): check the token and its read permission on the key path", resp.StatusCode)
	case resp.StatusCode == http.StatusNotFound:
		return out, errors.New("VAULT_KV_PATH not found (check VAULT_KV_MOUNT, VAULT_KV_PATH and that the mount is KV v2)")
	default:
		return out, fmt.Errorf("Vault returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return out, errors.New("Vault response is not a KV v2 secret")
	}
	return out, nil
}

func keyFromField(data map[string]any, field string, required bool) ([]byte, error) {
	raw, ok := data[field].(string)
	if !ok || raw == "" {
		if required {
			return nil, fmt.Errorf("Vault secret has no %q field", field)
		}
		return nil, nil
	}
	k, err := parseHexKey(field, raw)
	if err != nil {
		// parseHexKey messages name the field only, never the value.
		return nil, fmt.Errorf("Vault secret field %q is malformed: must be a 64-character hex string", field)
	}
	return k, nil
}

// refreshLocked fetches the latest version. Caller holds mu (or is the constructor).
func (v *VaultKeyring) refreshLocked() error {
	resp, err := v.fetch(0)
	if err != nil {
		return err
	}
	key, err := keyFromField(resp.Data.Data, "data_key", true)
	if err != nil {
		return err
	}
	fp, err := keyFromField(resp.Data.Data, "fingerprint_key", false)
	if err != nil {
		return err
	}
	id := "v" + strconv.Itoa(resp.Data.Metadata.Version)
	v.curID, v.curKey, v.fpKey = id, key, fp
	v.byVersion[id] = key
	now := v.cfg.Now()
	v.lastRefresh, v.lastSuccess = now, now
	if v.degraded {
		slog.Info("Vault key source recovered")
		v.degraded = false
	}
	return nil
}

func (v *VaultKeyring) ensureFreshLocked() error {
	now := v.cfg.Now()
	if now.Sub(v.lastRefresh) >= v.cfg.CacheTTL {
		if err := v.refreshLocked(); err != nil {
			v.lastRefresh = now // retry once per TTL, not on every call
			v.degraded = true
			if now.Sub(v.lastSuccess) > v.cfg.StaleMax {
				slog.Error("Vault key source unavailable beyond the allowed stale window; encryption operations now fail", "error", err.Error())
			} else {
				slog.Warn("Vault key refresh failed; serving the cached key", "error", err.Error())
			}
		}
	}
	if v.degraded && now.Sub(v.lastSuccess) > v.cfg.StaleMax {
		return errors.New("encryption key unavailable: Vault has been unreachable beyond the allowed stale window (VAULT_KEY_STALE_MAX)")
	}
	return nil
}

// Current returns the newest key and its id.
func (v *VaultKeyring) Current() (string, []byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ensureFreshLocked(); err != nil {
		return "", nil, err
	}
	return v.curID, v.curKey, nil
}

// ByID returns the key for an id such as "v3".
func (v *VaultKeyring) ByID(id string) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if k, ok := v.byVersion[id]; ok {
		return k, nil
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "v"))
	if err != nil || !strings.HasPrefix(id, "v") || n <= 0 {
		return nil, ErrKeyNotAvailable
	}
	resp, err := v.fetch(n)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKeyNotAvailable, err)
	}
	k, err := keyFromField(resp.Data.Data, "data_key", true)
	if err != nil {
		return nil, err
	}
	v.byVersion[id] = k
	return k, nil
}

// Legacy: Vault holds no legacy (unversioned) key; see LayeredKeyring.
func (v *VaultKeyring) Legacy() ([]byte, error) {
	return nil, errors.New("legacy key (APP_SECRET_KEY) not configured")
}

// FingerprintKey returns the optional fingerprint_key field.
func (v *VaultKeyring) FingerprintKey() ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ensureFreshLocked(); err != nil {
		return nil, err
	}
	return v.fpKey, nil
}

// Degraded reports whether the last refresh failed.
func (v *VaultKeyring) Degraded() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.degraded
}
