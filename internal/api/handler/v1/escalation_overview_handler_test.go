package v1_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	v1 "github.com/denisakp/ogoune/internal/api/handler/v1"
	"github.com/denisakp/ogoune/internal/domain"
)

type stubOverview struct {
	out *domain.EscalationOverview
	err error
}

func (s stubOverview) Overview(context.Context) (*domain.EscalationOverview, error) {
	return s.out, s.err
}

func TestEscalationOverviewHandler(t *testing.T) {
	avg := int64(412)
	for _, tc := range []struct {
		name   string
		svc    stubOverview
		status int
		body   string
	}{
		{"nothing yet", stubOverview{out: &domain.EscalationOverview{}}, 200,
			`"data":{"stats":{"policies":0,"covered_monitors":0,"escalated_30d":0,"avg_ack_seconds":null},"policies":[]}`},
		{"figures", stubOverview{out: &domain.EscalationOverview{
			EscalationFigures: domain.EscalationFigures{Escalated: 3, AvgAckSeconds: &avg}, CoveredMonitors: 7,
			Policies: []domain.EscalationPolicyOverview{{PolicyID: "p", ScopeLabel: "Payments", CoveredMonitors: 7,
				Problems: []domain.EscalationProblem{{Kind: domain.EscalationProblemStepUnreachable, Step: 2}}}, {PolicyID: "q", ScopeLabel: "x"}},
		}}, 200, `"data":{"stats":{"policies":2,"covered_monitors":7,"escalated_30d":3,"avg_ack_seconds":412},"policies":[` +
			`{"policy_id":"p","scope_label":"Payments","covered_monitors":7,"problems":[{"kind":"step_unreachable","step":2}]},` +
			`{"policy_id":"q","scope_label":"x","covered_monitors":0,"problems":[]}]}`},
		{"broken", stubOverview{err: errors.New("secret detail")}, 500, "INTERNAL_ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			v1.NewEscalationOverviewHandler(tc.svc).Get(w, httptest.NewRequest(http.MethodGet, "/escalation/overview", nil))
			assert.Equal(t, tc.status, w.Code)
			assert.Contains(t, w.Body.String(), tc.body)
			assert.NotContains(t, w.Body.String(), "secret detail")
		})
	}
}
