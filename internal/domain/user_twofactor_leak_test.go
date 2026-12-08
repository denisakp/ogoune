package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

// Spec 098 (FR-013): the stored two-factor value never serialises, whether it
// is the clear form or the protected one.
func TestUserJSONNeverContainsTwoFactorSecret(t *testing.T) {
	for _, stored := range []string{"JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP", "ogv1:env:AAAAAAAAAAAAAAAAAAAAAAAA"} {
		u := User{Email: "a@x.test", TwoFactorEnabled: true, TwoFactorSecret: stored}
		b, err := json.Marshal(u)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), stored) || strings.Contains(strings.ToLower(string(b)), "two_factor_secret") {
			t.Fatalf("secret leaked in JSON: %s", b)
		}
	}
}
