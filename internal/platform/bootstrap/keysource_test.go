package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/pkg/crypto"
)

const ksKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func clearKeyEnv(t *testing.T) {
	for _, k := range []string{"KEY_PROVIDER", "VAULT_ADDR", "VAULT_TOKEN", "VAULT_TOKEN_FILE", "VAULT_KV_PATH", "VAULT_KV_MOUNT", "APP_SECRET_KEY", "ERASURE_FINGERPRINT_KEY"} {
		t.Setenv(k, "")
	}
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })
}

// FR-001: default path unchanged, same messages.
func TestInitKeySource_EnvDefault(t *testing.T) {
	clearKeyEnv(t)
	err := InitKeySource()
	require.Error(t, err)
	assert.Equal(t, "APP_SECRET_KEY is required", err.Error())

	t.Setenv("APP_SECRET_KEY", "tooshort")
	err = InitKeySource()
	require.Error(t, err)
	assert.Equal(t, "APP_SECRET_KEY must be a 64-character hex string", err.Error())

	t.Setenv("APP_SECRET_KEY", ksKey)
	require.NoError(t, InitKeySource())
	enc, err := crypto.Encrypt("x")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(enc, "ogv1:env:"))
}

// FR-006: every Vault failure class names the faulty setting, no secret.
func TestInitKeySource_VaultFailuresNameTheSetting(t *testing.T) {
	clearKeyEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer srv.Close()
	const tok = "s.TOPSECRETTOKEN"

	cases := map[string]struct {
		env  map[string]string
		want string
	}{
		"rejected token": {map[string]string{"VAULT_ADDR": srv.URL, "VAULT_TOKEN": tok, "VAULT_KV_PATH": "ogoune"}, "VAULT_TOKEN"},
		"missing path":   {map[string]string{"VAULT_ADDR": srv.URL, "VAULT_TOKEN": tok}, "VAULT_KV_PATH"},
		"unreachable":    {map[string]string{"VAULT_ADDR": "http://127.0.0.1:1", "VAULT_TOKEN": tok, "VAULT_KV_PATH": "ogoune"}, "VAULT_ADDR"},
		"bad provider":   {map[string]string{"KEY_PROVIDER": "nope"}, "KEY_PROVIDER"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			err := InitKeySource()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
			assert.NotContains(t, err.Error(), tok)
		})
	}
}

func TestCheckFingerprintKey(t *testing.T) {
	clearKeyEnv(t)
	repo := fake.NewErasureFake()
	ctx := context.Background()

	// A key resolves (APP_SECRET_KEY, pre-097 behaviour): fine either way.
	t.Setenv("APP_SECRET_KEY", ksKey)
	require.NoError(t, CheckFingerprintKey(ctx, repo))

	// No key at all and no record yet: warn only.
	t.Setenv("APP_SECRET_KEY", "")
	require.NoError(t, CheckFingerprintKey(ctx, repo))

	// No key and a record exists: refuse, naming the setting.
	require.NoError(t, repo.Apply(ctx, domain.ErasurePlan{Record: domain.ErasureRecord{SubjectFingerprint: "fp"}}))
	err := CheckFingerprintKey(ctx, repo)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ERASURE_FINGERPRINT_KEY")

	// Pinning the key fixes it.
	t.Setenv("ERASURE_FINGERPRINT_KEY", ksKey)
	require.NoError(t, CheckFingerprintKey(ctx, repo))
}
