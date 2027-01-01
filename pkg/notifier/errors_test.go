package notifier

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secretURL = "https://hooks.example.com/services/T000/SECRET"

func TestSafeError(t *testing.T) {
	post := func(cause error) error {
		return &url.Error{Op: "Post", URL: secretURL, Err: cause}
	}
	refused := &net.OpError{Op: "dial", Net: "tcp",
		Addr: &net.TCPAddr{IP: net.IPv4(10, 0, 0, 1), Port: 443}, Err: errors.New("connect: connection refused")}

	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"status code", errors.New("webhook returned non-success status: 500"), "webhook returned non-success status: 500"},
		{"deadline", fmt.Errorf("failed to send slack notification: %w", post(context.DeadlineExceeded)),
			"failed to send slack notification: Post: context deadline exceeded"},
		{"dial", post(refused), "Post: dial tcp: connect: connection refused"},
		{"dns", post(&net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: "hooks.example.com"}}),
			"Post: dial tcp: dns lookup failed: no such host"},
		{"certificate", post(x509.HostnameError{Certificate: &x509.Certificate{}, Host: "hooks.example.com"}),
			"Post: x509: certificate does not match the host name"},
		{"parse", &url.Error{Op: "parse", URL: secretURL, Err: errors.New(`invalid port ":SECRET" after host`)},
			"parse: invalid URL"},
		{"redirect", post(errors.New(`failed to parse Location header "/SECRET": bad`)), "Post: invalid redirect"},
		{"joined", errors.Join(post(refused), post(context.Canceled)),
			"Post: dial tcp: connect: connection refused\nPost: context canceled"},
		{"flattened with %v", fmt.Errorf("last error: %v", post(refused)),
			`last error: Post "[url removed]": dial tcp 10.0.0.1:443: connect: connection refused`},
		{"quoted url with a space", errors.New(`Post "HTTP://h.example.com/a SECRET": EOF`), `Post "[url removed]": EOF`},
		{"bare url", errors.New("cannot reach " + secretURL + " now"), "cannot reach [url removed] now"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, SafeError(tt.err))
		})
	}
}

func TestSafeError_UnreachableNotifiers(t *testing.T) {
	const path = "/services/T000/B000/SECRETTOKEN"

	closed := httptest.NewServer(http.NotFoundHandler())
	closedURL := closed.URL
	closed.Close()
	closedHost := strings.TrimPrefix(closedURL, "http://")

	untrusted := httptest.NewTLSServer(http.NotFoundHandler())
	defer untrusted.Close()

	tests := []struct {
		name     string
		notifier Notifier
		host     string
	}{
		{"slack refused", NewSlackNotifier(closedURL+path, "", ""), closedHost},
		{"webhook refused", NewWebHookNotifier(closedURL+path, nil), closedHost},
		{"slack unknown host", NewSlackNotifier("https://hooks.slack.invalid"+path, "", ""), "hooks.slack.invalid"},
		{"webhook unknown host", NewWebHookNotifier("https://hook.invalid"+path, nil), "hook.invalid"},
		{"webhook bad certificate", NewWebHookNotifier(untrusted.URL+path, nil), strings.TrimPrefix(untrusted.URL, "https://")},
		{"webhook no scheme", NewWebHookNotifier("hook.invalid"+path, nil), "hook.invalid"},
		{"slack unparsable", NewSlackNotifier("https://hook.invalid:SECRETTOKEN/x", "", ""), "hook.invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.notifier.Send(context.Background(), NotificationPayload{Incident: downIncident()})
			require.Error(t, err)

			got := SafeError(err)
			assert.NotEmpty(t, got)
			assert.NotContains(t, got, "SECRETTOKEN")
			assert.NotContains(t, got, "/services/")
			assert.NotContains(t, got, tt.host)
		})
	}
}
