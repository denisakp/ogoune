// Package cloud holds the provider-neutral part of cloud integrations (spec
// 100): the Provider interface, its typed errors, discovery limits and a
// registry. A provider lives in its own subpackage and only describes how to
// verify a token and how to discover items.
package cloud

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
)

// ErrorKind classifies a provider failure. Messages are written by Ogoune per
// kind; provider response bodies are never copied into errors or logs.
type ErrorKind string

const (
	KindInvalidToken           ErrorKind = "invalid_token"
	KindInsufficientPermission ErrorKind = "insufficient_permission"
	KindRateLimited            ErrorKind = "rate_limited"
	KindUnreachable            ErrorKind = "unreachable"
	KindUnexpectedResponse     ErrorKind = "unexpected_response"
	// KindWriteAccess means the token's own permissions include write access.
	KindWriteAccess ErrorKind = "write_access"
)

// ProviderError is a typed provider failure.
type ProviderError struct {
	Kind       ErrorKind
	RetryAfter time.Duration // only for KindRateLimited, 0 when the provider gave none
	// WriteGroups names the offending permission groups for KindWriteAccess.
	WriteGroups []string
}

func (e *ProviderError) Error() string {
	switch e.Kind {
	case KindInvalidToken:
		return "the provider rejected the token (invalid, revoked or expired)"
	case KindInsufficientPermission:
		return "the token lacks a permission discovery needs"
	case KindRateLimited:
		if e.RetryAfter > 0 {
			return fmt.Sprintf("the provider asked to slow down; retry in %d s", int(e.RetryAfter.Seconds()))
		}
		return "the provider asked to slow down; retry shortly"
	case KindUnreachable:
		return "the provider could not be reached"
	case KindWriteAccess:
		return "the token has write access; use a read-only token"
	default:
		return "the provider returned an unexpected response"
	}
}

// KindOf extracts the kind of a provider error; ok is false for any other error.
func KindOf(err error) (ErrorKind, bool) {
	var pe *ProviderError
	if errors.As(err, &pe) {
		return pe.Kind, true
	}
	return "", false
}

// Limits bound one discovery run (FR-021). Constants, not settings.
type Limits struct {
	MaxRequests int
	MaxItems    int
	Timeout     time.Duration
}

// DefaultLimits is used by the services.
var DefaultLimits = Limits{MaxRequests: 200, MaxItems: 2000, Timeout: 60 * time.Second}

// VerifyResult is the outcome of checking a token.
type VerifyResult struct {
	// ReadOnlyVerified is true only when the provider let the token's own
	// permissions be read and none grants write access.
	ReadOnlyVerified bool
}

// Discovery is what a provider run found.
type Discovery struct {
	Items            []domain.DiscoveredItem
	Truncated        bool
	SkippedWildcards int
}

// Provider is implemented once per cloud provider.
type Provider interface {
	ID() domain.CloudProvider
	Label() string
	// Permissions is the operator-facing text of the read-only permissions the token needs.
	Permissions() string
	// Verify checks the token works and, where the provider allows it, that it is
	// read-only. A write-capable token returns a *ProviderError of KindWriteAccess.
	Verify(ctx context.Context, token Secret) (VerifyResult, error)
	Discover(ctx context.Context, token Secret, limits Limits) (Discovery, error)
}

// ProposedTypes are the monitor types every discovered hostname can become.
func ProposedTypes() []domain.ResourceType {
	return []domain.ResourceType{domain.ResourceHTTP, domain.ResourceDNS}
}

// Registry maps provider ids to implementations.
type Registry struct {
	mu sync.RWMutex
	m  map[domain.CloudProvider]Provider
}

func NewRegistry(providers ...Provider) *Registry {
	r := &Registry{m: map[domain.CloudProvider]Provider{}}
	for _, p := range providers {
		r.m[p.ID()] = p
	}
	return r
}

func (r *Registry) Get(id domain.CloudProvider) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.m[id]
	return p, ok
}

func (r *Registry) List() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Provider, 0, len(r.m))
	for _, p := range r.m {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out
}
