package crypto

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestFingerprintKeyOrder(t *testing.T) {
	t.Setenv("ERASURE_FINGERPRINT_KEY", "")
	t.Setenv("APP_SECRET_KEY", testKey)
	k, err := FingerprintKey()
	if err != nil || len(k) != 32 {
		t.Fatal(err)
	}
	raw, _ := (&EnvKeyProvider{}).GetEncryptionKey()
	if !bytes.Equal(k, raw) {
		t.Fatal("default must equal the raw APP_SECRET_KEY (pre-097 fingerprints keep matching)")
	}
	t.Setenv("ERASURE_FINGERPRINT_KEY", testKey2)
	k2, _ := FingerprintKey()
	if bytes.Equal(k2, raw) {
		t.Fatal("explicit key must override")
	}
	t.Setenv("ERASURE_FINGERPRINT_KEY", "short")
	if _, err := FingerprintKey(); err == nil {
		t.Fatal("malformed explicit key must fail")
	}
}

func TestFingerprintKeyIndependentOfDataKey(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", testKey)
	t.Setenv("ERASURE_FINGERPRINT_KEY", testKey2)
	before, _ := FingerprintKey()
	t.Setenv("APP_SECRET_KEY", testKey2[:63]+"0") // data key changes
	after, _ := FingerprintKey()
	if !bytes.Equal(before, after) {
		t.Fatal("changing the data key must not change the fingerprint key")
	}
}

func TestFingerprintKeyFromVaultAndMissing(t *testing.T) {
	t.Setenv("ERASURE_FINGERPRINT_KEY", "")
	t.Setenv("APP_SECRET_KEY", "")
	f := newFakeVault(t)
	vk, _ := NewVaultKeyring(vcfg(f, &clock{time.Unix(1, 0)}))
	SetGlobalKeyring(LayeredKeyring{Primary: vk})
	defer SetGlobalKeyring(EnvKeyring())
	k, err := FingerprintKey()
	if err != nil || len(k) != 32 {
		t.Fatal(err)
	}
	delete(f.versions[1], "fingerprint_key")
	vk2, _ := NewVaultKeyring(vcfg(f, &clock{time.Unix(1, 0)}))
	SetGlobalKeyring(vk2)
	if _, err := FingerprintKey(); !errors.Is(err, ErrNoFingerprintKey) {
		t.Fatalf("got %v", err)
	}
}
