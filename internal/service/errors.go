package service

import "errors"

// Service layer errors
var (
	// ErrValidationFailed indicates that input validation failed
	ErrValidationFailed = errors.New("validation failed")

	// ErrResourceNotFound indicates the requested resource was not found
	ErrResourceNotFound = errors.New("resource not found")

	// ErrIncidentResolved is returned when an action needs an open incident.
	ErrIncidentResolved = errors.New("incident is already resolved")

	// ErrSchedulerSync indicates scheduler synchronization failed
	ErrSchedulerSync = errors.New("scheduler synchronization failed")

	// ErrMaintenanceNotFound indicates the requested maintenance was not found
	ErrMaintenanceNotFound = errors.New("maintenance not found")

	// ErrInvalidCredentials is returned when email or password is incorrect
	ErrInvalidCredentials = errors.New("invalid email or password")

	// ErrUnauthorized is returned when authentication is required but not provided
	ErrUnauthorized = errors.New("unauthorized: authentication required")

	// ErrInvalidToken is returned when JWT token is invalid or expired
	ErrInvalidToken = errors.New("invalid or expired token")

	// ErrInvalidPassword is returned when password doesn't meet requirements
	ErrInvalidPassword = errors.New("password must be at least 8 characters")

	// ErrPasswordInitializationRefused is returned when the first-login password
	// setup is attempted for an account that has already set one.
	//
	// The same error covers "no such user", deliberately: the endpoint is
	// unauthenticated, so distinguishing the two would turn it into an oracle for
	// which email addresses have accounts.
	ErrPasswordInitializationRefused = errors.New("password initialization is not available for this account")

	// ErrChannelDisabled is returned when a send is asked of a disabled
	// notification channel (spec 095).
	ErrChannelDisabled = errors.New("notification channel is disabled")

	// ErrChannelNeedsRecipient is returned when enabling a channel whose
	// configuration is incomplete -- typically no recipient (spec 095).
	ErrChannelNeedsRecipient = errors.New("notification channel cannot be enabled until its configuration is complete")

	// ErrAPIKeyNotFound indicates the requested API key doesn't exist for the user
	ErrAPIKeyNotFound = errors.New("api key not found")

	// ErrAPIKeyLimitReached indicates user reached the hard API key limit
	ErrAPIKeyLimitReached = errors.New("maximum number of API keys reached")

	// ErrAPIKeyExpired indicates an API key has passed its expiry date
	ErrAPIKeyExpired = errors.New("API key has expired")

	// ErrAPIKeyRevoked indicates an API key has been revoked
	ErrAPIKeyRevoked = errors.New("invalid or revoked API key")

	// ErrAPIKeyInvalid indicates API key lookup failed
	ErrAPIKeyInvalid = errors.New("invalid or revoked API key")

	// ErrICMPUnavailable is returned when an ICMP monitor cannot be created because ICMP
	// is disabled or the runtime capability is not available on this host.
	ErrICMPUnavailable = errors.New("ICMP monitoring is unavailable: enable ENABLE_ICMP and ensure raw socket capability")

	// ErrCredentialNotFound is returned when no credential exists for a resource.
	ErrCredentialNotFound = errors.New("credential not found")

	// ErrCredentialInvalid is returned when the supplied credential payload fails validation.
	ErrCredentialInvalid = errors.New("invalid credential payload")

	// Agent device monitoring

	// ErrHostNotFound is returned when a host does not exist.
	ErrHostNotFound = errors.New("host not found")

	// ErrHostCredentialInvalid is returned when an agent credential is missing,
	// malformed, unknown, or revoked.
	ErrHostCredentialInvalid = errors.New("invalid or revoked host credential")
)
