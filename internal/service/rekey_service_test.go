package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/pkg/crypto"
)

const rekeyOldKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

type testRing struct{ id string }

func (r testRing) Current() (string, []byte, error) {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(i + 7)
	}
	return r.id, k, nil
}
func (r testRing) ByID(id string) ([]byte, error) {
	if id == r.id {
		_, k, _ := r.Current()
		return k, nil
	}
	return nil, crypto.ErrKeyNotAvailable
}
func (r testRing) Legacy() ([]byte, error) { return nil, errors.New("none") }

// seed writes values under the old env key (legacy + ogv1:env), then switches
// the process to a "v2" current key with the env key kept as the old one.
func seedRekey(t *testing.T) (*fake.RekeyFake, string) {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", rekeyOldKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })

	f := fake.NewRekeyFake()
	for _, id := range []string{"a", "b", "c"} {
		enc, err := crypto.Encrypt("plain-" + id)
		require.NoError(t, err)
		f.Put(port.RekeyChannelConfig, id, []byte(enc))
	}
	f.Put(port.RekeyCredentialPasswd, "p1", []byte("x+b41ZfCJQ+vqU7ZNTYzcXJbRQXwIDZEJNR21Ktco2DYf/kx1zvmHt/K5pMLfAO9+0+qZJMVqDyMWhF0+lmb7Hcs")) // legacy
	f.Put(port.RekeyCredentialOptions, "p1", nil)                                                                                               // NULL options
	crypto.SetGlobalKeyring(crypto.LayeredKeyring{Primary: testRing{id: "v2"}, Old: &crypto.EnvKeyProvider{}})
	return f, "v2"
}

func allUnder(t *testing.T, f *fake.RekeyFake, id string) {
	t.Helper()
	for target, ids := range map[port.RekeyTarget][]string{port.RekeyChannelConfig: {"a", "b", "c"}, port.RekeyCredentialPasswd: {"p1"}} {
		for _, i := range ids {
			kid, err := crypto.KeyIDOf(string(f.Get(target, i)))
			require.NoError(t, err)
			assert.Equal(t, id, kid, "%s/%s", target, i)
			_, err = crypto.Decrypt(string(f.Get(target, i)))
			require.NoError(t, err)
		}
	}
}

func TestRekey_MigratesEverythingAndVerifies(t *testing.T) {
	f, cur := seedRekey(t)
	svc := NewRekeyService(f)

	rep, err := svc.Run(context.Background(), RekeyDryRun)
	require.NoError(t, err)
	assert.Equal(t, 4, rep.Converted)
	assert.Equal(t, 0, f.Swaps, "dry-run writes nothing")

	rep, err = svc.Run(context.Background(), RekeyVerify)
	require.NoError(t, err)
	assert.Equal(t, 4, rep.Leftover)
	assert.Equal(t, 1, rep.ExitCode())

	rep, err = svc.Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	assert.Equal(t, 4, rep.Converted)
	assert.Equal(t, 1, rep.Empty, "NULL options skipped, not a failure")
	assert.Empty(t, rep.Failed)
	allUnder(t, f, cur)

	rep, err = svc.Run(context.Background(), RekeyVerify)
	require.NoError(t, err)
	assert.Equal(t, 0, rep.Leftover)
	assert.Equal(t, 0, rep.ExitCode(), "proof: nothing under the old key")

	rep, _ = svc.Run(context.Background(), RekeyMigrate)
	assert.Equal(t, 0, rep.Converted, "idempotent")
}

func TestRekey_ResumesAfterInterruption(t *testing.T) {
	f, cur := seedRekey(t)
	svc := NewRekeyService(f)
	boom := errors.New("crash")
	n := 0
	f.BeforeSwap = func(port.RekeyTarget, string) error {
		n++
		if n == 3 {
			return boom
		}
		return nil
	}
	_, err := svc.Run(context.Background(), RekeyMigrate)
	require.ErrorIs(t, err, boom)

	// Half done: every value is still readable (mixed old/new).
	for _, id := range []string{"a", "b", "c"} {
		_, err := crypto.Decrypt(string(f.Get(port.RekeyChannelConfig, id)))
		require.NoError(t, err)
	}
	f.BeforeSwap = nil
	rep, err := svc.Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	assert.Equal(t, 2, rep.Converted, "only what remained")
	assert.Equal(t, 2, rep.AlreadyOK)
	allUnder(t, f, cur)
}

func TestRekey_ConcurrentEditIsNotOverwritten(t *testing.T) {
	f, cur := seedRekey(t)
	svc := NewRekeyService(f)
	edited, _ := crypto.Encrypt("edited-by-user") // current key, written between read and swap
	f.BeforeSwap = func(target port.RekeyTarget, id string) error {
		if target == port.RekeyChannelConfig && id == "b" {
			f.Put(target, id, []byte(edited))
		}
		return nil
	}
	rep, err := svc.Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	assert.Equal(t, 1, rep.Conflicts)
	assert.Equal(t, 1, rep.ExitCode(), "conflict means re-run")
	got, err := crypto.Decrypt(string(f.Get(port.RekeyChannelConfig, "b")))
	require.NoError(t, err)
	assert.Equal(t, "edited-by-user", got)

	f.BeforeSwap = nil
	rep, _ = svc.Run(context.Background(), RekeyMigrate)
	assert.Equal(t, 0, rep.Conflicts)
	allUnder(t, f, cur)
}

func TestRekey_CorruptValueReportedAndUntouched(t *testing.T) {
	f, cur := seedRekey(t)
	f.Put(port.RekeyChannelConfig, "bad", []byte("bm90LWEtcmVhbC1jaXBoZXJ0ZXh0LWF0LWFsbC0xMjM0NTY3ODkw"))
	f.Put(port.RekeyChannelConfig, "bad2", []byte("ogv1:env:!!!"))
	before := f.Get(port.RekeyChannelConfig, "bad")

	rep, err := NewRekeyService(f).Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	require.Len(t, rep.Failed, 2)
	assert.Equal(t, "bad", rep.Failed[0].ID)
	assert.Equal(t, before, f.Get(port.RekeyChannelConfig, "bad"), "left as it was")
	assert.Equal(t, 1, rep.ExitCode())
	for _, fl := range rep.Failed {
		assert.False(t, strings.Contains(fl.Reason, "plain-"))
	}
	allUnder(t, f, cur) // everything else converted
	_ = cur
}

func TestRekey_BatchPagination(t *testing.T) {
	f, cur := seedRekey(t)
	svc := NewRekeyService(f)
	svc.batchSize = 1
	rep, err := svc.Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	assert.Equal(t, 4, rep.Converted)
	allUnder(t, f, cur)
}

func TestRekey_FailsWhenCurrentKeyUnavailable(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", "")
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	_, err := NewRekeyService(fake.NewRekeyFake()).Run(context.Background(), RekeyMigrate)
	require.Error(t, err)
}

// Spec 098: the two-factor secret was clear base32 before; rekey must treat any
// value without the versioned prefix as clear (a clear base32 string is also
// valid base64 and must never be taken for legacy ciphertext).
func seedTwoFactor(t *testing.T) *fake.RekeyFake {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", rekeyOldKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })
	f := fake.NewRekeyFake()
	f.Put(port.RekeyTwoFactorSecret, "u16", []byte("JBSWY3DPEHPK3PXP"))                 // 16 chars, valid base64
	f.Put(port.RekeyTwoFactorSecret, "u32", []byte("JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP")) // 32 chars, valid base64
	f.Put(port.RekeyTwoFactorSecret, "uempty", nil)                                     // 2FA off
	done, err := crypto.Encrypt("ALREADYPROTECTED234567")
	require.NoError(t, err)
	f.Put(port.RekeyTwoFactorSecret, "udone", []byte(done))
	return f
}

func TestRekey_TwoFactorSecretConvertsClearAndVerifies(t *testing.T) {
	f := seedTwoFactor(t)
	svc := NewRekeyService(f)
	ctx := context.Background()

	rep, err := svc.Run(ctx, RekeyDryRun)
	require.NoError(t, err)
	assert.Equal(t, 2, rep.Converted)
	assert.Empty(t, rep.Failed, "clear base32 must not be reported unreadable")
	assert.Equal(t, 0, f.Swaps)

	rep, err = svc.Run(ctx, RekeyVerify)
	require.NoError(t, err)
	assert.Equal(t, 2, rep.Leftover, "clear values count as not under the current key")
	assert.Equal(t, 1, rep.ExitCode())

	rep, err = svc.Run(ctx, RekeyMigrate)
	require.NoError(t, err)
	assert.Equal(t, 2, rep.Converted)
	assert.Equal(t, 1, rep.AlreadyOK)
	assert.Equal(t, 1, rep.Empty)
	assert.Empty(t, rep.Failed)

	var tf RekeyTargetCounts
	for _, c := range rep.PerTarget {
		if c.Target == port.RekeyTwoFactorSecret {
			tf = c
		}
	}
	assert.Equal(t, 2, tf.Converted)
	assert.Equal(t, 1, tf.Empty)

	for id, want := range map[string]string{"u16": "JBSWY3DPEHPK3PXP", "u32": "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"} {
		stored := string(f.Get(port.RekeyTwoFactorSecret, id))
		assert.True(t, crypto.IsVersioned(stored), id)
		got, err := crypto.Decrypt(stored)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}

	rep, err = svc.Run(ctx, RekeyVerify)
	require.NoError(t, err)
	assert.Equal(t, 0, rep.Leftover)
	assert.Equal(t, 0, rep.ExitCode())

	// A backup restored from before the conversion brings clear values back:
	// the next run converts them again.
	f.Put(port.RekeyTwoFactorSecret, "u16", []byte("JBSWY3DPEHPK3PXP"))
	rep, _ = svc.Run(ctx, RekeyMigrate)
	assert.Equal(t, 1, rep.Converted)
}

func TestRekey_TwoFactorSecretConcurrentChangeNotOverwritten(t *testing.T) {
	f := seedTwoFactor(t)
	edited, _ := crypto.Encrypt("REENROLLEDSECRET234567")
	f.BeforeSwap = func(target port.RekeyTarget, id string) error {
		if target == port.RekeyTwoFactorSecret && id == "u16" {
			f.Put(target, id, []byte(edited))
		}
		return nil
	}
	rep, err := NewRekeyService(f).Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	assert.Equal(t, 1, rep.Conflicts)
	assert.Equal(t, 1, rep.ExitCode())
	assert.Equal(t, edited, string(f.Get(port.RekeyTwoFactorSecret, "u16")), "the user's new secret is kept")
}

func TestRekey_TwoFactorSecretUnreadableReportedByID(t *testing.T) {
	f := seedTwoFactor(t)
	f.Put(port.RekeyTwoFactorSecret, "ubad", []byte("ogv1:env:!!!"))
	before := f.Get(port.RekeyTwoFactorSecret, "ubad")
	rep, err := NewRekeyService(f).Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	require.Len(t, rep.Failed, 1)
	assert.Equal(t, port.RekeyTwoFactorSecret, rep.Failed[0].Target)
	assert.Equal(t, "ubad", rep.Failed[0].ID)
	assert.Equal(t, before, f.Get(port.RekeyTwoFactorSecret, "ubad"))
	assert.Equal(t, 2, rep.Converted, "the rest continues")
}

func TestRekey_TwoFactorSecretMovesToNewKey(t *testing.T) {
	f := seedTwoFactor(t)
	crypto.SetGlobalKeyring(crypto.LayeredKeyring{Primary: testRing{id: "v2"}, Old: &crypto.EnvKeyProvider{}})
	rep, err := NewRekeyService(f).Run(context.Background(), RekeyMigrate)
	require.NoError(t, err)
	assert.Equal(t, 3, rep.Converted, "two clear + one under the old key")
	for _, id := range []string{"u16", "u32", "udone"} {
		kid, err := crypto.KeyIDOf(string(f.Get(port.RekeyTwoFactorSecret, id)))
		require.NoError(t, err)
		assert.Equal(t, "v2", kid, id)
	}
}
