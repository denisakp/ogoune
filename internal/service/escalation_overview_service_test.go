package service_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/internaltest"
	"github.com/denisakp/ogoune/internal/repository/store"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/crypto"
)

func TestEscalationOverview(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", strings.Repeat("0123456789abcdef", 4))
	crypto.SetGlobalProvider(&crypto.EnvKeyProvider{})
	internaltest.ForEachDialect(t, func(t *testing.T, fx *internaltest.DialectFixture) {
		ctx := context.Background()
		resources := store.NewResourceRepositorySQLC(fx.Runtime)
		components := store.NewComponentRepositorySQLC(fx.Runtime)
		tags := store.NewTagsRepositorySQLC(fx.Runtime)
		channels := store.NewNotificationChannelRepositorySQLC(fx.Runtime)
		policies := store.NewEscalationRepositorySQLC(fx.Runtime)
		runs := store.NewEscalationRunRepositorySQLC(fx.Runtime)
		svc := service.NewEscalationOverviewService(service.EscalationOverviewRepositories{
			Policies: policies, Resources: resources, Components: components, Tags: tags, Channels: channels, Runs: runs})

		empty, err := svc.Overview(ctx)
		require.NoError(t, err)
		assert.Empty(t, empty.Policies)
		assert.Nil(t, empty.AvgAckSeconds)

		pay, err := components.Create(ctx, &domain.Component{Name: "Payments"})
		require.NoError(t, err)
		critical, unused := &domain.Tags{Name: "critical"}, &domain.Tags{Name: "unused"}
		require.NoError(t, tags.Create(ctx, critical))
		require.NoError(t, tags.Create(ctx, unused))
		for i := range 5 {
			m := &domain.Resource{Name: fmt.Sprintf("m%d", i), Type: domain.ResourceHTTP, Target: fmt.Sprintf("https://m%d.invalid", i),
				Interval: 60, Timeout: 10, IsActive: i != 4, Status: domain.StatusUp}
			if i < 3 || i == 4 { // three active and one paused in the component
				m.ComponentID = &pay.ID
			}
			if i >= 2 { // the third one matches both policies
				m.Tags = []*domain.Tags{critical}
			}
			_, err := resources.Create(ctx, m)
			require.NoError(t, err)
		}
		channel := func(name string) string {
			ch := &domain.NotificationChannel{Name: name, Type: domain.NotificationChannelTypeWebhook, Config: []byte(`{"url":"https://x.invalid"}`)}
			require.NoError(t, channels.Create(ctx, ch))
			return ch.ID
		}
		good, off := channel("good"), channel("off")
		const disable = "UPDATE notification_channels SET disabled_at = CURRENT_TIMESTAMP, disabled_reason = 'erasure' WHERE name = 'off'"
		if db := fx.Runtime.SQLiteDB(); db != nil {
			_, err = db.ExecContext(ctx, disable)
		} else {
			_, err = fx.Runtime.PgxPool().Exec(ctx, disable)
		}
		require.NoError(t, err)

		policy := func(prio int, active bool, scope domain.EscalationScope, steps ...[]string) string {
			p := &domain.EscalationPolicy{Name: fmt.Sprintf("p%d", prio), Priority: prio, IsActive: active, Scope: scope}
			for i, ids := range steps {
				p.Steps = append(p.Steps, domain.EscalationStep{StepOrder: i + 1, DelayMinutes: 5, ChannelIDs: ids})
			}
			require.NoError(t, policies.Create(ctx, p))
			return p.ID
		}
		component := domain.EscalationScope{Kind: domain.EscalationScopeComponent, Value: pay.ID}
		tag := func(v string) domain.EscalationScope {
			return domain.EscalationScope{Kind: domain.EscalationScopeTag, Value: v}
		}
		want := []domain.EscalationPolicyOverview{
			{PolicyID: policy(1, false, component, []string{good}), ScopeLabel: "Payments"},
			{PolicyID: policy(2, true, component, []string{good, off}, []string{off, "deleted"}), ScopeLabel: "Payments", CoveredMonitors: 3,
				Problems: []domain.EscalationProblem{{Kind: domain.EscalationProblemStepUnreachable, Step: 2}}},
			{PolicyID: policy(3, true, tag("critical"), []string{good}), ScopeLabel: "critical", CoveredMonitors: 1},
			{PolicyID: policy(4, true, tag(critical.ID), []string{good}), ScopeLabel: "critical",
				Problems: []domain.EscalationProblem{{Kind: domain.EscalationProblemNoMonitor}}}, // all taken above
			{PolicyID: policy(5, true, tag(unused.ID), []string{good}), ScopeLabel: "unused",
				Problems: []domain.EscalationProblem{{Kind: domain.EscalationProblemNoMonitor}}},
			{PolicyID: policy(6, true, tag("gone"), []string{good}), ScopeLabel: "gone",
				Problems: []domain.EscalationProblem{{Kind: domain.EscalationProblemScopeMissing}}},
		}
		got, err := svc.Overview(ctx)
		require.NoError(t, err)
		assert.Equal(t, want, got.Policies)
		assert.Equal(t, 4, got.CoveredMonitors, "each monitor once")

		// The engine picks the same policy.
		match := service.NewEscalationService(policies, resources)
		all, err := resources.FindActive(ctx, 100, 0)
		require.NoError(t, err)
		picked := map[string]int{}
		for _, m := range all {
			p, err := match.MatchForResource(ctx, m.ID)
			require.NoError(t, err)
			if p != nil {
				picked[p.ID]++
			}
		}
		assert.Equal(t, map[string]int{want[1].PolicyID: 3, want[2].PolicyID: 1}, picked)
	})
}
