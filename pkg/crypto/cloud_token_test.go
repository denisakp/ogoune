package crypto

import (
	"strings"
	"testing"
)

func TestCloudTokenRoundTripAndEnvelope(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", strings.Repeat("ab", 32))
	SetGlobalKeyring(EnvKeyring())
	enc, err := EncryptCloudToken("cf-secret-token")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(enc), "ogv1:") {
		t.Fatalf("not an ogv1 envelope: %q", enc)
	}
	if strings.Contains(string(enc), "cf-secret-token") {
		t.Fatal("ciphertext contains the plaintext")
	}
	got, err := DecryptCloudToken(enc)
	if err != nil || got != "cf-secret-token" {
		t.Fatalf("round trip: %q %v", got, err)
	}
	enc[len(enc)-3] ^= 0x01
	if _, err := DecryptCloudToken(enc); err == nil {
		t.Fatal("tampered ciphertext must not decrypt")
	}
}

func TestCloudTokenFingerprint(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", strings.Repeat("ab", 32))
	a, err := CloudTokenFingerprint("cloudflare", "tok")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := CloudTokenFingerprint("cloudflare", "tok")
	c, _ := CloudTokenFingerprint("cloudflare", "tok2")
	d, _ := CloudTokenFingerprint("vercel", "tok")
	if a != b || a == c || a == d {
		t.Fatal("fingerprint must be stable, token-specific and provider-specific")
	}
	if strings.Contains(a, "tok") && len(a) < 32 {
		t.Fatal("fingerprint looks like the token")
	}
}
