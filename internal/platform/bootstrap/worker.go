package bootstrap

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"time"

	"github.com/denisakp/ogoune/internal/correlation"
	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/escalation"
	"github.com/denisakp/ogoune/internal/maintenance"
	"github.com/denisakp/ogoune/internal/monitoring"
	"github.com/denisakp/ogoune/internal/scheduler"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/internal/worker"
	"github.com/hibiken/asynq"
)

// InitWorker starts the scheduler runtime, dispatchers, heartbeat detector, and Asynq processor.
func InitWorker(app *App) {
	enrichmentService := service.NewEnrichmentService(30 * time.Second)
	app.ComponentService = service.NewComponentService(app.ComponentRepo, app.ResourceRepo, app.NotificationChannelRepo)
	pendingRetryService := service.NewPendingNotificationRetryService(
		app.NotificationRepo,
		app.IncidentRepo,
		app.NotificationChannelRepo,
		app.ComponentRepo,
		"",
		24*time.Hour,
	).WithPublicBaseURL(app.Cfg.AppBaseURL).WithEscalationRuns(app.EscalationRunRepo)

	if err := app.RuntimeScheduler.Start(context.Background(), NewResourceRepositoryAdapter(app.ResourceRepo)); err != nil {
		slog.Error("failed to start scheduler runtime", "error", err)
		os.Exit(1)
	}

	// Before anything that opens or closes incidents is built: the heartbeat
	// detector below and the workers of both modes share it.
	incidents := newMonitoringIncidentService(app)
	startEscalationEngine(app, incidents)
	app.DetectorIncidentSvc = incidents

	if app.SchedulerCfg.Mode == scheduler.ModeTimingWheel {
		initTimingWheelWorker(app, enrichmentService)
	} else {
		bootstrapAsynqScheduling(app)
	}

	runStartupPendingNotificationRetry(context.Background(), pendingRetryService)

	heartbeatDetector := service.NewHeartbeatDetectorService(app.ResourceRepo, app.MaintenanceRepo, app.DetectorIncidentSvc).
		WithComponents(app.ComponentService)
	if err := startHeartbeatDetector(context.Background(), heartbeatDetector, 60*time.Second); err != nil {
		slog.Error("failed to start heartbeat detector", "error", err)
		os.Exit(1)
	}
	slog.Info("heartbeat detector started", "interval", "60s")

	// Agent-down alerting (spec 083). Recurring scan, in every mode; guarded by config.
	if app.Cfg.AgentDownAlertsEnabled {
		liveness := service.NewHostLivenessService(
			app.HostRepo, app.HostAlertStateRepo, app.NotificationFeedService,
			app.NotificationChannelRepo, app.Cfg.HostFreshnessThreshold, app.Cfg.AgentDownExternalDelivery,
		)
		if err := liveness.Start(context.Background(), app.Cfg.AgentDownScanInterval); err != nil {
			slog.Error("failed to start host liveness scanner", "error", err)
			os.Exit(1)
		}
		slog.Info("host liveness scanner started", "interval", app.Cfg.AgentDownScanInterval.String(),
			"external_delivery", app.Cfg.AgentDownExternalDelivery)
	}

	// Probe location liveness (spec 099). Cheap scan; no-op without locations.
	if app.NotificationFeedService != nil {
		locLiveness := service.NewLocationLivenessService(app.LocationRepo, app.ResourceRepo, app.NotificationFeedService).
			WithExternalDelivery(app.NotificationChannelRepo, app.Cfg.AgentDownExternalDelivery)
		if err := locLiveness.Start(context.Background(), 30*time.Second); err != nil {
			slog.Error("failed to start location liveness scanner", "error", err)
		}
	}

	// Unread-notification escalation (spec 083 US2). Runs in every mode; guarded by config.
	if app.Cfg.NotificationEscalationEnabled {
		esc := service.NewNotificationEscalationService(
			app.NotificationFeedRepo, app.NotificationEscalationStateRepo,
			app.NotificationChannelRepo, app.Cfg.NotificationEscalationUnreadAge,
		)
		if err := esc.Start(context.Background(), app.Cfg.NotificationEscalationScanInterval); err != nil {
			slog.Error("failed to start notification escalation scanner", "error", err)
			os.Exit(1)
		}
		slog.Info("notification escalation scanner started",
			"interval", app.Cfg.NotificationEscalationScanInterval.String(),
			"unread_age", app.Cfg.NotificationEscalationUnreadAge.String())
	}

	if app.SchedulerCfg.Mode == scheduler.ModeAsynq {
		initAsynqProcessor(app, enrichmentService)
	} else {
		slog.Info("skipping Asynq worker initialization (TimingWheel mode)")
	}
}

// newMonitoringIncidentService builds the incident lifecycle service. There is
// one per process, whatever the runtime mode, so both modes alert alike.
// app.AsynqClient is nil in TimingWheel mode.
func newMonitoringIncidentService(app *App) *monitoring.IncidentService {
	svc := monitoring.NewIncidentService(
		app.IncidentRepo,
		app.IncidentEventStepRepo,
		app.NotificationRepo,
		app.NotificationChannelRepo,
		app.IncidentDiagnosticsRepo,
		app.AsynqClient,
	).
		WithCorrelator(correlation.New(app.HostEventRepo, app.HostRepo)). // causal narrative on down alerts (spec 091)
		WithHosts(app.HostRepo).                                          // freeze the host declaration at creation (spec 093)
		WithPublicBaseURL(app.Cfg.AppBaseURL)                             // PagerDuty links back to the incident (spec 096)
	if app.IncidentUpdateService != nil {
		svc.SetUpdateSeeder(app.IncidentUpdateService)
	}
	if app.NotificationFeedService != nil {
		svc.SetNotificationEmitter(app.NotificationFeedService)
	}
	return svc
}

// startEscalationEngine runs the escalation policies (spec 101), the same way in
// both modes: the database is its only queue.
func startEscalationEngine(app *App, incidents *monitoring.IncidentService) {
	engine, err := escalation.New(escalation.Deps{
		Runs: app.EscalationRunRepo, Acks: app.AcknowledgementRepo, Policies: app.EscalationRepo,
		Resources: app.ResourceRepo, Incidents: app.IncidentRepo, EventSteps: app.IncidentEventStepRepo,
		Channels: app.NotificationChannelRepo, Maintenances: app.MaintenanceRepo, Sender: incidents,
	})
	if err != nil {
		slog.Error("failed to build the escalation engine", "error", err)
		os.Exit(1)
	}
	incidents.WithEscalation(engine)
	app.EscalationEngine = engine
	engine.Start(escalation.ScanInterval)
}

// initTimingWheelWorker sets up the in-process dispatcher and daily expiry check for TimingWheel mode.
func initTimingWheelWorker(app *App, enrichmentService *service.EnrichmentService) {
	slog.Info("TimingWheel scheduler started")

	activeResources, err := app.ResourceRepo.FindActive(context.Background(), 10000, 0)
	if err == nil {
		slog.Info("TimingWheel loaded active resources", "count", len(activeResources))
	}

	tw, ok := app.RuntimeScheduler.(*scheduler.TimingWheelScheduler)
	if !ok {
		return
	}

	strategies := BuildStrategies(app.MetricsRecorder)
	executor := domain.NewCheckExecutor(strategies, app.MetricsRecorder)

	monitoringHandler := worker.NewMonitoringTaskHandler(app.ResourceRepo, app.MonitoringActivityRepo, app.MaintenanceRepo, app.IncidentDiagnosticsRepo, executor, app.DetectorIncidentSvc, app.ComponentService, app.ConfirmationScheduler).
		WithResourceHealth(app.ResourceHealthRepo).
		WithRounds(newRoundRunner(app, executor))

	startTimingWheelDispatcher(tw, monitoringHandler, app.SchedulerCfg.TimingWheel.MaxWorkers)
	startTimingWheelExpiryCheck(app, enrichmentService)
	startTimingWheelNotificationRetention(app)
	startTimingWheelReportCheck(app)
	startTimingWheelHostMetricsRetention(app)
	startTimingWheelHostEventsRetention(app)
}

// startTimingWheelHostEventsRetention runs the daily kernel event purge
// in-process: once at startup, then daily. Deletion only, never decimation.
func startTimingWheelHostEventsRetention(app *App) {
	if app.HostEventRepo == nil {
		return
	}
	handler := worker.NewHostEventsRetentionHandler(app.HostEventRepo, app.Cfg.HostEventsRetentionDays)
	_ = handler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeHostEventsRetention, nil)) // startup catch-up
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := handler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeHostEventsRetention, nil)); err != nil {
				slog.Error("TimingWheel host:events:retention failed", "error", err)
			}
		}
	}()
	slog.Info("TimingWheel daily host events retention scheduled")
}

// startTimingWheelHostMetricsRetention runs the daily host-metrics retention
// (decimate + purge) in-process: once at startup, then daily.
func startTimingWheelHostMetricsRetention(app *App) {
	if app.HostMetricsService == nil {
		return
	}
	handler := worker.NewHostMetricsRetentionHandler(app.HostMetricsService)
	_ = handler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeHostMetricsRetention, nil)) // startup catch-up
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := handler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeHostMetricsRetention, nil)); err != nil {
				slog.Error("TimingWheel host:metrics:retention failed", "error", err)
			}
		}
	}()
	slog.Info("TimingWheel daily host metrics retention scheduled")
}

// startTimingWheelReportCheck runs the monthly report catch-up scan in-process
// once at startup (self-heals a missed month on restart) then daily.
func startTimingWheelReportCheck(app *App) {
	if app.ReportService == nil {
		return
	}
	handler := worker.NewReportTaskHandler(app.ReportService)
	_ = handler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeReportCheck, nil)) // startup catch-up
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			_ = handler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeReportCheck, nil))
		}
	}()
	slog.Info("TimingWheel daily report check scheduled")
}

// startTimingWheelNotificationRetention runs the daily feed-retention prune in-process.
func startTimingWheelNotificationRetention(app *App) {
	if app.NotificationFeedRepo == nil {
		return
	}
	handler := worker.NewNotificationRetentionHandler(app.NotificationFeedRepo, app.Cfg.NotificationRetentionDays)
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := handler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeNotificationRetention, nil)); err != nil {
				slog.Error("TimingWheel notification:retention failed", "error", err)
			}
		}
	}()
	slog.Info("TimingWheel daily notification retention scheduled", "retention_days", app.Cfg.NotificationRetentionDays)
}

func startTimingWheelDispatcher(tw *scheduler.TimingWheelScheduler, handler *worker.MonitoringTaskHandler, maxWorkers int) {
	workers := maxWorkers
	if workers <= 0 {
		workers = 1
	}

	for i := 0; i < workers; i++ {
		go func() {
			for job := range tw.CheckJobs() {
				if job == nil || job.ResourceID == "" {
					continue
				}
				processTimingWheelJob(job, handler)
			}
		}()
	}

	slog.Info("TimingWheel check dispatcher started", "workers", workers)
}

func processTimingWheelJob(job *scheduler.CheckJob, handler *worker.MonitoringTaskHandler) {
	payload, err := json.Marshal(map[string]string{"resource_id": job.ResourceID})
	if err != nil {
		slog.Error("failed to marshal timingwheel payload", "resource_id", job.ResourceID, "error", err)
		return
	}

	task := asynq.NewTask("monitoring:check", payload)
	if err := handler.ProcessTask(context.Background(), task); err != nil {
		slog.Error("TimingWheel check failed", "resource_id", job.ResourceID, "error", err)
	}
}

func startTimingWheelExpiryCheck(app *App, enrichmentService *service.EnrichmentService) {
	twExpiryNotificationLogRepo := app.ExpiryNotificationLogRepo
	twExpiryService := service.NewExpiryNotificationService(
		twExpiryNotificationLogRepo,
		app.NotificationChannelRepo,
		service.ParseGlobalThresholds(app.Cfg.ExpiryAlertThresholds),
	)
	twExpiryHandler := worker.NewExpiryTaskHandler(app.ResourceRepo, app.NotificationChannelRepo, enrichmentService, twExpiryService)
	go func() {
		runExpiry := func() {
			if err := twExpiryHandler.ProcessTask(context.Background(), asynq.NewTask(worker.TypeExpiryCheck, nil)); err != nil {
				slog.Error("TimingWheel expiry:check failed", "error", err)
			}
		}
		// Startup catch-up so freshly-renewed certificates are refreshed without
		// waiting up to 24h for the first tick.
		runExpiry()
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			runExpiry()
		}
	}()
	slog.Info("TimingWheel daily expiry check scheduled")
}

// bootstrapAsynqScheduling schedules all active resources via the Asynq adapter at startup.
func bootstrapAsynqScheduling(app *App) {
	slog.Info("bootstrapping: scheduling active resources with Asynq")

	bootstrapCtx := context.Background()
	activeResources, err := app.ResourceRepo.FindActive(bootstrapCtx, 10000, 0)
	if err != nil {
		slog.Error("failed to fetch active resources during bootstrap", "error", err)
		os.Exit(1)
	}

	slog.Info("found active resources to schedule", "count", len(activeResources))

	successCount := 0
	failureCount := 0

	for _, resource := range activeResources {
		slog.Debug("scheduling resource", "name", resource.Name, "resource_id", resource.ID)

		if err := app.SchedulerAdapter.Schedule(bootstrapCtx, resource); err != nil {
			slog.Error("failed to schedule resource", "resource_id", resource.ID, "error", err)
			failureCount++
		} else {
			slog.Debug("successfully scheduled resource", "resource_id", resource.ID)
			successCount++
		}
	}

	slog.Info("bootstrap completed",
		"total", len(activeResources),
		"success", successCount,
		"failed", failureCount,
	)

	if failureCount > 0 {
		slog.Warn("some resources failed to schedule", "failed", failureCount)
	}
}

// initAsynqProcessor creates and starts the Asynq worker processor with all task handlers.
func initAsynqProcessor(app *App, enrichmentService *service.EnrichmentService) {
	slog.Info("initializing background worker for Asynq")

	strategies := BuildStrategies(app.MetricsRecorder)
	executor := domain.NewCheckExecutor(strategies, app.MetricsRecorder)

	monitoringHandler := worker.NewMonitoringTaskHandler(app.ResourceRepo, app.MonitoringActivityRepo, app.MaintenanceRepo, app.IncidentDiagnosticsRepo, executor, app.DetectorIncidentSvc, app.ComponentService, app.ConfirmationScheduler).
		WithResourceHealth(app.ResourceHealthRepo).
		WithRounds(newRoundRunner(app, executor))
	maintenanceTaskHandler := maintenance.NewTaskHandler(app.MaintenanceRepo, &maintenance.AsynqClientAdapter{Client: app.AsynqClient})

	expiryNotificationLogRepo := app.ExpiryNotificationLogRepo
	expiryService := service.NewExpiryNotificationService(
		expiryNotificationLogRepo,
		app.NotificationChannelRepo,
		service.ParseGlobalThresholds(app.Cfg.ExpiryAlertThresholds),
	)
	expiryTaskHandler := worker.NewExpiryTaskHandler(app.ResourceRepo, app.NotificationChannelRepo, enrichmentService, expiryService)

	if _, err := app.AsynqScheduler.Register("@daily", asynq.NewTask(worker.TypeExpiryCheck, nil)); err != nil {
		slog.Error("failed to register expiry:check scheduler", "error", err)
	}

	var retentionHandler *worker.NotificationRetentionHandler
	if app.NotificationFeedRepo != nil {
		retentionHandler = worker.NewNotificationRetentionHandler(app.NotificationFeedRepo, app.Cfg.NotificationRetentionDays)
		if _, err := app.AsynqScheduler.Register("@daily", asynq.NewTask(worker.TypeNotificationRetention, nil)); err != nil {
			slog.Error("failed to register notification:retention scheduler", "error", err)
		}
	}

	// Monthly report catch-up scan — daily tick, idempotent per period.
	var reportHandler *worker.ReportTaskHandler
	if app.ReportService != nil {
		reportHandler = worker.NewReportTaskHandler(app.ReportService)
		if _, err := app.AsynqScheduler.Register("@daily", asynq.NewTask(worker.TypeReportCheck, nil)); err != nil {
			slog.Error("failed to register report:check scheduler", "error", err)
		}
	}

	// Host metrics retention — daily decimate + purge.
	var hostMetricsRetentionHandler *worker.HostMetricsRetentionHandler
	if app.HostMetricsService != nil {
		hostMetricsRetentionHandler = worker.NewHostMetricsRetentionHandler(app.HostMetricsService)
		if _, err := app.AsynqScheduler.Register("@daily", asynq.NewTask(worker.TypeHostMetricsRetention, nil)); err != nil {
			slog.Error("failed to register host:metrics:retention scheduler", "error", err)
		}
	}

	app.Processor = worker.NewProcessor(app.RedisOpt, monitoringHandler, maintenanceTaskHandler, expiryTaskHandler, retentionHandler, reportHandler, hostMetricsRetentionHandler, worker.Config{
		Concurrency: app.SchedulerCfg.Asynq.Concurrency,
	})

	go func() {
		slog.Info("starting Asynq worker server")
		if err := app.Processor.Start(context.Background()); err != nil {
			slog.Error("could not run Asynq worker server", "error", err)
			os.Exit(1)
		}
	}()

	slog.Info("waiting for worker to start", "delay", "10s")
	time.Sleep(10 * time.Second)
	slog.Info("background worker started")
}

// newRoundRunner builds the multi-location round runner (spec 099). Wired at
// BOTH monitoring construction sites: a monitor with no remote location takes
// the unchanged single-check path in either runtime.
func newRoundRunner(app *App, executor monitoring.Executor) *monitoring.RoundRunner {
	rr := monitoring.NewRoundRunner(executor, app.LocationRepo)
	if app.LocationService != nil {
		app.LocationService.OnAssignmentChange = rr.Invalidate
	}
	if app.NotificationFeedService != nil {
		live := service.NewLocationLivenessService(app.LocationRepo, app.ResourceRepo, app.NotificationFeedService).
			WithExternalDelivery(app.NotificationChannelRepo, app.Cfg.AgentDownExternalDelivery)
		rr.OnUnsupported = live.OnUnsupported
	}
	app.RoundRunner = rr
	return rr
}
