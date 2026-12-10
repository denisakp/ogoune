package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
)

func TestCloudRepository_Contract(t *testing.T) {
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		res := store.NewResourceRepositorySQLC(fx.Runtime)
		seq := 0
		runCloudContract(t,
			store.NewCloudConnectionRepositorySQLC(fx.Runtime),
			store.NewResourceOriginRepositorySQLC(fx.Runtime),
			func(t *testing.T) string {
				seq++
				r := &domain.Resource{Name: "m", Type: domain.ResourceHTTP, Target: "https://example.invalid/" + string(rune('a'+seq)),
					IsActive: true, Interval: 60, Timeout: 10}
				created, err := res.Create(context.Background(), r)
				require.NoError(t, err)
				return created.ID
			},
			func(t *testing.T, id string) { require.NoError(t, res.Delete(context.Background(), id)) },
		)
	})
}

// The fake must honour the same behaviours so service tests can rely on it.
func TestCloudFake_Contract(t *testing.T) {
	f := fake.NewCloudFake()
	seq := 0
	runCloudContract(t, f, f,
		func(t *testing.T) string { seq++; return "res-" + string(rune('a'+seq)) },
		func(t *testing.T, id string) { f.MarkResourceDeleted(id) },
	)
}

func runCloudContract(t *testing.T, conns port.CloudConnectionRepository, origins port.ResourceOriginRepository,
	newResource func(*testing.T) string, deleteResource func(*testing.T, string)) {
	ctx := context.Background()
	mk := func(name, fp string) *domain.CloudConnection {
		c := &domain.CloudConnection{
			Provider: domain.CloudProviderCloudflare, Name: name,
			TokenEnc: []byte("ogv1:k:cipher-" + name), TokenFingerprint: fp,
			Status: domain.CloudConnected, ReadOnlyVerified: true, CreatedBy: "user-1",
		}
		require.NoError(t, conns.Create(ctx, c))
		require.NotEmpty(t, c.ID)
		return c
	}

	a := mk("main-account", "fp-a")
	b := mk("other-account", "fp-b")

	t.Run("crud and the token is only returned by GetToken", func(t *testing.T) {
		got, err := conns.FindByID(ctx, a.ID)
		require.NoError(t, err)
		assert.Equal(t, "main-account", got.Name)
		assert.Equal(t, domain.CloudConnected, got.Status)
		assert.True(t, got.ReadOnlyVerified)
		assert.Empty(t, got.TokenEnc, "FindByID must not load the ciphertext")
		assert.Empty(t, got.TokenFingerprint)

		list, err := conns.List(ctx)
		require.NoError(t, err)
		require.Len(t, list, 2)
		for _, c := range list {
			assert.Empty(t, c.TokenEnc, "List must not load the ciphertext")
		}

		tok, err := conns.GetToken(ctx, a.ID)
		require.NoError(t, err)
		assert.Equal(t, []byte("ogv1:k:cipher-main-account"), tok)
		_, err = conns.GetToken(ctx, "missing")
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("unique name and token fingerprint", func(t *testing.T) {
		err := conns.Create(ctx, &domain.CloudConnection{Provider: domain.CloudProviderCloudflare, Name: "main-account",
			TokenEnc: []byte("x"), TokenFingerprint: "fp-new"})
		assert.ErrorIs(t, err, repository.ErrDuplicate)
		err = conns.Create(ctx, &domain.CloudConnection{Provider: domain.CloudProviderCloudflare, Name: "new-name",
			TokenEnc: []byte("x"), TokenFingerprint: "fp-a"})
		assert.ErrorIs(t, err, repository.ErrDuplicate)
		id, err := conns.FindIDByFingerprint(ctx, domain.CloudProviderCloudflare, "fp-a")
		require.NoError(t, err)
		assert.Equal(t, a.ID, id)
		_, err = conns.FindIDByFingerprint(ctx, domain.CloudProviderCloudflare, "nope")
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("rename, status, replace token", func(t *testing.T) {
		require.NoError(t, conns.Rename(ctx, b.ID, "renamed"))
		assert.ErrorIs(t, conns.Rename(ctx, b.ID, "main-account"), repository.ErrDuplicate)
		assert.ErrorIs(t, conns.Rename(ctx, "missing", "x"), repository.ErrNotFound)

		now := time.Now().UTC()
		require.NoError(t, conns.SetStatus(ctx, &domain.CloudConnection{ID: b.ID, Status: domain.CloudNeedsAttention,
			StatusReason: domain.CloudReasonInvalidToken, ReadOnlyVerified: false, LastUsedAt: &now}))
		got, _ := conns.FindByID(ctx, b.ID)
		assert.Equal(t, domain.CloudNeedsAttention, got.Status)
		assert.Equal(t, domain.CloudReasonInvalidToken, got.StatusReason)
		require.NotNil(t, got.LastUsedAt)

		require.NoError(t, conns.ReplaceToken(ctx, &domain.CloudConnection{ID: b.ID, TokenEnc: []byte("ogv1:k:new"),
			TokenFingerprint: "fp-b2", ReadOnlyVerified: true, Status: domain.CloudConnected}))
		tok, _ := conns.GetToken(ctx, b.ID)
		assert.Equal(t, []byte("ogv1:k:new"), tok)
		got, _ = conns.FindByID(ctx, b.ID)
		assert.Equal(t, domain.CloudConnected, got.Status)
		assert.Equal(t, "renamed", got.Name)
		_, err := conns.FindIDByFingerprint(ctx, domain.CloudProviderCloudflare, "fp-b")
		assert.ErrorIs(t, err, repository.ErrNotFound, "the old token must be gone")
	})

	t.Run("list by creator", func(t *testing.T) {
		mine, err := conns.ListByCreator(ctx, "user-1")
		require.NoError(t, err)
		assert.Len(t, mine, 2)
		none, err := conns.ListByCreator(ctx, "someone-else")
		require.NoError(t, err)
		assert.Empty(t, none)
	})

	t.Run("origins: unique per item, live only, freed when the monitor is deleted", func(t *testing.T) {
		r1, r2 := newResource(t), newResource(t)
		key := "cloudflare:z1:www.example.com"
		require.NoError(t, origins.Insert(ctx, &domain.ResourceOrigin{ResourceID: r1, Provider: domain.CloudProviderCloudflare,
			ExternalKey: key, ConnectionID: a.ID, ConnectionName: "main-account"}))
		err := origins.Insert(ctx, &domain.ResourceOrigin{ResourceID: r2, Provider: domain.CloudProviderCloudflare,
			ExternalKey: key, ConnectionID: a.ID, ConnectionName: "main-account"})
		assert.ErrorIs(t, err, repository.ErrDuplicate)

		live, err := origins.ListLive(ctx, domain.CloudProviderCloudflare)
		require.NoError(t, err)
		require.Len(t, live, 1)
		assert.Equal(t, r1, live[0].ResourceID)
		n, err := origins.CountLiveByConnection(ctx, a.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, n)

		got, err := origins.FindByResource(ctx, r1)
		require.NoError(t, err)
		assert.Equal(t, "main-account", got.ConnectionName)
		assert.Equal(t, key, got.ExternalKey)
		_, err = origins.FindByResource(ctx, newResource(t))
		assert.ErrorIs(t, err, repository.ErrNotFound, "a monitor that was not imported has no origin")

		deleteResource(t, r1)
		_, err = origins.FindByResource(ctx, r1)
		assert.ErrorIs(t, err, repository.ErrNotFound, "a deleted monitor has no live origin")
		live, _ = origins.ListLive(ctx, domain.CloudProviderCloudflare)
		assert.Empty(t, live, "a deleted monitor no longer counts as imported")
		require.NoError(t, origins.Insert(ctx, &domain.ResourceOrigin{ResourceID: r2, Provider: domain.CloudProviderCloudflare,
			ExternalKey: key, ConnectionID: a.ID, ConnectionName: "main-account"}), "the item can be imported again")
	})

	t.Run("deleting a connection keeps origins and clears their connection id", func(t *testing.T) {
		live, err := origins.ListLive(ctx, domain.CloudProviderCloudflare)
		require.NoError(t, err)
		require.Len(t, live, 1)
		assert.Equal(t, a.ID, live[0].ConnectionID)

		require.NoError(t, conns.Delete(ctx, a.ID))
		_, err = conns.FindByID(ctx, a.ID)
		assert.ErrorIs(t, err, repository.ErrNotFound)
		assert.ErrorIs(t, conns.Delete(ctx, a.ID), repository.ErrNotFound)

		live, err = origins.ListLive(ctx, domain.CloudProviderCloudflare)
		require.NoError(t, err)
		require.Len(t, live, 1, "the monitor's origin stays")
		assert.Empty(t, live[0].ConnectionID)
		assert.Equal(t, "main-account", live[0].ConnectionName, "the name snapshot is kept as plain information")
	})
}
