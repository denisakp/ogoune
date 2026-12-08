// Package locationcred generates and hashes the credential a remote probe uses
// to authenticate to the instance (spec 099). It is distinct from a host's
// credential on purpose: independent revocation, no host-monitoring rights.
package locationcred

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const (
	prefix           = "lc_live_"
	entropyByteCount = 16
	publicPrefixLen  = 12
)

// Generate returns the raw credential (shown once), its hash and its public prefix.
func Generate() (raw, hash, pfx string, err error) {
	buf := make([]byte, entropyByteCount)
	if _, err := rand.Read(buf); err != nil {
		return "", "", "", fmt.Errorf("generate location credential: %w", err)
	}
	raw = prefix + hex.EncodeToString(buf)
	return raw, Hash(raw), ExtractPrefix(raw), nil
}

func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func ExtractPrefix(raw string) string {
	if len(raw) <= publicPrefixLen {
		return raw
	}
	return raw[:publicPrefixLen]
}

func IsFormat(token string) bool {
	return len(token) > len(prefix) && token[:len(prefix)] == prefix
}
