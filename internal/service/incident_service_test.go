package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubResolver counts the recoveries asked for. The full behaviour, alerts
// included, is covered by heartbeat_lifecycle_test.go.
type stubResolver struct {
	calls chan string
	err   error
}

func (s *stubResolver) ResolveIncident(_ context.Context, r *domain.Resource, _ domain.CheckResult) error {
	s.calls <- r.ID
	return s.err
}

func recoveryFixture(t *testing.T, status domain.ResourceStatus, resolverErr error) (*ResourceService, *fake.ResourceFake, *stubResolver, *domain.Resource) {
	t.Helper()
	resources := fake.NewResourceFake()
	r := &domain.Resource{Base: domain.Base{ID: "hb"}, Name: "Backup", Type: domain.ResourceHeartbeat, IsActive: true, Status: status}
	_, err := resources.Create(context.Background(), r)
	require.NoError(t, err)
	resolver := &stubResolver{calls: make(chan string, 10), err: resolverErr}
	return (&ResourceService{resources: resources}).WithHeartbeatIncidents(resolver), resources, resolver, r
}

func waitRecoveryEnd(t *testing.T, s *ResourceService, id string) {
	t.Helper()
	require.Eventually(t, func() bool {
		s.recoveries.mu.Lock()
		defer s.recoveries.mu.Unlock()
		return !s.recoveries.running[id]
	}, 2*time.Second, time.Millisecond)
}

func TestHandleHeartbeatRecovery_DownBecomesUp(t *testing.T) {
	svc, resources, resolver, r := recoveryFixture(t, domain.StatusDown, nil)
	require.NoError(t, svc.HandleHeartbeatRecovery(context.Background(), r))
	waitRecoveryEnd(t, svc, r.ID)

	updated, err := resources.FindByID(context.Background(), r.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusUp, updated.Status)
	assert.Len(t, resolver.calls, 1)
}

func TestHandleHeartbeatRecovery_FailureKeepsTheMonitorDown(t *testing.T) {
	svc, resources, resolver, r := recoveryFixture(t, domain.StatusDown, errors.New("db unavailable"))
	for range 2 {
		require.NoError(t, svc.HandleHeartbeatRecovery(context.Background(), r))
		waitRecoveryEnd(t, svc, r.ID)
	}

	updated, err := resources.FindByID(context.Background(), r.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusDown, updated.Status, "the next ping must be able to retry")
	assert.Len(t, resolver.calls, 2)
}

func TestHandleHeartbeatRecovery_UpIsCheckedOncePerStart(t *testing.T) {
	svc, _, resolver, r := recoveryFixture(t, domain.StatusUp, nil)
	for range 3 {
		require.NoError(t, svc.HandleHeartbeatRecovery(context.Background(), r))
		waitRecoveryEnd(t, svc, r.ID)
	}
	assert.Len(t, resolver.calls, 1)
}

func TestHandleHeartbeatRecovery_WithoutIncidentServiceIsAnError(t *testing.T) {
	assert.Error(t, (&ResourceService{}).HandleHeartbeatRecovery(context.Background(), &domain.Resource{}))
}
