package v1_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"

	v1 "github.com/denisakp/ogoune/internal/api/handler/v1"
	"github.com/denisakp/ogoune/internal/api/middleware"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/service"
)

type stubAcknowledger struct {
	err error
	got []string
}

func (s *stubAcknowledger) Acknowledge(_ context.Context, id, userID string, via domain.AcknowledgementVia) error {
	s.got = append(s.got, id+" "+userID+" "+string(via))
	return s.err
}

var ackTime = time.Date(2027, 1, 1, 2, 7, 0, 0, time.UTC)

func escalatedIncident() *domain.Incident {
	return &domain.Incident{
		Base: domain.Base{ID: "inc"}, StartedAt: ackTime,
		Acknowledgement: &domain.AcknowledgementDetail{UserName: "Ada", IncidentAcknowledgement: domain.IncidentAcknowledgement{
			UserID: "u1", Via: domain.AcknowledgedViaSession, At: ackTime}},
		Escalation: &domain.EscalationDetail{
			Run: domain.EscalationRun{PolicyID: "p", PolicyName: "Payments", State: domain.EscalationWaiting, NextStep: 2,
				NextDueAt: ackTime.Add(8 * time.Minute), Steps: make([]domain.EscalationRunStep, 3)},
			Deliveries: []domain.StepDelivery{{Step: 1, ChannelID: "c", ChannelName: "Ops", ChannelType: "slack", Status: domain.DeliverySent, UpdatedAt: ackTime}},
		},
	}
}

func TestIncidentV1_Acknowledge(t *testing.T) {
	for _, tc := range []struct {
		name, method string
		scope        domain.APIKeyScope
		err          error
		status       int
		body, called string
	}{
		{name: "from the page", method: "jwt", scope: domain.APIKeyScopeReadWrite, status: 200, body: `"name":"Ada"`, called: "inc u1 session"},
		{name: "with a key", method: "api_key", scope: domain.APIKeyScopeReadWrite, status: 200, body: `"via":"session"`, called: "inc u1 api_key"},
		{name: "read-only key", method: "api_key", scope: domain.APIKeyScopeRead, status: 403},
		{name: "unknown", method: "jwt", scope: domain.APIKeyScopeReadWrite, err: service.ErrResourceNotFound, status: 404, body: "RESOURCE_NOT_FOUND", called: "inc u1 session"},
		{name: "resolved", method: "jwt", scope: domain.APIKeyScopeReadWrite, err: service.ErrIncidentResolved, status: 409, body: "INCIDENT_RESOLVED", called: "inc u1 session"},
		{name: "broken", method: "jwt", scope: domain.APIKeyScopeReadWrite, err: errors.New("secret detail"), status: 500, body: "INTERNAL_ERROR", called: "inc u1 session"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			acks := &stubAcknowledger{err: tc.err}
			h := v1.NewIncidentHandler(&mockIncidentService{incident: escalatedIncident()}).WithAcknowledger(acks)
			r := chi.NewRouter()
			r.With(middleware.RequireReadWrite).Post("/incidents/{id}/acknowledge", h.Acknowledge)
			ctx := context.WithValue(context.Background(), "user_id", "u1")
			ctx = context.WithValue(ctx, "auth_method", tc.method)
			ctx = context.WithValue(ctx, "api_key_scope", tc.scope)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodPost, "/incidents/inc/acknowledge", nil))

			assert.Equal(t, tc.status, w.Code)
			assert.Contains(t, w.Body.String(), tc.body)
			assert.NotContains(t, w.Body.String(), "secret detail")
			if tc.called == "" {
				assert.Empty(t, acks.got)
			} else {
				assert.Equal(t, []string{tc.called}, acks.got)
			}
		})
	}
}

func TestIncidentV1_DetailEscalation(t *testing.T) {
	get := func(inc *domain.Incident) string {
		h := v1.NewIncidentHandler(&mockIncidentService{incident: inc, incidents: []*domain.Incident{inc}})
		w := httptest.NewRecorder()
		h.Get(w, httptest.NewRequest(http.MethodGet, "/incidents/inc", nil))
		return w.Body.String()
	}
	body := get(escalatedIncident())
	assert.Contains(t, body, `"acknowledgement":{"at":"2027-01-01T02:07:00Z","by":{"id":"u1","name":"Ada"},"via":"session"}`)
	assert.Contains(t, body, `"escalation":{"policy_id":"p","policy_name":"Payments","state":"waiting","end_reason":"","hold_reason":"","next_step":2,"total_steps":3,"next_due_at":"2027-01-01T02:15:00Z",`+
		`"deliveries":[{"step":1,"channel_id":"c","channel_name":"Ops","channel_type":"slack","status":"sent","detail":"","at":"2027-01-01T02:07:00Z"}]}`)

	erased := escalatedIncident()
	erased.Acknowledgement.UserID, erased.Acknowledgement.UserName = "", ""
	erased.Escalation.Run.State = domain.EscalationEnded
	body = get(erased)
	assert.Contains(t, body, `"acknowledgement":{"at":"2027-01-01T02:07:00Z","via":"session"}`)
	assert.Contains(t, body, `"next_step":0,"total_steps":3,"next_due_at":null`)

	// An incident without either reads exactly as before, in the list too.
	plain := &domain.Incident{Base: domain.Base{ID: "inc"}}
	assert.NotContains(t, get(plain), "acknowledgement")
	assert.NotContains(t, get(plain), "escalation")
}
