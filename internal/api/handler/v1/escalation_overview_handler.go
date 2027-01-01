package v1

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/denisakp/ogoune/internal/domain"
	dtoV1 "github.com/denisakp/ogoune/internal/dto/v1"
)

// EscalationOverviewProvider reads what the escalation policies cover.
type EscalationOverviewProvider interface {
	Overview(ctx context.Context) (*domain.EscalationOverview, error)
}

// EscalationOverviewHandler serves the figures of the Escalation page (spec 101).
type EscalationOverviewHandler struct {
	svc EscalationOverviewProvider
}

func NewEscalationOverviewHandler(svc EscalationOverviewProvider) *EscalationOverviewHandler {
	return &EscalationOverviewHandler{svc: svc}
}

// Get handles GET /api/v1/escalation/overview
//
// @Summary     What the escalation policies cover, and their figures over 30 days
// @Tags        escalation
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} dtoV1.SingleResponse[dtoV1.EscalationOverviewResponse]
// @Failure     401 {object} dtoV1.ErrorResponse
// @Failure     500 {object} dtoV1.ErrorResponse
// @Router      /escalation/overview [get]
func (h *EscalationOverviewHandler) Get(w http.ResponseWriter, r *http.Request) {
	o, err := h.svc.Overview(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "escalation overview not read", "error", err)
		respondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read the escalation overview")
		return
	}
	out := dtoV1.EscalationOverviewResponse{
		Stats: dtoV1.EscalationStatsResponse{
			Policies: len(o.Policies), CoveredMonitors: o.CoveredMonitors,
			Escalated30d: o.Escalated, AvgAckSeconds: o.AvgAckSeconds,
		},
		Policies: make([]dtoV1.EscalationPolicyOverviewResponse, 0, len(o.Policies)),
	}
	for _, p := range o.Policies {
		problems := make([]dtoV1.EscalationProblemResponse, 0, len(p.Problems))
		for _, x := range p.Problems {
			problems = append(problems, dtoV1.EscalationProblemResponse{Kind: string(x.Kind), Step: x.Step})
		}
		out.Policies = append(out.Policies, dtoV1.EscalationPolicyOverviewResponse{
			PolicyID: p.PolicyID, ScopeLabel: p.ScopeLabel, CoveredMonitors: p.CoveredMonitors, Problems: problems,
		})
	}
	respond(w, http.StatusOK, out)
}
