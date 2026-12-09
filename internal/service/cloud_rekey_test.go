package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
)

const cloudRekeyOldKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

type cloudRekeyRing struct{ id string }

func (r cloudRekeyRing) Current() (string, []byte, error) {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(i + 11)
	}
	return r.id, k, nil
}
func (r cloudRekeyRing) ByID(id string) ([]byte, error) {
	if id == r.id {
		_, k, _ := r.Current()
		return k, nil
	}
	return nil, crypto.ErrKeyNotAvailable
}
func (r cloudRekeyRing) Legacy() ([]byte, error) { return nil, errors.New("none") }

// Spec 100: `ogoune rekey` re-encrypts stored cloud tokens, and they stay usable.
func TestRekey_CoversCloudTokens(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", cloudRekeyOldKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })

	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		ctx := context.Background()
		crypto.SetGlobalKeyring(crypto.EnvKeyring())
		repo := store.NewCloudConnectionRepositorySQLC(fx.Runtime)

		enc, err := crypto.EncryptCloudToken("cf-rekey-token")
		require.NoError(t, err)
		c := &domain.CloudConnection{Provider: domain.CloudProviderCloudflare, Name: "rk", TokenEnc: enc, TokenFingerprint: "fp-rk"}
		require.NoError(t, repo.Create(ctx, c))
		oldKeyID, err := crypto.KeyIDOf(string(enc))
		require.NoError(t, err)

		crypto.SetGlobalKeyring(crypto.LayeredKeyring{Primary: cloudRekeyRing{id: "v2"}, Old: &crypto.EnvKeyProvider{}})
		svc := service.NewRekeyService(store.NewRekeyRepositorySQLC(fx.Runtime))

		rep, err := svc.Run(ctx, service.RekeyVerify)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, rep.Leftover, 1, "the token is still under the old key")

		rep, err = svc.Run(ctx, service.RekeyMigrate)
		require.NoError(t, err)
		assert.Empty(t, rep.Failed)

		stored, err := repo.GetToken(ctx, c.ID)
		require.NoError(t, err)
		newKeyID, err := crypto.KeyIDOf(string(stored))
		require.NoError(t, err)
		assert.Equal(t, "v2", newKeyID)
		assert.NotEqual(t, oldKeyID, newKeyID)
		plain, err := crypto.DecryptCloudToken(stored)
		require.NoError(t, err)
		assert.Equal(t, "cf-rekey-token", plain, "the token is still usable after rekey")

		rep, err = svc.Run(ctx, service.RekeyVerify)
		require.NoError(t, err)
		assert.Equal(t, 0, rep.Leftover)
	})
}
