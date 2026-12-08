package locationcred

import (
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	raw, hash, pfx, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if !IsFormat(raw) || Hash(raw) != hash || !strings.HasPrefix(raw, pfx) || len(pfx) != 12 {
		t.Fatalf("bad credential %q %q %q", raw, hash, pfx)
	}
	if strings.Contains(hash, raw) {
		t.Fatal("hash must not contain the credential")
	}
	raw2, _, _, _ := Generate()
	if raw == raw2 {
		t.Fatal("credentials must be unique")
	}
	if IsFormat("ag_live_abcdef") || IsFormat("lc_live_") || IsFormat("") {
		t.Fatal("IsFormat must reject host credentials and empty")
	}
}
