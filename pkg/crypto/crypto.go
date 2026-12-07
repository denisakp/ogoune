package crypto

import "fmt"

// Encrypt seals plaintext under the keyring's current key in the versioned
// form "ogv1:<keyid>:<base64>". Empty input stays empty.
func Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	id, key, err := GlobalKeyring().Current()
	if err != nil {
		return "", err
	}
	return sealV1(id, key, plaintext)
}

// Decrypt opens a value in either the versioned or the legacy form.
func Decrypt(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}
	p, err := ParseValue(ciphertext)
	if err != nil {
		return "", err
	}
	kr := GlobalKeyring()
	if !p.Versioned {
		key, err := kr.Legacy()
		if err != nil {
			return "", err
		}
		return open(key, p.Payload, nil)
	}
	key, err := kr.ByID(p.KeyID)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrKeyNotAvailable, p.KeyID)
	}
	return open(key, p.Payload, []byte(envelopePrefix+p.KeyID))
}
