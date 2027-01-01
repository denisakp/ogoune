package maintenance

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
)

// maxReconcileDelay bounds the sleep between two passes, so that a clock change
// or a suspended machine delays a transition by a minute at most.
const maxReconcileDelay = time.Minute

const (
	statusScheduled = "scheduled"
	statusActive    = "active"
	statusFinished  = "finished"
	statusCancelled = "cancelled"
)

// InProcessScheduler opens and closes recurring maintenance windows when no
// Redis is available. It keeps no queue: each pass derives the state a window
// should be in from its cron expression and the current time, so a restart in
// the middle of a window, or an edit, needs no special handling.
//
// One-time windows are not its job: the monitoring query reads their dates.
type InProcessScheduler struct {
	repo   port.MaintenanceRepository
	now    func() time.Time
	wake   chan struct{}
	mu     sync.Mutex
	warned map[string]string // maintenance ID -> last reason logged
}

func NewInProcessScheduler(repo port.MaintenanceRepository) *InProcessScheduler {
	return &InProcessScheduler{
		repo:   repo,
		now:    time.Now,
		wake:   make(chan struct{}, 1),
		warned: map[string]string{},
	}
}

// EnsureScheduled applies the current state immediately, then makes the loop
// recompute its next wake-up. Called after every create and update.
func (s *InProcessScheduler) EnsureScheduled(ctx context.Context) error {
	_, err := s.reconcile(ctx)
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return err
}

// Start runs the loop until ctx is cancelled.
func (s *InProcessScheduler) Start(ctx context.Context) {
	go func() {
		for {
			delay := maxReconcileDelay
			next, err := s.reconcile(ctx)
			if err != nil {
				slog.Error("maintenance windows not updated", "error", err)
			} else if !next.IsZero() {
				delay = min(delay, max(next.Sub(s.now()), 10*time.Millisecond))
			}
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-s.wake:
				timer.Stop()
			case <-timer.C:
			}
		}
	}()
}

// reconcile brings every window to the state it should have now and returns the
// time of the next transition, zero if there is none.
func (s *InProcessScheduler) reconcile(ctx context.Context) (time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.repo.List(ctx, "", 10000, 0)
	if err != nil {
		return time.Time{}, err
	}
	var next time.Time
	var errs []error
	for _, m := range list {
		now := s.now()
		changed, boundary, err := transition(m, now)
		s.warnOnce(m, err)
		if !boundary.IsZero() && (next.IsZero() || boundary.Before(next)) {
			next = boundary
		}
		if !changed {
			continue
		}
		// Re-read before writing: the row may have been edited since List.
		fresh, err := s.repo.FindByID(ctx, m.ID)
		if errors.Is(err, repository.ErrNotFound) {
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("maintenance %s: %w", m.ID, err))
			continue
		}
		if changed, _, _ := transition(fresh, now); !changed {
			continue
		}
		if err := s.repo.Update(ctx, fresh); err != nil {
			errs = append(errs, fmt.Errorf("maintenance %s: %w", m.ID, err))
			continue
		}
		slog.Info("maintenance window updated", "maintenance_id", fresh.ID, "status", fresh.Status)
	}
	return next, errors.Join(errs...)
}

// warnOnce logs why a window can never open, once per reason.
func (s *InProcessScheduler) warnOnce(m *domain.Maintenance, err error) {
	if err == nil {
		delete(s.warned, m.ID)
		return
	}
	if s.warned[m.ID] == err.Error() {
		return
	}
	s.warned[m.ID] = err.Error()
	slog.Warn("recurring maintenance window will not run", "maintenance_id", m.ID, "error", err)
}

// transition moves m to the state it should have at now. It reports whether m
// changed and when its state changes next.
func transition(m *domain.Maintenance, now time.Time) (changed bool, next time.Time, err error) {
	if m.Status == statusCancelled {
		return false, time.Time{}, nil
	}
	if m.Strategy != domain.Cron {
		// A recurring window edited into a one-time window while it was open
		// must not stay open: its dates decide from now on.
		if m.Status == statusActive && m.StartAt != nil && m.EndAt != nil {
			m.Status = statusScheduled
			return true, time.Time{}, nil
		}
		return false, time.Time{}, nil
	}

	start, end, nextStart, err := occurrence(m, now)
	if err != nil {
		if m.Status == statusActive {
			closeWindow(m, statusScheduled, now)
			return true, time.Time{}, err
		}
		return false, time.Time{}, err
	}

	if !start.IsZero() {
		if m.Status == statusActive && m.StartedAt != nil && !m.StartedAt.Before(start) {
			return false, end, nil
		}
		// Finished by hand during this occurrence: wait for the next one.
		if m.Status == statusFinished && m.EndedAt != nil && !m.EndedAt.Before(start) {
			return false, end, nil
		}
		m.Status = statusActive
		m.StartedAt = &now
		m.EndedAt = nil
		return true, end, nil
	}

	idle := statusScheduled
	if nextStart.IsZero() {
		idle = statusFinished
	}
	switch {
	case m.Status == statusActive:
		closeWindow(m, idle, now)
		return true, nextStart, nil
	case m.Status == statusScheduled && idle == statusFinished:
		m.Status = statusFinished
		return true, time.Time{}, nil
	}
	return false, nextStart, nil
}

func closeWindow(m *domain.Maintenance, status string, now time.Time) {
	m.Status = status
	m.EndedAt = &now
}

// occurrence returns the occurrence of a recurring window that contains now
// (zero start if none) and the start of the following one (zero if none).
// The effective dates bound when an occurrence may start, not when it ends.
func occurrence(m *domain.Maintenance, now time.Time) (start, end, next time.Time, err error) {
	if m.CronExpr == nil || m.WindowMinutes == nil || *m.WindowMinutes <= 0 {
		return start, end, next, errors.New("cron_expr and a positive window_minutes are required")
	}
	sched, err := cron.ParseStandard(*m.CronExpr)
	if err != nil {
		return start, end, next, fmt.Errorf("invalid cron_expr %q: %w", *m.CronExpr, err)
	}
	if every, ok := sched.(cron.ConstantDelaySchedule); ok {
		sched = anchoredSchedule{anchor: m.CreatedAt, every: every.Delay}
	}
	loc := time.UTC
	if m.Timezone != nil && *m.Timezone != "" {
		if loc, err = time.LoadLocation(*m.Timezone); err != nil {
			return start, end, next, fmt.Errorf("invalid timezone %q: %w", *m.Timezone, err)
		}
	}
	now = now.In(loc)
	window := time.Duration(*m.WindowMinutes) * time.Minute

	// firstAfter returns the first allowed start strictly after t.
	firstAfter := func(t time.Time) time.Time {
		if m.EffectiveFrom != nil && m.EffectiveFrom.After(t) {
			t = m.EffectiveFrom.In(loc).Add(-time.Nanosecond)
		}
		s := sched.Next(t)
		if m.EffectiveUntil != nil && s.After(*m.EffectiveUntil) {
			return time.Time{}
		}
		return s
	}

	if s := firstAfter(now.Add(-window)); !s.IsZero() && !s.After(now) {
		start, end = s, s.Add(window)
	}
	return start, end, firstAfter(now), nil
}

// anchoredSchedule gives "@every" expressions fixed start times. cron computes
// them relative to the time it is asked about, which has no current occurrence.
type anchoredSchedule struct {
	anchor time.Time
	every  time.Duration
}

func (a anchoredSchedule) Next(t time.Time) time.Time {
	n := max(t.Sub(a.anchor)/a.every+1, 1)
	return a.anchor.Add(n * a.every).In(t.Location())
}
