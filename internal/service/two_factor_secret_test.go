package service

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/pkg/crypto"
)

const totpTestKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func useTOTPKey(t *testing.T) {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", totpTestKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })
}

func TestOpenTwoFactorSecret(t *testing.T) {
	useTOTPKey(t)
	const secret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	sealed, err := crypto.Encrypt(secret)
	require.NoError(t, err)

	got, cause, err := openTwoFactorSecret("")
	require.NoError(t, err)
	assert.Equal(t, "", got)
	assert.Empty(t, cause)

	for _, clear := range []string{secret, "JBSWY3DPEHPK3PXP", "jbswy3dpehpk3pxp"} {
		got, _, err = openTwoFactorSecret(clear)
		require.NoError(t, err, clear)
		assert.Equal(t, clear, got, "clear form passes through")
	}

	got, _, err = openTwoFactorSecret(sealed)
	require.NoError(t, err)
	assert.Equal(t, secret, got)

	// Key unavailable.
	t.Setenv("APP_SECRET_KEY", "")
	_, cause, err = openTwoFactorSecret(sealed)
	assert.ErrorIs(t, err, ErrTwoFactorSecretUnreadable)
	assert.Contains(t, []string{twoFactorCauseKeyUnavailable, twoFactorCauseUnreadable}, cause)
	assert.NotContains(t, err.Error(), secret)

	// Wrong key.
	t.Setenv("APP_SECRET_KEY", strings.Repeat("ab", 32))
	_, cause, err = openTwoFactorSecret(sealed)
	assert.True(t, errors.Is(err, ErrTwoFactorSecretUnreadable))
	assert.Equal(t, twoFactorCauseUnreadable, cause)

	// Corrupt versioned value.
	_, cause, err = openTwoFactorSecret("ogv1:env:!!!")
	assert.True(t, errors.Is(err, ErrTwoFactorSecretUnreadable))
	assert.Equal(t, twoFactorCauseUnreadable, cause)
}

func TestValidateTwoFactorCode_FailsClosedAndLogsCause(t *testing.T) {
	useTOTPKey(t)
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	const secret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	sealed, err := crypto.Encrypt(secret)
	require.NoError(t, err)

	t.Setenv("APP_SECRET_KEY", strings.Repeat("cd", 32))
	assert.False(t, validateTwoFactorCode("u1", "123456", sealed))
	assert.False(t, validateTwoFactorCode("u1", "123456", ""), "empty secret never validates")

	out := buf.String()
	assert.Contains(t, out, "two-factor secret unreadable")
	assert.Contains(t, out, "user_id=u1")
	assert.Contains(t, out, "cause=value_unreadable")
	assert.NotContains(t, out, secret)
	assert.NotContains(t, out, sealed)
	assert.NotContains(t, out, "123456")
	assert.NotContains(t, out, totpTestKey)
}
