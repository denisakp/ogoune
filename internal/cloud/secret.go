package cloud

import (
	"fmt"
	"log/slog"
)

const redacted = "[redacted]"

// Secret wraps a third-party API token so it cannot reach a log line, an error
// message or a JSON document by accident. Every formatter prints "[redacted]";
// the raw value is only available through Reveal, at the one place that sends
// it to the provider.
type Secret struct{ v string }

// NewSecret wraps a token.
func NewSecret(v string) Secret { return Secret{v: v} }

// Reveal returns the raw token. Call it only when building the outbound request.
func (s Secret) Reveal() string { return s.v }

// Empty reports whether no token is held.
func (s Secret) Empty() bool { return s.v == "" }

func (Secret) String() string               { return redacted }
func (Secret) GoString() string             { return redacted }
func (Secret) Format(f fmt.State, _ rune)   { _, _ = f.Write([]byte(redacted)) }
func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + redacted + `"`), nil }
func (Secret) MarshalText() ([]byte, error) { return []byte(redacted), nil }
func (Secret) LogValue() slog.Value         { return slog.StringValue(redacted) }
