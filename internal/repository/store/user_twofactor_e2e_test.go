package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
)

// Enrol, confirm, sign in and disable through the real repository: the stored
// column is protected, the sign-in works, a re-enrolment replaces it, and a
// pending (unconfirmed) secret is protected too (spec 098: FR-003..FR-005).
func TestTwoFactor_EnrolStoresProtectedSecret(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", legacyCompatKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		ctx := context.Background()
		users := store.NewUserRepositorySQLC(fx.Runtime)
		auth := service.NewAuthService(users, service.NewJWTManager("test-secret", "ogoune", time.Hour))
		tf := service.NewTwoFactorService(auth, users, fake.NewTwoFactorResetTokenRepository(), nil, "https://app.test")

		u, err := users.Create(ctx, &domain.User{Email: "e2e-2fa@example.invalid", HashedPassword: "h", PasswordInitialized: true})
		require.NoError(t, err)

		setup, err := tf.Setup(ctx, u.ID)
		require.NoError(t, err)
		raw, err := users.FindByID(ctx, u.ID)
		require.NoError(t, err)
		assert.True(t, crypto.IsVersioned(raw.TwoFactorSecret), "pending secret already protected")
		assert.NotContains(t, raw.TwoFactorSecret, setup.Secret)
		assert.False(t, raw.TwoFactorEnabled)

		code, err := totp.GenerateCode(setup.Secret, time.Now())
		require.NoError(t, err)
		_, err = tf.Verify(ctx, u.ID, code)
		require.NoError(t, err)

		raw, _ = users.FindByID(ctx, u.ID)
		assert.True(t, raw.TwoFactorEnabled)
		assert.True(t, crypto.IsVersioned(raw.TwoFactorSecret))
		plain, err := crypto.Decrypt(raw.TwoFactorSecret)
		require.NoError(t, err)
		assert.Equal(t, setup.Secret, plain)

		code, _ = totp.GenerateCode(setup.Secret, time.Now())
		_, err = auth.Verify2FA(ctx, u.Email, code)
		require.NoError(t, err)

		require.NoError(t, tf.Disable(ctx, u.ID, code))
		raw, _ = users.FindByID(ctx, u.ID)
		assert.Equal(t, "", raw.TwoFactorSecret)
		assert.False(t, raw.TwoFactorEnabled)

		// Re-enrolment (after a reset) stores a new protected secret.
		again, err := tf.Setup(ctx, u.ID)
		require.NoError(t, err)
		assert.NotEqual(t, setup.Secret, again.Secret)
		raw, _ = users.FindByID(ctx, u.ID)
		assert.True(t, crypto.IsVersioned(raw.TwoFactorSecret))
	})
}
