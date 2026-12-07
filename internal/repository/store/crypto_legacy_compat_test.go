package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/database"
	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/pkg/crypto"
)

// Produced by the pre-097 release (no version, no AAD) with legacyCompatKey.
const (
	legacyCompatKey    = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	legacyCompatVector = "x+b41ZfCJQ+vqU7ZNTYzcXJbRQXwIDZEJNR21Ktco2DYf/kx1zvmHt/K5pMLfAO9+0+qZJMVqDyMWhF0+lmb7Hcs"
	legacyCompatPlain  = `{"url":"https://hooks.example/legacy"}`
)

func rawExec(t *testing.T, fx *internaltest.DialectFixture, pgSQL, liteSQL string, args ...any) {
	t.Helper()
	ctx := context.Background()
	switch fx.Runtime.Driver {
	case database.DriverPostgres:
		_, err := fx.Runtime.PgxPool().Exec(ctx, pgSQL, args...)
		require.NoError(t, err)
	default:
		_, err := fx.Runtime.SQLiteDB().ExecContext(ctx, liteSQL, args...)
		require.NoError(t, err)
	}
}

// SC-001: values written by the previous release stay readable, new values are
// versioned, and both coexist in the same table.
func TestLegacyCiphertextRemainsReadable(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", legacyCompatKey)
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	t.Cleanup(func() { crypto.SetGlobalKeyring(crypto.EnvKeyring()) })

	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		ctx := context.Background()
		seedResources(t, fx, "legacy-res-a", "legacy-res-b")

		chRepo := store.NewNotificationChannelRepositorySQLC(fx.Runtime)
		legacyCh := &domain.NotificationChannel{Name: "legacy", Type: domain.NotificationChannelType("webhook"), Config: []byte(`{"x":"y"}`)}
		require.NoError(t, chRepo.Create(ctx, legacyCh))
		rawExec(t, fx, "UPDATE notification_channels SET config=$1 WHERE id=$2",
			"UPDATE notification_channels SET config=? WHERE id=?", []byte(legacyCompatVector), legacyCh.ID)
		newCh := &domain.NotificationChannel{Name: "new", Type: domain.NotificationChannelType("webhook"), Config: []byte(`{"a":"b"}`)}
		require.NoError(t, chRepo.Create(ctx, newCh))

		got, err := chRepo.FindByID(ctx, legacyCh.ID)
		require.NoError(t, err)
		assert.Equal(t, legacyCompatPlain, string(got.Config))
		got, err = chRepo.FindByID(ctx, newCh.ID)
		require.NoError(t, err)
		assert.Equal(t, `{"a":"b"}`, string(got.Config))

		credRepo := store.NewResourceCredentialRepositorySQLC(fx.Runtime)
		require.NoError(t, credRepo.Upsert(ctx, &domain.ResourceCredential{ResourceID: "legacy-res-a", Username: "u", Password: []byte("p"), Options: []byte(`{"o":1}`)}))
		rawExec(t, fx, "UPDATE resource_credentials SET password=$1, options=$2 WHERE resource_id=$3",
			"UPDATE resource_credentials SET password=?, options=? WHERE resource_id=?", []byte(legacyCompatVector), []byte(legacyCompatVector), "legacy-res-a")
		c, err := credRepo.Get(ctx, "legacy-res-a")
		require.NoError(t, err)
		assert.Equal(t, legacyCompatPlain, string(c.Password))
		assert.Equal(t, legacyCompatPlain, string(c.Options))

		// A fresh credential on the same table is versioned and readable.
		require.NoError(t, credRepo.Upsert(ctx, &domain.ResourceCredential{ResourceID: "legacy-res-b", Username: "u", Password: []byte("fresh"), Options: []byte(`{}`)}))
		c, err = credRepo.Get(ctx, "legacy-res-b")
		require.NoError(t, err)
		assert.Equal(t, "fresh", string(c.Password))
	})
}
