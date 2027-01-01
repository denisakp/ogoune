package notifier

import (
	"context"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
)

// ComponentNotification carries derived component state for aggregated notifications.
type ComponentNotification struct {
	Component domain.Component
	Status    domain.ComponentStatus
	Previous  *domain.ComponentStatus
	Impacted  []ComponentResource
}

// ComponentResource captures a simplified view of a resource for notifications.
type ComponentResource struct {
	ID     string
	Name   string
	Status domain.ResourceStatus
}

// NotificationPayload is a union of either a resource incident, a component update, or an expiry alert.
// Exactly one field should be non-nil per dispatch.
type NotificationPayload struct {
	Incident  *domain.Incident
	Component *ComponentNotification
	Expiry    *ExpiryNotification
	Flapping  *FlappingNotification
	Reminder  *ReminderNotification
	Report    *ReportNotification
	Operator  *OperatorNotification

	// Explanation qualifies Incident; it is NOT another arm of the union above
	// (spec 091). Non-nil only alongside Incident, and only when a kernel event
	// fell inside the incident's correlation window.
	//
	// Nil is the normal case, and every renderer MUST then produce exactly the
	// bytes it produced before this field existed -- no empty element, no null
	// key, no stray whitespace. That is asserted against captured fixtures in
	// golden_incident_test.go rather than left to review (FR-012, SC-003).
	Explanation *domain.IncidentExplanation

	// Escalation says the message comes from an escalation step (spec 101). Like
	// Explanation it qualifies Incident and is not another arm of the union. Nil
	// gives exactly the usual bytes.
	Escalation *EscalationNotification
}

// EscalationNotification qualifies Incident on a message sent by an escalation step (spec 101).
type EscalationNotification struct {
	PolicyName  string
	Step        int
	TotalSteps  int
	OpenMinutes int
}

// OperatorNotification is a plain operator-facing message (spec 083): an
// agent-down / recovery alert or an unread-notification digest. It carries no
// monitoring-specific structure — the SMTP and webhook notifiers render it
// generically. It is NOT a new channel type; existing channels deliver it.
type OperatorNotification struct {
	Title string   // subject / heading
	Body  string   // one-line summary
	Items []string // optional bullet list (e.g. offline hosts, unread entries)
}

// ExpiryNotification carries expiry-specific data for threshold alert dispatching.
type ExpiryNotification struct {
	Resource      domain.Resource
	ExpiryType    string // "ssl" | "domain"
	DaysRemaining int
	ExpiresAt     time.Time
	Issuer        string // certificate issuer (SSL) or registrar (domain)
	Threshold     int    // which threshold triggered this alert
	TriggeredAt   time.Time
}

type FlappingNotification struct {
	Resource           domain.Resource
	TransitionCount    int
	WindowSeconds      int
	MaxDurationMinutes int
	FlapStartedAt      *time.Time
	Stabilized         bool
	FinalStatus        domain.ResourceStatus
	TriggeredAt        time.Time
}

type ReminderNotification struct {
	Resource       domain.Resource
	Incident       domain.Incident
	ElapsedMinutes int
	TriggeredAt    time.Time
}

// Notifier defines the interface for sending notifications.
// Both SMTP and Webhook notifiers implement this interface.
type Notifier interface {
	Send(ctx context.Context, payload NotificationPayload) error
}
