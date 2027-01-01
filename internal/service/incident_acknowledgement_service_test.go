package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
)

type stubEnder struct {
	ended []string
	err   error
}

func (s *stubEnder) End(_ context.Context, id string, reason domain.EscalationEndReason) error {
	s.ended = append(s.ended, id+":"+string(reason))
	return s.err
}

type ackFixture struct {
	svc       *IncidentAcknowledgementService
	detail    *IncidentService
	runs      *fake.EscalationRunFake
	users     *fake.UserRepository
	ender     *stubEnder
	incidents *fake.IncidentFake
}

func newAckFixture(t *testing.T, resolvedAt *time.Time) *ackFixture {
	t.Helper()
	f := &ackFixture{runs: fake.NewEscalationRunFake(), users: fake.NewUserRepository(), ender: &stubEnder{}, incidents: fake.NewIncidentFake()}
	_, err := f.incidents.Create(context.Background(), &domain.Incident{Base: domain.Base{ID: "inc"}, ResourceID: "res", StartedAt: time.Now(), ResolvedAt: resolvedAt})
	require.NoError(t, err)
	for _, name := range []string{"Ada", "Grace"} {
		_, err := f.users.Create(context.Background(), &domain.User{Base: domain.Base{ID: name}, Name: name, Email: name + "@example.com"})
		require.NoError(t, err)
	}
	steps := fake.NewIncidentEventStepFake()
	f.svc = NewIncidentAcknowledgementService(f.incidents, f.runs, steps, f.ender)
	f.detail = NewIncidentService(f.incidents, steps, nil, nil, 0).WithEscalation(f.runs, f.runs, f.users)
	return f
}

func TestAcknowledge_KeepsTheFirst(t *testing.T) {
	ctx := context.Background()
	f := newAckFixture(t, nil)
	require.NoError(t, f.svc.Acknowledge(ctx, "inc", "Ada", domain.AcknowledgedViaSession))
	require.NoError(t, f.svc.Acknowledge(ctx, "inc", "Grace", domain.AcknowledgedViaAPIKey))

	got, err := f.detail.GetIncidentByID(ctx, "inc")
	require.NoError(t, err)
	require.NotNil(t, got.Acknowledgement)
	assert.Equal(t, "Ada", got.Acknowledgement.UserName)
	assert.Equal(t, domain.AcknowledgedViaSession, got.Acknowledgement.Via)
	assert.Equal(t, []string{"inc:acknowledged", "inc:acknowledged"}, f.ender.ended, "a repeated call stops a chain the first one could not")
	require.Len(t, got.EventStep, 1, "one timeline entry")
	assert.Equal(t, domain.IncidentEventStepAcknowledged, got.EventStep[0].Step)
	assert.Nil(t, got.EventStep[0].Message, "the timeline names nobody")
}

func TestAcknowledge_Refused(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	f := newAckFixture(t, &now)
	assert.ErrorIs(t, f.svc.Acknowledge(ctx, "inc", "Ada", domain.AcknowledgedViaSession), ErrIncidentResolved)
	assert.ErrorIs(t, f.svc.Acknowledge(ctx, "nope", "Ada", domain.AcknowledgedViaSession), ErrResourceNotFound)
	assert.Empty(t, f.ender.ended)
}

func TestAcknowledge_StandsWhenTheChainCannotBeStopped(t *testing.T) {
	f := newAckFixture(t, nil)
	f.ender.err = errors.New("database is down")
	require.NoError(t, f.svc.Acknowledge(context.Background(), "inc", "Ada", domain.AcknowledgedViaSession))
	_, err := f.runs.GetAcknowledgement(context.Background(), "inc")
	assert.NoError(t, err)
}

func TestIncidentDetail_Escalation(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name  string
		run   *domain.EscalationRun
		shown bool
	}{
		{"never evaluated", nil, false},
		{"no policy", &domain.EscalationRun{State: domain.EscalationNone}, false},
		{"open before the upgrade", &domain.EscalationRun{State: domain.EscalationEnded, EndReason: domain.EscalationEndBeforeUpgrade}, false},
		{"running", &domain.EscalationRun{State: domain.EscalationWaiting, PolicyName: "Payments", NextStep: 1}, true},
		{"completed", &domain.EscalationRun{State: domain.EscalationEnded, EndReason: domain.EscalationEndCompleted}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAckFixture(t, nil)
			if tc.run != nil {
				tc.run.IncidentID = "inc"
				_, err := f.runs.InsertRun(ctx, tc.run)
				require.NoError(t, err)
			}
			got, err := f.detail.GetIncidentByID(ctx, "inc")
			require.NoError(t, err)
			assert.Equal(t, tc.shown, got.Escalation != nil)
			assert.Nil(t, got.Acknowledgement)
		})
	}
}
