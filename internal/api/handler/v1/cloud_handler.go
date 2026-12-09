package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
	dtoV1 "github.com/denisakp/ogoune/internal/dto/v1"
	"github.com/denisakp/ogoune/internal/service"
)

// CloudHandler is the operator API for cloud connections and imports (spec 100).
// No response, error message or log line carries a token.
type CloudHandler struct {
	conns   *service.CloudConnectionService
	imports *service.CloudImportService
}

func NewCloudHandler(conns *service.CloudConnectionService, imports *service.CloudImportService) *CloudHandler {
	return &CloudHandler{conns: conns, imports: imports}
}

func mapCloudConnection(c *domain.CloudConnection) dtoV1.CloudConnectionResponse {
	out := dtoV1.CloudConnectionResponse{
		ID: c.ID, Provider: string(c.Provider), Name: c.Name, Status: string(c.Status),
		StatusReason: string(c.StatusReason), ReadOnlyVerified: c.ReadOnlyVerified,
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
	}
	if c.LastUsedAt != nil {
		s := c.LastUsedAt.UTC().Format(time.RFC3339)
		out.LastUsedAt = &s
	}
	return out
}

// providerMessage is the operator-facing text for a failure; fixed per kind.
func providerMessage(err error) string {
	var pe *cloud.ProviderError
	if errors.As(err, &pe) {
		if pe.Kind == cloud.KindWriteAccess && len(pe.WriteGroups) > 0 {
			return pe.Error() + ": remove " + strings.Join(pe.WriteGroups, ", ")
		}
		return pe.Error()
	}
	return ""
}

// fail maps service and provider errors to the contract. fresh is true when the
// token was just submitted (create/rotate), so a rejected token is a validation
// problem rather than a conflict with stored state.
func (h *CloudHandler) fail(w http.ResponseWriter, r *http.Request, err error, fresh bool, what string) {
	var pe *cloud.ProviderError
	switch {
	case errors.As(err, &pe):
		switch pe.Kind {
		case cloud.KindInvalidToken, cloud.KindInsufficientPermission:
			status := http.StatusConflict
			if fresh {
				status = http.StatusUnprocessableEntity
			}
			respondError(w, r, status, "TOKEN_INVALID", pe.Error())
		case cloud.KindWriteAccess:
			respondError(w, r, http.StatusUnprocessableEntity, "TOKEN_WRITE_ACCESS", providerMessage(err))
		case cloud.KindRateLimited:
			if pe.RetryAfter > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(int(pe.RetryAfter.Seconds())))
			}
			respondError(w, r, http.StatusTooManyRequests, "PROVIDER_RATE_LIMITED", pe.Error())
		case cloud.KindUnreachable:
			respondError(w, r, http.StatusBadGateway, "PROVIDER_UNREACHABLE", pe.Error())
		default:
			respondError(w, r, http.StatusBadGateway, "PROVIDER_UNEXPECTED", pe.Error())
		}
	case errors.Is(err, service.ErrCloudConnectionNotFound):
		respondError(w, r, http.StatusNotFound, "NOT_FOUND", "not found")
	case errors.Is(err, service.ErrCloudConnectionDuplicate):
		respondError(w, r, http.StatusConflict, "DUPLICATE_CONNECTION", err.Error())
	case errors.Is(err, service.ErrValidationFailed):
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	default:
		respondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", what)
	}
}

// Providers handles GET /api/v1/cloud/providers
//
// @Summary     List cloud providers and the permissions their token needs
// @Tags        cloud
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} dtoV1.SingleResponse[[]dtoV1.CloudProviderResponse]
// @Router      /cloud/providers [get]
func (h *CloudHandler) Providers(w http.ResponseWriter, r *http.Request) {
	out := []dtoV1.CloudProviderResponse{}
	for _, p := range h.conns.Providers() {
		out = append(out, dtoV1.CloudProviderResponse{ID: string(p.ID()), Label: p.Label(), Permissions: p.Permissions()})
	}
	respond(w, http.StatusOK, out)
}

// Create handles POST /api/v1/cloud/connections
//
// @Summary     Connect a cloud account
// @Tags        cloud
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       body body dtoV1.CreateCloudConnectionRequest true "Connection"
// @Success     201 {object} dtoV1.SingleResponse[dtoV1.CloudConnectionResponse]
// @Failure     409 {object} dtoV1.ErrorResponse
// @Failure     422 {object} dtoV1.ErrorResponse
// @Failure     429 {object} dtoV1.ErrorResponse
// @Failure     502 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections [post]
func (h *CloudHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dtoV1.CreateCloudConnectionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "invalid request body")
		return
	}
	c, err := h.conns.Create(r.Context(), service.CreateCloudConnectionInput{
		Provider: domain.CloudProvider(req.Provider), Name: req.Name, Token: req.Token, CreatedBy: userIDFromContext(r)})
	if err != nil {
		h.fail(w, r, err, true, "failed to create connection")
		return
	}
	respond(w, http.StatusCreated, mapCloudConnection(c))
}

// List handles GET /api/v1/cloud/connections
//
// @Summary     List cloud connections
// @Tags        cloud
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} dtoV1.SingleResponse[[]dtoV1.CloudConnectionResponse]
// @Router      /cloud/connections [get]
func (h *CloudHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.conns.List(r.Context())
	if err != nil {
		h.fail(w, r, err, false, "failed to list connections")
		return
	}
	out := make([]dtoV1.CloudConnectionResponse, 0, len(list))
	for _, c := range list {
		out = append(out, mapCloudConnection(c))
	}
	respond(w, http.StatusOK, out)
}

// Get handles GET /api/v1/cloud/connections/{id}
//
// @Summary     Get a cloud connection
// @Tags        cloud
// @Security    BearerAuth
// @Produce     json
// @Param       id path string true "Connection id"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.CloudConnectionResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections/{id} [get]
func (h *CloudHandler) Get(w http.ResponseWriter, r *http.Request) {
	c, err := h.conns.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err, false, "failed to get connection")
		return
	}
	respond(w, http.StatusOK, mapCloudConnection(c))
}

// Rename handles PATCH /api/v1/cloud/connections/{id}
//
// @Summary     Rename a cloud connection
// @Tags        cloud
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path string true "Connection id"
// @Param       body body dtoV1.RenameCloudConnectionRequest true "Name"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.CloudConnectionResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Failure     409 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections/{id} [patch]
func (h *CloudHandler) Rename(w http.ResponseWriter, r *http.Request) {
	var req dtoV1.RenameCloudConnectionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "invalid request body")
		return
	}
	c, err := h.conns.Rename(r.Context(), chi.URLParam(r, "id"), req.Name)
	if err != nil {
		h.fail(w, r, err, false, "failed to rename connection")
		return
	}
	respond(w, http.StatusOK, mapCloudConnection(c))
}

// Rotate handles POST /api/v1/cloud/connections/{id}/rotate
//
// @Summary     Replace the token of a cloud connection
// @Tags        cloud
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path string true "Connection id"
// @Param       body body dtoV1.RotateCloudConnectionRequest true "New token"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.CloudConnectionResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Failure     422 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections/{id}/rotate [post]
func (h *CloudHandler) Rotate(w http.ResponseWriter, r *http.Request) {
	var req dtoV1.RotateCloudConnectionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "invalid request body")
		return
	}
	c, err := h.conns.Rotate(r.Context(), chi.URLParam(r, "id"), req.Token)
	if err != nil {
		h.fail(w, r, err, true, "failed to rotate token")
		return
	}
	respond(w, http.StatusOK, mapCloudConnection(c))
}

// Test handles POST /api/v1/cloud/connections/{id}/test
//
// @Summary     Test a cloud connection
// @Tags        cloud
// @Security    BearerAuth
// @Produce     json
// @Param       id path string true "Connection id"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.CloudTestResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections/{id}/test [post]
func (h *CloudHandler) Test(w http.ResponseWriter, r *http.Request) {
	res, conn, err := h.conns.Test(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err, false, "failed to test connection")
		return
	}
	msg := "The provider accepted the token."
	if !res.OK {
		msg = providerMessage(res.Err)
		if msg == "" {
			msg = "The test failed."
		}
	}
	respond(w, http.StatusOK, dtoV1.CloudTestResponse{OK: res.OK, ReadOnlyVerified: res.ReadOnlyVerified, Message: msg, Connection: mapCloudConnection(conn)})
}

// Delete handles DELETE /api/v1/cloud/connections/{id}
//
// @Summary     Remove a cloud connection (monitors already created are kept)
// @Tags        cloud
// @Security    BearerAuth
// @Param       id path string true "Connection id"
// @Success     204
// @Failure     404 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections/{id} [delete]
func (h *CloudHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.conns.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		h.fail(w, r, err, false, "failed to delete connection")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Discover handles GET /api/v1/cloud/connections/{id}/discoveries
//
// @Summary     Discover what a cloud connection can see (creates nothing)
// @Tags        cloud
// @Security    BearerAuth
// @Produce     json
// @Param       id path string true "Connection id"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.CloudDiscoveryResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Failure     409 {object} dtoV1.ErrorResponse
// @Failure     429 {object} dtoV1.ErrorResponse
// @Failure     502 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections/{id}/discoveries [get]
func (h *CloudHandler) Discover(w http.ResponseWriter, r *http.Request) {
	d, err := h.imports.Discover(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err, false, "failed to discover")
		return
	}
	items := make([]dtoV1.CloudDiscoveredItem, 0, len(d.Items))
	for _, it := range d.Items {
		types := make([]string, 0, len(it.ProposedTypes))
		for _, t := range it.ProposedTypes {
			types = append(types, string(t))
		}
		di := dtoV1.CloudDiscoveredItem{Key: it.Key, Hostname: it.Hostname, ProposedTypes: types, State: string(it.State)}
		if it.ResourceID != "" {
			id := it.ResourceID
			di.MonitorID = &id
		}
		items = append(items, di)
	}
	respond(w, http.StatusOK, dtoV1.CloudDiscoveryResponse{Items: items, Truncated: d.Truncated,
		SkippedWildcards: d.SkippedWildcards, FetchedAt: d.FetchedAt.UTC().Format(time.RFC3339)})
}

// Import handles POST /api/v1/cloud/connections/{id}/import
//
// @Summary     Create monitors from selected discovered items
// @Tags        cloud
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path string true "Connection id"
// @Param       body body dtoV1.CloudImportRequest true "Selection"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.CloudImportResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Failure     422 {object} dtoV1.ErrorResponse
// @Router      /cloud/connections/{id}/import [post]
func (h *CloudHandler) Import(w http.ResponseWriter, r *http.Request) {
	var req dtoV1.CloudImportRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "invalid request body")
		return
	}
	items := make([]service.ImportItem, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, service.ImportItem{Key: it.Key, Type: domain.ResourceType(it.Type)})
	}
	outs, err := h.imports.Import(r.Context(), chi.URLParam(r, "id"), service.CloudImportRequest{
		Items: items, Interval: req.Interval, Timeout: req.Timeout, ChannelIDs: req.NotificationChannelIDs})
	if err != nil {
		h.fail(w, r, err, false, "failed to import")
		return
	}
	results := make([]dtoV1.CloudImportResult, 0, len(outs))
	for _, o := range outs {
		res := dtoV1.CloudImportResult{Key: o.Key, Outcome: o.Outcome, Message: o.Message}
		if o.MonitorID != "" {
			id := o.MonitorID
			res.MonitorID = &id
		}
		results = append(results, res)
	}
	respond(w, http.StatusOK, dtoV1.CloudImportResponse{Results: results})
}
