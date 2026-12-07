package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/pkg/crypto"
)

const erasureTestKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func useErasureTestKey(t *testing.T) {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", erasureTestKey)
	crypto.SetGlobalProvider(&crypto.EnvKeyProvider{})
}

func TestErasureFingerprint(t *testing.T) {
	useErasureTestKey(t)

	a, err := ErasureFingerprint("jane@example.com")
	require.NoError(t, err)
	b, err := ErasureFingerprint("  Jane@Example.COM ")
	require.NoError(t, err)
	assert.Equal(t, a, b, "case and spacing do not matter")
	assert.Len(t, a, 64, "hex HMAC-SHA256")
	assert.NotContains(t, a, "jane")

	c, err := ErasureFingerprint("john@example.com")
	require.NoError(t, err)
	assert.NotEqual(t, a, c)

	t.Setenv("APP_SECRET_KEY", "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
	d, err := ErasureFingerprint("jane@example.com")
	require.NoError(t, err)
	assert.NotEqual(t, a, d, "keyed: another install cannot match it")
}

// SC-005 / spec 097 US4: a fingerprint recorded by the pre-097 release (raw
// APP_SECRET_KEY as HMAC key) still matches, and it survives a data-key change
// once the fingerprint key is pinned.
func TestErasureFingerprint_StableAcrossDataKeyChange(t *testing.T) {
	useErasureTestKey(t)
	t.Setenv("ERASURE_FINGERPRINT_KEY", "")
	const recorded = "47a4b62f124bb79162974adb25d3eac818e0f9195ed82106520fbba61f690550"

	got, err := ErasureFingerprint("jane@example.com")
	require.NoError(t, err)
	assert.Equal(t, recorded, got, "pre-097 fingerprints keep matching")

	// Operator moves the data key (e.g. to Vault) after pinning the old value.
	t.Setenv("ERASURE_FINGERPRINT_KEY", erasureTestKey)
	t.Setenv("APP_SECRET_KEY", "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
	got, err = ErasureFingerprint("jane@example.com")
	require.NoError(t, err)
	assert.Equal(t, recorded, got, "data key change must not change the fingerprint")
}
