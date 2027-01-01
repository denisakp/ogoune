package service_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/denisakp/ogoune/internal/api/handler"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/dto"
	"github.com/denisakp/ogoune/internal/monitoring"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository/fake"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// heartbeatRig drives a heartbeat monitor the way production does: created
// through the service, pinged over HTTP, scanned by the detector, with real
// SQLite storage and one webhook channel recording what is sent.
type heartbeatRig struct {
	t         *testing.T
	resources port.ResourceRepository
	incidents port.IncidentRepository
	windows   port.MaintenanceRepository
	detector  *service.HeartbeatDetectorService
	router    http.Handler
	monitor   *domain.Resource

	mu   sync.Mutex
	sent []string // "DOWN" / "UP"
}

func newHeartbeatRig(t *testing.T) *heartbeatRig {
	t.Helper()
	t.Setenv("APP_SECRET_KEY", strings.Repeat("0123456789abcdef", 4))
	crypto.SetGlobalProvider(&crypto.EnvKeyProvider{})
	fx := internaltest.SetupSQLite(t)
	ctx := context.Background()
	rig := &heartbeatRig{t: t}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		status, _ := body["status"].(string)
		rig.mu.Lock()
		rig.sent = append(rig.sent, status)
		rig.mu.Unlock()
	}))
	t.Cleanup(server.Close)

	rig.resources = store.NewResourceRepositorySQLC(fx.Runtime)
	rig.incidents = store.NewIncidentRepositorySQLC(fx.Runtime)
	rig.windows = store.NewMaintenanceRepositorySQLC(fx.Runtime)
	channels := store.NewNotificationChannelRepositorySQLC(fx.Runtime)
	config, err := json.Marshal(map[string]string{"url": server.URL})
	require.NoError(t, err)
	require.NoError(t, channels.Create(ctx, &domain.NotificationChannel{
		Name: "hook", Type: domain.NotificationChannelType("webhook"), Config: config, EnabledByDefault: true,
	}))

	lifecycle := monitoring.NewIncidentService(rig.incidents, store.NewIncidentEventStepRepositorySQLC(fx.Runtime),
		store.NewNotificationRepositorySQLC(fx.Runtime), channels, store.NewIncidentDiagnosticsRepositorySQLC(fx.Runtime), nil)
	svc := service.NewResourceService(rig.resources, rig.incidents, store.NewTagsRepositorySQLC(fx.Runtime), channels,
		fake.NewSchedulerFake(), store.NewMonitoringActivityRepositorySQLC(fx.Runtime), nil, nil).WithHeartbeatIncidents(lifecycle)
	rig.detector = service.NewHeartbeatDetectorService(rig.resources, rig.windows, lifecycle)

	r := chi.NewRouter()
	r.Post("/ping/{slug}", handler.NewPingHandler(svc).Ping)
	rig.router = r

	interval, grace := 60, 60
	rig.monitor, err = svc.CreateResource(ctx, &dto.CreateResourcePayload{
		Name: "nightly backup", Type: domain.ResourceHeartbeat, Interval: 60, Timeout: 10,
		HeartbeatInterval: &interval, HeartbeatGrace: &grace,
	})
	require.NoError(t, err)
	return rig
}

func (r *heartbeatRig) ping() {
	r.t.Helper()
	rec := httptest.NewRecorder()
	r.router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ping/"+*r.monitor.HeartbeatSlug, nil))
	require.Equal(r.t, http.StatusOK, rec.Code)
}

// miss moves the last ping into the past, then runs one detection cycle.
func (r *heartbeatRig) miss() {
	r.t.Helper()
	require.NoError(r.t, r.resources.UpdateLastPingAt(context.Background(), r.monitor.ID, time.Now().UTC().Add(-time.Hour)))
	require.NoError(r.t, r.detector.Detect(context.Background()))
}

func (r *heartbeatRig) status() domain.ResourceStatus {
	r.t.Helper()
	res, err := r.resources.FindByID(context.Background(), r.monitor.ID)
	require.NoError(r.t, err)
	return res.Status
}

func (r *heartbeatRig) messages() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string{}, r.sent...)
}

func (r *heartbeatRig) waitStatus(want domain.ResourceStatus) {
	r.t.Helper()
	require.Eventually(r.t, func() bool { return r.status() == want }, 5*time.Second, 10*time.Millisecond,
		"monitor should become %s", want)
}

func (r *heartbeatRig) incidentCount() (open, total int) {
	r.t.Helper()
	all, err := r.incidents.FindByResource(context.Background(), r.monitor.ID, 50, 0)
	require.NoError(r.t, err)
	for _, i := range all {
		if i.ResolvedAt == nil {
			open++
		}
	}
	return open, len(all)
}

func TestHeartbeatLifecycle_MissAlertRecoverMissAgain(t *testing.T) {
	rig := newHeartbeatRig(t)

	rig.ping()
	rig.waitStatus(domain.StatusUp)
	assert.Empty(t, rig.messages(), "a first ping is not a recovery")

	rig.miss()
	assert.Equal(t, domain.StatusDown, rig.status())
	assert.Equal(t, []string{"DOWN"}, rig.messages())

	// Still missing on the next scans: one incident, one alert.
	require.NoError(t, rig.detector.Detect(context.Background()))
	assert.Equal(t, []string{"DOWN"}, rig.messages())

	rig.ping()
	rig.waitStatus(domain.StatusUp)
	assert.Equal(t, []string{"DOWN", "UP"}, rig.messages())
	open, total := rig.incidentCount()
	assert.Equal(t, 0, open)
	assert.Equal(t, 1, total)

	rig.miss()
	assert.Equal(t, []string{"DOWN", "UP", "DOWN"}, rig.messages(), "a later miss must alert again")
	open, total = rig.incidentCount()
	assert.Equal(t, 1, open)
	assert.Equal(t, 2, total)
}

func TestHeartbeatLifecycle_MaintenanceHoldsTheAlert(t *testing.T) {
	rig := newHeartbeatRig(t)
	ctx := context.Background()
	start, end := time.Now().UTC().Add(-time.Hour), time.Now().UTC().Add(time.Hour)
	window, err := rig.windows.Create(ctx, &domain.Maintenance{
		Title: "backup server upgrade", Strategy: "one_time", Status: "active",
		StartAt: &start, EndAt: &end, Resources: []*domain.Resource{rig.monitor},
	})
	require.NoError(t, err)

	rig.miss()
	assert.Empty(t, rig.messages())
	assert.Equal(t, domain.StatusUp, rig.status())

	require.NoError(t, rig.windows.Delete(ctx, window.ID))
	require.NoError(t, rig.detector.Detect(ctx))
	assert.Equal(t, []string{"DOWN"}, rig.messages(), "still missing after the window: alert")
}

// Older versions left the monitor up with its incident open.
func TestHeartbeatLifecycle_ClosesAnIncidentLeftOpen(t *testing.T) {
	rig := newHeartbeatRig(t)
	_, err := rig.incidents.Create(context.Background(), &domain.Incident{
		ResourceID: rig.monitor.ID, Cause: string(domain.MissedHeartbeat), StartedAt: time.Now().Add(-72 * time.Hour),
	})
	require.NoError(t, err)

	rig.ping()
	require.Eventually(t, func() bool { open, _ := rig.incidentCount(); return open == 0 }, 5*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { return len(rig.messages()) == 1 }, 5*time.Second, 10*time.Millisecond)
	assert.Equal(t, []string{"UP"}, rig.messages())
}

func TestHeartbeatLifecycle_ConcurrentPingsSendOneRecovery(t *testing.T) {
	rig := newHeartbeatRig(t)
	rig.miss()

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(rig.ping)
	}
	wg.Wait()
	rig.waitStatus(domain.StatusUp)
	assert.Equal(t, []string{"DOWN", "UP"}, rig.messages())
}
