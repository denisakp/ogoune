package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

// Produced by the pre-097 release (no version, no AAD) with testKey.
const legacyVector = "x+b41ZfCJQ+vqU7ZNTYzcXJbRQXwIDZEJNR21Ktco2DYf/kx1zvmHt/K5pMLfAO9+0+qZJMVqDyMWhF0+lmb7Hcs"
const legacyPlain = `{"url":"https://hooks.example/legacy"}`

func useKey(t *testing.T, k string) {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", k)
	SetGlobalKeyring(EnvKeyring())
	t.Cleanup(func() { SetGlobalKeyring(EnvKeyring()) })
}

func TestLegacyVectorStillDecrypts(t *testing.T) {
	useKey(t, testKey)
	got, err := Decrypt(legacyVector)
	if err != nil || got != legacyPlain {
		t.Fatalf("legacy value must decrypt: %q %v", got, err)
	}
}

func TestEncryptWritesV1AndRoundTrips(t *testing.T) {
	useKey(t, testKey)
	c, err := Encrypt("hello")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(c, "ogv1:env:") {
		t.Fatalf("want ogv1:env: prefix, got %q", c)
	}
	if got, err := Decrypt(c); err != nil || got != "hello" {
		t.Fatalf("round trip: %q %v", got, err)
	}
	if id, _ := KeyIDOf(c); id != "env" {
		t.Fatalf("key id %q", id)
	}
	if id, _ := KeyIDOf(legacyVector); id != "" {
		t.Fatalf("legacy has no key id, got %q", id)
	}
}

func TestMixedValuesBothDecrypt(t *testing.T) {
	useKey(t, testKey)
	v1, _ := Encrypt("new")
	for _, c := range []string{legacyVector, v1} {
		if _, err := Decrypt(c); err != nil {
			t.Fatalf("mixed decrypt: %v", err)
		}
	}
}

func TestLegacyNeverParsedAsV1(t *testing.T) {
	for i := 0; i < 5000; i++ {
		b := make([]byte, 1+i%64)
		_, _ = rand.Read(b)
		p, err := ParseValue(base64.StdEncoding.EncodeToString(b))
		if err != nil || p.Versioned {
			t.Fatalf("random base64 must parse as legacy: %+v %v", p, err)
		}
	}
}

func TestTamperedKeyIDFails(t *testing.T) {
	useKey(t, testKey)
	c, _ := Encrypt("x")
	if _, err := Decrypt(strings.Replace(c, "ogv1:env:", "ogv1:v9:", 1)); !errors.Is(err, ErrKeyNotAvailable) {
		t.Fatalf("unknown key id: %v", err)
	}
}

func TestMalformedEnvelope(t *testing.T) {
	useKey(t, testKey)
	for _, c := range []string{"ogv1:", "ogv1:env", "ogv1:env:!!!notb64", "ogv1::abcd"} {
		if _, err := Decrypt(c); err == nil {
			t.Fatalf("%q must fail", c)
		}
	}
}

func TestWrongKeyAfterV1(t *testing.T) {
	useKey(t, testKey)
	c, _ := Encrypt("x")
	t.Setenv("APP_SECRET_KEY", testKey2)
	if _, err := Decrypt(c); err == nil {
		t.Fatal("wrong key must fail")
	}
}

type fixedRing struct {
	id       string
	key, leg []byte
}

func (f fixedRing) Current() (string, []byte, error) { return f.id, f.key, nil }
func (f fixedRing) ByID(id string) ([]byte, error) {
	if id == f.id {
		return f.key, nil
	}
	return nil, ErrKeyNotAvailable
}
func (f fixedRing) Legacy() ([]byte, error) { return f.leg, nil }

func TestAADBindsKeyID(t *testing.T) {
	key := make([]byte, 32)
	c, err := sealV1("a", key, "secret")
	if err != nil {
		t.Fatal(err)
	}
	// Re-label the envelope with another id served by the same key bytes.
	relabeled := strings.Replace(c, "ogv1:a:", "ogv1:b:", 1)
	SetGlobalKeyring(fixedRing{id: "b", key: key})
	defer SetGlobalKeyring(EnvKeyring())
	if _, err := Decrypt(relabeled); err == nil {
		t.Fatal("relabeled key id must fail authentication")
	}
}

func TestLayeredKeyringReadsOldEnvValuesAfterSwitch(t *testing.T) {
	useKey(t, testKey)
	oldV1, _ := Encrypt("old")
	newKey := make([]byte, 32)
	for i := range newKey {
		newKey[i] = byte(i + 1)
	}
	SetGlobalKeyring(LayeredKeyring{Primary: fixedRing{id: "v2", key: newKey}, Old: &EnvKeyProvider{}})
	defer SetGlobalKeyring(EnvKeyring())
	if got, err := Decrypt(oldV1); err != nil || got != "old" {
		t.Fatalf("env-id value under layered: %q %v", got, err)
	}
	if got, err := Decrypt(legacyVector); err != nil || got != legacyPlain {
		t.Fatalf("legacy under layered: %q %v", got, err)
	}
	nc, _ := Encrypt("new")
	if !strings.HasPrefix(nc, "ogv1:v2:") {
		t.Fatalf("writes use current: %q", nc)
	}
}

func TestIsVersioned(t *testing.T) {
	useKey(t, testKey)
	sealed, err := Encrypt("JBSWY3DPEHPK3PXP")
	if err != nil {
		t.Fatal(err)
	}
	if !IsVersioned(sealed) {
		t.Fatal("encrypted value must be versioned")
	}
	for _, clear := range []string{"", "JBSWY3DPEHPK3PXP", "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP", "jbswy3dpehpk3pxp", legacyVector} {
		if IsVersioned(clear) {
			t.Fatalf("%q must not be versioned", clear)
		}
	}
}
