package v1

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/denisakp/ogoune/internal/api/middleware"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/pkg/agentwire"
)

const (
	probeLongPoll    = 25 * time.Second
	probePollEvery   = time.Second
	probeClaimBatch  = 10
	probeNoContent   = http.StatusNoContent
	probeSchemaError = "unsupported schema_version"
)

type probeResources interface {
	FindByID(ctx context.Context, id string) (*domain.Resource, error)
}

// ProbeHandler is what a remote probe talks to (spec 099). Authenticated by the
// location credential only; it can fetch the checks assigned to the calling
// location and post their results, nothing else.
type ProbeHandler struct {
	locs      port.LocationRepository
	resources probeResources
	now       func() time.Time
	longPoll  time.Duration
	pollEvery time.Duration
}

func NewProbeHandler(locs port.LocationRepository, resources probeResources) *ProbeHandler {
	return &ProbeHandler{locs: locs, resources: resources, now: time.Now, longPoll: probeLongPoll, pollEvery: probePollEvery}
}

// SetTiming shortens the long-poll. Tests only.
func (h *ProbeHandler) SetTiming(longPoll, pollEvery time.Duration) {
	h.longPoll, h.pollEvery = longPoll, pollEvery
}

func parseTypes(q string) []string {
	var out []string
	for _, t := range strings.Split(q, ",") {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// Work handles GET /api/v1/probe/work (long-poll).
func (h *ProbeHandler) Work(w http.ResponseWriter, r *http.Request) {
	loc, ok := middleware.LocationFromContext(r.Context())
	if !ok {
		respondError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or revoked location credential")
		return
	}
	ctx := r.Context()
	types := parseTypes(r.URL.Query().Get("types"))
	if len(types) == 0 {
		types = loc.Capabilities
	}
	_ = h.locs.TouchSeen(ctx, loc.ID, h.now(), types)

	// The server's global write timeout is shorter than the long-poll; lift it
	// for this request only, or the connection is cut before the answer.
	_ = http.NewResponseController(w).SetWriteDeadline(h.now().Add(h.longPoll + 10*time.Second))

	deadline := h.now().Add(h.longPoll)
	for {
		reqs, err := h.locs.ClaimPending(ctx, loc.ID, h.now(), probeClaimBatch)
		if err != nil {
			respondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read work")
			return
		}
		if work := h.build(ctx, loc.ID, reqs); len(work.Requests) > 0 {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(work)
			return
		}
		if !h.now().Before(deadline) {
			w.WriteHeader(probeNoContent)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(h.pollEvery):
		}
		// A revoked or disabled probe must stop at once, even mid long-poll.
		if cur, err := h.locs.FindByID(ctx, loc.ID); err != nil || !cur.IsActive {
			respondError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or revoked location credential")
			return
		}
		_ = h.locs.TouchSeen(ctx, loc.ID, h.now(), types)
	}
}

// build turns claimed requests into probe work. A request whose monitor is gone,
// inactive, or no longer assigned to this location is dropped (it will be
// silent for its round); a credential is included only when the operator
// allowed it for this exact pair.
func (h *ProbeHandler) build(ctx context.Context, locationID string, reqs []domain.LocationRequest) agentwire.ProbeWork {
	work := agentwire.ProbeWork{SchemaVersion: agentwire.ProbeSchemaVersion, Requests: []agentwire.ProbeRequest{}}
	for _, q := range reqs {
		res, err := h.resources.FindByID(ctx, q.ResourceID)
		if err != nil || !res.IsActive {
			continue
		}
		as, err := h.locs.ListAssignments(ctx, q.ResourceID)
		if err != nil {
			continue
		}
		var assigned *domain.ResourceLocation
		for i := range as {
			if as[i].LocationID == locationID {
				assigned = &as[i]
			}
		}
		if assigned == nil {
			continue
		}
		pr := agentwire.ProbeRequest{
			ID: q.ID, RoundID: q.RoundID,
			DeadlineMs: time.Until(q.ExpiresAt).Milliseconds(),
			Monitor: agentwire.ProbeMonitor{
				ID: res.ID, Name: res.Name, Type: string(res.Type), Target: res.Target, TimeoutSeconds: res.Timeout,
				Keyword: res.Keyword, KeywordMode: res.KeywordMode, ProtocolType: res.ProtocolType, ProtocolPort: res.ProtocolPort,
			},
		}
		if assigned.AllowCredentials && res.Credential != nil {
			pr.Credential = &agentwire.ProbeSecret{
				Username: res.Credential.Username,
				Password: string(res.Credential.Password),
				Options:  string(res.Credential.Options),
			}
		}
		work.Requests = append(work.Requests, pr)
	}
	return work
}

// Results handles POST /api/v1/probe/results.
func (h *ProbeHandler) Results(w http.ResponseWriter, r *http.Request) {
	loc, ok := middleware.LocationFromContext(r.Context())
	if !ok {
		respondError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or revoked location credential")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, agentwire.MaxProbeBodySize)
	var in agentwire.ProbeResult
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respondError(w, r, http.StatusBadRequest, "BAD_REQUEST", "invalid result")
		return
	}
	if in.SchemaVersion != agentwire.ProbeSchemaVersion {
		respondError(w, r, http.StatusBadRequest, "BAD_REQUEST", probeSchemaError)
		return
	}
	var status domain.LocationOutcome
	switch in.Status {
	case "up":
		status = domain.LocationUp
	case "down":
		status = domain.LocationDown
	default:
		respondError(w, r, http.StatusBadRequest, "BAD_REQUEST", "status must be up or down")
		return
	}
	ctx := r.Context()
	req, err := h.locs.FindRequest(ctx, in.RequestID)
	if err != nil || req.LocationID != loc.ID {
		// Unknown, or addressed to another location: indistinguishable on purpose.
		respondError(w, r, http.StatusNotFound, "NOT_FOUND", "unknown request")
		return
	}
	cause := in.Cause
	if len(cause) > agentwire.MaxProbeCauseLen {
		cause = cause[:agentwire.MaxProbeCauseLen]
	}
	ms := in.ResponseTimeMs
	if ms < 0 {
		ms = 0
	}
	late := false
	if round, err := h.locs.FindRound(ctx, req.RoundID); err == nil && round.ClosedAt != nil {
		late = true
	}
	inserted, err := h.locs.InsertResult(ctx, &domain.RoundResult{
		RoundID: req.RoundID, LocationID: loc.ID, Status: status, ResponseTimeMs: ms, Cause: cause,
		ReceivedAt: h.now(), Late: late, // the instance's clock, never the probe's
	})
	if err != nil {
		respondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to store result")
		return
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"accepted": inserted, "duplicate": !inserted})
}
