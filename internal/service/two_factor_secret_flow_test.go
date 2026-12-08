package service_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/pkg/crypto"
)

const flowKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func useFlowKey(t *testing.T) {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", flowKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })
}

// Upgrade compatibility: a secret stored clear by the previous release keeps
// working (US1 / FR-001 / FR-002), and backup codes still work.
func TestTwoFactorSecret_ClearStoredSecretStillSignsIn(t *testing.T) {
	useFlowKey(t)
	ctx := context.Background()
	authSvc, _, users, u, codes := enrolTwoFactor(t) // fake repo keeps the clear form
	require.False(t, crypto.IsVersioned(u.TwoFactorSecret))

	otp, err := totp.GenerateCode(u.TwoFactorSecret, time.Now())
	require.NoError(t, err)
	_, err = authSvc.Verify2FA(ctx, u.Email, otp)
	require.NoError(t, err)

	_, err = authSvc.Verify2FA(ctx, u.Email, "000000")
	assert.Error(t, err, "wrong code refused as before")

	_, err = authSvc.Verify2FA(ctx, u.Email, codes[0])
	require.NoError(t, err, "backup code still works")
	_ = users
}

// A protected secret verifies like a clear one, including Verify (enrolment
// confirmation) and Disable.
func TestTwoFactorSecret_ProtectedSecretSignsInAndDisables(t *testing.T) {
	useFlowKey(t)
	ctx := context.Background()
	authSvc, tfSvc, users, u, _ := enrolTwoFactor(t)

	clear := u.TwoFactorSecret
	sealed, err := crypto.Encrypt(clear)
	require.NoError(t, err)
	u.TwoFactorSecret = sealed
	require.NoError(t, users.Update(ctx, u))

	otp, err := totp.GenerateCode(clear, time.Now())
	require.NoError(t, err)
	_, err = authSvc.Verify2FA(ctx, u.Email, otp)
	require.NoError(t, err)

	require.NoError(t, tfSvc.Disable(ctx, u.ID, otp))
	after, _ := users.FindByID(ctx, u.ID)
	assert.Equal(t, "", after.TwoFactorSecret)
}

// Fail closed: with the key unavailable a correct TOTP code is refused and the
// log names the cause without leaking anything; a backup code (hash only) still
// works (FR-011, FR-012, FR-018, SC-005); users without 2FA are unaffected.
func TestTwoFactorSecret_KeyUnavailableFailsClosed(t *testing.T) {
	useFlowKey(t)
	ctx := context.Background()
	authSvc, tfSvc, users, u, codes := enrolTwoFactor(t)

	clear := u.TwoFactorSecret
	sealed, err := crypto.Encrypt(clear)
	require.NoError(t, err)
	u.TwoFactorSecret = sealed
	require.NoError(t, users.Update(ctx, u))
	otp, err := totp.GenerateCode(clear, time.Now())
	require.NoError(t, err)

	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	t.Setenv("APP_SECRET_KEY", strings.Repeat("ef", 32)) // a different key: value unreadable

	_, err = authSvc.Verify2FA(ctx, u.Email, otp)
	assert.Error(t, err, "correct code refused when the secret cannot be opened")
	assert.Error(t, tfSvc.Disable(ctx, u.ID, otp))

	logs := buf.String()
	assert.Contains(t, logs, "two-factor secret unreadable")
	assert.Contains(t, logs, "user_id="+u.ID)
	assert.Contains(t, logs, "cause=")
	for _, leak := range []string{clear, sealed, otp, flowKey, strings.Repeat("ef", 32)} {
		assert.NotContains(t, logs, leak)
	}

	_, err = authSvc.Verify2FA(ctx, u.Email, codes[0])
	require.NoError(t, err, "backup code works during a key outage")

	other := seedUser(t, users, "plain@x.test", false)
	got, err := users.FindByID(ctx, other.ID)
	require.NoError(t, err)
	assert.False(t, got.HasTwoFactor())
}
