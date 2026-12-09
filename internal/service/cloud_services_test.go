package service_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/dto"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
)

const sentinelToken = "cf-sentinel-TOKEN-0123456789"

// fakeProvider is a scriptable cloud.Provider.
type fakeProvider struct {
	mu          sync.Mutex
	hosts       []string
	verifyErr   error
	discoverErr error
	readOnly    bool
	truncated   bool
	verified    int
	discovered  int
	seenTokens  []string
}

func (p *fakeProvider) ID() domain.CloudProvider { return domain.CloudProviderCloudflare }
func (p *fakeProvider) Label() string            { return "Cloudflare" }
func (p *fakeProvider) Permissions() string      { return "Zone Read, DNS Read" }

func (p *fakeProvider) Verify(_ context.Context, t cloud.Secret) (cloud.VerifyResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.verified++
	p.seenTokens = append(p.seenTokens, t.Reveal())
	if p.verifyErr != nil {
		return cloud.VerifyResult{}, p.verifyErr
	}
	return cloud.VerifyResult{ReadOnlyVerified: p.readOnly}, nil
}

func (p *fakeProvider) Discover(_ context.Context, t cloud.Secret, _ cloud.Limits) (cloud.Discovery, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.discovered++
	p.seenTokens = append(p.seenTokens, t.Reveal())
	if p.discoverErr != nil {
		return cloud.Discovery{}, p.discoverErr
	}
	d := cloud.Discovery{Truncated: p.truncated}
	for _, h := range p.hosts {
		d.Items = append(d.Items, domain.DiscoveredItem{Key: "cloudflare:z1:" + h, Hostname: h, ProposedTypes: cloud.ProposedTypes()})
	}
	return d, nil
}

// fakeMonitors records monitors created through the import.
type fakeMonitors struct {
	mu      sync.Mutex
	created []*dto.CreateResourcePayload
	deleted []string
	failFor string
	nextID  int
}

func (m *fakeMonitors) CreateResource(_ context.Context, pl *dto.CreateResourcePayload) (*domain.Resource, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failFor != "" && strings.Contains(pl.Target, m.failFor) {
		return nil, fmt.Errorf("%w: bad target", service.ErrValidationFailed)
	}
	m.nextID++
	m.created = append(m.created, pl)
	return &domain.Resource{Base: domain.Base{ID: fmt.Sprintf("res-%d", m.nextID)}}, nil
}

func (m *fakeMonitors) DeleteResource(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleted = append(m.deleted, id)
	return nil
}

type cloudRig struct {
	prov     *fakeProvider
	repo     *fake.CloudFake
	conns    *service.CloudConnectionService
	imp      *service.CloudImportService
	monitors *fakeMonitors
	channels *fake.NotificationChannelFake
}

func newCloudRig(t *testing.T) *cloudRig {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", strings.Repeat("ab", 32))
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	prov := &fakeProvider{hosts: []string{"a.example.com", "b.example.com", "c.example.com"}, readOnly: true}
	repo := fake.NewCloudFake()
	conns := service.NewCloudConnectionService(repo, cloud.NewRegistry(prov))
	mon := &fakeMonitors{}
	ch := fake.NewNotificationChannelFake()
	require.NoError(t, ch.Create(context.Background(), &domain.NotificationChannel{Base: domain.Base{ID: "ch-1"}, Name: "ops-email"}))
	imp := service.NewCloudImportService(conns, repo, mon, ch)
	return &cloudRig{prov: prov, repo: repo, conns: conns, imp: imp, monitors: mon, channels: ch}
}

func (r *cloudRig) connect(t *testing.T, name, token string) *domain.CloudConnection {
	t.Helper()
	c, err := r.conns.Create(context.Background(), service.CreateCloudConnectionInput{
		Provider: domain.CloudProviderCloudflare, Name: name, Token: token, CreatedBy: "user-1"})
	require.NoError(t, err)
	return c
}

func TestCloudConnection_CreateStoresEncryptedToken(t *testing.T) {
	r := newCloudRig(t)
	c := r.connect(t, "main", sentinelToken)
	assert.Equal(t, domain.CloudConnected, c.Status)
	assert.True(t, c.ReadOnlyVerified)
	assert.Empty(t, c.TokenEnc)

	enc, err := r.repo.GetToken(context.Background(), c.ID)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(enc), "ogv1:"))
	assert.NotContains(t, string(enc), sentinelToken)
	plain, err := crypto.DecryptCloudToken(enc)
	require.NoError(t, err)
	assert.Equal(t, sentinelToken, plain)
}

func TestCloudConnection_CreateRefusals(t *testing.T) {
	ctx := context.Background()
	in := func(tok string) service.CreateCloudConnectionInput {
		return service.CreateCloudConnectionInput{Provider: domain.CloudProviderCloudflare, Name: "n", Token: tok}
	}

	t.Run("verification failure stores nothing", func(t *testing.T) {
		r := newCloudRig(t)
		r.prov.verifyErr = &cloud.ProviderError{Kind: cloud.KindInvalidToken}
		_, err := r.conns.Create(ctx, in(sentinelToken))
		var pe *cloud.ProviderError
		require.True(t, errors.As(err, &pe))
		list, _ := r.repo.List(ctx)
		assert.Empty(t, list)
	})
	t.Run("write token refused and named", func(t *testing.T) {
		r := newCloudRig(t)
		r.prov.verifyErr = &cloud.ProviderError{Kind: cloud.KindWriteAccess, WriteGroups: []string{"DNS Write"}}
		_, err := r.conns.Create(ctx, in(sentinelToken))
		var pe *cloud.ProviderError
		require.True(t, errors.As(err, &pe))
		assert.Equal(t, []string{"DNS Write"}, pe.WriteGroups)
		list, _ := r.repo.List(ctx)
		assert.Empty(t, list)
	})
	t.Run("discovery failure stores nothing", func(t *testing.T) {
		r := newCloudRig(t)
		r.prov.discoverErr = &cloud.ProviderError{Kind: cloud.KindInsufficientPermission}
		_, err := r.conns.Create(ctx, in(sentinelToken))
		require.Error(t, err)
		list, _ := r.repo.List(ctx)
		assert.Empty(t, list)
	})
	t.Run("unconfirmed read-only is accepted and flagged", func(t *testing.T) {
		r := newCloudRig(t)
		r.prov.readOnly = false
		c, err := r.conns.Create(ctx, in(sentinelToken))
		require.NoError(t, err)
		assert.False(t, c.ReadOnlyVerified)
		assert.Equal(t, domain.CloudConnected, c.Status)
	})
	t.Run("duplicate token and duplicate name", func(t *testing.T) {
		r := newCloudRig(t)
		r.connect(t, "first", sentinelToken)
		_, err := r.conns.Create(ctx, service.CreateCloudConnectionInput{Provider: domain.CloudProviderCloudflare, Name: "second", Token: sentinelToken})
		assert.ErrorIs(t, err, service.ErrCloudConnectionDuplicate)
		_, err = r.conns.Create(ctx, service.CreateCloudConnectionInput{Provider: domain.CloudProviderCloudflare, Name: "first", Token: "other-token"})
		assert.ErrorIs(t, err, service.ErrCloudConnectionDuplicate)
	})
	t.Run("validation", func(t *testing.T) {
		r := newCloudRig(t)
		_, err := r.conns.Create(ctx, service.CreateCloudConnectionInput{Provider: "nope", Name: "n", Token: "t"})
		assert.ErrorIs(t, err, service.ErrValidationFailed)
		_, err = r.conns.Create(ctx, service.CreateCloudConnectionInput{Provider: domain.CloudProviderCloudflare, Name: " ", Token: "t"})
		assert.ErrorIs(t, err, service.ErrValidationFailed)
		_, err = r.conns.Create(ctx, service.CreateCloudConnectionInput{Provider: domain.CloudProviderCloudflare, Name: "n", Token: ""})
		assert.ErrorIs(t, err, service.ErrValidationFailed)
	})
}

func TestCloudConnection_RotateTestDelete(t *testing.T) {
	ctx := context.Background()
	r := newCloudRig(t)
	c := r.connect(t, "main", "old-token-value")

	t.Run("rotate replaces the token, keeps identity", func(t *testing.T) {
		got, err := r.conns.Rotate(ctx, c.ID, "new-token-value")
		require.NoError(t, err)
		assert.Equal(t, c.ID, got.ID)
		enc, _ := r.repo.GetToken(ctx, c.ID)
		plain, _ := crypto.DecryptCloudToken(enc)
		assert.Equal(t, "new-token-value", plain)
		_, err = r.repo.FindIDByFingerprint(ctx, domain.CloudProviderCloudflare, mustFP(t, "old-token-value"))
		assert.Error(t, err, "the old token must be gone")
	})
	t.Run("rotate to a rejected token keeps the old one", func(t *testing.T) {
		r.prov.verifyErr = &cloud.ProviderError{Kind: cloud.KindWriteAccess, WriteGroups: []string{"Zone Write"}}
		_, err := r.conns.Rotate(ctx, c.ID, "write-token")
		require.Error(t, err)
		r.prov.verifyErr = nil
		enc, _ := r.repo.GetToken(ctx, c.ID)
		plain, _ := crypto.DecryptCloudToken(enc)
		assert.Equal(t, "new-token-value", plain)
	})
	t.Run("rotate to another connection's token is a duplicate", func(t *testing.T) {
		r.connect(t, "second", "second-token")
		_, err := r.conns.Rotate(ctx, c.ID, "second-token")
		assert.ErrorIs(t, err, service.ErrCloudConnectionDuplicate)
	})
	t.Run("test updates status per failure kind", func(t *testing.T) {
		r.prov.discoverErr = &cloud.ProviderError{Kind: cloud.KindInvalidToken}
		res, conn, err := r.conns.Test(ctx, c.ID)
		require.NoError(t, err)
		assert.False(t, res.OK)
		assert.Equal(t, domain.CloudNeedsAttention, conn.Status)
		assert.Equal(t, domain.CloudReasonInvalidToken, conn.StatusReason)

		r.prov.discoverErr = nil
		res, conn, err = r.conns.Test(ctx, c.ID)
		require.NoError(t, err)
		assert.True(t, res.OK)
		assert.Equal(t, domain.CloudConnected, conn.Status)
		assert.Empty(t, conn.StatusReason)
	})
	t.Run("transient failures keep the status but show the reason", func(t *testing.T) {
		r.prov.discoverErr = &cloud.ProviderError{Kind: cloud.KindRateLimited, RetryAfter: 7e9}
		_, conn, err := r.conns.Test(ctx, c.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.CloudConnected, conn.Status)
		assert.Equal(t, domain.CloudReasonRateLimited, conn.StatusReason)
		r.prov.discoverErr = nil
	})
	t.Run("delete removes the connection", func(t *testing.T) {
		require.NoError(t, r.conns.Delete(ctx, c.ID))
		_, err := r.conns.Get(ctx, c.ID)
		assert.ErrorIs(t, err, service.ErrCloudConnectionNotFound)
		assert.ErrorIs(t, r.conns.Delete(ctx, c.ID), service.ErrCloudConnectionNotFound)
	})
}

func mustFP(t *testing.T, tok string) string {
	t.Helper()
	fp, err := crypto.CloudTokenFingerprint("cloudflare", tok)
	require.NoError(t, err)
	return fp
}

func TestCloudImport_DiscoverStates(t *testing.T) {
	ctx := context.Background()
	r := newCloudRig(t)
	c := r.connect(t, "main", sentinelToken)

	d, err := r.imp.Discover(ctx, c.ID)
	require.NoError(t, err)
	require.Len(t, d.Items, 3)
	for _, it := range d.Items {
		assert.Equal(t, domain.DiscoveryNew, it.State)
	}
	assert.Empty(t, r.monitors.created, "discovery creates nothing")

	out, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: []service.ImportItem{
		{Key: "cloudflare:z1:a.example.com", Type: domain.ResourceHTTP}}})
	require.NoError(t, err)
	require.Equal(t, service.ImportCreated, out[0].Outcome)

	d, _ = r.imp.Discover(ctx, c.ID)
	states := map[string]domain.DiscoveryState{}
	for _, it := range d.Items {
		states[it.Hostname] = it.State
	}
	assert.Equal(t, domain.DiscoveryImported, states["a.example.com"])
	assert.Equal(t, domain.DiscoveryNew, states["b.example.com"])

	r.prov.hosts = []string{"b.example.com", "c.example.com"} // a vanished at the provider
	d, _ = r.imp.Discover(ctx, c.ID)
	var gone int
	for _, it := range d.Items {
		if it.State == domain.DiscoveryNoLongerFound {
			gone++
			assert.Equal(t, "a.example.com", it.Hostname)
		}
	}
	assert.Equal(t, 1, gone)

	r.prov.truncated = true
	d, _ = r.imp.Discover(ctx, c.ID)
	assert.True(t, d.Truncated)
	for _, it := range d.Items {
		assert.NotEqual(t, domain.DiscoveryNoLongerFound, it.State, "a cut-off run cannot claim an item is gone")
	}
}

func TestCloudImport_Import(t *testing.T) {
	ctx := context.Background()
	httpItem := func(h string) service.ImportItem {
		return service.ImportItem{Key: "cloudflare:z1:" + h, Type: domain.ResourceHTTP}
	}

	t.Run("only selected items become monitors, with defaults and channels", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		out, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{
			Items:      []service.ImportItem{httpItem("a.example.com"), {Key: "cloudflare:z1:b.example.com", Type: domain.ResourceDNS}},
			ChannelIDs: []string{"ch-1"}})
		require.NoError(t, err)
		require.Len(t, out, 2)
		assert.Equal(t, service.ImportCreated, out[0].Outcome)
		require.Len(t, r.monitors.created, 2)
		a, b := r.monitors.created[0], r.monitors.created[1]
		assert.Equal(t, "https://a.example.com", a.Target)
		assert.Equal(t, domain.ResourceHTTP, a.Type)
		assert.Equal(t, 60, a.Interval)
		assert.Equal(t, 10, a.Timeout)
		assert.Equal(t, []string{"ops-email"}, a.NotificationChannelNames)
		assert.Equal(t, "b.example.com", b.Target)
		assert.Equal(t, domain.ResourceDNS, b.Type)
	})
	t.Run("re-import proposes and creates zero duplicates", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		req := service.CloudImportRequest{Items: []service.ImportItem{httpItem("a.example.com")}}
		_, err := r.imp.Import(ctx, c.ID, req)
		require.NoError(t, err)
		out, err := r.imp.Import(ctx, c.ID, req)
		require.NoError(t, err)
		assert.Equal(t, service.ImportAlreadyImported, out[0].Outcome)
		assert.Len(t, r.monitors.created, 1)
	})
	t.Run("the caller cannot choose the target", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		out, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: []service.ImportItem{
			{Key: "cloudflare:z1:evil.internal", Type: domain.ResourceHTTP}}})
		require.NoError(t, err)
		assert.Equal(t, service.ImportNotFound, out[0].Outcome)
		assert.Empty(t, r.monitors.created)
	})
	t.Run("a failed discovery creates nothing", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		r.prov.discoverErr = &cloud.ProviderError{Kind: cloud.KindUnreachable}
		_, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: []service.ImportItem{httpItem("a.example.com")}})
		require.Error(t, err)
		assert.Empty(t, r.monitors.created)
	})
	t.Run("one item failing does not stop the others", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		r.monitors.failFor = "b.example.com"
		out, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: []service.ImportItem{
			httpItem("a.example.com"), httpItem("b.example.com"), httpItem("c.example.com")}})
		require.NoError(t, err)
		assert.Equal(t, []string{service.ImportCreated, service.ImportFailed, service.ImportCreated},
			[]string{out[0].Outcome, out[1].Outcome, out[2].Outcome})
	})
	t.Run("deleted monitor becomes proposable again", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		out, _ := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: []service.ImportItem{httpItem("a.example.com")}})
		r.repo.MarkResourceDeleted(out[0].MonitorID)
		d, _ := r.imp.Discover(ctx, c.ID)
		for _, it := range d.Items {
			assert.Equal(t, domain.DiscoveryNew, it.State)
		}
		out, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: []service.ImportItem{httpItem("a.example.com")}})
		require.NoError(t, err)
		assert.Equal(t, service.ImportCreated, out[0].Outcome)
	})
	t.Run("validation", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		bad := 5
		for name, req := range map[string]service.CloudImportRequest{
			"empty":           {},
			"bad interval":    {Items: []service.ImportItem{httpItem("a.example.com")}, Interval: &bad},
			"bad type":        {Items: []service.ImportItem{{Key: "cloudflare:z1:a.example.com", Type: domain.ResourceTCP}}},
			"unknown channel": {Items: []service.ImportItem{httpItem("a.example.com")}, ChannelIDs: []string{"nope"}},
		} {
			_, err := r.imp.Import(ctx, c.ID, req)
			assert.ErrorIs(t, err, service.ErrValidationFailed, name)
		}
		assert.Empty(t, r.monitors.created)
	})
	t.Run("50 items import in one confirmation", func(t *testing.T) {
		r := newCloudRig(t)
		r.prov.hosts = nil
		var items []service.ImportItem
		for i := 0; i < 50; i++ {
			h := fmt.Sprintf("h%d.example.com", i)
			r.prov.hosts = append(r.prov.hosts, h)
			items = append(items, httpItem(h))
		}
		c := r.connect(t, "main", sentinelToken)
		out, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: items})
		require.NoError(t, err)
		assert.Len(t, out, 50)
		assert.Len(t, r.monitors.created, 50)
	})
	t.Run("a stored token that cannot be decrypted is reported without key hints", func(t *testing.T) {
		r := newCloudRig(t)
		c := r.connect(t, "main", sentinelToken)
		t.Setenv("APP_SECRET_KEY", strings.Repeat("cd", 32))
		crypto.SetGlobalKeyring(crypto.EnvKeyring())
		_, err := r.imp.Discover(ctx, c.ID)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), sentinelToken)
	})
}

// The token must not appear in logs, errors or any value the services return.
func TestCloudServices_TokenNeverLeaks(t *testing.T) {
	ctx := context.Background()
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)

	r := newCloudRig(t)
	var seen []string
	rec := func(v any, err error) {
		seen = append(seen, fmt.Sprintf("%+v|%#v", v, v))
		if err != nil {
			seen = append(seen, err.Error())
		}
	}

	c, err := r.conns.Create(ctx, service.CreateCloudConnectionInput{Provider: domain.CloudProviderCloudflare, Name: "m", Token: sentinelToken})
	rec(c, err)
	got, err := r.conns.Get(ctx, c.ID)
	rec(got, err)
	list, err := r.conns.List(ctx)
	rec(list, err)
	rot, err := r.conns.Rotate(ctx, c.ID, sentinelToken+"-2")
	rec(rot, err)
	res, conn, err := r.conns.Test(ctx, c.ID)
	rec(res, err)
	rec(conn, nil)
	d, err := r.imp.Discover(ctx, c.ID)
	rec(d, err)
	out, err := r.imp.Import(ctx, c.ID, service.CloudImportRequest{Items: []service.ImportItem{{Key: "cloudflare:z1:a.example.com", Type: domain.ResourceHTTP}}})
	rec(out, err)

	// failure paths too
	r.prov.verifyErr = &cloud.ProviderError{Kind: cloud.KindInvalidToken}
	_, err = r.conns.Rotate(ctx, c.ID, sentinelToken+"-3")
	rec(nil, err)
	r.prov.verifyErr = nil
	r.prov.discoverErr = &cloud.ProviderError{Kind: cloud.KindRateLimited}
	_, err = r.imp.Discover(ctx, c.ID)
	rec(nil, err)

	for _, s := range append(seen, logs.String()) {
		assert.NotContains(t, s, sentinelToken)
	}
}
