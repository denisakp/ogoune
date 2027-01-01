package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
)

// EscalationEnder stops the escalation of one incident.
type EscalationEnder interface {
	End(ctx context.Context, incidentID string, reason domain.EscalationEndReason) error
}

// IncidentAcknowledgementService records who took charge of an incident and
// stops its escalation (spec 101).
type IncidentAcknowledgementService struct {
	incidents  port.IncidentRepository
	acks       port.AcknowledgementRepository
	eventSteps port.IncidentEventStepRepository
	escalation EscalationEnder
	now        func() time.Time
}

func NewIncidentAcknowledgementService(
	incidents port.IncidentRepository,
	acks port.AcknowledgementRepository,
	eventSteps port.IncidentEventStepRepository,
	escalation EscalationEnder,
) *IncidentAcknowledgementService {
	return &IncidentAcknowledgementService{
		incidents: incidents, acks: acks, eventSteps: eventSteps, escalation: escalation,
		now: func() time.Time { return time.Now().UTC() },
	}
}

// Acknowledge takes charge of an open incident. The first acknowledgement stays:
// a second one changes nothing and is not an error.
func (s *IncidentAcknowledgementService) Acknowledge(ctx context.Context, incidentID, userID string, via domain.AcknowledgementVia) error {
	incident, err := s.incidents.FindByID(ctx, incidentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: incident not found", ErrResourceNotFound)
		}
		return fmt.Errorf("acknowledge incident: %w", err)
	}
	if incident.ResolvedAt != nil {
		return ErrIncidentResolved
	}

	first, err := s.acks.Acknowledge(ctx, &domain.IncidentAcknowledgement{
		IncidentID: incidentID, UserID: userID, Via: via, At: s.now(),
	})
	if err != nil {
		return fmt.Errorf("acknowledge incident: %w", err)
	}
	// Also on a repeated call: the first one may have failed to stop the chain.
	// The acknowledgement is stored, so the engine stops it by itself otherwise.
	if err := s.escalation.End(ctx, incidentID, domain.EscalationEndAcknowledged); err != nil {
		slog.Error("acknowledged, but the escalation was not stopped yet", "incident_id", incidentID, "error", err)
	}
	if !first {
		return nil
	}
	// No name here: the account can be erased, the timeline cannot.
	if _, err := s.eventSteps.Create(ctx, &domain.IncidentEventStep{
		IncidentID: incidentID, Step: domain.IncidentEventStepAcknowledged,
	}); err != nil {
		slog.Warn("acknowledgement not written to the timeline", "incident_id", incidentID, "error", err)
	}
	return nil
}
