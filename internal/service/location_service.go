package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/locationcred"
)

var (
	// ErrLocationNotFound: no such location.
	ErrLocationNotFound = errors.New("location not found")
	// ErrLocationNameTaken: another location already has that name.
	ErrLocationNameTaken = errors.New("location name already taken")
	// ErrLocationCredentialInvalid: a probe credential is missing, unknown or revoked.
	ErrLocationCredentialInvalid = errors.New("invalid or revoked location credential")
)

// LocationFieldIssue is one problem with an assignment, tied to a request field.
type LocationFieldIssue struct {
	Field   string
	Message string
}

// AssignmentError lists why an assignment was refused. It matches
// ErrValidationFailed so handlers map it to a 422 with field errors.
type AssignmentError struct{ Issues []LocationFieldIssue }

func (e *AssignmentError) Error() string {
	parts := make([]string, 0, len(e.Issues))
	for _, i := range e.Issues {
		parts = append(parts, i.Field+": "+i.Message)
	}
	return "invalid location assignment: " + strings.Join(parts, "; ")
}
func (e *AssignmentError) Is(target error) bool { return target == ErrValidationFailed }

type locationResources interface {
	FindByID(ctx context.Context, id string) (*domain.Resource, error)
}

// LocationService manages probe locations and their assignment to monitors
// (spec 099): registration with a one-time credential, enable/disable, rotate,
// delete with monitor adjustment, and the rules an assignment must meet.
type LocationService struct {
	repo      port.LocationRepository
	resources locationResources
	// OnAssignmentChange is told which monitor's locations changed, so cached
	// state (the round runner's) is dropped and the change applies next round.
	OnAssignmentChange func(resourceID string)
}

func NewLocationService(repo port.LocationRepository, resources locationResources) *LocationService {
	return &LocationService{repo: repo, resources: resources}
}

func (s *LocationService) changed(id string) {
	if s.OnAssignmentChange != nil {
		s.OnAssignmentChange(id)
	}
}

func validLocationName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 || name == domain.MainLocationID {
		return "", ErrValidationFailed
	}
	return name, nil
}

// Create registers a location and returns the raw credential, shown once.
func (s *LocationService) Create(ctx context.Context, name string) (*domain.Location, string, error) {
	name, err := validLocationName(name)
	if err != nil {
		return nil, "", err
	}
	raw, hash, prefix, err := locationcred.Generate()
	if err != nil {
		return nil, "", err
	}
	loc := &domain.Location{Name: name, CredentialHash: hash, CredentialPrefix: prefix, IsActive: true, State: domain.LocationStateNever}
	if err := s.repo.Create(ctx, loc); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, "", ErrLocationNameTaken
		}
		return nil, "", err
	}
	return loc, raw, nil
}

func (s *LocationService) Get(ctx context.Context, id string) (*domain.Location, error) {
	l, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrLocationNotFound
		}
		return nil, err
	}
	return l, nil
}

func (s *LocationService) List(ctx context.Context) ([]*domain.Location, error) {
	return s.repo.List(ctx)
}

// Update renames and/or enables or disables a location. Disabling takes effect
// on the probe's next request and removes it from every monitor's count.
func (s *LocationService) Update(ctx context.Context, id string, name *string, active *bool) (*domain.Location, error) {
	l, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		n, err := validLocationName(*name)
		if err != nil {
			return nil, err
		}
		l.Name = n
	}
	if active != nil {
		l.IsActive = *active
	}
	if err := s.repo.Update(ctx, l); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrLocationNameTaken
		}
		return nil, err
	}
	if active != nil {
		ids, _ := s.repo.ListResourcesForLocation(ctx, id)
		for _, rid := range ids {
			s.changed(rid)
		}
	}
	return l, nil
}

// RotateCredential replaces the credential; the old one stops working at once.
func (s *LocationService) RotateCredential(ctx context.Context, id string) (*domain.Location, string, error) {
	l, err := s.Get(ctx, id)
	if err != nil {
		return nil, "", err
	}
	raw, hash, prefix, err := locationcred.Generate()
	if err != nil {
		return nil, "", err
	}
	if err := s.repo.UpdateCredential(ctx, id, hash, prefix); err != nil {
		return nil, "", err
	}
	l.CredentialPrefix = prefix
	return l, raw, nil
}

// Delete removes a location and keeps every monitor valid: a monitor left with
// no location falls back to the main instance, and a required number above the
// remaining count is lowered. It returns the monitors that were adjusted.
func (s *LocationService) Delete(ctx context.Context, id string) ([]string, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	affected, err := s.repo.RemoveLocationAssignments(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, rid := range affected {
		rest, err := s.repo.ListAssignments(ctx, rid)
		if err != nil {
			return nil, err
		}
		req, _ := s.repo.GetRequired(ctx, rid)
		if len(rest) == 0 {
			rest = []domain.ResourceLocation{{ResourceID: rid, LocationID: domain.MainLocationID}}
		}
		if req != nil && *req > len(rest) {
			v := len(rest)
			req = &v
		}
		if err := s.repo.ReplaceAssignments(ctx, rid, rest, req); err != nil {
			return nil, err
		}
		s.changed(rid)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return nil, err
	}
	sort.Strings(affected)
	return affected, nil
}

// Authenticate resolves a raw probe credential to its active location.
func (s *LocationService) Authenticate(ctx context.Context, raw string) (*domain.Location, error) {
	if !locationcred.IsFormat(raw) {
		return nil, ErrLocationCredentialInvalid
	}
	l, err := s.repo.FindActiveByCredentialHash(ctx, locationcred.Hash(raw))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrLocationCredentialInvalid
		}
		return nil, err
	}
	return l, nil
}

// ResourceLocations is a monitor's assignments and required number.
type ResourceLocations struct {
	Assignments []domain.ResourceLocation
	// Required is the rule in force: the stored one, else a majority.
	Required int
	// Explicit is true when the operator set the number.
	Explicit bool
}

func (s *LocationService) GetResourceLocations(ctx context.Context, resourceID string) (*ResourceLocations, error) {
	as, err := s.repo.ListAssignments(ctx, resourceID)
	if err != nil {
		return nil, err
	}
	out := &ResourceLocations{Assignments: as}
	total := len(as)
	if total == 0 {
		total = 1
		out.Assignments = []domain.ResourceLocation{{ResourceID: resourceID, LocationID: domain.MainLocationID}}
	}
	if v, err := s.repo.GetRequired(ctx, resourceID); err == nil && v != nil {
		out.Required, out.Explicit = *v, true
	} else {
		out.Required = total/2 + 1
	}
	return out, nil
}

// SetResourceLocations replaces a monitor's locations and required number.
// A single main location (or none) is stored as no assignment at all, which is
// exactly the pre-099 state.
func (s *LocationService) SetResourceLocations(ctx context.Context, resourceID string, assignments []domain.ResourceLocation, required *int) error {
	res, err := s.resources.FindByID(ctx, resourceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrResourceNotFound
		}
		return err
	}
	var issues []LocationFieldIssue
	seen := map[string]bool{}
	cleaned := make([]domain.ResourceLocation, 0, len(assignments))
	for _, a := range assignments {
		if seen[a.LocationID] {
			issues = append(issues, LocationFieldIssue{"locations", "duplicate location " + a.LocationID})
			continue
		}
		seen[a.LocationID] = true
		a.ResourceID = resourceID
		if a.LocationID == domain.MainLocationID {
			a.AllowCredentials = true // the instance already holds them
			cleaned = append(cleaned, a)
			continue
		}
		loc, err := s.repo.FindByID(ctx, a.LocationID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				issues = append(issues, LocationFieldIssue{"locations", "unknown location " + a.LocationID})
				continue
			}
			return err
		}
		switch {
		case !loc.IsActive:
			issues = append(issues, LocationFieldIssue{"locations", fmt.Sprintf("location %q is disabled", loc.Name)})
		case res.Type == domain.ResourceHeartbeat:
			issues = append(issues, LocationFieldIssue{"locations", "heartbeat monitors cannot be checked from a probe"})
		case loc.State == domain.LocationStateNever || len(loc.Capabilities) == 0:
			issues = append(issues, LocationFieldIssue{"locations", fmt.Sprintf("location %q has not connected yet; start its probe first", loc.Name)})
		case !loc.CanRun(res.Type):
			issues = append(issues, LocationFieldIssue{"locations", fmt.Sprintf("location %q cannot run %s checks", loc.Name, res.Type)})
		case res.Credential != nil && !a.AllowCredentials:
			issues = append(issues, LocationFieldIssue{"locations", fmt.Sprintf("this monitor uses stored credentials; allow credentials for %q or remove it", loc.Name)})
		}
		cleaned = append(cleaned, a)
	}
	if len(cleaned) == 0 {
		issues = append(issues, LocationFieldIssue{"locations", "a monitor needs at least one location"})
	}
	if len(cleaned) > domain.MaxLocationsPerMonitor {
		issues = append(issues, LocationFieldIssue{"locations", fmt.Sprintf("at most %d locations", domain.MaxLocationsPerMonitor)})
	}
	if required != nil && (*required < 1 || *required > len(cleaned)) {
		issues = append(issues, LocationFieldIssue{"required", fmt.Sprintf("must be between 1 and %d", len(cleaned))})
	}
	if len(issues) > 0 {
		return &AssignmentError{Issues: issues}
	}

	if len(cleaned) == 1 && cleaned[0].LocationID == domain.MainLocationID {
		cleaned, required = nil, nil // back to the default, nothing stored
	}
	if err := s.repo.ReplaceAssignments(ctx, resourceID, cleaned, required); err != nil {
		return err
	}
	s.changed(resourceID)
	return nil
}
