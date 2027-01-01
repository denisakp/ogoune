package notifier

import (
	"crypto/x509"
	"errors"
	"net"
	"net/url"
	"regexp"
	"strings"
)

// A Slack or webhook URL is a secret. The quoted form comes first because a
// quoted URL may contain spaces.
var (
	quotedURL = regexp.MustCompile(`(?i)"https?://(?:\\.|[^"\\])*"`)
	bareURL   = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
)

const urlRemoved = "[url removed]"

// SafeError returns the cause of a send failure without any URL or target host,
// so that it is safe to store and show. Nil gives "".
func SafeError(err error) string {
	if err == nil {
		return ""
	}
	text := quotedURL.ReplaceAllString(safeText(err), `"`+urlRemoved+`"`)
	return bareURL.ReplaceAllString(text, urlRemoved)
}

// safeText rewrites the error types that carry an address, anywhere in the chain.
func safeText(err error) string {
	switch e := err.(type) {
	case *url.Error:
		// A parse error quotes pieces of the URL itself, so none of it is kept.
		if e.Op == "parse" {
			return "parse: invalid URL"
		}
		// net/http quotes the Location header, which may hold a secret path.
		if e.Err != nil && strings.HasPrefix(e.Err.Error(), "failed to parse Location header") {
			return e.Op + ": invalid redirect"
		}
		return joinCause(e.Op, e.Err)
	case *net.OpError:
		return joinCause(strings.TrimSpace(e.Op+" "+e.Net), e.Err)
	case *net.DNSError:
		return "dns lookup failed: " + e.Err
	case *net.AddrError:
		return "address error: " + e.Err
	case x509.HostnameError:
		return "x509: certificate does not match the host name"
	}

	// Any other wrapper: keep its words and clean the text of what it wraps.
	text := err.Error()
	var children []error
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		children = joined.Unwrap()
	} else if child := errors.Unwrap(err); child != nil {
		children = []error{child}
	}
	for _, child := range children {
		if child == nil || child.Error() == "" {
			continue
		}
		text = strings.Replace(text, child.Error(), safeText(child), 1)
	}
	return text
}

func joinCause(op string, cause error) string {
	if cause == nil {
		return op
	}
	return op + ": " + safeText(cause)
}
