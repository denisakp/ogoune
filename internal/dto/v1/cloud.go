package v1

// CreateCloudConnectionRequest connects a cloud account. The token is accepted
// here and never returned by any response.
// @name CreateCloudConnectionRequest
type CreateCloudConnectionRequest struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	Token    string `json:"token"`
}

// RenameCloudConnectionRequest renames a connection.
// @name RenameCloudConnectionRequest
type RenameCloudConnectionRequest struct {
	Name string `json:"name"`
}

// RotateCloudConnectionRequest replaces the stored token.
// @name RotateCloudConnectionRequest
type RotateCloudConnectionRequest struct {
	Token string `json:"token"`
}

// CloudConnectionResponse is a stored connection. It has no token field.
// @name CloudConnectionResponse
type CloudConnectionResponse struct {
	ID               string  `json:"id"`
	Provider         string  `json:"provider"`
	Name             string  `json:"name"`
	Status           string  `json:"status"` // connected | needs_attention
	StatusReason     string  `json:"status_reason"`
	ReadOnlyVerified bool    `json:"read_only_verified"`
	LastUsedAt       *string `json:"last_used_at"`
	CreatedAt        string  `json:"created_at"`
}

// CloudProviderResponse describes a provider and the permissions its token needs.
// @name CloudProviderResponse
type CloudProviderResponse struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Permissions string `json:"permissions"`
}

// CloudTestResponse is the outcome of testing a stored connection.
// @name CloudTestResponse
type CloudTestResponse struct {
	OK               bool                    `json:"ok"`
	ReadOnlyVerified bool                    `json:"read_only_verified"`
	Message          string                  `json:"message"`
	Connection       CloudConnectionResponse `json:"connection"`
}

// CloudDiscoveredItem is one discovered item and its relation to existing monitors.
// @name CloudDiscoveredItem
type CloudDiscoveredItem struct {
	Key           string   `json:"key"`
	Hostname      string   `json:"hostname"`
	ProposedTypes []string `json:"proposed_types"`
	State         string   `json:"state"` // new | imported | no_longer_found
	MonitorID     *string  `json:"monitor_id"`
}

// CloudDiscoveryResponse lists what a connection can see.
// @name CloudDiscoveryResponse
type CloudDiscoveryResponse struct {
	Items            []CloudDiscoveredItem `json:"items"`
	Truncated        bool                  `json:"truncated"`
	SkippedWildcards int                   `json:"skipped_wildcards"`
	FetchedAt        string                `json:"fetched_at"`
}

// CloudImportItem selects one discovered item and the monitor type to create.
// @name CloudImportItem
type CloudImportItem struct {
	Key  string `json:"key"`
	Type string `json:"type"` // http | dns
}

// CloudImportRequest confirms an import. Targets are never taken from the request.
// @name CloudImportRequest
type CloudImportRequest struct {
	Items                  []CloudImportItem `json:"items"`
	Interval               *int              `json:"interval,omitempty"`
	Timeout                *int              `json:"timeout,omitempty"`
	NotificationChannelIDs []string          `json:"notification_channel_ids,omitempty"`
}

// CloudImportResult is the outcome for one requested item.
// @name CloudImportResult
type CloudImportResult struct {
	Key       string  `json:"key"`
	Outcome   string  `json:"outcome"` // created | already_imported | not_found | failed
	MonitorID *string `json:"monitor_id,omitempty"`
	Message   string  `json:"message,omitempty"`
}

// CloudImportResponse lists per-item outcomes.
// @name CloudImportResponse
type CloudImportResponse struct {
	Results []CloudImportResult `json:"results"`
}
