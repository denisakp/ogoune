package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1handler "github.com/denisakp/ogoune/internal/api/handler/v1"
	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/dto"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
)

const routeSentinel = "cf-route-sentinel-TOKEN"

type routeProvider struct {
	verifyErr   error
	discoverErr error
}

func (routeProvider) ID() domain.CloudProvider { return domain.CloudProviderCloudflare }
func (routeProvider) Label() string            { return "Cloudflare" }
func (routeProvider) Permissions() string      { return "Zone Read, DNS Read" }
func (p routeProvider) Verify(context.Context, cloud.Secret) (cloud.VerifyResult, error) {
	return cloud.VerifyResult{ReadOnlyVerified: true}, p.verifyErr
}
func (p routeProvider) Discover(context.Context, cloud.Secret, cloud.Limits) (cloud.Discovery, error) {
	if p.discoverErr != nil {
		return cloud.Discovery{}, p.discoverErr
	}
	return cloud.Discovery{Items: []domain.DiscoveredItem{{Key: "cloudflare:z1:a.example.com", Hostname: "a.example.com", ProposedTypes: cloud.ProposedTypes()}}}, nil
}

type routeMonitors struct{ n int }

func (m *routeMonitors) CreateResource(context.Context, *dto.CreateResourcePayload) (*domain.Resource, error) {
	m.n++
	return &domain.Resource{Base: domain.Base{ID: "res-1"}}, nil
}
func (m *routeMonitors) DeleteResource(context.Context, string) error { return nil }

func newCloudRouter(t *testing.T, p routeProvider) (http.Handler, *fake.CloudFake) {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", strings.Repeat("ab", 32))
	crypto.SetGlobalKeyring(crypto.EnvKeyring())
	repo := fake.NewCloudFake()
	conns := service.NewCloudConnectionService(repo, cloud.NewRegistry(p))
	imp := service.NewCloudImportService(conns, repo, &routeMonitors{}, fake.NewNotificationChannelFake())
	r := chi.NewRouter()
	mountCloudRoutes(r, v1handler.NewCloudHandler(conns, imp))
	return r, repo
}

func do(h http.Handler, method, path, body string, scope domain.APIKeyScope) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	ctx := context.WithValue(req.Context(), "auth_method", "api_key")
	ctx = context.WithValue(ctx, "api_key_scope", scope)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req.WithContext(ctx))
	return rr
}

func TestCloudRoutes_ScopeMatrix(t *testing.T) {
	h, repo := newCloudRouter(t, routeProvider{})
	created := do(h, http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"main","token":"`+routeSentinel+`"}`, domain.APIKeyScopeReadWrite)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var env struct {
		Data struct{ ID string } `json:"data"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &env))
	id := env.Data.ID
	require.NotEmpty(t, id)
	_ = repo

	writes := []struct{ method, path, body string }{
		{http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"x","token":"t"}`},
		{http.MethodPatch, "/cloud/connections/" + id, `{"name":"y"}`},
		{http.MethodPost, "/cloud/connections/" + id + "/rotate", `{"token":"t2"}`},
		{http.MethodPost, "/cloud/connections/" + id + "/test", ``},
		{http.MethodGet, "/cloud/connections/" + id + "/discoveries", ``},
		{http.MethodPost, "/cloud/connections/" + id + "/import", `{"items":[{"key":"cloudflare:z1:a.example.com","type":"http"}]}`},
		{http.MethodDelete, "/cloud/connections/" + id, ``},
	}
	for _, w := range writes {
		rr := do(h, w.method, w.path, w.body, domain.APIKeyScopeRead)
		assert.Equal(t, http.StatusForbidden, rr.Code, "%s %s must be refused for a read-scoped key", w.method, w.path)
		assert.NotContains(t, rr.Body.String(), routeSentinel)
	}
	// The connection survived every refused write.
	still := do(h, http.MethodGet, "/cloud/connections/"+id, ``, domain.APIKeyScopeRead)
	assert.Equal(t, http.StatusOK, still.Code)
	for _, p := range []string{"/cloud/providers", "/cloud/connections", "/cloud/connections/" + id} {
		rr := do(h, http.MethodGet, p, ``, domain.APIKeyScopeRead)
		assert.Equal(t, http.StatusOK, rr.Code, p)
		assert.NotContains(t, rr.Body.String(), routeSentinel)
		assert.NotContains(t, rr.Body.String(), "token")
	}
}

func TestCloudRoutes_ErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		prov   routeProvider
		status int
		code   string
		header string
	}{
		{"invalid token on create", routeProvider{verifyErr: &cloud.ProviderError{Kind: cloud.KindInvalidToken}}, 422, "TOKEN_INVALID", ""},
		{"write access", routeProvider{verifyErr: &cloud.ProviderError{Kind: cloud.KindWriteAccess, WriteGroups: []string{"DNS Write"}}}, 422, "TOKEN_WRITE_ACCESS", ""},
		{"rate limited", routeProvider{verifyErr: &cloud.ProviderError{Kind: cloud.KindRateLimited, RetryAfter: 7e9}}, 429, "PROVIDER_RATE_LIMITED", "7"},
		{"unreachable", routeProvider{verifyErr: &cloud.ProviderError{Kind: cloud.KindUnreachable}}, 502, "PROVIDER_UNREACHABLE", ""},
		{"unexpected", routeProvider{verifyErr: &cloud.ProviderError{Kind: cloud.KindUnexpectedResponse}}, 502, "PROVIDER_UNEXPECTED", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, repo := newCloudRouter(t, c.prov)
			rr := do(h, http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"main","token":"`+routeSentinel+`"}`, domain.APIKeyScopeReadWrite)
			assert.Equal(t, c.status, rr.Code)
			var pd struct{ Type, Detail string }
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &pd))
			assert.Equal(t, c.code, pd.Type)
			assert.NotContains(t, rr.Body.String(), routeSentinel)
			if c.header != "" {
				assert.Equal(t, c.header, rr.Header().Get("Retry-After"))
			}
			list, _ := repo.List(context.Background())
			assert.Empty(t, list, "nothing stored on failure")
		})
	}

	t.Run("stored token rejected is a conflict, duplicate and not found", func(t *testing.T) {
		h, _ := newCloudRouter(t, routeProvider{})
		rr := do(h, http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"main","token":"`+routeSentinel+`"}`, domain.APIKeyScopeReadWrite)
		require.Equal(t, 201, rr.Code)
		dup := do(h, http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"other","token":"`+routeSentinel+`"}`, domain.APIKeyScopeReadWrite)
		assert.Equal(t, 409, dup.Code)
		assert.Contains(t, dup.Body.String(), "DUPLICATE_CONNECTION")
		nf := do(h, http.MethodGet, "/cloud/connections/missing", ``, domain.APIKeyScopeRead)
		assert.Equal(t, 404, nf.Code)
		bad := do(h, http.MethodPost, "/cloud/connections", `{"provider":"nope","name":"n","token":"t"}`, domain.APIKeyScopeReadWrite)
		assert.Equal(t, 422, bad.Code)
		big := do(h, http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"n","token":"`+strings.Repeat("a", 70<<10)+`"}`, domain.APIKeyScopeReadWrite)
		assert.Equal(t, 422, big.Code, "oversized bodies are refused")
	})

	t.Run("discover with a revoked stored token is 409", func(t *testing.T) {
		p := routeProvider{}
		h, repo := newCloudRouter(t, p)
		rr := do(h, http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"main","token":"`+routeSentinel+`"}`, domain.APIKeyScopeReadWrite)
		require.Equal(t, 201, rr.Code)
		list, _ := repo.List(context.Background())
		// swap the registry's provider behaviour by rebuilding the router over the same repo
		conns := service.NewCloudConnectionService(repo, cloud.NewRegistry(routeProvider{discoverErr: &cloud.ProviderError{Kind: cloud.KindInvalidToken}}))
		h2 := chi.NewRouter()
		mountCloudRoutes(h2, v1handler.NewCloudHandler(conns, service.NewCloudImportService(conns, repo, &routeMonitors{}, fake.NewNotificationChannelFake())))
		d := do(h2, http.MethodGet, "/cloud/connections/"+list[0].ID+"/discoveries", ``, domain.APIKeyScopeReadWrite)
		assert.Equal(t, 409, d.Code)
		assert.Contains(t, d.Body.String(), "TOKEN_INVALID")
		again, _ := repo.FindByID(context.Background(), list[0].ID)
		assert.Equal(t, domain.CloudNeedsAttention, again.Status)
	})
}

func TestCloudRoutes_ImportHappyPath(t *testing.T) {
	h, _ := newCloudRouter(t, routeProvider{})
	rr := do(h, http.MethodPost, "/cloud/connections", `{"provider":"cloudflare","name":"main","token":"`+routeSentinel+`"}`, domain.APIKeyScopeReadWrite)
	require.Equal(t, 201, rr.Code)
	var env struct {
		Data struct{ ID string } `json:"data"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &env)

	d := do(h, http.MethodGet, "/cloud/connections/"+env.Data.ID+"/discoveries", ``, domain.APIKeyScopeReadWrite)
	require.Equal(t, 200, d.Code)
	assert.Contains(t, d.Body.String(), `"state":"new"`)

	imp := do(h, http.MethodPost, "/cloud/connections/"+env.Data.ID+"/import", `{"items":[{"key":"cloudflare:z1:a.example.com","type":"http"}]}`, domain.APIKeyScopeReadWrite)
	require.Equal(t, 200, imp.Code, imp.Body.String())
	assert.Contains(t, imp.Body.String(), `"outcome":"created"`)
	assert.NotContains(t, imp.Body.String(), routeSentinel)
}
