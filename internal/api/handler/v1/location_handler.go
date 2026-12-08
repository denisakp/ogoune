package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/denisakp/ogoune/internal/domain"
	dtoV1 "github.com/denisakp/ogoune/internal/dto/v1"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/service"
)

// LocationHandler is the operator API for probe locations and for choosing
// where a monitor runs (spec 099).
type LocationHandler struct {
	svc  *service.LocationService
	repo port.LocationRepository
}

func NewLocationHandler(svc *service.LocationService, repo port.LocationRepository) *LocationHandler {
	return &LocationHandler{svc: svc, repo: repo}
}

func mapLocation(l *domain.Location) dtoV1.LocationResponse {
	out := dtoV1.LocationResponse{
		ID: l.ID, Name: l.Name, CredentialPrefix: l.CredentialPrefix, IsActive: l.IsActive,
		State: l.State, Capabilities: l.Capabilities, CreatedAt: l.CreatedAt.UTC().Format(time.RFC3339),
	}
	if out.Capabilities == nil {
		out.Capabilities = []string{}
	}
	if l.LastSeenAt != nil {
		s := l.LastSeenAt.UTC().Format(time.RFC3339)
		out.LastSeenAt = &s
	}
	if l.OfflineSince != nil {
		s := l.OfflineSince.UTC().Format(time.RFC3339)
		out.OfflineSince = &s
	}
	return out
}

func (h *LocationHandler) fail(w http.ResponseWriter, r *http.Request, err error, what string) {
	var ae *service.AssignmentError
	switch {
	case errors.As(err, &ae):
		fields := make([]dtoV1.FieldError, 0, len(ae.Issues))
		for _, i := range ae.Issues {
			fields = append(fields, dtoV1.FieldError{Field: i.Field, Message: i.Message})
		}
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "validation failed", fields...)
	case errors.Is(err, service.ErrLocationNotFound), errors.Is(err, service.ErrResourceNotFound):
		respondError(w, r, http.StatusNotFound, "NOT_FOUND", "not found")
	case errors.Is(err, service.ErrLocationNameTaken):
		respondError(w, r, http.StatusConflict, "CONFLICT", "a location with this name already exists")
	case errors.Is(err, service.ErrValidationFailed):
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "validation failed", dtoV1.FieldError{Field: "name", Message: "required, at most 64 characters, not \"main\""})
	default:
		respondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", what)
	}
}

// Create handles POST /api/v1/locations
//
// @Summary     Register a probe location
// @Tags        locations
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       body body dtoV1.CreateLocationRequest true "Location"
// @Success     201 {object} dtoV1.SingleResponse[dtoV1.CreateLocationResponse]
// @Failure     409 {object} dtoV1.ErrorResponse
// @Failure     422 {object} dtoV1.ErrorResponse
// @Router      /locations [post]
func (h *LocationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dtoV1.CreateLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "invalid request body")
		return
	}
	loc, raw, err := h.svc.Create(r.Context(), req.Name)
	if err != nil {
		h.fail(w, r, err, "failed to create location")
		return
	}
	respond(w, http.StatusCreated, dtoV1.CreateLocationResponse{Location: mapLocation(loc), Credential: raw})
}

// List handles GET /api/v1/locations
//
// @Summary     List probe locations
// @Tags        locations
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} dtoV1.SingleResponse[[]dtoV1.LocationResponse]
// @Router      /locations [get]
func (h *LocationHandler) List(w http.ResponseWriter, r *http.Request) {
	locs, err := h.svc.List(r.Context())
	if err != nil {
		h.fail(w, r, err, "failed to list locations")
		return
	}
	out := make([]dtoV1.LocationResponse, 0, len(locs))
	for _, l := range locs {
		out = append(out, mapLocation(l))
	}
	respond(w, http.StatusOK, out)
}

// Update handles PATCH /api/v1/locations/{id}
//
// @Summary     Rename, enable or disable a location
// @Tags        locations
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id   path string true "Location ID"
// @Param       body body dtoV1.UpdateLocationRequest true "Changes"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.LocationResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Router      /locations/{id} [patch]
func (h *LocationHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req dtoV1.UpdateLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "invalid request body")
		return
	}
	loc, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), req.Name, req.IsActive)
	if err != nil {
		h.fail(w, r, err, "failed to update location")
		return
	}
	respond(w, http.StatusOK, mapLocation(loc))
}

// RotateCredential handles POST /api/v1/locations/{id}/rotate-credential
//
// @Summary     Rotate a location credential
// @Tags        locations
// @Security    BearerAuth
// @Produce     json
// @Param       id path string true "Location ID"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.CreateLocationResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Router      /locations/{id}/rotate-credential [post]
func (h *LocationHandler) RotateCredential(w http.ResponseWriter, r *http.Request) {
	loc, raw, err := h.svc.RotateCredential(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err, "failed to rotate credential")
		return
	}
	respond(w, http.StatusOK, dtoV1.CreateLocationResponse{Location: mapLocation(loc), Credential: raw})
}

// Delete handles DELETE /api/v1/locations/{id}
//
// @Summary     Delete a location
// @Tags        locations
// @Security    BearerAuth
// @Produce     json
// @Param       id path string true "Location ID"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.DeleteLocationResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Router      /locations/{id} [delete]
func (h *LocationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	adjusted, err := h.svc.Delete(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err, "failed to delete location")
		return
	}
	if adjusted == nil {
		adjusted = []string{}
	}
	respond(w, http.StatusOK, dtoV1.DeleteLocationResponse{AdjustedMonitors: adjusted})
}

// SetMonitorLocations handles PUT /api/v1/monitors/{id}/locations
//
// @Summary     Choose where a monitor runs
// @Tags        locations
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id   path string true "Monitor ID"
// @Param       body body dtoV1.SetMonitorLocationsRequest true "Locations and rule"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.MonitorLocationsResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Failure     422 {object} dtoV1.ErrorResponse
// @Router      /monitors/{id}/locations [put]
func (h *LocationHandler) SetMonitorLocations(w http.ResponseWriter, r *http.Request) {
	var req dtoV1.SetMonitorLocationsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "invalid request body")
		return
	}
	id := chi.URLParam(r, "id")
	as := make([]domain.ResourceLocation, 0, len(req.Locations))
	for _, l := range req.Locations {
		as = append(as, domain.ResourceLocation{LocationID: l.ID, AllowCredentials: l.AllowCredentials})
	}
	if err := h.svc.SetResourceLocations(r.Context(), id, as, req.Required); err != nil {
		h.fail(w, r, err, "failed to set locations")
		return
	}
	h.writeMonitorLocations(w, r, id)
}

// GetMonitorLocations handles GET /api/v1/monitors/{id}/locations
//
// @Summary     A monitor's locations and their latest results
// @Tags        locations
// @Security    BearerAuth
// @Produce     json
// @Param       id path string true "Monitor ID"
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.MonitorLocationsResponse]
// @Failure     404 {object} dtoV1.ErrorResponse
// @Router      /monitors/{id}/locations [get]
func (h *LocationHandler) GetMonitorLocations(w http.ResponseWriter, r *http.Request) {
	h.writeMonitorLocations(w, r, chi.URLParam(r, "id"))
}

func (h *LocationHandler) writeMonitorLocations(w http.ResponseWriter, r *http.Request, resourceID string) {
	ctx := r.Context()
	rl, err := h.svc.GetResourceLocations(ctx, resourceID)
	if err != nil {
		h.fail(w, r, err, "failed to read locations")
		return
	}
	all, err := h.repo.List(ctx)
	if err != nil {
		h.fail(w, r, err, "failed to read locations")
		return
	}
	byID := map[string]*domain.Location{}
	for _, l := range all {
		byID[l.ID] = l
	}
	results, _ := h.repo.LatestResults(ctx, resourceID)
	latest := map[string]domain.RoundResult{}
	for _, rr := range results {
		latest[rr.LocationID] = rr
	}

	out := dtoV1.MonitorLocationsResponse{Locations: []dtoV1.MonitorLocationResponse{}, Required: rl.Required, RequiredExplicit: rl.Explicit}
	reporting, silent := 0, 0
	for _, a := range rl.Assignments {
		m := dtoV1.MonitorLocationResponse{ID: a.LocationID, AllowCredentials: a.AllowCredentials}
		if a.LocationID == domain.MainLocationID {
			m.Name, m.State = "Main instance", domain.LocationStateOnline
		} else if l, ok := byID[a.LocationID]; ok {
			m.Name, m.State = l.Name, l.State
		} else {
			continue
		}
		if rr, ok := latest[a.LocationID]; ok {
			m.LastResult = &dtoV1.LocationResultResponse{
				Status: string(rr.Status), ResponseTimeMs: rr.ResponseTimeMs, Cause: rr.Cause,
				ReceivedAt: rr.ReceivedAt.UTC().Format(time.RFC3339), Late: rr.Late,
			}
			if rr.Status == domain.LocationSilent {
				silent++
			} else {
				reporting++
			}
		}
		out.Locations = append(out.Locations, m)
	}
	sort.SliceStable(out.Locations, func(i, j int) bool {
		if (out.Locations[i].ID == domain.MainLocationID) != (out.Locations[j].ID == domain.MainLocationID) {
			return out.Locations[i].ID == domain.MainLocationID
		}
		return out.Locations[i].Name < out.Locations[j].Name
	})
	out.ChecksImpaired = silent > 0
	out.NotChecked = silent > 0 && reporting == 0
	respond(w, http.StatusOK, out)
}
