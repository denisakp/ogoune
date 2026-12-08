package v1

// CreateLocationRequest registers a probe location.
// @name CreateLocationRequest
type CreateLocationRequest struct {
	Name string `json:"name"`
}

// UpdateLocationRequest renames and/or enables or disables a location.
// @name UpdateLocationRequest
type UpdateLocationRequest struct {
	Name     *string `json:"name,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
}

// LocationResponse is a probe location. The credential is never part of it.
// @name LocationResponse
type LocationResponse struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	CredentialPrefix string   `json:"credential_prefix"`
	IsActive         bool     `json:"is_active"`
	State            string   `json:"state"` // never | online | offline
	LastSeenAt       *string  `json:"last_seen_at"`
	OfflineSince     *string  `json:"offline_since"`
	Capabilities     []string `json:"capabilities"`
	CreatedAt        string   `json:"created_at"`
}

// CreateLocationResponse carries the credential, shown once.
// @name CreateLocationResponse
type CreateLocationResponse struct {
	Location   LocationResponse `json:"location"`
	Credential string           `json:"credential"`
}

// DeleteLocationResponse lists the monitors that had to be adjusted.
// @name DeleteLocationResponse
type DeleteLocationResponse struct {
	AdjustedMonitors []string `json:"adjusted_monitors"`
}

// MonitorLocationInput is one location chosen for a monitor.
// @name MonitorLocationInput
type MonitorLocationInput struct {
	// ID is a location id, or "main" for the instance itself.
	ID               string `json:"id"`
	AllowCredentials bool   `json:"allow_credentials"`
}

// SetMonitorLocationsRequest replaces a monitor's locations and N-of-M rule.
// @name SetMonitorLocationsRequest
type SetMonitorLocationsRequest struct {
	Locations []MonitorLocationInput `json:"locations"`
	// Required is how many locations must fail; omitted means a majority.
	Required *int `json:"required,omitempty"`
}

// LocationResultResponse is one location's latest result for a monitor.
// @name LocationResultResponse
type LocationResultResponse struct {
	Status         string `json:"status"` // up | down | silent
	ResponseTimeMs int    `json:"response_time_ms"`
	Cause          string `json:"cause,omitempty"`
	ReceivedAt     string `json:"received_at"`
	Late           bool   `json:"late"`
}

// MonitorLocationResponse is a location as seen from one monitor.
// @name MonitorLocationResponse
type MonitorLocationResponse struct {
	ID               string                  `json:"id"`
	Name             string                  `json:"name"`
	State            string                  `json:"state"` // main locations are always online
	AllowCredentials bool                    `json:"allow_credentials"`
	LastResult       *LocationResultResponse `json:"last_result"`
}

// MonitorLocationsResponse is a monitor's locations, rule and health of its checks.
// @name MonitorLocationsResponse
type MonitorLocationsResponse struct {
	Locations        []MonitorLocationResponse `json:"locations"`
	Required         int                       `json:"required"`
	RequiredExplicit bool                      `json:"required_explicit"`
	// ChecksImpaired: at least one location did not answer its latest round.
	ChecksImpaired bool `json:"checks_impaired"`
	// NotChecked: no location answered its latest round, so the monitor is
	// effectively not being checked and must not be read as healthy.
	NotChecked bool `json:"not_checked"`
}
