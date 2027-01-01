// Package escalation runs the escalation policies (spec 101): it starts a chain
// when an incident opens, sends its steps when they are due, and makes sure that
// every channel it alerted learns about the recovery.
//
// The database is the only memory. Every step is read from it and recorded in
// it, so a restart changes nothing and several processes can share the work.
package escalation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	"github.com/denisakp/ogoune/pkg/notifier"
	"github.com/oklog/ulid/v2"
)

const (
	// ScanInterval is how often due steps are looked for.
	ScanInterval = 5 * time.Second
	// leaseFor is how long a chain is reserved. Renewed before each message, so
	// it must stay well above sendTimeout.
	leaseFor = 2 * time.Minute
	// staleAfter is when a message still "sending" is taken for interrupted.
	staleAfter = 2 * time.Minute
	// sendTimeout is the most one message can take. SMTP has no limit of its own.
	sendTimeout = 45 * time.Second
	// heartbeatSettle is how long a heartbeat monitor must stay down after a
	// hold: it is never checked, and its detector runs every minute.
	heartbeatSettle = time.Minute
	// workers is how many chains use the database at once. A chain that waits for
	// a channel does not count.
	workers = 10
	// perChannel is how many messages one channel receives at once, and
	// channelWait how long a chain waits for its turn before it goes on with its
	// other channels. Together they keep a channel that never answers from
	// delaying the messages of the others.
	perChannel  = 10
	channelWait = 10 * time.Second
)

var errSendTimeout = errors.New("timed out")

// Sender is what the engine needs from the incident service.
type Sender interface {
	// SendToChannel sends one message and records nothing.
	SendToChannel(ctx context.Context, ch *domain.NotificationChannel, p notifier.NotificationPayload) error
	// Explain returns the cause found on the host, or nil.
	Explain(ctx context.Context, incident *domain.Incident) *domain.IncidentExplanation
	// UsualChannels are the channels alerted without any policy.
	UsualChannels(ctx context.Context, r *domain.Resource) ([]*domain.NotificationChannel, error)
}

type maintenanceWindows interface {
	FindActiveForResource(ctx context.Context, resourceID string, now time.Time) ([]*domain.Maintenance, error)
	HasEndedForResource(ctx context.Context, resourceID string, since, now time.Time) (bool, error)
}

// Deps are all required.
type Deps struct {
	Runs         port.EscalationRunRepository
	Acks         port.AcknowledgementRepository
	Policies     port.EscalationRepository
	Resources    port.ResourceRepository
	Incidents    port.IncidentRepository
	EventSteps   port.IncidentEventStepRepository
	Channels     port.NotificationChannelRepository
	Maintenances maintenanceWindows
	Sender       Sender
}

// Engine starts, runs and ends the chains.
type Engine struct {
	Deps
	now         func() time.Time
	sendTimeout time.Duration
	channelWait time.Duration
	// beforeSend is a test hook, called once a message is claimed.
	beforeSend func(d domain.StepDelivery)

	pool     chan struct{}
	wake     chan struct{}
	stopping chan struct{}
	stopOnce sync.Once
	loop     sync.WaitGroup // the scan loop
	tasks    sync.WaitGroup // chains and recoveries being handled

	mu    sync.Mutex
	busy  map[string]bool          // tasks queued or running in this process
	turns map[string]chan struct{} // by channel identifier
}

// New checks that nothing is missing: otherwise it would only show as a panic
// at the first incident.
func New(d Deps) (*Engine, error) {
	if d.Runs == nil || d.Acks == nil || d.Policies == nil || d.Resources == nil || d.Incidents == nil ||
		d.EventSteps == nil || d.Channels == nil || d.Maintenances == nil || d.Sender == nil {
		return nil, errors.New("escalation engine: missing dependency")
	}
	return &Engine{
		Deps: d, now: time.Now, sendTimeout: sendTimeout, channelWait: channelWait,
		pool: make(chan struct{}, workers), wake: make(chan struct{}, 1), stopping: make(chan struct{}),
		busy: map[string]bool{}, turns: map[string]chan struct{}{},
	}, nil
}

// Start scans at once, then every interval and whenever Wake is called.
func (e *Engine) Start(interval time.Duration) {
	e.loop.Add(1)
	go func() {
		defer e.loop.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			e.safely("scan", func() { e.scan(context.Background()) })
			select {
			case <-e.stopping:
				return
			case <-ticker.C:
			case <-e.wake:
			}
		}
	}()
	slog.Info("escalation engine started", "interval", interval)
}

// Stop takes no new work and waits for the messages being sent. What is left is
// picked up at the next start.
func (e *Engine) Stop(ctx context.Context) error {
	e.stopOnce.Do(func() { close(e.stopping) })
	done := make(chan struct{})
	go func() {
		e.loop.Wait()
		e.tasks.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Wake asks for a scan now.
func (e *Engine) Wake() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) isStopping() bool {
	select {
	case <-e.stopping:
		return true
	default:
		return false
	}
}

// scan hands out the work and does not wait for it: a slow channel must not
// delay the other chains.
func (e *Engine) scan(ctx context.Context) {
	e.startMissing(ctx)

	now := e.now()
	stale := now.Add(-staleAfter)
	if err := e.Runs.FailInterrupted(ctx, stale, now); err != nil {
		slog.Warn("escalation: closing interrupted steps failed", "error", err)
	}
	ids, err := e.Runs.ListRunsToHandle(ctx, now)
	if err != nil {
		slog.Error("escalation: reading due steps failed", "error", err)
	}
	for _, id := range ids {
		e.dispatch("run/"+id, func() { e.handle(ctx, id) })
	}
	recoveries, err := e.Runs.ListRecoveriesDue(ctx, stale)
	if err != nil {
		slog.Error("escalation: reading recoveries failed", "error", err)
	}
	for _, d := range recoveries {
		e.dispatch("recovery/"+d.IncidentID+"/"+d.ChannelID, func() { e.sendRecovery(ctx, d.IncidentID, d.ChannelID) })
	}
}

// dispatch runs fn in the pool, unless the same work is already there.
func (e *Engine) dispatch(key string, fn func()) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.busy[key] {
		return
	}
	e.busy[key] = true
	e.tasks.Add(1)
	go func() {
		defer e.tasks.Done()
		defer func() {
			e.mu.Lock()
			delete(e.busy, key)
			e.mu.Unlock()
		}()
		select {
		case e.pool <- struct{}{}:
		case <-e.stopping:
			return
		}
		defer func() { <-e.pool }()
		if !e.isStopping() {
			e.safely(key, fn)
		}
	}()
}

// outsidePool lets another chain work while this one waits. Only for work
// started by dispatch.
func (e *Engine) outsidePool(wait func()) {
	<-e.pool
	defer func() { e.pool <- struct{}{} }()
	wait()
}

// takeTurn waits for the right to send to a channel. Without an answer in time
// it returns false, and the message is tried again at a later scan.
func (e *Engine) takeTurn(channelID string) (release func(), ok bool) {
	e.mu.Lock()
	turn := e.turns[channelID]
	if turn == nil {
		turn = make(chan struct{}, perChannel)
		e.turns[channelID] = turn
	}
	e.mu.Unlock()

	release = func() { <-turn }
	select {
	case turn <- struct{}{}:
		return release, true
	default:
	}
	e.outsidePool(func() {
		timer := time.NewTimer(e.channelWait)
		defer timer.Stop()
		select {
		case turn <- struct{}{}:
			ok = true
		case <-timer.C:
		case <-e.stopping:
		}
	})
	return release, ok
}

// safely keeps a defect here from stopping the server, and the checks with it.
func (e *Engine) safely(what string, fn func()) {
	defer func() {
		if p := recover(); p != nil {
			slog.Error("escalation: unexpected failure", "task", what, "panic", p)
		}
	}()
	fn()
}

// handle takes a chain that has something to do and moves it forward.
func (e *Engine) handle(ctx context.Context, incidentID string) {
	owner, now := ulid.Make().String(), e.now()
	taken, err := e.Runs.TakeLease(ctx, incidentID, owner, now, now.Add(leaseFor))
	if err != nil || !taken {
		if err != nil {
			slog.Error("escalation: lease failed", "incident_id", incidentID, "error", err)
		}
		return
	}
	// Does nothing when the chain has moved on, which releases the lease too.
	defer func() {
		if err := e.Runs.ReleaseLease(ctx, incidentID, owner); err != nil {
			slog.Warn("escalation: lease not released, it will expire", "incident_id", incidentID, "error", err)
		}
	}()
	if err := e.runStep(ctx, incidentID, owner); err != nil {
		slog.Error("escalation: step not finished, retrying", "incident_id", incidentID, "error", err)
	}
}

func (e *Engine) runStep(ctx context.Context, incidentID, owner string) error {
	run, err := e.Runs.GetRun(ctx, incidentID)
	if err != nil {
		return err
	}
	incident, reason, err := e.readIncident(ctx, incidentID)
	if err != nil {
		return err
	}
	if reason != "" {
		return e.End(ctx, incidentID, reason)
	}
	now := e.now()
	if run.NextDueAt.After(now) {
		return nil
	}
	if run.NextStep < 1 || run.NextStep > len(run.Steps) {
		return e.End(ctx, incidentID, domain.EscalationEndCompleted)
	}
	if wait, err := e.mustWait(ctx, run, incident, owner, now); err != nil || wait {
		return err
	}
	if done, err := e.sendStep(ctx, run, incident, owner); err != nil || !done {
		return err
	}
	if run.NextStep == len(run.Steps) {
		return e.End(ctx, incidentID, domain.EscalationEndCompleted)
	}
	// The next delay counts from now, so late steps never come all at once.
	now = e.now()
	_, err = e.Runs.Advance(ctx, incidentID, owner, run.NextStep+1, now.Add(run.Steps[run.NextStep].Delay()), now)
	return err
}

// readIncident reads the incident as it is now, and why its chain must end if
// it must.
func (e *Engine) readIncident(ctx context.Context, id string) (*domain.Incident, domain.EscalationEndReason, error) {
	incident, err := e.Incidents.FindByID(ctx, id)
	if err != nil {
		return nil, "", fmt.Errorf("read incident: %w", err)
	}
	if incident.ResolvedAt != nil {
		deleted, err := e.closedByDeletion(ctx, incident)
		if err != nil {
			return nil, "", err
		}
		if deleted {
			return incident, domain.EscalationEndMonitorPaused, nil
		}
		return incident, domain.EscalationEndResolved, nil
	}
	switch _, err := e.Acks.GetAcknowledgement(ctx, id); {
	case err == nil:
		return incident, domain.EscalationEndAcknowledged, nil
	case !errors.Is(err, repository.ErrNotFound):
		return nil, "", fmt.Errorf("read acknowledgement: %w", err)
	}
	if !incident.Resource.IsActive {
		return incident, domain.EscalationEndMonitorPaused, nil
	}
	return incident, "", nil
}

// closedByDeletion tells an incident closed because its monitor was deleted from
// one whose service came back: only the second has a "resolved" entry.
func (e *Engine) closedByDeletion(ctx context.Context, incident *domain.Incident) (bool, error) {
	if incident.ResolvedAt == nil || incident.Resource.IsActive {
		return false, nil
	}
	timeline, err := e.EventSteps.ListByIncident(ctx, incident.ID)
	if err != nil {
		return false, fmt.Errorf("read timeline: %w", err)
	}
	for _, entry := range timeline {
		if entry.Step == domain.IncidentEventStepResolved {
			return false, nil
		}
	}
	return true, nil
}

// End ends a live chain and says why on the timeline. It does nothing when the
// incident has no live chain.
func (e *Engine) End(ctx context.Context, incidentID string, reason domain.EscalationEndReason) error {
	ended, err := e.Runs.End(ctx, incidentID, reason, e.now())
	if err != nil {
		return fmt.Errorf("end escalation: %w", err)
	}
	if ended {
		e.note(ctx, incidentID, domain.IncidentEventStepEscalationEnded, "Escalation ended: "+endLabels[reason])
	}
	return nil
}

var endLabels = map[domain.EscalationEndReason]string{
	domain.EscalationEndResolved:      "incident resolved",
	domain.EscalationEndAcknowledged:  "incident acknowledged",
	domain.EscalationEndCompleted:     "all steps handled",
	domain.EscalationEndMonitorPaused: "monitor paused or deleted",
}

// note adds a timeline entry. Losing one never stops a chain.
func (e *Engine) note(ctx context.Context, incidentID string, step domain.IncidentEventStepType, message string) {
	if _, err := e.EventSteps.Create(ctx, &domain.IncidentEventStep{IncidentID: incidentID, Step: step, Message: &message}); err != nil {
		slog.Warn("escalation: timeline entry not written", "incident_id", incidentID, "step", step, "error", err)
	}
}
