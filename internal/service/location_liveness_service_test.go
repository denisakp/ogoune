package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
)

type captureFeed struct{ got []domain.EmittedNotification }

func (c *captureFeed) Emit(_ context.Context, n domain.EmittedNotification) error {
	c.got = append(c.got, n)
	return nil
}

func TestLocationLiveness_OfflineOnceThenRecovery(t *testing.T) {
	ctx := context.Background()
	rig := newLocRig(t, domain.ResourceHTTP)
	l := rig.connect(t, "eu", "http")
	require.NoError(t, rig.locs.TouchSeen(ctx, l.ID, time.Now(), []string{"http"}))

	feed := &captureFeed{}
	live := NewLocationLivenessService(rig.locs, fake.NewResourceFake(), feed)
	now := time.Now()
	live.SetNow(func() time.Time { return now })

	require.NoError(t, live.Detect(ctx))
	assert.Empty(t, feed.got, "fresh location is silent")

	now = now.Add(5 * time.Minute)
	require.NoError(t, live.Detect(ctx))
	require.NoError(t, live.Detect(ctx))
	require.Len(t, feed.got, 1, "one alert per offline episode")
	assert.Equal(t, domain.NotificationCategoryLocation, feed.got[0].Category)
	assert.Equal(t, domain.NotificationSeverityError, feed.got[0].Severity)

	require.NoError(t, rig.locs.TouchSeen(ctx, l.ID, now, []string{"http"}))
	require.NoError(t, live.Detect(ctx))
	require.Len(t, feed.got, 2)
	assert.Equal(t, domain.NotificationSeveritySuccess, feed.got[1].Severity)
}

// With external delivery on but no SMTP channel, the feed is still written and
// nothing fails: delivery is best-effort and never blocks a scan.
func TestLocationLiveness_ExternalDeliveryWithoutSMTPChannel(t *testing.T) {
	ctx := context.Background()
	rig := newLocRig(t, domain.ResourceHTTP)
	l := rig.connect(t, "eu", "http")
	require.NoError(t, rig.locs.TouchSeen(ctx, l.ID, time.Now(), []string{"http"}))

	feed := &captureFeed{}
	live := NewLocationLivenessService(rig.locs, fake.NewResourceFake(), feed).
		WithExternalDelivery(fake.NewNotificationChannelFake(), true)
	now := time.Now().Add(10 * time.Minute)
	live.SetNow(func() time.Time { return now })

	require.NoError(t, live.Detect(ctx))
	require.Len(t, feed.got, 1)
}
