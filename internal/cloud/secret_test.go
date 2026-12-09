package cloud

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"
)

func TestSecretNeverPrintsTheToken(t *testing.T) {
	const tok = "cf-super-secret-value"
	s := NewSecret(tok)
	outs := []string{
		s.String(), s.GoString(),
		fmt.Sprintf("%v", s), fmt.Sprintf("%+v", s), fmt.Sprintf("%#v", s), fmt.Sprintf("%s", s), fmt.Sprintf("%q", s),
		fmt.Sprint(s), fmt.Sprintf("%v", &s), fmt.Sprintf("%+v", struct{ T Secret }{s}),
	}
	j, err := json.Marshal(struct{ T Secret }{s})
	if err != nil {
		t.Fatal(err)
	}
	outs = append(outs, string(j))
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("x", "token", s, slog.Any("t2", s))
	slog.New(slog.NewTextHandler(&buf, nil)).Info("x", "token", s)
	outs = append(outs, buf.String())
	for _, o := range outs {
		if bytes.Contains([]byte(o), []byte(tok)) {
			t.Fatalf("token leaked: %q", o)
		}
	}
	if s.Reveal() != tok {
		t.Fatal("Reveal must return the raw value")
	}
}

func TestProviderErrorMessagesAreFixedText(t *testing.T) {
	for _, k := range []ErrorKind{KindInvalidToken, KindInsufficientPermission, KindRateLimited, KindUnreachable, KindUnexpectedResponse, KindWriteAccess} {
		if (&ProviderError{Kind: k}).Error() == "" {
			t.Fatalf("no message for %s", k)
		}
	}
	if k, ok := KindOf(fmt.Errorf("wrapped: %w", &ProviderError{Kind: KindRateLimited})); !ok || k != KindRateLimited {
		t.Fatal("KindOf must see through wrapping")
	}
}
