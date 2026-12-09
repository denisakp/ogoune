package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/dto"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
)

// Import defaults (FR-022). Constants, not settings.
const (
	cloudImportInterval = 60
	cloudImportTimeout  = 10
	cloudImportMaxItems = 500
)

// Import outcomes, one per requested item.
const (
	ImportCreated         = "created"
	ImportAlreadyImported = "already_imported"
	ImportNotFound        = "not_found"
	ImportFailed          = "failed"
)

// CloudMonitorManager is the slice of ResourceService the import needs. Monitors
// are only ever created through it, so target validation, defaults and
// scheduling apply exactly as for a monitor created by hand.
type CloudMonitorManager interface {
	CreateResource(ctx context.Context, payload *dto.CreateResourcePayload) (*domain.Resource, error)
	DeleteResource(ctx context.Context, resourceID string) error
}

// CloudImportService discovers what a connection can see and imports it.
type CloudImportService struct {
	conns    *CloudConnectionService
	origins  port.ResourceOriginRepository
	monitors CloudMonitorManager
	channels port.NotificationChannelRepository
	limits   cloud.Limits
	now      func() time.Time
}

func NewCloudImportService(conns *CloudConnectionService, origins port.ResourceOriginRepository,
	monitors CloudMonitorManager, channels port.NotificationChannelRepository) *CloudImportService {
	return &CloudImportService{conns: conns, origins: origins, monitors: monitors, channels: channels,
		limits: cloud.DefaultLimits, now: func() time.Time { return time.Now().UTC() }}
}

// SetLimits replaces the discovery limits (tests).
func (s *CloudImportService) SetLimits(l cloud.Limits) { s.limits = l }

// CloudDiscovery is a reviewed-before-import listing.
type CloudDiscovery struct {
	Items            []domain.DiscoveredItem
	Truncated        bool
	SkippedWildcards int
	FetchedAt        time.Time
}

// Discover lists what the provider reports, marked new / imported / no longer
// found. It creates nothing. A failed run returns the error and changes nothing
// except the connection's status.
func (s *CloudImportService) Discover(ctx context.Context, connectionID string) (*CloudDiscovery, error) {
	conn, p, secret, err := s.conns.access(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	found, err := p.Discover(ctx, secret, s.limits)
	s.conns.RecordOutcome(ctx, conn, err, nil)
	if err != nil {
		return nil, err
	}
	live, err := s.origins.ListLive(ctx, conn.Provider)
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]*domain.ResourceOrigin, len(live))
	for _, o := range live {
		byKey[o.ExternalKey] = o
	}
	seen := make(map[string]bool, len(found.Items))
	items := make([]domain.DiscoveredItem, 0, len(found.Items))
	for _, it := range found.Items {
		seen[it.Key] = true
		if o, ok := byKey[it.Key]; ok {
			it.State, it.ResourceID = domain.DiscoveryImported, o.ResourceID
		} else {
			it.State = domain.DiscoveryNew
		}
		items = append(items, it)
	}
	// Items this connection imported earlier that the provider no longer lists.
	// Only meaningful when the run was complete.
	if !found.Truncated {
		var gone []domain.DiscoveredItem
		for _, o := range live {
			if o.ConnectionID == conn.ID && !seen[o.ExternalKey] {
				gone = append(gone, domain.DiscoveredItem{Key: o.ExternalKey, Hostname: hostnameOfKey(o.ExternalKey),
					State: domain.DiscoveryNoLongerFound, ResourceID: o.ResourceID})
			}
		}
		sort.Slice(gone, func(i, j int) bool { return gone[i].Key < gone[j].Key })
		items = append(items, gone...)
	}
	return &CloudDiscovery{Items: items, Truncated: found.Truncated, SkippedWildcards: found.SkippedWildcards, FetchedAt: s.now()}, nil
}

func hostnameOfKey(key string) string {
	parts := strings.SplitN(key, ":", 3)
	if len(parts) == 3 {
		return parts[2]
	}
	return key
}

// ImportItem is one requested import: only the item key and the chosen type are
// taken from the caller. The target is always rebuilt from the server's own discovery.
type ImportItem struct {
	Key  string
	Type domain.ResourceType
}

type CloudImportRequest struct {
	Items      []ImportItem
	Interval   *int
	Timeout    *int
	ChannelIDs []string
}

type CloudImportOutcome struct {
	Key       string
	Outcome   string
	MonitorID string
	Message   string
}

func (s *CloudImportService) channelNames(ctx context.Context, ids []string) ([]string, error) {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		ch, err := s.channels.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, fmt.Errorf("%w: unknown notification channel", ErrValidationFailed)
			}
			return nil, err
		}
		names = append(names, ch.Name)
	}
	return names, nil
}

// Import creates one monitor per requested item that is new. Items succeed or
// fail independently. Nothing is created when discovery itself fails.
func (s *CloudImportService) Import(ctx context.Context, connectionID string, req CloudImportRequest) ([]CloudImportOutcome, error) {
	if len(req.Items) == 0 || len(req.Items) > cloudImportMaxItems {
		return nil, fmt.Errorf("%w: select between 1 and %d items", ErrValidationFailed, cloudImportMaxItems)
	}
	interval, timeout := cloudImportInterval, cloudImportTimeout
	if req.Interval != nil {
		interval = *req.Interval
	}
	if req.Timeout != nil {
		timeout = *req.Timeout
	}
	if interval < 10 || interval > 3600 || timeout < 1 || timeout > 60 {
		return nil, fmt.Errorf("%w: interval must be 10-3600 s and timeout 1-60 s", ErrValidationFailed)
	}
	for _, it := range req.Items {
		if it.Type != domain.ResourceHTTP && it.Type != domain.ResourceDNS {
			return nil, fmt.Errorf("%w: type must be http or dns", ErrValidationFailed)
		}
	}
	chNames, err := s.channelNames(ctx, req.ChannelIDs)
	if err != nil {
		return nil, err
	}
	d, err := s.Discover(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	conn, err := s.conns.Get(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]domain.DiscoveredItem, len(d.Items))
	for _, it := range d.Items {
		byKey[it.Key] = it
	}

	out := make([]CloudImportOutcome, 0, len(req.Items))
	done := map[string]bool{}
	for _, want := range req.Items {
		o := CloudImportOutcome{Key: want.Key}
		it, ok := byKey[want.Key]
		switch {
		case done[want.Key]:
			continue
		case !ok || it.State == domain.DiscoveryNoLongerFound:
			o.Outcome, o.Message = ImportNotFound, "not found in the latest discovery"
			if d.Truncated {
				o.Message += " (the run was cut off; it may exist beyond the limit)"
			}
		case it.State == domain.DiscoveryImported:
			o.Outcome, o.MonitorID = ImportAlreadyImported, it.ResourceID
		default:
			o = s.createOne(ctx, conn, it, want.Type, interval, timeout, chNames)
		}
		done[want.Key] = true
		out = append(out, o)
	}
	return out, nil
}

func (s *CloudImportService) createOne(ctx context.Context, conn *domain.CloudConnection, it domain.DiscoveredItem,
	typ domain.ResourceType, interval, timeout int, channelNames []string) CloudImportOutcome {
	o := CloudImportOutcome{Key: it.Key}
	allowed := false
	for _, t := range it.ProposedTypes {
		if t == typ {
			allowed = true
		}
	}
	if !allowed {
		o.Outcome, o.Message = ImportFailed, "this type is not proposed for this item"
		return o
	}
	payload := &dto.CreateResourcePayload{
		Name: it.Hostname, Type: typ, Interval: interval, Timeout: timeout, Target: it.Hostname,
		NotificationChannelNames: channelNames,
	}
	if typ == domain.ResourceHTTP {
		payload.Target = "https://" + it.Hostname
	} else {
		payload.Name = it.Hostname + " (DNS)"
	}
	created, err := s.monitors.CreateResource(ctx, payload)
	if created == nil {
		o.Outcome = ImportFailed
		if errors.Is(err, ErrValidationFailed) {
			o.Message = err.Error()
		} else {
			o.Message = "could not create the monitor"
		}
		return o
	}
	// A scheduler sync error still leaves a created monitor; keep going.
	origin := &domain.ResourceOrigin{ResourceID: created.ID, Provider: conn.Provider, ExternalKey: it.Key,
		ConnectionID: conn.ID, ConnectionName: conn.Name, CreatedAt: s.now()}
	if ierr := s.origins.Insert(ctx, origin); ierr != nil {
		// Never leave a monitor without its origin: that is how duplicates start.
		_ = s.monitors.DeleteResource(ctx, created.ID)
		if errors.Is(ierr, repository.ErrDuplicate) {
			o.Outcome = ImportAlreadyImported
			return o
		}
		o.Outcome, o.Message = ImportFailed, "could not record the origin of the monitor"
		return o
	}
	o.Outcome, o.MonitorID = ImportCreated, created.ID
	return o
}
