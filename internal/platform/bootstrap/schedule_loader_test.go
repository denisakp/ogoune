package bootstrap

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/scheduler"
)

// Checking a heartbeat monitor gives it the status "error", and its silence is
// then never reported.
func TestScheduleLoader_LeavesHeartbeatsOut(t *testing.T) {
	ctx := context.Background()
	repo := store.NewResourceRepositorySQLC(internaltest.SetupSQLite(t).Runtime)
	slug, every := "550e8400-e29b-41d4-a716-446655440009", 60
	web, err := repo.Create(ctx, &domain.Resource{Name: "web", Type: domain.ResourceHTTP, Target: "https://example.invalid", Interval: 60, Timeout: 5, IsActive: true})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &domain.Resource{Name: "backup", Type: domain.ResourceHeartbeat, Interval: 60, Timeout: 5, IsActive: true,
		HeartbeatSlug: &slug, HeartbeatInterval: &every, HeartbeatGrace: &every})
	require.NoError(t, err)

	items, err := NewResourceRepositoryAdapter(repo).FindScheduledResources(ctx)
	require.NoError(t, err)
	assert.Equal(t, []scheduler.ScheduleItem{{ResourceID: web.ID, Interval: time.Minute}}, items)
}
