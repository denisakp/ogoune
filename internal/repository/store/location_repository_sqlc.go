package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	pgsqlc "github.com/denisakp/ogoune/internal/repository/sqlc/pg"
	sqlitesqlc "github.com/denisakp/ogoune/internal/repository/sqlc/sqlite"
)

// LocationRepositorySQLC implements port.LocationRepository (spec 099).
//
// Both dialects expose structurally identical rows (epoch-millisecond int64,
// 0/1 flags); each is adapted to the neutral locQueries below so the wrapper
// logic is written once.
type LocationRepositorySQLC struct {
	pool *pgxpool.Pool
	db   *sql.DB
	q    locQueries
}

// Neutral row shapes shared by both dialect adapters.
type locRow struct {
	ID, Name, CredentialHash, CredentialPrefix, Capabilities, State string
	IsActive, Alerted, CreatedMs, UpdatedMs                         int64
	LastSeenMs, CapabilitiesMs, OfflineSinceMs                      *int64
}

type locAssignRow struct {
	ResourceID, LocationID           string
	AllowCredentials, UnsupportedAlt int64
}

type locRoundRow struct {
	ID, ResourceID, Outcome string
	StartedMs, Required     int64
	Total                   int64
	ClosedMs                *int64
}

type locResultRow struct {
	RoundID, LocationID, Status, Cause string
	ResponseTimeMs, ReceivedMs, Late   int64
}

type locReqRow struct {
	ID, RoundID, ResourceID, LocationID string
	CreatedMs, ExpiresMs                int64
	ClaimedMs                           *int64
}

type locQueries interface {
	createLocation(ctx context.Context, r locRow) error
	findLocation(ctx context.Context, id string) (locRow, error)
	findActiveByHash(ctx context.Context, hash string) (locRow, error)
	listLocations(ctx context.Context) ([]locRow, error)
	updateLocation(ctx context.Context, id, name string, active, nowMs int64) (int64, error)
	updateCredential(ctx context.Context, id, hash, prefix string, nowMs int64) (int64, error)
	deleteLocation(ctx context.Context, id string) (int64, error)
	touchSeen(ctx context.Context, id string, seenMs int64, caps string) (int64, error)
	updateLiveness(ctx context.Context, id, state string, offlineMs *int64, alerted, nowMs int64) (int64, error)

	listAssignments(ctx context.Context, resourceID string) ([]locAssignRow, error)
	deleteAssignments(ctx context.Context, resourceID string) error
	insertAssignment(ctx context.Context, a locAssignRow) error
	upsertRule(ctx context.Context, resourceID string, required int64) error
	deleteRule(ctx context.Context, resourceID string) error
	getRule(ctx context.Context, resourceID string) (int64, error)
	resourcesForLocation(ctx context.Context, locationID string) ([]string, error)
	deleteLocationAssignments(ctx context.Context, locationID string) error
	countRemote(ctx context.Context, resourceID string) (int64, error)
	markUnsupported(ctx context.Context, resourceID, locationID string) error

	createRound(ctx context.Context, r locRoundRow) error
	closeRound(ctx context.Context, id, outcome string, closedMs int64) (int64, error)
	findRound(ctx context.Context, id string) (locRoundRow, error)
	insertResult(ctx context.Context, r locResultRow) (int64, error)
	listResults(ctx context.Context, roundID string) ([]locResultRow, error)
	latestResults(ctx context.Context, resourceID string) ([]locResultRow, error)
	deleteResultsBefore(ctx context.Context, beforeMs int64) error
	deleteRoundsBefore(ctx context.Context, beforeMs int64) error

	enqueue(ctx context.Context, r locReqRow) error
	listClaimable(ctx context.Context, locationID string, nowMs int64, limit int) ([]locReqRow, error)
	claim(ctx context.Context, id string, claimedMs int64) (int64, error)
	findRequest(ctx context.Context, id string) (locReqRow, error)
	deleteExpiredRequests(ctx context.Context, beforeMs int64) error
}

func NewLocationRepositorySQLC(rt SqlcRuntime) port.LocationRepository {
	r := &LocationRepositorySQLC{}
	if pool := rt.PgxPool(); pool != nil {
		r.pool = pool
		r.q = pgLoc{pgsqlc.New(pool)}
	} else if db := rt.SQLiteDB(); db != nil {
		r.db = db
		r.q = sqliteLoc{sqlitesqlc.New(db)}
	}
	return r
}

func (r *LocationRepositorySQLC) check() error {
	if r.q == nil {
		return fmt.Errorf("location_repository_sqlc: unconfigured runtime")
	}
	return nil
}

// inTx runs fn against a transaction-bound query set.
func (r *LocationRepositorySQLC) inTx(ctx context.Context, fn func(q locQueries) error) error {
	switch {
	case r.pool != nil:
		tx, err := r.pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := fn(pgLoc{pgsqlc.New(r.pool).WithTx(tx)}); err != nil {
			return err
		}
		return tx.Commit(ctx)
	case r.db != nil:
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		if err := fn(sqliteLoc{sqlitesqlc.New(r.db).WithTx(tx)}); err != nil {
			return err
		}
		return tx.Commit()
	default:
		return r.check()
	}
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func msPtr(t *time.Time) *int64 {
	if t == nil {
		return nil
	}
	v := t.UnixMilli()
	return &v
}

func timePtrMs(v *int64) *time.Time {
	if v == nil {
		return nil
	}
	t := time.UnixMilli(*v)
	return &t
}

func splitCaps(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, ",")
}

func joinCaps(c []string) string { return strings.Join(c, ",") }

func locFromRow(r locRow) *domain.Location {
	return &domain.Location{
		Base: domain.Base{
			ID:        r.ID,
			CreatedAt: time.UnixMilli(r.CreatedMs),
			UpdatedAt: time.UnixMilli(r.UpdatedMs),
		},
		Name:             r.Name,
		CredentialHash:   r.CredentialHash,
		CredentialPrefix: r.CredentialPrefix,
		IsActive:         r.IsActive != 0,
		LastSeenAt:       timePtrMs(r.LastSeenMs),
		Capabilities:     splitCaps(r.Capabilities),
		CapabilitiesAt:   timePtrMs(r.CapabilitiesMs),
		State:            r.State,
		OfflineSince:     timePtrMs(r.OfflineSinceMs),
		Alerted:          r.Alerted != 0,
	}
}

func mapLocErr(err error, what string) error {
	if err == nil {
		return nil
	}
	if isNoRows(err) {
		return repository.ErrNotFound
	}
	if isUniqueViolation(err) {
		return repository.ErrDuplicate
	}
	return fmt.Errorf("sqlc: %s: %w", what, err)
}

func isUniqueViolation(err error) bool {
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "unique") || strings.Contains(low, "duplicate") || strings.Contains(low, "23505")
}

func affected(n int64, err error, what string) error {
	if err != nil {
		return mapLocErr(err, what)
	}
	if n == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// ---- Locations ----

func (r *LocationRepositorySQLC) Create(ctx context.Context, l *domain.Location) error {
	if err := r.check(); err != nil {
		return err
	}
	l.EnsureID()
	now := time.Now()
	if l.CreatedAt.IsZero() {
		l.CreatedAt = now
	}
	l.UpdatedAt = now
	if l.State == "" {
		l.State = domain.LocationStateNever
	}
	return mapLocErr(r.q.createLocation(ctx, locRow{
		ID: l.ID, Name: l.Name, CredentialHash: l.CredentialHash, CredentialPrefix: l.CredentialPrefix,
		IsActive: b2i(l.IsActive), Capabilities: joinCaps(l.Capabilities), State: l.State,
		Alerted: b2i(l.Alerted), CreatedMs: l.CreatedAt.UnixMilli(), UpdatedMs: l.UpdatedAt.UnixMilli(),
	}), "create location")
}

func (r *LocationRepositorySQLC) FindByID(ctx context.Context, id string) (*domain.Location, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	row, err := r.q.findLocation(ctx, id)
	if err != nil {
		return nil, mapLocErr(err, "find location")
	}
	return locFromRow(row), nil
}

func (r *LocationRepositorySQLC) FindActiveByCredentialHash(ctx context.Context, hash string) (*domain.Location, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	row, err := r.q.findActiveByHash(ctx, hash)
	if err != nil {
		return nil, mapLocErr(err, "find location by credential")
	}
	return locFromRow(row), nil
}

func (r *LocationRepositorySQLC) List(ctx context.Context) ([]*domain.Location, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.q.listLocations(ctx)
	if err != nil {
		return nil, mapLocErr(err, "list locations")
	}
	out := make([]*domain.Location, 0, len(rows))
	for _, row := range rows {
		out = append(out, locFromRow(row))
	}
	return out, nil
}

func (r *LocationRepositorySQLC) Update(ctx context.Context, l *domain.Location) error {
	if err := r.check(); err != nil {
		return err
	}
	now := time.Now()
	n, err := r.q.updateLocation(ctx, l.ID, l.Name, b2i(l.IsActive), now.UnixMilli())
	if err := affected(n, err, "update location"); err != nil {
		return err
	}
	l.UpdatedAt = now
	return nil
}

func (r *LocationRepositorySQLC) UpdateCredential(ctx context.Context, id, hash, prefix string) error {
	if err := r.check(); err != nil {
		return err
	}
	n, err := r.q.updateCredential(ctx, id, hash, prefix, time.Now().UnixMilli())
	return affected(n, err, "update location credential")
}

func (r *LocationRepositorySQLC) Delete(ctx context.Context, id string) error {
	if err := r.check(); err != nil {
		return err
	}
	n, err := r.q.deleteLocation(ctx, id)
	return affected(n, err, "delete location")
}

func (r *LocationRepositorySQLC) TouchSeen(ctx context.Context, id string, at time.Time, capabilities []string) error {
	if err := r.check(); err != nil {
		return err
	}
	n, err := r.q.touchSeen(ctx, id, at.UnixMilli(), joinCaps(capabilities))
	return affected(n, err, "touch location")
}

func (r *LocationRepositorySQLC) UpdateLiveness(ctx context.Context, id, state string, offlineSince *time.Time, alerted bool) error {
	if err := r.check(); err != nil {
		return err
	}
	n, err := r.q.updateLiveness(ctx, id, state, msPtr(offlineSince), b2i(alerted), time.Now().UnixMilli())
	return affected(n, err, "update location liveness")
}

// ---- Assignments ----

func (r *LocationRepositorySQLC) ListAssignments(ctx context.Context, resourceID string) ([]domain.ResourceLocation, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.q.listAssignments(ctx, resourceID)
	if err != nil {
		return nil, mapLocErr(err, "list assignments")
	}
	out := make([]domain.ResourceLocation, 0, len(rows))
	for _, a := range rows {
		out = append(out, domain.ResourceLocation{
			ResourceID: a.ResourceID, LocationID: a.LocationID,
			AllowCredentials: a.AllowCredentials != 0, UnsupportedAlerted: a.UnsupportedAlt != 0,
		})
	}
	return out, nil
}

func (r *LocationRepositorySQLC) ReplaceAssignments(ctx context.Context, resourceID string, assignments []domain.ResourceLocation, required *int) error {
	if err := r.check(); err != nil {
		return err
	}
	return r.inTx(ctx, func(q locQueries) error {
		if err := q.deleteAssignments(ctx, resourceID); err != nil {
			return mapLocErr(err, "replace assignments")
		}
		for _, a := range assignments {
			if err := q.insertAssignment(ctx, locAssignRow{
				ResourceID: resourceID, LocationID: a.LocationID,
				AllowCredentials: b2i(a.AllowCredentials), UnsupportedAlt: b2i(a.UnsupportedAlerted),
			}); err != nil {
				return mapLocErr(err, "replace assignments")
			}
		}
		if required == nil {
			if err := q.deleteRule(ctx, resourceID); err != nil {
				return mapLocErr(err, "replace assignments")
			}
			return nil
		}
		return mapLocErr(q.upsertRule(ctx, resourceID, int64(*required)), "replace assignments")
	})
}

func (r *LocationRepositorySQLC) GetRequired(ctx context.Context, resourceID string) (*int, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	v, err := r.q.getRule(ctx, resourceID)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, mapLocErr(err, "get required")
	}
	n := int(v)
	return &n, nil
}

func (r *LocationRepositorySQLC) ListResourcesForLocation(ctx context.Context, locationID string) ([]string, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	ids, err := r.q.resourcesForLocation(ctx, locationID)
	return ids, mapLocErr(err, "list resources for location")
}

func (r *LocationRepositorySQLC) RemoveLocationAssignments(ctx context.Context, locationID string) ([]string, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	var ids []string
	err := r.inTx(ctx, func(q locQueries) error {
		var err error
		if ids, err = q.resourcesForLocation(ctx, locationID); err != nil {
			return err
		}
		return q.deleteLocationAssignments(ctx, locationID)
	})
	if err != nil {
		return nil, mapLocErr(err, "remove location assignments")
	}
	return ids, nil
}

func (r *LocationRepositorySQLC) HasRemote(ctx context.Context, resourceID string) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	n, err := r.q.countRemote(ctx, resourceID)
	if err != nil {
		return false, mapLocErr(err, "has remote")
	}
	return n > 0, nil
}

func (r *LocationRepositorySQLC) MarkUnsupportedAlerted(ctx context.Context, resourceID, locationID string) error {
	if err := r.check(); err != nil {
		return err
	}
	return mapLocErr(r.q.markUnsupported(ctx, resourceID, locationID), "mark unsupported alerted")
}

// ---- Rounds ----

func (r *LocationRepositorySQLC) CreateRound(ctx context.Context, rd *domain.CheckRound) error {
	if err := r.check(); err != nil {
		return err
	}
	if rd.StartedAt.IsZero() {
		rd.StartedAt = time.Now()
	}
	return mapLocErr(r.q.createRound(ctx, locRoundRow{
		ID: rd.ID, ResourceID: rd.ResourceID, StartedMs: rd.StartedAt.UnixMilli(), ClosedMs: msPtr(rd.ClosedAt),
		Required: int64(rd.Required), Total: int64(rd.Total), Outcome: string(rd.Outcome),
	}), "create round")
}

func (r *LocationRepositorySQLC) CloseRound(ctx context.Context, id string, outcome domain.RoundOutcome, at time.Time) error {
	if err := r.check(); err != nil {
		return err
	}
	n, err := r.q.closeRound(ctx, id, string(outcome), at.UnixMilli())
	return affected(n, err, "close round")
}

func resultFromRow(x locResultRow) domain.RoundResult {
	return domain.RoundResult{
		RoundID: x.RoundID, LocationID: x.LocationID, Status: domain.LocationOutcome(x.Status),
		ResponseTimeMs: int(x.ResponseTimeMs), Cause: x.Cause, ReceivedAt: time.UnixMilli(x.ReceivedMs), Late: x.Late != 0,
	}
}

func (r *LocationRepositorySQLC) InsertResult(ctx context.Context, rr *domain.RoundResult) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	if rr.ReceivedAt.IsZero() {
		rr.ReceivedAt = time.Now()
	}
	n, err := r.q.insertResult(ctx, locResultRow{
		RoundID: rr.RoundID, LocationID: rr.LocationID, Status: string(rr.Status),
		ResponseTimeMs: int64(rr.ResponseTimeMs), Cause: rr.Cause, ReceivedMs: rr.ReceivedAt.UnixMilli(), Late: b2i(rr.Late),
	})
	if err != nil {
		return false, mapLocErr(err, "insert round result")
	}
	return n == 1, nil
}

func (r *LocationRepositorySQLC) ListResults(ctx context.Context, roundID string) ([]domain.RoundResult, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.q.listResults(ctx, roundID)
	if err != nil {
		return nil, mapLocErr(err, "list round results")
	}
	out := make([]domain.RoundResult, 0, len(rows))
	for _, x := range rows {
		out = append(out, resultFromRow(x))
	}
	return out, nil
}

func (r *LocationRepositorySQLC) LatestResults(ctx context.Context, resourceID string) ([]domain.RoundResult, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.q.latestResults(ctx, resourceID)
	if err != nil {
		return nil, mapLocErr(err, "latest round results")
	}
	// Rows are ordered by location then round desc: keep the first per location
	// (ties on received time resolved deterministically).
	out := make([]domain.RoundResult, 0, len(rows))
	seen := map[string]bool{}
	for _, x := range rows {
		if seen[x.LocationID] {
			continue
		}
		seen[x.LocationID] = true
		out = append(out, resultFromRow(x))
	}
	return out, nil
}

func (r *LocationRepositorySQLC) FindRound(ctx context.Context, id string) (*domain.CheckRound, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	x, err := r.q.findRound(ctx, id)
	if err != nil {
		return nil, mapLocErr(err, "find round")
	}
	return &domain.CheckRound{
		ID: x.ID, ResourceID: x.ResourceID, StartedAt: time.UnixMilli(x.StartedMs), ClosedAt: timePtrMs(x.ClosedMs),
		Required: int(x.Required), Total: int(x.Total), Outcome: domain.RoundOutcome(x.Outcome),
	}, nil
}

func (r *LocationRepositorySQLC) DeleteRoundsBefore(ctx context.Context, before time.Time) error {
	if err := r.check(); err != nil {
		return err
	}
	return r.inTx(ctx, func(q locQueries) error {
		if err := q.deleteResultsBefore(ctx, before.UnixMilli()); err != nil {
			return mapLocErr(err, "delete round results")
		}
		return mapLocErr(q.deleteRoundsBefore(ctx, before.UnixMilli()), "delete rounds")
	})
}

// ---- Work queue ----

func (r *LocationRepositorySQLC) EnqueueRequest(ctx context.Context, q *domain.LocationRequest) error {
	if err := r.check(); err != nil {
		return err
	}
	if q.ID == "" {
		b := domain.Base{}
		b.EnsureID()
		q.ID = b.ID
	}
	if q.CreatedAt.IsZero() {
		q.CreatedAt = time.Now()
	}
	return mapLocErr(r.q.enqueue(ctx, locReqRow{
		ID: q.ID, RoundID: q.RoundID, ResourceID: q.ResourceID, LocationID: q.LocationID,
		CreatedMs: q.CreatedAt.UnixMilli(), ClaimedMs: msPtr(q.ClaimedAt), ExpiresMs: q.ExpiresAt.UnixMilli(),
	}), "enqueue location request")
}

func reqFromRow(x locReqRow) domain.LocationRequest {
	return domain.LocationRequest{
		ID: x.ID, RoundID: x.RoundID, ResourceID: x.ResourceID, LocationID: x.LocationID,
		CreatedAt: time.UnixMilli(x.CreatedMs), ClaimedAt: timePtrMs(x.ClaimedMs), ExpiresAt: time.UnixMilli(x.ExpiresMs),
	}
}

// ClaimPending selects candidates then claims each with a conditional UPDATE;
// only rows whose UPDATE affected one row are returned, so concurrent callers
// never receive the same request.
func (r *LocationRepositorySQLC) ClaimPending(ctx context.Context, locationID string, now time.Time, limit int) ([]domain.LocationRequest, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		return []domain.LocationRequest{}, nil
	}
	rows, err := r.q.listClaimable(ctx, locationID, now.UnixMilli(), limit)
	if err != nil {
		return nil, mapLocErr(err, "list claimable requests")
	}
	out := make([]domain.LocationRequest, 0, len(rows))
	for _, x := range rows {
		n, err := r.q.claim(ctx, x.ID, now.UnixMilli())
		if err != nil {
			return out, mapLocErr(err, "claim request")
		}
		if n != 1 {
			continue
		}
		c := now.UnixMilli()
		x.ClaimedMs = &c
		out = append(out, reqFromRow(x))
	}
	return out, nil
}

func (r *LocationRepositorySQLC) FindRequest(ctx context.Context, id string) (*domain.LocationRequest, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	x, err := r.q.findRequest(ctx, id)
	if err != nil {
		return nil, mapLocErr(err, "find request")
	}
	q := reqFromRow(x)
	return &q, nil
}

func (r *LocationRepositorySQLC) DeleteExpiredRequests(ctx context.Context, before time.Time) error {
	if err := r.check(); err != nil {
		return err
	}
	return mapLocErr(r.q.deleteExpiredRequests(ctx, before.UnixMilli()), "delete expired requests")
}

// ---- Postgres adapter ----

type pgLoc struct{ q *pgsqlc.Queries }

func pgI8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func pgI8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func pgLocRow(x pgsqlc.CheckLocation) locRow {
	return locRow{
		ID: x.ID, Name: x.Name, CredentialHash: x.CredentialHash, CredentialPrefix: x.CredentialPrefix,
		Capabilities: x.Capabilities, State: x.State, IsActive: x.IsActive, Alerted: x.Alerted,
		CreatedMs: x.CreatedMs, UpdatedMs: x.UpdatedMs,
		LastSeenMs: pgI8Ptr(x.LastSeenMs), CapabilitiesMs: pgI8Ptr(x.CapabilitiesMs), OfflineSinceMs: pgI8Ptr(x.OfflineSinceMs),
	}
}

func pgResRow(x pgsqlc.CheckRoundResult) locResultRow {
	return locResultRow{RoundID: x.RoundID, LocationID: x.LocationID, Status: x.Status, Cause: x.Cause,
		ResponseTimeMs: x.ResponseTimeMs, ReceivedMs: x.ReceivedMs, Late: x.Late}
}

func pgReqRow(x pgsqlc.LocationCheckRequest) locReqRow {
	return locReqRow{ID: x.ID, RoundID: x.RoundID, ResourceID: x.ResourceID, LocationID: x.LocationID,
		CreatedMs: x.CreatedMs, ExpiresMs: x.ExpiresMs, ClaimedMs: pgI8Ptr(x.ClaimedMs)}
}

func (p pgLoc) createLocation(ctx context.Context, r locRow) error {
	return p.q.CreateLocation(ctx, pgsqlc.CreateLocationParams{ID: r.ID, Name: r.Name, CredentialHash: r.CredentialHash,
		CredentialPrefix: r.CredentialPrefix, IsActive: r.IsActive, Capabilities: r.Capabilities, State: r.State,
		Alerted: r.Alerted, CreatedMs: r.CreatedMs, UpdatedMs: r.UpdatedMs})
}
func (p pgLoc) findLocation(ctx context.Context, id string) (locRow, error) {
	x, err := p.q.FindLocationByID(ctx, id)
	return pgLocRow(x), err
}
func (p pgLoc) findActiveByHash(ctx context.Context, h string) (locRow, error) {
	x, err := p.q.FindActiveLocationByCredentialHash(ctx, h)
	return pgLocRow(x), err
}
func (p pgLoc) listLocations(ctx context.Context) ([]locRow, error) {
	xs, err := p.q.ListLocations(ctx)
	out := make([]locRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, pgLocRow(x))
	}
	return out, err
}
func (p pgLoc) updateLocation(ctx context.Context, id, name string, active, nowMs int64) (int64, error) {
	return p.q.UpdateLocation(ctx, pgsqlc.UpdateLocationParams{ID: id, Name: name, IsActive: active, UpdatedMs: nowMs})
}
func (p pgLoc) updateCredential(ctx context.Context, id, hash, prefix string, nowMs int64) (int64, error) {
	return p.q.UpdateLocationCredential(ctx, pgsqlc.UpdateLocationCredentialParams{ID: id, CredentialHash: hash, CredentialPrefix: prefix, UpdatedMs: nowMs})
}
func (p pgLoc) deleteLocation(ctx context.Context, id string) (int64, error) {
	return p.q.DeleteLocation(ctx, id)
}
func (p pgLoc) touchSeen(ctx context.Context, id string, seenMs int64, caps string) (int64, error) {
	return p.q.TouchLocationSeen(ctx, pgsqlc.TouchLocationSeenParams{ID: id, SeenMs: pgI8(&seenMs), Capabilities: caps})
}
func (p pgLoc) updateLiveness(ctx context.Context, id, state string, offlineMs *int64, alerted, nowMs int64) (int64, error) {
	return p.q.UpdateLocationLiveness(ctx, pgsqlc.UpdateLocationLivenessParams{ID: id, State: state, OfflineSinceMs: pgI8(offlineMs), Alerted: alerted, UpdatedMs: nowMs})
}
func (p pgLoc) listAssignments(ctx context.Context, rid string) ([]locAssignRow, error) {
	xs, err := p.q.ListResourceLocations(ctx, rid)
	out := make([]locAssignRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, locAssignRow{x.ResourceID, x.LocationID, x.AllowCredentials, x.UnsupportedAlerted})
	}
	return out, err
}
func (p pgLoc) deleteAssignments(ctx context.Context, rid string) error {
	return p.q.DeleteResourceLocations(ctx, rid)
}
func (p pgLoc) insertAssignment(ctx context.Context, a locAssignRow) error {
	return p.q.InsertResourceLocation(ctx, pgsqlc.InsertResourceLocationParams{ResourceID: a.ResourceID, LocationID: a.LocationID,
		AllowCredentials: a.AllowCredentials, UnsupportedAlerted: a.UnsupportedAlt})
}
func (p pgLoc) upsertRule(ctx context.Context, rid string, req int64) error {
	return p.q.UpsertResourceLocationRule(ctx, pgsqlc.UpsertResourceLocationRuleParams{ResourceID: rid, Required: req})
}
func (p pgLoc) deleteRule(ctx context.Context, rid string) error {
	return p.q.DeleteResourceLocationRule(ctx, rid)
}
func (p pgLoc) getRule(ctx context.Context, rid string) (int64, error) {
	return p.q.GetResourceLocationRule(ctx, rid)
}
func (p pgLoc) resourcesForLocation(ctx context.Context, lid string) ([]string, error) {
	ids, err := p.q.ListResourceIDsForLocation(ctx, lid)
	if ids == nil {
		ids = []string{}
	}
	return ids, err
}
func (p pgLoc) deleteLocationAssignments(ctx context.Context, lid string) error {
	return p.q.DeleteLocationAssignments(ctx, lid)
}
func (p pgLoc) countRemote(ctx context.Context, rid string) (int64, error) {
	return p.q.CountRemoteResourceLocations(ctx, rid)
}
func (p pgLoc) markUnsupported(ctx context.Context, rid, lid string) error {
	return p.q.MarkUnsupportedAlerted(ctx, pgsqlc.MarkUnsupportedAlertedParams{ResourceID: rid, LocationID: lid})
}
func (p pgLoc) createRound(ctx context.Context, r locRoundRow) error {
	return p.q.CreateCheckRound(ctx, pgsqlc.CreateCheckRoundParams{ID: r.ID, ResourceID: r.ResourceID, StartedMs: r.StartedMs,
		ClosedMs: pgI8(r.ClosedMs), Required: r.Required, Total: r.Total, Outcome: r.Outcome})
}
func (p pgLoc) closeRound(ctx context.Context, id, outcome string, closedMs int64) (int64, error) {
	return p.q.CloseCheckRound(ctx, pgsqlc.CloseCheckRoundParams{ID: id, Outcome: outcome, ClosedMs: pgI8(&closedMs)})
}
func (p pgLoc) findRound(ctx context.Context, id string) (locRoundRow, error) {
	x, err := p.q.FindCheckRound(ctx, id)
	return locRoundRow{ID: x.ID, ResourceID: x.ResourceID, Outcome: x.Outcome, StartedMs: x.StartedMs,
		Required: x.Required, Total: x.Total, ClosedMs: pgI8Ptr(x.ClosedMs)}, err
}
func (p pgLoc) insertResult(ctx context.Context, r locResultRow) (int64, error) {
	return p.q.InsertRoundResult(ctx, pgsqlc.InsertRoundResultParams{RoundID: r.RoundID, LocationID: r.LocationID, Status: r.Status,
		ResponseTimeMs: r.ResponseTimeMs, Cause: r.Cause, ReceivedMs: r.ReceivedMs, Late: r.Late})
}
func (p pgLoc) listResults(ctx context.Context, rid string) ([]locResultRow, error) {
	xs, err := p.q.ListRoundResults(ctx, rid)
	out := make([]locResultRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, pgResRow(x))
	}
	return out, err
}
func (p pgLoc) latestResults(ctx context.Context, rid string) ([]locResultRow, error) {
	xs, err := p.q.ListLatestRoundResults(ctx, rid)
	out := make([]locResultRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, pgResRow(pgsqlc.CheckRoundResult(x)))
	}
	return out, err
}
func (p pgLoc) deleteResultsBefore(ctx context.Context, ms int64) error {
	return p.q.DeleteRoundResultsBefore(ctx, ms)
}
func (p pgLoc) deleteRoundsBefore(ctx context.Context, ms int64) error {
	return p.q.DeleteRoundsBefore(ctx, ms)
}
func (p pgLoc) enqueue(ctx context.Context, r locReqRow) error {
	return p.q.EnqueueLocationRequest(ctx, pgsqlc.EnqueueLocationRequestParams{ID: r.ID, RoundID: r.RoundID, ResourceID: r.ResourceID,
		LocationID: r.LocationID, CreatedMs: r.CreatedMs, ClaimedMs: pgI8(r.ClaimedMs), ExpiresMs: r.ExpiresMs})
}
func (p pgLoc) listClaimable(ctx context.Context, lid string, nowMs int64, limit int) ([]locReqRow, error) {
	xs, err := p.q.ListClaimableLocationRequests(ctx, pgsqlc.ListClaimableLocationRequestsParams{LocationID: lid, NowMs: nowMs, MaxRows: int32(limit)})
	out := make([]locReqRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, pgReqRow(x))
	}
	return out, err
}
func (p pgLoc) claim(ctx context.Context, id string, ms int64) (int64, error) {
	return p.q.ClaimLocationRequest(ctx, pgsqlc.ClaimLocationRequestParams{ID: id, ClaimedMs: pgI8(&ms)})
}
func (p pgLoc) findRequest(ctx context.Context, id string) (locReqRow, error) {
	x, err := p.q.FindLocationRequest(ctx, id)
	return pgReqRow(x), err
}
func (p pgLoc) deleteExpiredRequests(ctx context.Context, ms int64) error {
	return p.q.DeleteExpiredLocationRequests(ctx, ms)
}

// ---- SQLite adapter ----

type sqliteLoc struct{ q *sqlitesqlc.Queries }

func nullI8(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

func nullI8Ptr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func sqLocRow(x sqlitesqlc.CheckLocation) locRow {
	return locRow{
		ID: x.ID, Name: x.Name, CredentialHash: x.CredentialHash, CredentialPrefix: x.CredentialPrefix,
		Capabilities: x.Capabilities, State: x.State, IsActive: x.IsActive, Alerted: x.Alerted,
		CreatedMs: x.CreatedMs, UpdatedMs: x.UpdatedMs,
		LastSeenMs: nullI8Ptr(x.LastSeenMs), CapabilitiesMs: nullI8Ptr(x.CapabilitiesMs), OfflineSinceMs: nullI8Ptr(x.OfflineSinceMs),
	}
}

func sqResRow(x sqlitesqlc.CheckRoundResult) locResultRow {
	return locResultRow{RoundID: x.RoundID, LocationID: x.LocationID, Status: x.Status, Cause: x.Cause,
		ResponseTimeMs: x.ResponseTimeMs, ReceivedMs: x.ReceivedMs, Late: x.Late}
}

func sqReqRow(x sqlitesqlc.LocationCheckRequest) locReqRow {
	return locReqRow{ID: x.ID, RoundID: x.RoundID, ResourceID: x.ResourceID, LocationID: x.LocationID,
		CreatedMs: x.CreatedMs, ExpiresMs: x.ExpiresMs, ClaimedMs: nullI8Ptr(x.ClaimedMs)}
}

func (p sqliteLoc) createLocation(ctx context.Context, r locRow) error {
	return p.q.CreateLocation(ctx, sqlitesqlc.CreateLocationParams{ID: r.ID, Name: r.Name, CredentialHash: r.CredentialHash,
		CredentialPrefix: r.CredentialPrefix, IsActive: r.IsActive, Capabilities: r.Capabilities, State: r.State,
		Alerted: r.Alerted, CreatedMs: r.CreatedMs, UpdatedMs: r.UpdatedMs})
}
func (p sqliteLoc) findLocation(ctx context.Context, id string) (locRow, error) {
	x, err := p.q.FindLocationByID(ctx, id)
	return sqLocRow(x), err
}
func (p sqliteLoc) findActiveByHash(ctx context.Context, h string) (locRow, error) {
	x, err := p.q.FindActiveLocationByCredentialHash(ctx, h)
	return sqLocRow(x), err
}
func (p sqliteLoc) listLocations(ctx context.Context) ([]locRow, error) {
	xs, err := p.q.ListLocations(ctx)
	out := make([]locRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, sqLocRow(x))
	}
	return out, err
}
func (p sqliteLoc) updateLocation(ctx context.Context, id, name string, active, nowMs int64) (int64, error) {
	return p.q.UpdateLocation(ctx, sqlitesqlc.UpdateLocationParams{ID: id, Name: name, IsActive: active, UpdatedMs: nowMs})
}
func (p sqliteLoc) updateCredential(ctx context.Context, id, hash, prefix string, nowMs int64) (int64, error) {
	return p.q.UpdateLocationCredential(ctx, sqlitesqlc.UpdateLocationCredentialParams{ID: id, CredentialHash: hash, CredentialPrefix: prefix, UpdatedMs: nowMs})
}
func (p sqliteLoc) deleteLocation(ctx context.Context, id string) (int64, error) {
	return p.q.DeleteLocation(ctx, id)
}
func (p sqliteLoc) touchSeen(ctx context.Context, id string, seenMs int64, caps string) (int64, error) {
	return p.q.TouchLocationSeen(ctx, sqlitesqlc.TouchLocationSeenParams{ID: id, SeenMs: nullI8(&seenMs), Capabilities: caps})
}
func (p sqliteLoc) updateLiveness(ctx context.Context, id, state string, offlineMs *int64, alerted, nowMs int64) (int64, error) {
	return p.q.UpdateLocationLiveness(ctx, sqlitesqlc.UpdateLocationLivenessParams{ID: id, State: state, OfflineSinceMs: nullI8(offlineMs), Alerted: alerted, UpdatedMs: nowMs})
}
func (p sqliteLoc) listAssignments(ctx context.Context, rid string) ([]locAssignRow, error) {
	xs, err := p.q.ListResourceLocations(ctx, rid)
	out := make([]locAssignRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, locAssignRow{x.ResourceID, x.LocationID, x.AllowCredentials, x.UnsupportedAlerted})
	}
	return out, err
}
func (p sqliteLoc) deleteAssignments(ctx context.Context, rid string) error {
	return p.q.DeleteResourceLocations(ctx, rid)
}
func (p sqliteLoc) insertAssignment(ctx context.Context, a locAssignRow) error {
	return p.q.InsertResourceLocation(ctx, sqlitesqlc.InsertResourceLocationParams{ResourceID: a.ResourceID, LocationID: a.LocationID,
		AllowCredentials: a.AllowCredentials, UnsupportedAlerted: a.UnsupportedAlt})
}
func (p sqliteLoc) upsertRule(ctx context.Context, rid string, req int64) error {
	return p.q.UpsertResourceLocationRule(ctx, sqlitesqlc.UpsertResourceLocationRuleParams{ResourceID: rid, Required: req})
}
func (p sqliteLoc) deleteRule(ctx context.Context, rid string) error {
	return p.q.DeleteResourceLocationRule(ctx, rid)
}
func (p sqliteLoc) getRule(ctx context.Context, rid string) (int64, error) {
	return p.q.GetResourceLocationRule(ctx, rid)
}
func (p sqliteLoc) resourcesForLocation(ctx context.Context, lid string) ([]string, error) {
	ids, err := p.q.ListResourceIDsForLocation(ctx, lid)
	if ids == nil {
		ids = []string{}
	}
	return ids, err
}
func (p sqliteLoc) deleteLocationAssignments(ctx context.Context, lid string) error {
	return p.q.DeleteLocationAssignments(ctx, lid)
}
func (p sqliteLoc) countRemote(ctx context.Context, rid string) (int64, error) {
	return p.q.CountRemoteResourceLocations(ctx, rid)
}
func (p sqliteLoc) markUnsupported(ctx context.Context, rid, lid string) error {
	return p.q.MarkUnsupportedAlerted(ctx, sqlitesqlc.MarkUnsupportedAlertedParams{ResourceID: rid, LocationID: lid})
}
func (p sqliteLoc) createRound(ctx context.Context, r locRoundRow) error {
	return p.q.CreateCheckRound(ctx, sqlitesqlc.CreateCheckRoundParams{ID: r.ID, ResourceID: r.ResourceID, StartedMs: r.StartedMs,
		ClosedMs: nullI8(r.ClosedMs), Required: r.Required, Total: r.Total, Outcome: r.Outcome})
}
func (p sqliteLoc) closeRound(ctx context.Context, id, outcome string, closedMs int64) (int64, error) {
	return p.q.CloseCheckRound(ctx, sqlitesqlc.CloseCheckRoundParams{ID: id, Outcome: outcome, ClosedMs: nullI8(&closedMs)})
}
func (p sqliteLoc) findRound(ctx context.Context, id string) (locRoundRow, error) {
	x, err := p.q.FindCheckRound(ctx, id)
	return locRoundRow{ID: x.ID, ResourceID: x.ResourceID, Outcome: x.Outcome, StartedMs: x.StartedMs,
		Required: x.Required, Total: x.Total, ClosedMs: nullI8Ptr(x.ClosedMs)}, err
}
func (p sqliteLoc) insertResult(ctx context.Context, r locResultRow) (int64, error) {
	return p.q.InsertRoundResult(ctx, sqlitesqlc.InsertRoundResultParams{RoundID: r.RoundID, LocationID: r.LocationID, Status: r.Status,
		ResponseTimeMs: r.ResponseTimeMs, Cause: r.Cause, ReceivedMs: r.ReceivedMs, Late: r.Late})
}
func (p sqliteLoc) listResults(ctx context.Context, rid string) ([]locResultRow, error) {
	xs, err := p.q.ListRoundResults(ctx, rid)
	out := make([]locResultRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, sqResRow(x))
	}
	return out, err
}
func (p sqliteLoc) latestResults(ctx context.Context, rid string) ([]locResultRow, error) {
	xs, err := p.q.ListLatestRoundResults(ctx, rid)
	out := make([]locResultRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, sqResRow(sqlitesqlc.CheckRoundResult(x)))
	}
	return out, err
}
func (p sqliteLoc) deleteResultsBefore(ctx context.Context, ms int64) error {
	return p.q.DeleteRoundResultsBefore(ctx, ms)
}
func (p sqliteLoc) deleteRoundsBefore(ctx context.Context, ms int64) error {
	return p.q.DeleteRoundsBefore(ctx, ms)
}
func (p sqliteLoc) enqueue(ctx context.Context, r locReqRow) error {
	return p.q.EnqueueLocationRequest(ctx, sqlitesqlc.EnqueueLocationRequestParams{ID: r.ID, RoundID: r.RoundID, ResourceID: r.ResourceID,
		LocationID: r.LocationID, CreatedMs: r.CreatedMs, ClaimedMs: nullI8(r.ClaimedMs), ExpiresMs: r.ExpiresMs})
}
func (p sqliteLoc) listClaimable(ctx context.Context, lid string, nowMs int64, limit int) ([]locReqRow, error) {
	xs, err := p.q.ListClaimableLocationRequests(ctx, sqlitesqlc.ListClaimableLocationRequestsParams{LocationID: lid, NowMs: nowMs, MaxRows: int64(limit)})
	out := make([]locReqRow, 0, len(xs))
	for _, x := range xs {
		out = append(out, sqReqRow(x))
	}
	return out, err
}
func (p sqliteLoc) claim(ctx context.Context, id string, ms int64) (int64, error) {
	return p.q.ClaimLocationRequest(ctx, sqlitesqlc.ClaimLocationRequestParams{ID: id, ClaimedMs: nullI8(&ms)})
}
func (p sqliteLoc) findRequest(ctx context.Context, id string) (locReqRow, error) {
	x, err := p.q.FindLocationRequest(ctx, id)
	return sqReqRow(x), err
}
func (p sqliteLoc) deleteExpiredRequests(ctx context.Context, ms int64) error {
	return p.q.DeleteExpiredLocationRequests(ctx, ms)
}
