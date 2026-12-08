package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
)

const e2eOldKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestParseRekeyArgs(t *testing.T) {
	m, err := parseRekeyArgs(nil, io.Discard)
	require.NoError(t, err)
	assert.Equal(t, service.RekeyMigrate, m)
	m, _ = parseRekeyArgs([]string{"--dry-run"}, io.Discard)
	assert.Equal(t, service.RekeyDryRun, m)
	m, _ = parseRekeyArgs([]string{"--verify"}, io.Discard)
	assert.Equal(t, service.RekeyVerify, m)
	_, err = parseRekeyArgs([]string{"--dry-run", "--verify"}, io.Discard)
	assert.Error(t, err)
	_, err = parseRekeyArgs([]string{"extra"}, io.Discard)
	assert.Error(t, err)
	_, err = parseRekeyArgs([]string{"--nope"}, io.Discard)
	assert.Error(t, err)
}

type v2Ring struct{}

func (v2Ring) Current() (string, []byte, error) {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(200 - i)
	}
	return "v2", k, nil
}
func (r v2Ring) ByID(id string) ([]byte, error) {
	if id != "v2" {
		return nil, crypto.ErrKeyNotAvailable
	}
	_, k, _ := r.Current()
	return k, nil
}
func (v2Ring) Legacy() ([]byte, error) { return nil, errors.New("none") }

// SC-002/003/004 end to end on SQLite: seed under the env key, switch the
// current key (env kept as the old one), rekey, verify.
func TestRekeyEndToEnd(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", e2eOldKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })

	fx := internaltest.SetupSQLite(t)
	ctx := context.Background()
	resRepo := store.NewResourceRepositorySQLC(fx.Runtime)
	_, err := resRepo.Create(ctx, &domain.Resource{Base: domain.Base{ID: "e2e-res"}, Name: "r", Type: domain.ResourceHTTP, Target: "https://example.invalid", IsActive: true, Interval: 60, Timeout: 10})
	require.NoError(t, err)
	chRepo := store.NewNotificationChannelRepositorySQLC(fx.Runtime)
	credRepo := store.NewResourceCredentialRepositorySQLC(fx.Runtime)

	var chIDs []string
	for _, n := range []string{"one", "two", "three"} {
		ch := &domain.NotificationChannel{Name: n, Type: domain.NotificationChannelType("webhook"), Config: []byte(`{"u":"` + n + `"}`)}
		require.NoError(t, chRepo.Create(ctx, ch))
		chIDs = append(chIDs, ch.ID)
	}
	require.NoError(t, credRepo.Upsert(ctx, &domain.ResourceCredential{ResourceID: "e2e-res", Username: "u", Password: []byte("pw"), Options: []byte(`{"o":1}`)}))

	crypto.SetGlobalKeyring(crypto.LayeredKeyring{Primary: v2Ring{}, Old: &crypto.EnvKeyProvider{}})
	repo := store.NewRekeyRepositorySQLC(fx.Runtime)

	var out bytes.Buffer
	assert.Equal(t, 1, runRekeyWith(ctx, service.RekeyVerify, repo, &out), "before: leftovers")
	assert.NotContains(t, out.String(), "pw")

	out.Reset()
	assert.Equal(t, 0, runRekeyWith(ctx, service.RekeyDryRun, repo, &out))
	assert.Contains(t, out.String(), "would convert: 5")

	out.Reset()
	assert.Equal(t, 0, runRekeyWith(ctx, service.RekeyMigrate, repo, &out))
	assert.Contains(t, out.String(), "converted: 5")
	assert.Contains(t, out.String(), "ERASURE_FINGERPRINT_KEY")

	out.Reset()
	assert.Equal(t, 0, runRekeyWith(ctx, service.RekeyVerify, repo, &out), "after: proof")
	assert.Contains(t, out.String(), "no value remains under an old key")

	// Everything still reads through the normal repositories, under v2 alone.
	crypto.SetGlobalKeyring(v2Ring{})
	for i, id := range chIDs {
		got, err := chRepo.FindByID(ctx, id)
		require.NoError(t, err)
		assert.True(t, strings.Contains(string(got.Config), []string{"one", "two", "three"}[i]))
	}
	c, err := credRepo.Get(ctx, "e2e-res")
	require.NoError(t, err)
	assert.Equal(t, "pw", string(c.Password))
	assert.Equal(t, `{"o":1}`, string(c.Options))
}

func TestRekeyInterruptedThenResumed(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", e2eOldKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })
	fx := internaltest.SetupSQLite(t)
	ctx := context.Background()
	chRepo := store.NewNotificationChannelRepositorySQLC(fx.Runtime)
	for _, n := range []string{"a", "b", "c", "d"} {
		require.NoError(t, chRepo.Create(ctx, &domain.NotificationChannel{Name: n, Type: domain.NotificationChannelType("webhook"), Config: []byte(`{"u":"` + n + `"}`)}))
	}
	crypto.SetGlobalKeyring(crypto.LayeredKeyring{Primary: v2Ring{}, Old: &crypto.EnvKeyProvider{}})
	real := store.NewRekeyRepositorySQLC(fx.Runtime)

	// Crash on the third write.
	calls := 0
	crash := &crashRepo{RekeyRepository: real, failOn: 3, calls: &calls}
	var out bytes.Buffer
	assert.Equal(t, 1, runRekeyWith(ctx, service.RekeyMigrate, crash, &out))
	assert.Contains(t, out.String(), "re-run")

	// Everything is still readable mid-way.
	all, err := chRepo.List(ctx, 100, 0)
	require.NoError(t, err)
	require.Len(t, all, 4)

	out.Reset()
	assert.Equal(t, 0, runRekeyWith(ctx, service.RekeyMigrate, real, &out))
	assert.Contains(t, out.String(), "converted: 2")
	assert.Equal(t, 0, runRekeyWith(ctx, service.RekeyVerify, real, io.Discard))
}

type crashRepo struct {
	port.RekeyRepository
	failOn int
	calls  *int
}

func (c *crashRepo) SwapEncrypted(ctx context.Context, t port.RekeyTarget, id string, o, n []byte) (bool, error) {
	*c.calls++
	if *c.calls == c.failOn {
		return false, errors.New("simulated crash")
	}
	return c.RekeyRepository.SwapEncrypted(ctx, t, id, o, n)
}
