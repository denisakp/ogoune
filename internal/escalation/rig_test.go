package escalation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/monitoring"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("APP_SECRET_KEY", strings.Repeat("0123456789abcdef", 4))
	crypto.SetGlobalProvider(&crypto.EnvKeyProvider{})
	os.Exit(m.Run())
}

var errBroken = fmt.Errorf("database is down")

// rig is the real thing except for the clock: real storage, the real incident
// service, real webhook channels. Each channel records what it receives.
type rig struct {
	t         *testing.T
	fx        *internaltest.DialectFixture
	engine    *Engine
	lifecycle *monitoring.IncidentService

	resources    port.ResourceRepository
	incidents    port.IncidentRepository
	channels     port.NotificationChannelRepository
	policies     port.EscalationRepository
	maintenances port.MaintenanceRepository
	runs         *brokenRuns
	windows      *brokenWindows

	component *domain.Component
	usual     *domain.NotificationChannel // alerted without any policy

	mu     sync.Mutex
	offset time.Duration
	got    []string                               // "usual:DOWN", "a:step1", "a:UP"...
	onSend map[string]func(w http.ResponseWriter) // by channel name
	byName map[string]*domain.NotificationChannel //
	server *httptest.Server
}

// brokenRuns fails on demand.
type brokenRuns struct {
	*store.EscalationRunRepositorySQLC
	insertRun error
}

func (b *brokenRuns) InsertRun(ctx context.Context, r *domain.EscalationRun) (bool, error) {
	if b.insertRun != nil {
		return false, b.insertRun
	}
	return b.EscalationRunRepositorySQLC.InsertRun(ctx, r)
}

type brokenWindows struct {
	port.MaintenanceRepository
	err error
}

func (b *brokenWindows) FindActiveForResource(ctx context.Context, id string, now time.Time) ([]*domain.Maintenance, error) {
	if b.err != nil {
		return nil, b.err
	}
	return b.MaintenanceRepository.FindActiveForResource(ctx, id, now)
}

func newRig(t *testing.T) *rig { return newRigOn(t, internaltest.SetupSQLite(t)) }

func newRigOn(t *testing.T, fx *internaltest.DialectFixture) *rig {
	t.Helper()
	ctx := context.Background()
	r := &rig{t: t, fx: fx, onSend: map[string]func(http.ResponseWriter){}, byName: map[string]*domain.NotificationChannel{}}
	r.server = httptest.NewServer(http.HandlerFunc(r.receive))
	t.Cleanup(r.server.Close)

	r.resources = store.NewResourceRepositorySQLC(fx.Runtime)
	r.incidents = store.NewIncidentRepositorySQLC(fx.Runtime)
	r.channels = store.NewNotificationChannelRepositorySQLC(fx.Runtime)
	r.policies = store.NewEscalationRepositorySQLC(fx.Runtime)
	r.maintenances = store.NewMaintenanceRepositorySQLC(fx.Runtime)
	r.runs = &brokenRuns{EscalationRunRepositorySQLC: store.NewEscalationRunRepositorySQLC(fx.Runtime)}
	r.windows = &brokenWindows{MaintenanceRepository: r.maintenances}

	components := store.NewComponentRepositorySQLC(fx.Runtime)
	r.component = &domain.Component{Name: "Payments"}
	created, err := components.Create(ctx, r.component)
	require.NoError(t, err)
	r.component = created
	r.usual = r.channel("usual", true)
	r.start()
	return r
}

// start builds the engine and the incident service, as a process start does.
func (r *rig) start() {
	r.engine, r.lifecycle = r.process()
}

// process is one more server on the same database.
func (r *rig) process() (*Engine, *monitoring.IncidentService) {
	r.t.Helper()
	steps := store.NewIncidentEventStepRepositorySQLC(r.fx.Runtime)
	lifecycle := monitoring.NewIncidentService(r.incidents, steps, store.NewNotificationRepositorySQLC(r.fx.Runtime),
		r.channels, store.NewIncidentDiagnosticsRepositorySQLC(r.fx.Runtime), nil)
	engine, err := New(Deps{Runs: r.runs, Acks: r.runs, Policies: r.policies, Resources: r.resources, Incidents: r.incidents,
		EventSteps: steps, Channels: r.channels, Maintenances: r.windows, Sender: lifecycle})
	require.NoError(r.t, err)
	engine.now = r.now
	lifecycle.WithEscalation(engine)
	return engine, lifecycle
}

func (r *rig) now() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return time.Now().Add(r.offset)
}

func (r *rig) receive(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Status     string `json:"status"`
		Escalation *struct {
			Step int `json:"step"`
		} `json:"escalation"`
	}
	_ = json.NewDecoder(req.Body).Decode(&body)
	name := strings.TrimPrefix(req.URL.Path, "/")
	what := body.Status
	if body.Escalation != nil {
		what = fmt.Sprintf("step%d", body.Escalation.Step)
	}
	r.mu.Lock()
	hook := r.onSend[name]
	r.mu.Unlock()
	if hook != nil {
		hook(w)
	}
	r.mu.Lock()
	r.got = append(r.got, name+":"+what)
	r.mu.Unlock()
}

func (r *rig) whenSending(channel string, fn func(w http.ResponseWriter)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onSend[channel] = fn
}

// received returns the messages since the last call, in order.
func (r *rig) received() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.got
	r.got = nil
	return out
}

func (r *rig) channel(name string, usual bool) *domain.NotificationChannel {
	r.t.Helper()
	config, err := json.Marshal(map[string]string{"url": r.server.URL + "/" + name})
	require.NoError(r.t, err)
	ch := &domain.NotificationChannel{Name: name, Type: domain.NotificationChannelType("webhook"), Config: config, EnabledByDefault: usual}
	require.NoError(r.t, r.channels.Create(context.Background(), ch))
	r.byName[name] = ch
	return ch
}

type step struct {
	delay    int
	channels []string
}

// policy saves an active policy on the component. Channels are created by name.
func (r *rig) policy(name string, steps ...step) *domain.EscalationPolicy {
	r.t.Helper()
	ctx := context.Background()
	prio, err := r.policies.NextPriority(ctx)
	require.NoError(r.t, err)
	p := &domain.EscalationPolicy{Name: name, Scope: domain.EscalationScope{Kind: domain.EscalationScopeComponent, Value: r.component.ID}, IsActive: true, Priority: prio}
	for i, s := range steps {
		ids := []string{}
		for _, n := range s.channels {
			if r.byName[n] == nil {
				r.channel(n, false)
			}
			ids = append(ids, r.byName[n].ID)
		}
		p.Steps = append(p.Steps, domain.EscalationStep{StepOrder: i + 1, DelayMinutes: s.delay, ChannelIDs: ids})
	}
	require.NoError(r.t, r.policies.Create(ctx, p))
	return p
}

func (r *rig) monitor(change ...func(*domain.Resource)) *domain.Resource {
	r.t.Helper()
	m := &domain.Resource{Name: "checkout", Type: domain.ResourceHTTP, Target: "https://example.invalid", IsActive: true,
		Interval: 60, Timeout: 10, Status: domain.StatusDown, ComponentID: &r.component.ID}
	for _, c := range change {
		c(m)
	}
	m, err := r.resources.Create(context.Background(), m)
	require.NoError(r.t, err)
	r.status(m, domain.StatusDown)
	return m
}

// status stores what a check would have stored, now.
func (r *rig) status(m *domain.Resource, s domain.ResourceStatus) {
	r.t.Helper()
	now := r.now()
	at := &now
	require.NoError(r.t, r.resources.UpdateMonitoringState(context.Background(), m.ID, port.UpdateMonitoringStateRequest{Status: &s, LastChecked: &at}))
}

func (r *rig) open(m *domain.Resource) string {
	r.t.Helper()
	require.NoError(r.t, r.lifecycle.CreateIncident(context.Background(), m, domain.CheckResult{Status: "down"}))
	inc, err := r.incidents.FindActiveByResourceID(context.Background(), m.ID)
	require.NoError(r.t, err)
	return inc.ID
}

func (r *rig) resolve(m *domain.Resource) {
	r.t.Helper()
	r.status(m, domain.StatusUp)
	require.NoError(r.t, r.lifecycle.ResolveIncident(context.Background(), m, domain.CheckResult{Status: "up"}))
}

func (r *rig) acknowledge(incidentID string) {
	r.t.Helper()
	require.NoError(r.t, r.acks().Acknowledge(context.Background(), incidentID, "u", domain.AcknowledgedViaSession))
}

func (r *rig) acks() *service.IncidentAcknowledgementService {
	return service.NewIncidentAcknowledgementService(r.incidents, r.runs, store.NewIncidentEventStepRepositorySQLC(r.fx.Runtime), r.engine)
}

// scan runs one cycle and waits for everything it started. The second pass
// sends what the first one made possible, as the next cycle would.
func (r *rig) scan() {
	for range 2 {
		r.engine.scan(context.Background())
		r.engine.tasks.Wait()
	}
}

// after moves the clock, then runs one cycle.
func (r *rig) after(d time.Duration) []string {
	r.mu.Lock()
	r.offset += d
	r.mu.Unlock()
	r.scan()
	return r.received()
}

func (r *rig) run(incidentID string) *domain.EscalationRun {
	r.t.Helper()
	run, err := r.runs.GetRun(context.Background(), incidentID)
	require.NoError(r.t, err)
	return run
}

func (r *rig) deliveries(incidentID string) map[string]domain.StepDelivery {
	r.t.Helper()
	all, err := r.runs.ListDeliveries(context.Background(), incidentID)
	require.NoError(r.t, err)
	out := map[string]domain.StepDelivery{}
	for _, d := range all {
		name := d.ChannelID
		for n, ch := range r.byName {
			if ch.ID == d.ChannelID {
				name = n
			}
		}
		out[fmt.Sprintf("%s:%d", name, d.Step)] = d
	}
	return out
}

// timeline returns the messages written for one type of entry, oldest first.
func (r *rig) timeline(incidentID string, kind domain.IncidentEventStepType) []string {
	r.t.Helper()
	all, err := store.NewIncidentEventStepRepositorySQLC(r.fx.Runtime).List(context.Background(), 1000, 0)
	require.NoError(r.t, err)
	out := []string{}
	for i := len(all) - 1; i >= 0; i-- { // newest first
		if all[i].IncidentID == incidentID && all[i].Step == kind && all[i].Message != nil {
			out = append(out, *all[i].Message)
		}
	}
	return out
}

func (r *rig) window(m *domain.Resource, length time.Duration) *domain.Maintenance {
	r.t.Helper()
	from, to := r.now().UTC(), r.now().UTC().Add(length)
	w := &domain.Maintenance{Title: "upgrade", Strategy: domain.OneTime, Status: "scheduled",
		StartAt: &from, EndAt: &to, Resources: []*domain.Resource{m}}
	w, err := r.maintenances.Create(context.Background(), w)
	require.NoError(r.t, err)
	return w
}

const minute = time.Minute
