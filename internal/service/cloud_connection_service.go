package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/crypto"
)

var (
	// ErrCloudConnectionNotFound is returned when a connection does not exist.
	ErrCloudConnectionNotFound = errors.New("cloud connection not found")
	// ErrCloudConnectionDuplicate is returned when the name or the token is already connected.
	ErrCloudConnectionDuplicate = errors.New("a connection with this name or token already exists")
)

const (
	cloudNameMax  = 100
	cloudTokenMax = 4096
)

// verifyLimits keeps the connect-time discovery probe to one request: enough to
// prove the token can list zones, without walking the account.
var verifyLimits = cloud.Limits{MaxRequests: 1, MaxItems: 1, Timeout: 20 * time.Second}

// CloudConnectionService manages stored cloud connections (spec 100). The token
// is only ever in plaintext inside one call, wrapped in cloud.Secret.
type CloudConnectionService struct {
	repo      port.CloudConnectionRepository
	providers *cloud.Registry
	now       func() time.Time
}

func NewCloudConnectionService(repo port.CloudConnectionRepository, providers *cloud.Registry) *CloudConnectionService {
	return &CloudConnectionService{repo: repo, providers: providers, now: func() time.Time { return time.Now().UTC() }}
}

// SetNow replaces the clock (tests).
func (s *CloudConnectionService) SetNow(f func() time.Time) { s.now = f }

// Providers lists the available providers.
func (s *CloudConnectionService) Providers() []cloud.Provider { return s.providers.List() }

type CreateCloudConnectionInput struct {
	Provider  domain.CloudProvider
	Name      string
	Token     string
	CreatedBy string
}

func (s *CloudConnectionService) provider(id domain.CloudProvider) (cloud.Provider, error) {
	p, ok := s.providers.Get(id)
	if !ok {
		return nil, fmt.Errorf("%w: unknown provider", ErrValidationFailed)
	}
	return p, nil
}

func validateCloudName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > cloudNameMax {
		return "", fmt.Errorf("%w: name must be 1 to %d characters", ErrValidationFailed, cloudNameMax)
	}
	return name, nil
}

func validateCloudToken(token string) error {
	if strings.TrimSpace(token) == "" || len(token) > cloudTokenMax {
		return fmt.Errorf("%w: token is required", ErrValidationFailed)
	}
	return nil
}

// check proves a token works: it is accepted, read-only where the provider lets
// that be checked, and able to list. Nothing is stored here.
func (s *CloudConnectionService) check(ctx context.Context, p cloud.Provider, token cloud.Secret) (cloud.VerifyResult, error) {
	vr, err := p.Verify(ctx, token)
	if err != nil {
		return cloud.VerifyResult{}, err
	}
	if _, err := p.Discover(ctx, token, verifyLimits); err != nil {
		return cloud.VerifyResult{}, err
	}
	return vr, nil
}

// Create verifies the token and stores the connection. On any failure nothing is stored.
func (s *CloudConnectionService) Create(ctx context.Context, in CreateCloudConnectionInput) (*domain.CloudConnection, error) {
	p, err := s.provider(in.Provider)
	if err != nil {
		return nil, err
	}
	name, err := validateCloudName(in.Name)
	if err != nil {
		return nil, err
	}
	if err := validateCloudToken(in.Token); err != nil {
		return nil, err
	}
	secret := cloud.NewSecret(in.Token)

	fp, err := crypto.CloudTokenFingerprint(string(in.Provider), in.Token)
	if err != nil {
		return nil, fmt.Errorf("cloud connection: %w", err)
	}
	if _, err := s.repo.FindIDByFingerprint(ctx, in.Provider, fp); err == nil {
		return nil, ErrCloudConnectionDuplicate
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	vr, err := s.check(ctx, p, secret)
	if err != nil {
		return nil, err
	}
	enc, err := crypto.EncryptCloudToken(in.Token)
	if err != nil {
		return nil, fmt.Errorf("cloud connection: encrypt token: %w", err)
	}
	now := s.now()
	c := &domain.CloudConnection{
		Provider: in.Provider, Name: name, TokenEnc: enc, TokenFingerprint: fp,
		Status: domain.CloudConnected, ReadOnlyVerified: vr.ReadOnlyVerified,
		LastUsedAt: &now, CreatedBy: in.CreatedBy, CreatedAt: now,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrCloudConnectionDuplicate
		}
		return nil, err
	}
	return s.repo.FindByID(ctx, c.ID)
}

func (s *CloudConnectionService) Get(ctx context.Context, id string) (*domain.CloudConnection, error) {
	c, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrCloudConnectionNotFound
	}
	return c, err
}

func (s *CloudConnectionService) List(ctx context.Context) ([]*domain.CloudConnection, error) {
	return s.repo.List(ctx)
}

func (s *CloudConnectionService) Rename(ctx context.Context, id, name string) (*domain.CloudConnection, error) {
	name, err := validateCloudName(name)
	if err != nil {
		return nil, err
	}
	switch err := s.repo.Rename(ctx, id, name); {
	case errors.Is(err, repository.ErrNotFound):
		return nil, ErrCloudConnectionNotFound
	case errors.Is(err, repository.ErrDuplicate):
		return nil, ErrCloudConnectionDuplicate
	case err != nil:
		return nil, err
	}
	return s.repo.FindByID(ctx, id)
}

// Rotate replaces the stored token after verifying the new one like Create does.
// The old token stays in place if verification fails.
func (s *CloudConnectionService) Rotate(ctx context.Context, id, token string) (*domain.CloudConnection, error) {
	conn, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	p, err := s.provider(conn.Provider)
	if err != nil {
		return nil, err
	}
	if err := validateCloudToken(token); err != nil {
		return nil, err
	}
	fp, err := crypto.CloudTokenFingerprint(string(conn.Provider), token)
	if err != nil {
		return nil, fmt.Errorf("cloud connection: %w", err)
	}
	if owner, err := s.repo.FindIDByFingerprint(ctx, conn.Provider, fp); err == nil && owner != id {
		return nil, ErrCloudConnectionDuplicate
	} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	vr, err := s.check(ctx, p, cloud.NewSecret(token))
	if err != nil {
		return nil, err
	}
	enc, err := crypto.EncryptCloudToken(token)
	if err != nil {
		return nil, fmt.Errorf("cloud connection: encrypt token: %w", err)
	}
	now := s.now()
	err = s.repo.ReplaceToken(ctx, &domain.CloudConnection{
		ID: id, TokenEnc: enc, TokenFingerprint: fp, ReadOnlyVerified: vr.ReadOnlyVerified,
		Status: domain.CloudConnected, LastUsedAt: &now,
	})
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, ErrCloudConnectionNotFound
	case errors.Is(err, repository.ErrDuplicate):
		return nil, ErrCloudConnectionDuplicate
	case err != nil:
		return nil, err
	}
	return s.repo.FindByID(ctx, id)
}

// CloudTestResult is the outcome of testing a stored connection.
type CloudTestResult struct {
	OK               bool
	ReadOnlyVerified bool
	Err              error // a *cloud.ProviderError (or other) when OK is false
}

// Test re-verifies the stored token and records the outcome on the connection.
func (s *CloudConnectionService) Test(ctx context.Context, id string) (*CloudTestResult, *domain.CloudConnection, error) {
	conn, p, secret, err := s.access(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	vr, cerr := s.check(ctx, p, secret)
	s.RecordOutcome(ctx, conn, cerr, &vr)
	updated, ferr := s.repo.FindByID(ctx, id)
	if ferr != nil {
		return nil, nil, ferr
	}
	return &CloudTestResult{OK: cerr == nil, ReadOnlyVerified: cerr == nil && vr.ReadOnlyVerified, Err: cerr}, updated, nil
}

// Delete removes the connection and its token. Monitors created from it are untouched.
func (s *CloudConnectionService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); errors.Is(err, repository.ErrNotFound) {
		return ErrCloudConnectionNotFound
	} else {
		return err
	}
}

// access loads a connection and decrypts its token for one provider call.
func (s *CloudConnectionService) access(ctx context.Context, id string) (*domain.CloudConnection, cloud.Provider, cloud.Secret, error) {
	conn, err := s.Get(ctx, id)
	if err != nil {
		return nil, nil, cloud.Secret{}, err
	}
	p, err := s.provider(conn.Provider)
	if err != nil {
		return nil, nil, cloud.Secret{}, err
	}
	enc, err := s.repo.GetToken(ctx, id)
	if err != nil {
		return nil, nil, cloud.Secret{}, err
	}
	plain, err := crypto.DecryptCloudToken(enc)
	if err != nil {
		// Do not include the underlying error: it can carry key material hints.
		return nil, nil, cloud.Secret{}, fmt.Errorf("cloud connection: stored token cannot be decrypted (check the encryption key)")
	}
	return conn, p, cloud.NewSecret(plain), nil
}

// RecordOutcome updates a connection's status after a provider call.
// Success: connected. Invalid/insufficient/write-access: needs attention.
// Rate limited or unreachable: the reason is shown but the status is kept, so a
// provider hiccup never marks a good token as broken.
func (s *CloudConnectionService) RecordOutcome(ctx context.Context, conn *domain.CloudConnection, callErr error, vr *cloud.VerifyResult) {
	upd := &domain.CloudConnection{ID: conn.ID, Status: conn.Status, StatusReason: conn.StatusReason,
		ReadOnlyVerified: conn.ReadOnlyVerified, LastUsedAt: conn.LastUsedAt}
	now := s.now()
	if callErr == nil {
		upd.Status, upd.StatusReason, upd.LastUsedAt = domain.CloudConnected, domain.CloudReasonNone, &now
		if vr != nil {
			upd.ReadOnlyVerified = vr.ReadOnlyVerified
		}
	} else if kind, ok := cloud.KindOf(callErr); ok {
		switch kind {
		case cloud.KindInvalidToken:
			upd.Status, upd.StatusReason = domain.CloudNeedsAttention, domain.CloudReasonInvalidToken
		case cloud.KindInsufficientPermission, cloud.KindWriteAccess:
			upd.Status, upd.StatusReason = domain.CloudNeedsAttention, domain.CloudReasonInsufficientPermission
		case cloud.KindRateLimited:
			upd.StatusReason = domain.CloudReasonRateLimited
		case cloud.KindUnreachable:
			upd.StatusReason = domain.CloudReasonUnreachable
		default:
			return // unexpected response: nothing reliable to record
		}
	} else {
		return
	}
	_ = s.repo.SetStatus(ctx, upd) // best effort: the caller's result matters more
}
