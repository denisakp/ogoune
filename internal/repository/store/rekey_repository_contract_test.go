package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
)

// Spec 097: raw listing + compare-and-swap, on both dialects.
func TestRekeyRepository_Contract(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", legacyCompatKey)
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		ctx := context.Background()
		seedResources(t, fx, "rk-res-1", "rk-res-2")
		chRepo := store.NewNotificationChannelRepositorySQLC(fx.Runtime)
		credRepo := store.NewResourceCredentialRepositorySQLC(fx.Runtime)
		repo := store.NewRekeyRepositorySQLC(fx.Runtime)

		var ids []string
		for _, n := range []string{"rk-1", "rk-2", "rk-3"} {
			ch := &domain.NotificationChannel{Name: n, Type: domain.NotificationChannelType("webhook"), Config: []byte(`{"u":"` + n + `"}`)}
			require.NoError(t, chRepo.Create(ctx, ch))
			ids = append(ids, ch.ID)
		}
		require.NoError(t, credRepo.Upsert(ctx, &domain.ResourceCredential{ResourceID: "rk-res-1", Username: "u", Password: []byte("pw"), Options: []byte(`{"o":1}`)}))
		require.NoError(t, credRepo.Upsert(ctx, &domain.ResourceCredential{ResourceID: "rk-res-2", Username: "u", Password: []byte("pw2")}))

		// Pagination over raw (encrypted) values, ordered by id.
		var seen []string
		after := ""
		for {
			page, err := repo.ListEncrypted(ctx, port.RekeyChannelConfig, after, 2)
			require.NoError(t, err)
			for _, v := range page {
				assert.NotContains(t, string(v.Value), "rk-", "raw value must be ciphertext")
				seen = append(seen, v.ID)
			}
			if len(page) < 2 {
				break
			}
			after = page[len(page)-1].ID
		}
		assert.Subset(t, seen, ids)
		assert.IsIncreasing(t, seen)

		creds, err := repo.ListEncrypted(ctx, port.RekeyCredentialPasswd, "", 50)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(creds), 2)
		opts, err := repo.ListEncrypted(ctx, port.RekeyCredentialOptions, "", 50)
		require.NoError(t, err)
		assert.Len(t, opts, len(creds))

		// CAS hit.
		page, _ := repo.ListEncrypted(ctx, port.RekeyChannelConfig, "", 100)
		var target port.RekeyValue
		for _, v := range page {
			if v.ID == ids[0] {
				target = v
			}
		}
		ok, err := repo.SwapEncrypted(ctx, port.RekeyChannelConfig, ids[0], target.Value, []byte("swapped"))
		require.NoError(t, err)
		assert.True(t, ok)
		// CAS miss: the value changed since it was read.
		ok, err = repo.SwapEncrypted(ctx, port.RekeyChannelConfig, ids[0], target.Value, []byte("again"))
		require.NoError(t, err)
		assert.False(t, ok)
		page, _ = repo.ListEncrypted(ctx, port.RekeyChannelConfig, "", 100)
		for _, v := range page {
			if v.ID == ids[0] {
				assert.Equal(t, "swapped", string(v.Value))
			}
		}
		// Credential columns swap independently.
		ok, err = repo.SwapEncrypted(ctx, port.RekeyCredentialPasswd, creds[0].ID, creds[0].Value, []byte("np"))
		require.NoError(t, err)
		assert.True(t, ok)
		ok, err = repo.SwapEncrypted(ctx, port.RekeyCredentialPasswd, creds[0].ID, creds[0].Value, []byte("np2"))
		require.NoError(t, err)
		assert.False(t, ok)

		// Spec 098: users.two_factor_secret (stored clear before, protected now).
		userRepo := store.NewUserRepositorySQLC(fx.Runtime)
		u1, err := userRepo.Create(ctx, &domain.User{Email: "rk-2fa-1@example.invalid", HashedPassword: "h"})
		require.NoError(t, err)
		u2, err := userRepo.Create(ctx, &domain.User{Email: "rk-2fa-2@example.invalid", HashedPassword: "h"})
		require.NoError(t, err)
		require.NoError(t, userRepo.UpdateTwoFactorSecret(ctx, u1.ID, "JBSWY3DPEHPK3PXP", true))

		users, err := repo.ListEncrypted(ctx, port.RekeyTwoFactorSecret, "", 100)
		require.NoError(t, err)
		byID := map[string]string{}
		for _, v := range users {
			byID[v.ID] = string(v.Value)
		}
		assert.Contains(t, byID[u1.ID], "ogv1:", "raw value is the protected form")
		assert.NotContains(t, byID[u1.ID], "JBSWY3DPEHPK3PXP")
		assert.Equal(t, "", byID[u2.ID], "no secret stays empty")

		// CAS swap of a clear value (as left by the previous release).
		old := []byte("OLDCLEARSECRET234567")
		ok, err = repo.SwapEncrypted(ctx, port.RekeyTwoFactorSecret, u2.ID, []byte(""), old)
		require.NoError(t, err)
		assert.True(t, ok)
		ok, err = repo.SwapEncrypted(ctx, port.RekeyTwoFactorSecret, u2.ID, []byte(""), []byte("X"))
		require.NoError(t, err)
		assert.False(t, ok, "stale old value never overwrites")
		users, _ = repo.ListEncrypted(ctx, port.RekeyTwoFactorSecret, u2.ID[:len(u2.ID)-1], 100)
		found := false
		for _, v := range users {
			if v.ID == u2.ID {
				found = true
				assert.Equal(t, string(old), string(v.Value))
			}
		}
		assert.True(t, found)
	})
}
