package domain

import "time"

// CloudProvider identifies a cloud provider Ogoune can read from (spec 100).
type CloudProvider string

const CloudProviderCloudflare CloudProvider = "cloudflare"

// CloudConnectionStatus is the health of a stored connection.
type CloudConnectionStatus string

const (
	CloudConnected      CloudConnectionStatus = "connected"
	CloudNeedsAttention CloudConnectionStatus = "needs_attention"
)

// CloudStatusReason says why a connection needs attention.
type CloudStatusReason string

const (
	CloudReasonNone                   CloudStatusReason = ""
	CloudReasonInvalidToken           CloudStatusReason = "invalid_token"
	CloudReasonInsufficientPermission CloudStatusReason = "insufficient_permission"
	CloudReasonRateLimited            CloudStatusReason = "rate_limited"
	CloudReasonUnreachable            CloudStatusReason = "unreachable"
)

// CloudConnection links this instance to one account at one provider. The
// token exists only as an encrypted envelope (TokenEnc, never serialised); no
// plaintext field exists on purpose.
type CloudConnection struct {
	ID               string
	Provider         CloudProvider
	Name             string
	TokenEnc         []byte `json:"-"`
	TokenFingerprint string `json:"-"`
	Status           CloudConnectionStatus
	StatusReason     CloudStatusReason
	ReadOnlyVerified bool
	LastUsedAt       *time.Time
	CreatedBy        string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ResourceOrigin records which discovered item a monitor was created from.
// Keyed by (Provider, ExternalKey) rather than by connection so the record
// outlives its connection. ConnectionID is empty once that connection is gone.
type ResourceOrigin struct {
	ResourceID     string
	Provider       CloudProvider
	ExternalKey    string
	ConnectionID   string
	ConnectionName string
	CreatedAt      time.Time
}

// DiscoveryState is where a discovered item stands relative to existing monitors.
type DiscoveryState string

const (
	DiscoveryNew           DiscoveryState = "new"
	DiscoveryImported      DiscoveryState = "imported"
	DiscoveryNoLongerFound DiscoveryState = "no_longer_found"
)

// DiscoveredItem is something the provider reports. Never persisted.
type DiscoveredItem struct {
	Key           string
	Hostname      string
	ProposedTypes []ResourceType
	State         DiscoveryState
	ResourceID    string // set when State is imported or no_longer_found
}

// NewULID returns a fresh ULID string (same generator as Base.EnsureID).
func NewULID() string {
	var b Base
	b.EnsureID()
	return b.ID
}
