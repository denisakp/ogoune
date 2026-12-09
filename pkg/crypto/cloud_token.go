package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// EncryptCloudToken seals a third-party API token (spec 100) with the current
// keyring key. The result is the standard ogv1 envelope; like every other stored
// secret it is covered by `ogoune rekey`.
func EncryptCloudToken(plaintext string) ([]byte, error) {
	s, err := Encrypt(plaintext)
	if err != nil {
		return nil, err
	}
	return []byte(s), nil
}

// DecryptCloudToken is the inverse of EncryptCloudToken.
func DecryptCloudToken(ciphertext []byte) (string, error) {
	return Decrypt(string(ciphertext))
}

// CloudTokenFingerprint is a keyed, non-reversible digest of a token. It lets
// the system refuse the same token twice without storing anything from which the
// token could be recovered. It is domain-separated from other fingerprints.
func CloudTokenFingerprint(provider, token string) (string, error) {
	key, err := FingerprintKey()
	if err != nil {
		return "", fmt.Errorf("cloud token fingerprint: %w", err)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("cloud-token\x00" + provider + "\x00" + token))
	return hex.EncodeToString(mac.Sum(nil)), nil
}
