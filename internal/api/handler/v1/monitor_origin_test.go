package v1_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1 "github.com/denisakp/ogoune/internal/api/handler/v1"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository"
)

type stubOrigins map[string]*domain.ResourceOrigin

func (s stubOrigins) FindByResource(_ context.Context, id string) (*domain.ResourceOrigin, error) {
	if o, ok := s[id]; ok {
		return o, nil
	}
	return nil, repository.ErrNotFound
}

func getMonitorBody(t *testing.T, o stubOrigins, id string) map[string]any {
	t.Helper()
	h := v1.NewMonitorHandler(&mockMonitorService{}, nil, nil)
	if o != nil {
		h.WithOrigins(o)
	}
	r := chi.NewRouter()
	r.Get("/api/v1/monitors/{id}", h.Get)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/monitors/"+id, nil))
	require.Equal(t, http.StatusOK, rr.Code)
	var out struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &out))
	return out.Data
}

func TestMonitorHandler_Get_ShowsCloudOrigin(t *testing.T) {
	data := getMonitorBody(t, stubOrigins{"m1": {
		ResourceID: "m1", Provider: domain.CloudProvider("cloudflare"),
		ConnectionID: "c1", ConnectionName: "cf-test",
		CreatedAt: time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC),
	}}, "m1")

	origin, ok := data["origin"].(map[string]any)
	require.True(t, ok, "origin should be an object")
	assert.Equal(t, "cloudflare", origin["provider"])
	assert.Equal(t, "cf-test", origin["connection_name"])
	assert.Equal(t, "c1", origin["connection_id"])
	assert.Equal(t, "2026-12-10T06:00:00Z", origin["imported_at"])
}

func TestMonitorHandler_Get_OriginKeptAfterConnectionRemoved(t *testing.T) {
	data := getMonitorBody(t, stubOrigins{"m1": {
		ResourceID: "m1", Provider: domain.CloudProvider("cloudflare"), ConnectionName: "cf-test",
	}}, "m1")

	origin := data["origin"].(map[string]any)
	assert.Equal(t, "cf-test", origin["connection_name"])
	_, hasID := origin["connection_id"]
	assert.False(t, hasID, "connection id is omitted once the connection is gone")
}

func TestMonitorHandler_Get_OriginNullWhenNotImported(t *testing.T) {
	for name, o := range map[string]stubOrigins{"no provider": nil, "not imported": {}} {
		t.Run(name, func(t *testing.T) {
			data := getMonitorBody(t, o, "m9")
			v, present := data["origin"]
			assert.True(t, present, "origin key is always present")
			assert.Nil(t, v)
		})
	}
}
