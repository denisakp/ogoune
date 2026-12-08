package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

// envelopePrefix marks a versioned value: "ogv1:<keyid>:<base64(nonce||sealed)>".
// The standard base64 alphabet has no ':', so a legacy value (plain base64)
// can never be mistaken for a versioned one.
const envelopePrefix = "ogv1:"

// ErrKeyNotAvailable is returned when a value names a key id the keyring
// cannot supply.
var ErrKeyNotAvailable = errors.New("encryption key not available")

// ErrMalformedEnvelope is returned for a value that starts like a versioned
// envelope but cannot be parsed.
var ErrMalformedEnvelope = errors.New("malformed ciphertext envelope")

// Parsed describes how a stored value is encoded.
type Parsed struct {
	Versioned bool
	KeyID     string // empty for legacy values
	Payload   []byte // nonce || sealed
}

// ParseValue classifies a stored value without decrypting it.
func ParseValue(value string) (Parsed, error) {
	if !strings.HasPrefix(value, envelopePrefix) {
		payload, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return Parsed{}, err
		}
		return Parsed{Payload: payload}, nil
	}
	rest := value[len(envelopePrefix):]
	i := strings.IndexByte(rest, ':')
	if i <= 0 {
		return Parsed{}, ErrMalformedEnvelope
	}
	payload, err := base64.StdEncoding.DecodeString(rest[i+1:])
	if err != nil {
		return Parsed{}, fmt.Errorf("%w: %v", ErrMalformedEnvelope, err)
	}
	return Parsed{Versioned: true, KeyID: rest[:i], Payload: payload}, nil
}

// IsVersioned reports whether a stored value is in the versioned form. It
// looks only at the prefix: a clear base32 secret never contains ':', so it can
// never be mistaken for a versioned value (and a legacy base64 value cannot
// either). Use it where a value may legitimately be clear text; KeyIDOf would
// misread a clear base32 string as legacy base64.
func IsVersioned(value string) bool { return strings.HasPrefix(value, envelopePrefix) }

// KeyIDOf returns the key id protecting a stored value ("" for legacy).
func KeyIDOf(value string) (string, error) {
	p, err := ParseValue(value)
	if err != nil {
		return "", err
	}
	return p.KeyID, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func sealV1(keyID string, key []byte, plaintext string) (string, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, nonce, []byte(plaintext), []byte(envelopePrefix+keyID))
	return envelopePrefix + keyID + ":" + base64.StdEncoding.EncodeToString(append(nonce, sealed...)), nil
}

func open(key, payload, aad []byte) (string, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	n := gcm.NonceSize()
	if len(payload) < n {
		return "", errors.New("ciphertext payload too short")
	}
	pt, err := gcm.Open(nil, payload[:n], payload[n:], aad)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}
