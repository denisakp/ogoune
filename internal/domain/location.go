package domain

import "time"
import "slices"

// MainLocationID is the built-in location: the instance running Ogoune. It is
// not a row of check_locations; it appears in resource_locations only when a
// monitor combines the main instance with probes (spec 099).
const MainLocationID = "main"

// LocationOutcome is what one location said about one round.
type LocationOutcome string

const (
	LocationUp     LocationOutcome = "up"
	LocationDown   LocationOutcome = "down"
	LocationSilent LocationOutcome = "silent" // did not answer; neither failure nor success
)

// RoundOutcome is the decided result of a round (spec 099, contracts/quorum.md).
type RoundOutcome string

const (
	RoundFailed    RoundOutcome = "failed"
	RoundOK        RoundOutcome = "ok"
	RoundUndecided RoundOutcome = "undecided"
)

// Location liveness states.
const (
	LocationStateNever   = "never"
	LocationStateOnline  = "online"
	LocationStateOffline = "offline"
)

// MaxLocationsPerMonitor bounds a monitor's location list.
const MaxLocationsPerMonitor = 10

// Location is a remote probe the operator registered. The credential is stored
// hashed; it is shown once, at creation or rotation.
type Location struct {
	Base
	Name             string     `json:"name"`
	CredentialHash   string     `json:"-"`
	CredentialPrefix string     `json:"credential_prefix"`
	IsActive         bool       `json:"is_active"`
	LastSeenAt       *time.Time `json:"last_seen_at"`
	// Capabilities lists the check types the probe declared it can run, as of
	// CapabilitiesAt. Empty until the first connection.
	Capabilities   []string   `json:"capabilities"`
	CapabilitiesAt *time.Time `json:"capabilities_at"`
	State          string     `json:"state"`
	OfflineSince   *time.Time `json:"offline_since"`
	Alerted        bool       `json:"-"`
}

// CanRun reports whether the probe declared support for a check type.
func (l *Location) CanRun(t ResourceType) bool {
	return slices.Contains(l.Capabilities, string(t))
}

// ResourceLocation assigns a location to a monitor.
type ResourceLocation struct {
	ResourceID         string `json:"resource_id"`
	LocationID         string `json:"location_id"`
	AllowCredentials   bool   `json:"allow_credentials"`
	UnsupportedAlerted bool   `json:"-"`
}

// CheckRound is one execution of a multi-location monitor.
type CheckRound struct {
	ID         string
	ResourceID string
	StartedAt  time.Time
	ClosedAt   *time.Time
	Required   int
	Total      int
	Outcome    RoundOutcome
}

// RoundResult is what one location reported (or failed to report) in a round.
type RoundResult struct {
	RoundID        string          `json:"round_id"`
	LocationID     string          `json:"location_id"`
	Status         LocationOutcome `json:"status"`
	ResponseTimeMs int             `json:"response_time_ms"`
	Cause          string          `json:"cause,omitempty"`
	ReceivedAt     time.Time       `json:"received_at"`
	Late           bool            `json:"late"`
}

// LocationRequest asks one probe to run one check for one round. It never
// carries a secret: the payload is built when the probe fetches it.
type LocationRequest struct {
	ID         string
	RoundID    string
	ResourceID string
	LocationID string
	CreatedAt  time.Time
	ClaimedAt  *time.Time
	ExpiresAt  time.Time
}

// LocationOutcomeView is a location's verdict attached to a decided
// CheckResult so incidents can say who failed and who did not.
type LocationOutcomeView struct {
	LocationID     string
	Name           string
	Status         LocationOutcome
	ResponseTimeMs int
}
