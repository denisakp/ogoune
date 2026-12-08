package service

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/pquerna/otp/totp"

	"github.com/denisakp/ogoune/pkg/crypto"
)

// Causes logged when a stored two-factor secret cannot be opened (spec 098,
// contracts/log-events.md). They name what the operator must fix; they never
// carry the secret, the code, the key or the stored value.
const (
	twoFactorCauseKeyUnavailable = "key_unavailable"
	twoFactorCauseUnreadable     = "value_unreadable"
)

// ErrTwoFactorSecretUnreadable means the stored secret could not be opened.
// Callers must refuse the code: an unreadable secret is never empty and never
// a match.
var ErrTwoFactorSecretUnreadable = errors.New("two-factor secret unreadable")

// openTwoFactorSecret turns the stored value of users.two_factor_secret into
// the base32 secret used to validate a code. Empty stays empty; a value
// without the "ogv1:" prefix is the pre-098 clear form and is returned as is
// (until `ogoune rekey` converts it); a versioned value is decrypted. On
// failure the second result is the operator-facing cause.
func openTwoFactorSecret(stored string) (secret, cause string, err error) {
	if stored == "" || !crypto.IsVersioned(stored) {
		return stored, "", nil
	}
	plain, derr := crypto.Decrypt(stored)
	if derr != nil {
		cause = twoFactorCauseUnreadable
		if errors.Is(derr, crypto.ErrKeyNotAvailable) {
			cause = twoFactorCauseKeyUnavailable
		}
		return "", cause, ErrTwoFactorSecretUnreadable
	}
	return plain, "", nil
}

// validateTwoFactorCode reports whether code matches the stored secret. It
// fails closed: any problem opening the secret logs an ERROR (user id and
// cause only) and returns false.
func validateTwoFactorCode(userID, code, stored string) bool {
	secret, cause, err := openTwoFactorSecret(stored)
	if err != nil {
		slog.Error("two-factor secret unreadable", "user_id", userID, "cause", cause)
		return false
	}
	if secret == "" {
		return false
	}
	return totp.Validate(strings.TrimSpace(code), secret)
}
