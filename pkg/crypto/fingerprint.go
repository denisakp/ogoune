package crypto

import (
	"errors"
	"os"
)

// FingerprintKeyer is implemented by key sources that carry a dedicated
// fingerprint key (the Vault provider).
type FingerprintKeyer interface {
	FingerprintKey() ([]byte, error)
}

// ErrNoFingerprintKey means no source resolves a fingerprint key.
var ErrNoFingerprintKey = errors.New("no erasure fingerprint key: set ERASURE_FINGERPRINT_KEY (to the previous APP_SECRET_KEY value on an existing install) or a fingerprint_key field in the Vault secret")

// FingerprintKey returns the key used only for the privacy-erasure
// fingerprint HMAC, independent of the data key. Order:
//  1. ERASURE_FINGERPRINT_KEY (64 hex);
//  2. APP_SECRET_KEY, byte-identical to the pre-097 behaviour, so fingerprints
//     recorded before this feature keep matching;
//  3. the key source's own fingerprint_key (Vault).
func FingerprintKey() ([]byte, error) {
	if v := os.Getenv("ERASURE_FINGERPRINT_KEY"); v != "" {
		return parseHexKey("ERASURE_FINGERPRINT_KEY", v)
	}
	if v := os.Getenv("APP_SECRET_KEY"); v != "" {
		return parseHexKey("APP_SECRET_KEY", v)
	}
	if fk, ok := GlobalKeyring().(FingerprintKeyer); ok {
		k, err := fk.FingerprintKey()
		if err != nil {
			return nil, err
		}
		if len(k) > 0 {
			return k, nil
		}
	}
	return nil, ErrNoFingerprintKey
}
