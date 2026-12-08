package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository/fake"
)

type locRig struct {
	svc  *LocationService
	locs *fake.LocationFake
	res  *domain.Resource
}

func newLocRig(t *testing.T, rtype domain.ResourceType) *locRig {
	t.Helper()
	locs := fake.NewLocationFake()
	resources := fake.NewResourceFake()
	r, err := resources.Create(context.Background(), &domain.Resource{Name: "m", Type: rtype, Target: "x", Timeout: 5})
	require.NoError(t, err)
	return &locRig{svc: NewLocationService(locs, resources), locs: locs, res: r}
}

// connect makes a location look like it has run its probe once.
func (r *locRig) connect(t *testing.T, name string, caps ...string) *domain.Location {
	t.Helper()
	l, _, err := r.svc.Create(context.Background(), name)
	require.NoError(t, err)
	require.NoError(t, r.locs.TouchSeen(context.Background(), l.ID, time.Now(), caps))
	got, _ := r.svc.Get(context.Background(), l.ID)
	return got
}

func issues(err error) []LocationFieldIssue {
	var ae *AssignmentError
	if errors.As(err, &ae) {
		return ae.Issues
	}
	return nil
}

func TestSetResourceLocations_Validation(t *testing.T) {
	ctx := context.Background()
	rig := newLocRig(t, domain.ResourceHTTP)
	a := rig.connect(t, "a", "http")
	b := rig.connect(t, "b", "http")
	never, _, _ := rig.svc.Create(ctx, "never")
	dns := rig.connect(t, "dnsonly", "dns")
	two := func(v int) *int { return &v }

	cases := []struct {
		name string
		as   []domain.ResourceLocation
		req  *int
		bad  bool
	}{
		{"main plus two, majority", []domain.ResourceLocation{{LocationID: "main"}, {LocationID: a.ID}, {LocationID: b.ID}}, nil, false},
		{"2 of 3", []domain.ResourceLocation{{LocationID: "main"}, {LocationID: a.ID}, {LocationID: b.ID}}, two(2), false},
		{"required above M", []domain.ResourceLocation{{LocationID: "main"}, {LocationID: a.ID}}, two(3), true},
		{"required zero", []domain.ResourceLocation{{LocationID: "main"}, {LocationID: a.ID}}, two(0), true},
		{"empty", nil, nil, true},
		{"duplicate", []domain.ResourceLocation{{LocationID: a.ID}, {LocationID: a.ID}}, nil, true},
		{"never connected refused", []domain.ResourceLocation{{LocationID: never.ID}}, nil, true},
		{"cannot run type", []domain.ResourceLocation{{LocationID: dns.ID}}, nil, true},
		{"unknown", []domain.ResourceLocation{{LocationID: "nope"}}, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := rig.svc.SetResourceLocations(ctx, rig.res.ID, c.as, c.req)
			if c.bad {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrValidationFailed)
				assert.NotEmpty(t, issues(err))
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSetResourceLocations_MainOnlyStoresNothing(t *testing.T) {
	ctx := context.Background()
	rig := newLocRig(t, domain.ResourceHTTP)
	a := rig.connect(t, "a", "http")
	require.NoError(t, rig.svc.SetResourceLocations(ctx, rig.res.ID, []domain.ResourceLocation{{LocationID: "main"}, {LocationID: a.ID}}, nil))
	require.NoError(t, rig.svc.SetResourceLocations(ctx, rig.res.ID, []domain.ResourceLocation{{LocationID: "main"}}, nil))
	as, _ := rig.locs.ListAssignments(ctx, rig.res.ID)
	assert.Empty(t, as, "back to main only must equal the pre-feature state")
}

func TestSetResourceLocations_HeartbeatRefused(t *testing.T) {
	rig := newLocRig(t, domain.ResourceHeartbeat)
	a := rig.connect(t, "a", "http")
	assert.Error(t, rig.svc.SetResourceLocations(context.Background(), rig.res.ID, []domain.ResourceLocation{{LocationID: a.ID}}, nil))
}

func TestDelete_AdjustsMonitors(t *testing.T) {
	ctx := context.Background()
	rig := newLocRig(t, domain.ResourceHTTP)
	a := rig.connect(t, "a", "http")
	b := rig.connect(t, "b", "http")
	three := 3
	require.NoError(t, rig.svc.SetResourceLocations(ctx, rig.res.ID, []domain.ResourceLocation{{LocationID: "main"}, {LocationID: a.ID}, {LocationID: b.ID}}, &three))

	adjusted, err := rig.svc.Delete(ctx, a.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{rig.res.ID}, adjusted)
	got, err := rig.svc.GetResourceLocations(ctx, rig.res.ID)
	require.NoError(t, err)
	assert.Len(t, got.Assignments, 2)
	assert.Equal(t, 2, got.Required, "required lowered to the remaining count")

	// Removing the last probe leaves the monitor on the main instance.
	_, err = rig.svc.Delete(ctx, b.ID)
	require.NoError(t, err)
	got, _ = rig.svc.GetResourceLocations(ctx, rig.res.ID)
	require.Len(t, got.Assignments, 1)
	assert.Equal(t, "main", got.Assignments[0].LocationID)
}

func TestCredentialShownOnceAndRotated(t *testing.T) {
	ctx := context.Background()
	rig := newLocRig(t, domain.ResourceHTTP)
	l, raw, err := rig.svc.Create(ctx, "x")
	require.NoError(t, err)
	assert.NotEqual(t, raw, l.CredentialHash, "only the hash is stored")
	got, err := rig.svc.Authenticate(ctx, raw)
	require.NoError(t, err)
	assert.Equal(t, l.ID, got.ID)
	_, raw2, err := rig.svc.RotateCredential(ctx, l.ID)
	require.NoError(t, err)
	_, err = rig.svc.Authenticate(ctx, raw)
	assert.ErrorIs(t, err, ErrLocationCredentialInvalid)
	_, err = rig.svc.Authenticate(ctx, raw2)
	assert.NoError(t, err)
	_, _, err = rig.svc.Create(ctx, "x")
	assert.ErrorIs(t, err, ErrLocationNameTaken)
	_, _, err = rig.svc.Create(ctx, "main")
	assert.ErrorIs(t, err, ErrValidationFailed)
}

func TestSingleLocationMonitorWritesNothing(t *testing.T) {
	ctx := context.Background()
	rig := newLocRig(t, domain.ResourceHTTP)
	as, _ := rig.locs.ListAssignments(ctx, rig.res.ID)
	assert.Empty(t, as)
	got, err := rig.svc.GetResourceLocations(ctx, rig.res.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, got.Required)
	assert.False(t, got.Explicit)
}
