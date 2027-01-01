package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/internal/worker"
)

// dailyJob is one task that runs at startup, then once a day.
type dailyJob struct {
	name string
	run  func(context.Context) error
}

// dailyJobs lists the daily tasks. They are the same in both runtime modes and
// run in this process: nothing goes through Redis.
//
// The order matters, they run one after the other. The expiry check is last
// because it asks the network about every HTTP monitor and can be long.
func dailyJobs(app *App, enrichment *service.EnrichmentService) []dailyJob {
	var jobs []dailyJob
	if app.ReportService != nil {
		h := worker.NewReportTaskHandler(app.ReportService)
		jobs = append(jobs, dailyJob{worker.TypeReportCheck, func(ctx context.Context) error { return h.ProcessTask(ctx, nil) }})
	}
	if app.NotificationFeedRepo != nil {
		h := worker.NewNotificationRetentionHandler(app.NotificationFeedRepo, app.Cfg.NotificationRetentionDays)
		jobs = append(jobs, dailyJob{worker.TypeNotificationRetention, func(ctx context.Context) error { return h.ProcessTask(ctx, nil) }})
	}
	if app.HostEventRepo != nil {
		h := worker.NewHostEventsRetentionHandler(app.HostEventRepo, app.Cfg.HostEventsRetentionDays)
		jobs = append(jobs, dailyJob{worker.TypeHostEventsRetention, func(ctx context.Context) error { return h.ProcessTask(ctx, nil) }})
	}
	if app.HostMetricsService != nil {
		h := worker.NewHostMetricsRetentionHandler(app.HostMetricsService)
		jobs = append(jobs, dailyJob{worker.TypeHostMetricsRetention, func(ctx context.Context) error { return h.ProcessTask(ctx, nil) }})
	}
	expiry := worker.NewExpiryTaskHandler(app.ResourceRepo, app.NotificationChannelRepo, enrichment,
		service.NewExpiryNotificationService(app.ExpiryNotificationLogRepo, app.NotificationChannelRepo,
			service.ParseGlobalThresholds(app.Cfg.ExpiryAlertThresholds)))
	return append(jobs, dailyJob{worker.TypeExpiryCheck, func(ctx context.Context) error { return expiry.ProcessTask(ctx, nil) }})
}

// startDailyJobs runs the jobs now, then at every interval, until ctx ends. The
// run at startup catches up what was missed while the server was stopped. It
// does not block.
func startDailyJobs(ctx context.Context, jobs []dailyJob, every time.Duration) {
	go func() {
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			for _, job := range jobs {
				if err := runDailyJob(ctx, job); err != nil {
					slog.Error("daily job failed", "job", job.name, "error", err)
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	slog.Info("daily jobs started", "count", len(jobs), "interval", every.String())
}

// runDailyJob turns a panic into an error: one broken job must not stop the
// server or the jobs after it.
func runDailyJob(ctx context.Context, job dailyJob) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	return job.run(ctx)
}
