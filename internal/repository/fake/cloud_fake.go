package fake

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
)

// CloudFake is an in-memory port.CloudConnectionRepository and
// port.ResourceOriginRepository (spec 100). Origins share state with the
// connections so Delete clears connection ids exactly like the SQL stores.
type CloudFake struct {
	mu      sync.Mutex
	conns   map[string]*domain.CloudConnection
	origins map[string]*domain.ResourceOrigin // by resource id
	dead    map[string]bool                   // resource ids of deleted monitors
}

func NewCloudFake() *CloudFake {
	return &CloudFake{
		conns:   map[string]*domain.CloudConnection{},
		origins: map[string]*domain.ResourceOrigin{},
		dead:    map[string]bool{},
	}
}

var (
	_ port.CloudConnectionRepository = (*CloudFake)(nil)
	_ port.ResourceOriginRepository  = (*CloudFake)(nil)
)

// MarkResourceDeleted simulates the monitor being deleted (is_active = 0).
func (f *CloudFake) MarkResourceDeleted(resourceID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dead[resourceID] = true
}

func cloneConn(c *domain.CloudConnection) *domain.CloudConnection {
	cp := *c
	cp.TokenEnc, cp.TokenFingerprint = nil, "" // reads never return the token
	return &cp
}

func (f *CloudFake) Create(_ context.Context, c *domain.CloudConnection) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.conns {
		if o.Provider == c.Provider && (o.Name == c.Name || o.TokenFingerprint == c.TokenFingerprint) {
			return repository.ErrDuplicate
		}
	}
	if c.ID == "" {
		c.ID = domain.NewULID()
	}
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if c.Status == "" {
		c.Status = domain.CloudConnected
	}
	stored := *c
	stored.TokenEnc = append([]byte(nil), c.TokenEnc...)
	f.conns[c.ID] = &stored
	return nil
}

func (f *CloudFake) FindByID(_ context.Context, id string) (*domain.CloudConnection, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.conns[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return cloneConn(c), nil
}

func (f *CloudFake) list(match func(*domain.CloudConnection) bool) []*domain.CloudConnection {
	var out []*domain.CloudConnection
	for _, c := range f.conns {
		if match(c) {
			out = append(out, cloneConn(c))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (f *CloudFake) List(_ context.Context) ([]*domain.CloudConnection, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.list(func(*domain.CloudConnection) bool { return true }), nil
}

func (f *CloudFake) ListByCreator(_ context.Context, userID string) ([]*domain.CloudConnection, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.list(func(c *domain.CloudConnection) bool { return c.CreatedBy == userID }), nil
}

func (f *CloudFake) GetToken(_ context.Context, id string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.conns[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return append([]byte(nil), c.TokenEnc...), nil
}

func (f *CloudFake) FindIDByFingerprint(_ context.Context, p domain.CloudProvider, fp string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.conns {
		if c.Provider == p && c.TokenFingerprint == fp {
			return c.ID, nil
		}
	}
	return "", repository.ErrNotFound
}

func (f *CloudFake) Rename(_ context.Context, id, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.conns[id]
	if !ok {
		return repository.ErrNotFound
	}
	for _, o := range f.conns {
		if o.ID != id && o.Provider == c.Provider && o.Name == name {
			return repository.ErrDuplicate
		}
	}
	c.Name, c.UpdatedAt = name, time.Now().UTC()
	return nil
}

func (f *CloudFake) ReplaceToken(_ context.Context, in *domain.CloudConnection) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.conns[in.ID]
	if !ok {
		return repository.ErrNotFound
	}
	for _, o := range f.conns {
		if o.ID != in.ID && o.Provider == c.Provider && o.TokenFingerprint == in.TokenFingerprint {
			return repository.ErrDuplicate
		}
	}
	c.TokenEnc = append([]byte(nil), in.TokenEnc...)
	c.TokenFingerprint, c.ReadOnlyVerified = in.TokenFingerprint, in.ReadOnlyVerified
	c.Status, c.StatusReason, c.LastUsedAt = in.Status, in.StatusReason, in.LastUsedAt
	c.UpdatedAt = time.Now().UTC()
	return nil
}

func (f *CloudFake) SetStatus(_ context.Context, in *domain.CloudConnection) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.conns[in.ID]
	if !ok {
		return repository.ErrNotFound
	}
	c.Status, c.StatusReason, c.ReadOnlyVerified, c.LastUsedAt = in.Status, in.StatusReason, in.ReadOnlyVerified, in.LastUsedAt
	c.UpdatedAt = time.Now().UTC()
	return nil
}

func (f *CloudFake) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.conns[id]; !ok {
		return repository.ErrNotFound
	}
	for _, o := range f.origins {
		if o.ConnectionID == id {
			o.ConnectionID = ""
		}
	}
	delete(f.conns, id)
	return nil
}

func (f *CloudFake) Insert(_ context.Context, o *domain.ResourceOrigin) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for rid, ex := range f.origins {
		if ex.Provider == o.Provider && ex.ExternalKey == o.ExternalKey {
			if !f.dead[rid] {
				return repository.ErrDuplicate
			}
			delete(f.origins, rid) // freed: its monitor was deleted
		}
	}
	if o.CreatedAt.IsZero() {
		o.CreatedAt = time.Now().UTC()
	}
	cp := *o
	f.origins[o.ResourceID] = &cp
	return nil
}

func (f *CloudFake) ListLive(_ context.Context, p domain.CloudProvider) ([]*domain.ResourceOrigin, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*domain.ResourceOrigin
	for rid, o := range f.origins {
		if o.Provider == p && !f.dead[rid] {
			cp := *o
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ExternalKey < out[j].ExternalKey })
	return out, nil
}

func (f *CloudFake) CountLiveByConnection(_ context.Context, connectionID string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for rid, o := range f.origins {
		if o.ConnectionID == connectionID && !f.dead[rid] {
			n++
		}
	}
	return n, nil
}

func (f *CloudFake) FindByResource(_ context.Context, resourceID string) (*domain.ResourceOrigin, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.origins[resourceID]
	if !ok || f.dead[resourceID] {
		return nil, repository.ErrNotFound
	}
	cp := *o
	return &cp, nil
}
