package bootstrap

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/config"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/internal/worker"
)

func TestStartDailyJobs_RunsNowThenAgain_WhateverTheJobsDo(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ran := make(chan string, 100)
	startDailyJobs(ctx, []dailyJob{
		{"fails", func(context.Context) error { ran <- "fails"; return errors.New("no") }},
		{"panics", func(context.Context) error { ran <- "panics"; panic("boom") }},
		{"works", func(context.Context) error { ran <- "works"; return nil }},
	}, 20*time.Millisecond)

	for _, want := range []string{"fails", "panics", "works", "fails", "panics", "works"} {
		select {
		case got := <-ran:
			require.Equal(t, want, got)
		case <-time.After(5 * time.Second):
			t.Fatalf("%q did not run", want)
		}
	}
}

func TestDailyJobs_ListsEveryTask(t *testing.T) {
	rt := internaltest.SetupSQLite(t).Runtime
	app := &App{
		Cfg:                       &config.Config{},
		ResourceRepo:              store.NewResourceRepositorySQLC(rt),
		NotificationChannelRepo:   store.NewNotificationChannelRepositorySQLC(rt),
		NotificationFeedRepo:      store.NewNotificationFeedRepositorySQLC(rt),
		HostEventRepo:             store.NewHostEventRepositorySQLC(rt),
		ExpiryNotificationLogRepo: store.NewExpiryNotificationLogRepositorySQLC(rt),
		ReportService:             &service.ReportService{},
		HostMetricsService:        &service.HostMetricsService{},
	}
	var names []string
	for _, j := range dailyJobs(app, service.NewEnrichmentService(time.Second)) {
		names = append(names, j.name)
	}
	assert.Equal(t, []string{
		worker.TypeReportCheck, worker.TypeNotificationRetention, worker.TypeHostEventsRetention,
		worker.TypeHostMetricsRetention, worker.TypeExpiryCheck,
	}, names)
}
