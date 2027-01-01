package v1

// EscalationOverviewResponse is what the escalation policies cover and did.
// @name EscalationOverviewResponse
type EscalationOverviewResponse struct {
	Stats    EscalationStatsResponse            `json:"stats"`
	Policies []EscalationPolicyOverviewResponse `json:"policies"`
}

// EscalationStatsResponse holds the figures of the Escalation page.
// @name EscalationStatsResponse
type EscalationStatsResponse struct {
	Policies        int `json:"policies"`
	CoveredMonitors int `json:"covered_monitors"`
	// Escalated30d counts the incidents opened in the last 30 days that sent at
	// least one step.
	Escalated30d int `json:"escalated_30d"`
	// AvgAckSeconds is the average time between opening and acknowledgement over
	// the same period; null when nothing was acknowledged.
	AvgAckSeconds *int64 `json:"avg_ack_seconds"`
}

// EscalationPolicyOverviewResponse is what one policy covers today.
// @name EscalationPolicyOverviewResponse
type EscalationPolicyOverviewResponse struct {
	PolicyID   string `json:"policy_id"`
	ScopeLabel string `json:"scope_label"`
	// CoveredMonitors leaves out the monitors taken by a policy above this one.
	CoveredMonitors int                         `json:"covered_monitors"`
	Problems        []EscalationProblemResponse `json:"problems"`
}

// EscalationProblemResponse is a reason why a policy or a step reaches nobody.
// @name EscalationProblemResponse
type EscalationProblemResponse struct {
	// Kind is "scope_missing", "no_monitor" or "step_unreachable".
	Kind string `json:"kind"`
	// Step is set for "step_unreachable" only.
	Step int `json:"step,omitempty"`
}
