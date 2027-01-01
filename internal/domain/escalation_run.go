package domain

import "time"

// EscalationRunState is where the chain of one incident stands (spec 101).
type EscalationRunState string

const (
	// EscalationNone: the incident was evaluated and no policy matched. Final.
	EscalationNone EscalationRunState = "none"
	// EscalationWaiting: the next step is due at NextDueAt.
	EscalationWaiting EscalationRunState = "waiting"
	// EscalationHeld: a step is due but must wait (see HoldReason).
	EscalationHeld EscalationRunState = "held"
	// EscalationEnded: nothing more is sent (see EndReason). Final.
	EscalationEnded EscalationRunState = "ended"
)

// EscalationEndReason says why a chain ended.
type EscalationEndReason string

const (
	EscalationEndResolved      EscalationEndReason = "resolved"
	EscalationEndAcknowledged  EscalationEndReason = "acknowledged"
	EscalationEndCompleted     EscalationEndReason = "completed"
	EscalationEndMonitorPaused EscalationEndReason = "monitor_paused"
	// EscalationEndBeforeUpgrade marks the incidents that were open when the
	// engine was installed. Written by migration 0040 only.
	EscalationEndBeforeUpgrade EscalationEndReason = "before_upgrade"
)

// EscalationHoldReason says why a due step waits.
type EscalationHoldReason string

const (
	EscalationHoldMaintenance EscalationHoldReason = "maintenance"
	EscalationHoldFlapping    EscalationHoldReason = "flapping"
)

// EscalationRunStep is one step as it was when the incident opened.
type EscalationRunStep struct {
	Order        int      `json:"order"`
	DelayMinutes int      `json:"delay_minutes"`
	ChannelIDs   []string `json:"channel_ids"`
}

// Delay is the time between the previous step, or the opening of the incident,
// and this one.
func (s EscalationRunStep) Delay() time.Duration { return time.Duration(s.DelayMinutes) * time.Minute }

// EscalationRun is the chain of one incident. A zero time means "none".
type EscalationRun struct {
	IncidentID string
	PolicyID   string
	PolicyName string
	Steps      []EscalationRunStep
	State      EscalationRunState
	EndReason  EscalationEndReason
	NextStep   int // 1-based
	NextDueAt  time.Time
	HoldReason EscalationHoldReason
	HoldSeenAt time.Time // last scan that saw the hold
	LeaseOwner string
	LeaseUntil time.Time
	StartedAt  time.Time // when the incident opened
	EndedAt    time.Time
	UpdatedAt  time.Time
}

// IsLive reports whether the chain can still send a step.
func (r *EscalationRun) IsLive() bool {
	return r.State == EscalationWaiting || r.State == EscalationHeld
}

// Ran reports whether a policy applied to the incident: false for an incident
// without a policy and for one that was open at the upgrade.
func (r *EscalationRun) Ran() bool {
	return r.State != EscalationNone && r.EndReason != EscalationEndBeforeUpgrade
}

// StepDeliveryStatus is the result of one step on one channel.
type StepDeliveryStatus string

const (
	// DeliveryPending is used by recovery messages only: owed, not sent yet.
	DeliveryPending StepDeliveryStatus = "pending"
	DeliverySending StepDeliveryStatus = "sending"
	DeliverySent    StepDeliveryStatus = "sent"
	DeliveryFailed  StepDeliveryStatus = "failed"
	DeliverySkipped StepDeliveryStatus = "skipped"
)

// Details of a delivery that is not an error text.
const (
	DeliveryDetailDisabled     = "disabled"
	DeliveryDetailDeleted      = "deleted"
	DeliveryDetailResolved     = "resolved"
	DeliveryDetailAcknowledged = "acknowledged"
	DeliveryDetailInterrupted  = "interrupted"
)

// RecoveryStep is the step number of a recovery message.
const RecoveryStep = 0

// StepDelivery is one message of a chain: one step on one channel. Detail never
// holds a secret.
type StepDelivery struct {
	IncidentID  string
	Step        int // RecoveryStep for the recovery message
	ChannelID   string
	ChannelName string
	ChannelType NotificationChannelType
	Status      StepDeliveryStatus
	Detail      string
	AttemptedAt time.Time
	UpdatedAt   time.Time
	// Retaken is set by ClaimDelivery and not stored: an earlier attempt was cut
	// short, and its message may have arrived.
	Retaken bool
}

// AcknowledgementVia says how an incident was acknowledged.
type AcknowledgementVia string

const (
	AcknowledgedViaSession AcknowledgementVia = "session"
	AcknowledgedViaAPIKey  AcknowledgementVia = "api_key"
)

// IncidentAcknowledgement records who took charge of an incident.
// UserID is empty once the account was erased.
type IncidentAcknowledgement struct {
	IncidentID string
	UserID     string
	Via        AcknowledgementVia
	At         time.Time
}

// AcknowledgementDetail is an acknowledgement with the name of its author, empty
// once the account was erased.
type AcknowledgementDetail struct {
	IncidentAcknowledgement
	UserName string
}

// EscalationDetail is the chain of an incident and every message it sent.
type EscalationDetail struct {
	Run        EscalationRun
	Deliveries []StepDelivery
}

// EscalationFigures are the numbers of the Escalation page over a period.
// AvgAckSeconds is nil when nothing was acknowledged.
type EscalationFigures struct {
	Escalated     int
	AvgAckSeconds *int64
}

// EscalationProblem is a reason why a policy, or one of its steps, reaches nobody.
type EscalationProblem struct {
	Kind EscalationProblemKind
	Step int // 1-based; 0 when the problem is not about one step
}

type EscalationProblemKind string

const (
	// EscalationProblemScopeMissing: the component or the tag no longer exists.
	EscalationProblemScopeMissing EscalationProblemKind = "scope_missing"
	// EscalationProblemNoMonitor: no active monitor, or a policy above takes them.
	EscalationProblemNoMonitor EscalationProblemKind = "no_monitor"
	// EscalationProblemStepUnreachable: every channel is disabled, deleted or unreadable.
	EscalationProblemStepUnreachable EscalationProblemKind = "step_unreachable"
)

// EscalationPolicyOverview is what one policy covers today. A monitor counts for
// the first active policy that matches it, and for no other.
type EscalationPolicyOverview struct {
	PolicyID        string
	ScopeLabel      string
	CoveredMonitors int
	Problems        []EscalationProblem
}

// EscalationOverview is the content of the Escalation page.
type EscalationOverview struct {
	EscalationFigures
	CoveredMonitors int
	Policies        []EscalationPolicyOverview
}

// EscalationPolicyMatches reports whether the scope of a policy covers the
// monitor. A tag is matched by identifier or by name: policies saved by older
// versions hold the name.
func EscalationPolicyMatches(p *EscalationPolicy, r *Resource) bool {
	switch p.Scope.Kind {
	case EscalationScopeComponent:
		return r.ComponentID != nil && *r.ComponentID == p.Scope.Value
	case EscalationScopeTag:
		for _, t := range r.Tags {
			if t != nil && (t.ID == p.Scope.Value || t.Name == p.Scope.Value) {
				return true
			}
		}
	}
	return false
}

// FirstMatchingPolicy returns the first active policy that covers the monitor,
// or nil. The policies must be in priority order.
func FirstMatchingPolicy(policies []*EscalationPolicy, r *Resource) *EscalationPolicy {
	for _, p := range policies {
		if p.IsActive && EscalationPolicyMatches(p, r) {
			return p
		}
	}
	return nil
}
