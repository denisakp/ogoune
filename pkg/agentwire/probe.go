package agentwire

// ProbeSchemaVersion is the version of the probe wire format (spec 099).
const ProbeSchemaVersion = 1

// ProbeWork is the body of GET /api/v1/probe/work: check requests the probe
// must run. It carries only the monitors assigned to the calling location, and
// a credential only where the operator explicitly allowed it for that pair.
type ProbeWork struct {
	SchemaVersion int            `json:"schema_version"`
	Requests      []ProbeRequest `json:"requests"`
}

// ProbeRequest is one check to run.
type ProbeRequest struct {
	ID         string       `json:"id"`
	RoundID    string       `json:"round_id"`
	DeadlineMs int64        `json:"deadline_ms"` // how long the probe has, from receipt
	Monitor    ProbeMonitor `json:"monitor"`
	Credential *ProbeSecret `json:"credential,omitempty"`
}

// ProbeMonitor is the part of a monitor a probe needs to run its check. It is
// an explicit list on purpose: nothing else of the monitor leaves the instance.
type ProbeMonitor struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Type           string  `json:"type"`
	Target         string  `json:"target"`
	TimeoutSeconds int     `json:"timeout"`
	Keyword        *string `json:"keyword,omitempty"`
	KeywordMode    *string `json:"keyword_mode,omitempty"`
	ProtocolType   *string `json:"protocol_type,omitempty"`
	ProtocolPort   *int    `json:"protocol_port,omitempty"`
}

// ProbeSecret is the stored credential of a monitor, sent only with an allowed
// request. The probe must never store or log it.
type ProbeSecret struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Options  string `json:"options,omitempty"`
}

// ProbeResult is the body of POST /api/v1/probe/results.
type ProbeResult struct {
	SchemaVersion  int    `json:"schema_version"`
	RequestID      string `json:"request_id"`
	Status         string `json:"status"` // "up" | "down"
	ResponseTimeMs int    `json:"response_time_ms"`
	Cause          string `json:"cause,omitempty"`
}

// Limits the server enforces on a result.
const (
	MaxProbeCauseLen = 512
	MaxProbeBodySize = 8 * 1024
)
