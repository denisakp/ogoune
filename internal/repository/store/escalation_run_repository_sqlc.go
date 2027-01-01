package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/repository"
	pgsqlc "github.com/denisakp/ogoune/internal/repository/sqlc/pg"
	sqlitesqlc "github.com/denisakp/ogoune/internal/repository/sqlc/sqlite"
)

// EscalationRunRepositorySQLC implements port.EscalationRunRepository and
// port.AcknowledgementRepository (spec 101).
//
// The columns are text and epoch milliseconds only, so both dialects generate
// the same structs. The SQLite ones are used here as the neutral shape, and
// pgEsc converts them.
type EscalationRunRepositorySQLC struct {
	q escQueries
}

type escQueries interface {
	InsertEscalationRun(context.Context, sqlitesqlc.InsertEscalationRunParams) (int64, error)
	GetEscalationRun(context.Context, string) (sqlitesqlc.IncidentEscalation, error)
	ListOpenIncidentsWithoutEscalationRun(context.Context) ([]string, error)
	ListEscalationRunsToHandle(context.Context, sqlitesqlc.ListEscalationRunsToHandleParams) ([]string, error)
	TakeEscalationLease(context.Context, sqlitesqlc.TakeEscalationLeaseParams) (int64, error)
	RenewEscalationLease(context.Context, sqlitesqlc.RenewEscalationLeaseParams) (int64, error)
	ReleaseEscalationLease(context.Context, sqlitesqlc.ReleaseEscalationLeaseParams) error
	AdvanceEscalationRun(context.Context, sqlitesqlc.AdvanceEscalationRunParams) (int64, error)
	HoldEscalationRun(context.Context, sqlitesqlc.HoldEscalationRunParams) (int64, error)
	EndEscalationRun(context.Context, sqlitesqlc.EndEscalationRunParams) (int64, error)
	InsertEscalationDelivery(context.Context, sqlitesqlc.InsertEscalationDeliveryParams) (int64, error)
	RetakeEscalationDelivery(context.Context, sqlitesqlc.RetakeEscalationDeliveryParams) (int64, error)
	FinishEscalationDelivery(context.Context, sqlitesqlc.FinishEscalationDeliveryParams) (int64, error)
	ListEscalationDeliveries(context.Context, string) ([]sqlitesqlc.IncidentEscalationDelivery, error)
	ListEscalationRecoveriesDue(context.Context, int64) ([]sqlitesqlc.ListEscalationRecoveriesDueRow, error)
	FailInterruptedEscalationDeliveries(context.Context, sqlitesqlc.FailInterruptedEscalationDeliveriesParams) error
	CountEscalatedIncidentsSince(context.Context, int64) (int64, error)
	ListAcknowledgementDelaysSince(context.Context, int64) ([]sqlitesqlc.ListAcknowledgementDelaysSinceRow, error)
	InsertIncidentAcknowledgement(context.Context, sqlitesqlc.InsertIncidentAcknowledgementParams) (int64, error)
	GetIncidentAcknowledgement(context.Context, string) (sqlitesqlc.IncidentAcknowledgement, error)
	ListIncidentAcknowledgementsByUser(context.Context, string) ([]sqlitesqlc.IncidentAcknowledgement, error)
}

// The generated SQLite queries already have the neutral shape.
var _ escQueries = (*sqlitesqlc.Queries)(nil)

func NewEscalationRunRepositorySQLC(rt SqlcRuntime) *EscalationRunRepositorySQLC {
	r := &EscalationRunRepositorySQLC{}
	if pool := rt.PgxPool(); pool != nil {
		r.q = pgEsc{pgsqlc.New(pool)}
	} else if db := rt.SQLiteDB(); db != nil {
		r.q = sqlitesqlc.New(db)
	}
	return r
}

func (r *EscalationRunRepositorySQLC) check() error {
	if r.q == nil {
		return fmt.Errorf("escalation_run_repository_sqlc: unconfigured runtime")
	}
	return nil
}

// absurdLease is how far ahead a lease can end before it is taken for the work
// of a clock that was wrong. Without it, a clock set back would block a chain.
const absurdLease = 15 * time.Minute

func toMs(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

func fromMs(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

// changed turns an affected-row count into "did it happen".
func changed(n int64, err error) (bool, error) { return n > 0, err }

// --- runs --------------------------------------------------------------------

func (r *EscalationRunRepositorySQLC) InsertRun(ctx context.Context, run *domain.EscalationRun) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	steps := run.Steps
	if steps == nil {
		steps = []domain.EscalationRunStep{}
	}
	raw, err := json.Marshal(steps)
	if err != nil {
		return false, err
	}
	return changed(r.q.InsertEscalationRun(ctx, sqlitesqlc.InsertEscalationRunParams{
		IncidentID: run.IncidentID, PolicyID: run.PolicyID, PolicyName: run.PolicyName,
		Steps: string(raw), State: string(run.State), NextStep: int64(run.NextStep),
		NextDueMs: toMs(run.NextDueAt), StartedMs: toMs(run.StartedAt), UpdatedMs: toMs(run.UpdatedAt),
	}))
}

func (r *EscalationRunRepositorySQLC) GetRun(ctx context.Context, incidentID string) (*domain.EscalationRun, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	row, err := r.q.GetEscalationRun(ctx, incidentID)
	if err != nil {
		if isNoRows(err) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	out := &domain.EscalationRun{
		IncidentID: row.IncidentID, PolicyID: row.PolicyID, PolicyName: row.PolicyName,
		State: domain.EscalationRunState(row.State), EndReason: domain.EscalationEndReason(row.EndReason),
		NextStep: int(row.NextStep), NextDueAt: fromMs(row.NextDueMs),
		HoldReason: domain.EscalationHoldReason(row.HoldReason), HoldSeenAt: fromMs(row.HoldSeenMs),
		LeaseOwner: row.LeaseOwner, LeaseUntil: fromMs(row.LeaseUntilMs),
		StartedAt: fromMs(row.StartedMs), EndedAt: fromMs(row.EndedMs), UpdatedAt: fromMs(row.UpdatedMs),
	}
	if err := json.Unmarshal([]byte(row.Steps), &out.Steps); err != nil {
		return nil, fmt.Errorf("escalation steps of incident %s: %w", incidentID, err)
	}
	return out, nil
}

func (r *EscalationRunRepositorySQLC) ListIncidentsWithoutRun(ctx context.Context) ([]string, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	return r.q.ListOpenIncidentsWithoutEscalationRun(ctx)
}

func (r *EscalationRunRepositorySQLC) ListRunsToHandle(ctx context.Context, now time.Time) ([]string, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	return r.q.ListEscalationRunsToHandle(ctx, sqlitesqlc.ListEscalationRunsToHandleParams{
		NowMs: toMs(now), AbsurdMs: toMs(now.Add(absurdLease)),
	})
}

func (r *EscalationRunRepositorySQLC) TakeLease(ctx context.Context, incidentID, owner string, now, until time.Time) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	return changed(r.q.TakeEscalationLease(ctx, sqlitesqlc.TakeEscalationLeaseParams{
		LeaseOwner: owner, LeaseUntilMs: toMs(until), IncidentID: incidentID,
		NowMs: toMs(now), AbsurdMs: toMs(now.Add(absurdLease)),
	}))
}

func (r *EscalationRunRepositorySQLC) RenewLease(ctx context.Context, incidentID, owner string, until time.Time) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	return changed(r.q.RenewEscalationLease(ctx, sqlitesqlc.RenewEscalationLeaseParams{
		LeaseUntilMs: toMs(until), IncidentID: incidentID, LeaseOwner: owner,
	}))
}

func (r *EscalationRunRepositorySQLC) ReleaseLease(ctx context.Context, incidentID, owner string) error {
	if err := r.check(); err != nil {
		return err
	}
	return r.q.ReleaseEscalationLease(ctx, sqlitesqlc.ReleaseEscalationLeaseParams{IncidentID: incidentID, LeaseOwner: owner})
}

func (r *EscalationRunRepositorySQLC) Advance(ctx context.Context, incidentID, owner string, nextStep int, due, now time.Time) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	return changed(r.q.AdvanceEscalationRun(ctx, sqlitesqlc.AdvanceEscalationRunParams{
		NextStep: int64(nextStep), NextDueMs: toMs(due), UpdatedMs: toMs(now), IncidentID: incidentID, LeaseOwner: owner,
	}))
}

func (r *EscalationRunRepositorySQLC) Hold(ctx context.Context, incidentID, owner string, reason domain.EscalationHoldReason, now time.Time) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	return changed(r.q.HoldEscalationRun(ctx, sqlitesqlc.HoldEscalationRunParams{
		HoldReason: string(reason), HoldSeenMs: toMs(now), IncidentID: incidentID, LeaseOwner: owner,
	}))
}

func (r *EscalationRunRepositorySQLC) End(ctx context.Context, incidentID string, reason domain.EscalationEndReason, now time.Time) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	return changed(r.q.EndEscalationRun(ctx, sqlitesqlc.EndEscalationRunParams{
		EndReason: string(reason), EndedMs: toMs(now), IncidentID: incidentID,
	}))
}

// --- deliveries --------------------------------------------------------------

func (r *EscalationRunRepositorySQLC) InsertDelivery(ctx context.Context, d *domain.StepDelivery) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	return changed(r.q.InsertEscalationDelivery(ctx, sqlitesqlc.InsertEscalationDeliveryParams{
		IncidentID: d.IncidentID, StepOrder: int64(d.Step), ChannelID: d.ChannelID,
		ChannelName: d.ChannelName, ChannelType: string(d.ChannelType),
		Status: string(d.Status), Detail: d.Detail,
		AttemptedMs: toMs(d.AttemptedAt), UpdatedMs: toMs(d.UpdatedAt),
	}))
}

// ClaimDelivery tries to create the row, then to take an existing one. Each
// statement is atomic, so at most one caller gets true.
func (r *EscalationRunRepositorySQLC) ClaimDelivery(ctx context.Context, d *domain.StepDelivery, stale time.Time) (bool, error) {
	claim := *d
	claim.Status, claim.Detail, claim.UpdatedAt = domain.DeliverySending, "", d.AttemptedAt
	if ok, err := r.InsertDelivery(ctx, &claim); err != nil || ok {
		return ok, err
	}
	retaken, err := changed(r.q.RetakeEscalationDelivery(ctx, sqlitesqlc.RetakeEscalationDeliveryParams{
		ChannelName: d.ChannelName, ChannelType: string(d.ChannelType), AttemptedMs: toMs(d.AttemptedAt),
		IncidentID: d.IncidentID, StepOrder: int64(d.Step), ChannelID: d.ChannelID, StaleMs: toMs(stale),
	}))
	d.Retaken = retaken
	return retaken, err
}

func (r *EscalationRunRepositorySQLC) FinishDelivery(ctx context.Context, d *domain.StepDelivery) error {
	if err := r.check(); err != nil {
		return err
	}
	_, err := r.q.FinishEscalationDelivery(ctx, sqlitesqlc.FinishEscalationDeliveryParams{
		Status: string(d.Status), Detail: d.Detail, UpdatedMs: toMs(d.UpdatedAt),
		IncidentID: d.IncidentID, StepOrder: int64(d.Step), ChannelID: d.ChannelID, AttemptedMs: toMs(d.AttemptedAt),
	})
	return err
}

func (r *EscalationRunRepositorySQLC) ListDeliveries(ctx context.Context, incidentID string) ([]domain.StepDelivery, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.q.ListEscalationDeliveries(ctx, incidentID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.StepDelivery, len(rows))
	for i, d := range rows {
		out[i] = domain.StepDelivery{
			IncidentID: d.IncidentID, Step: int(d.StepOrder), ChannelID: d.ChannelID,
			ChannelName: d.ChannelName, ChannelType: domain.NotificationChannelType(d.ChannelType),
			Status: domain.StepDeliveryStatus(d.Status), Detail: d.Detail,
			AttemptedAt: fromMs(d.AttemptedMs), UpdatedAt: fromMs(d.UpdatedMs),
		}
	}
	return out, nil
}

func (r *EscalationRunRepositorySQLC) ListRecoveriesDue(ctx context.Context, stale time.Time) ([]domain.StepDelivery, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.q.ListEscalationRecoveriesDue(ctx, toMs(stale))
	if err != nil {
		return nil, err
	}
	out := make([]domain.StepDelivery, len(rows))
	for i, d := range rows {
		out[i] = domain.StepDelivery{IncidentID: d.IncidentID, Step: domain.RecoveryStep, ChannelID: d.ChannelID}
	}
	return out, nil
}

func (r *EscalationRunRepositorySQLC) FailInterrupted(ctx context.Context, stale, now time.Time) error {
	if err := r.check(); err != nil {
		return err
	}
	return r.q.FailInterruptedEscalationDeliveries(ctx, sqlitesqlc.FailInterruptedEscalationDeliveriesParams{
		UpdatedMs: toMs(now), StaleMs: toMs(stale),
	})
}

func (r *EscalationRunRepositorySQLC) Figures(ctx context.Context, since time.Time) (domain.EscalationFigures, error) {
	var out domain.EscalationFigures
	if err := r.check(); err != nil {
		return out, err
	}
	n, err := r.q.CountEscalatedIncidentsSince(ctx, toMs(since))
	if err != nil {
		return out, err
	}
	out.Escalated = int(n)
	rows, err := r.q.ListAcknowledgementDelaysSince(ctx, toMs(since))
	if err != nil || len(rows) == 0 {
		return out, err
	}
	var total int64
	for _, row := range rows {
		total += max(row.AcknowledgedMs-row.StartedMs, 0)
	}
	avg := total / int64(len(rows)) / 1000
	out.AvgAckSeconds = &avg
	return out, nil
}

// --- acknowledgements --------------------------------------------------------

func (r *EscalationRunRepositorySQLC) Acknowledge(ctx context.Context, a *domain.IncidentAcknowledgement) (bool, error) {
	if err := r.check(); err != nil {
		return false, err
	}
	return changed(r.q.InsertIncidentAcknowledgement(ctx, sqlitesqlc.InsertIncidentAcknowledgementParams{
		IncidentID: a.IncidentID, AcknowledgedBy: a.UserID, Via: string(a.Via), AcknowledgedMs: toMs(a.At),
	}))
}

func ackFromRow(row sqlitesqlc.IncidentAcknowledgement) domain.IncidentAcknowledgement {
	return domain.IncidentAcknowledgement{
		IncidentID: row.IncidentID, UserID: row.AcknowledgedBy,
		Via: domain.AcknowledgementVia(row.Via), At: fromMs(row.AcknowledgedMs),
	}
}

func (r *EscalationRunRepositorySQLC) GetAcknowledgement(ctx context.Context, incidentID string) (*domain.IncidentAcknowledgement, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	row, err := r.q.GetIncidentAcknowledgement(ctx, incidentID)
	if err != nil {
		if isNoRows(err) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	a := ackFromRow(row)
	return &a, nil
}

func (r *EscalationRunRepositorySQLC) ListAcknowledgementsByUser(ctx context.Context, userID string) ([]domain.IncidentAcknowledgement, error) {
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.q.ListIncidentAcknowledgementsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.IncidentAcknowledgement, len(rows))
	for i, row := range rows {
		out[i] = ackFromRow(row)
	}
	return out, nil
}

// --- PostgreSQL adapter ------------------------------------------------------

type pgEsc struct{ q *pgsqlc.Queries }

func (p pgEsc) InsertEscalationRun(ctx context.Context, a sqlitesqlc.InsertEscalationRunParams) (int64, error) {
	return p.q.InsertEscalationRun(ctx, pgsqlc.InsertEscalationRunParams(a))
}

func (p pgEsc) GetEscalationRun(ctx context.Context, id string) (sqlitesqlc.IncidentEscalation, error) {
	row, err := p.q.GetEscalationRun(ctx, id)
	return sqlitesqlc.IncidentEscalation(row), err
}

func (p pgEsc) ListOpenIncidentsWithoutEscalationRun(ctx context.Context) ([]string, error) {
	return p.q.ListOpenIncidentsWithoutEscalationRun(ctx)
}

func (p pgEsc) ListEscalationRunsToHandle(ctx context.Context, a sqlitesqlc.ListEscalationRunsToHandleParams) ([]string, error) {
	return p.q.ListEscalationRunsToHandle(ctx, pgsqlc.ListEscalationRunsToHandleParams(a))
}

func (p pgEsc) TakeEscalationLease(ctx context.Context, a sqlitesqlc.TakeEscalationLeaseParams) (int64, error) {
	return p.q.TakeEscalationLease(ctx, pgsqlc.TakeEscalationLeaseParams(a))
}

func (p pgEsc) RenewEscalationLease(ctx context.Context, a sqlitesqlc.RenewEscalationLeaseParams) (int64, error) {
	return p.q.RenewEscalationLease(ctx, pgsqlc.RenewEscalationLeaseParams(a))
}

func (p pgEsc) ReleaseEscalationLease(ctx context.Context, a sqlitesqlc.ReleaseEscalationLeaseParams) error {
	return p.q.ReleaseEscalationLease(ctx, pgsqlc.ReleaseEscalationLeaseParams(a))
}

func (p pgEsc) AdvanceEscalationRun(ctx context.Context, a sqlitesqlc.AdvanceEscalationRunParams) (int64, error) {
	return p.q.AdvanceEscalationRun(ctx, pgsqlc.AdvanceEscalationRunParams(a))
}

func (p pgEsc) HoldEscalationRun(ctx context.Context, a sqlitesqlc.HoldEscalationRunParams) (int64, error) {
	return p.q.HoldEscalationRun(ctx, pgsqlc.HoldEscalationRunParams(a))
}

func (p pgEsc) EndEscalationRun(ctx context.Context, a sqlitesqlc.EndEscalationRunParams) (int64, error) {
	return p.q.EndEscalationRun(ctx, pgsqlc.EndEscalationRunParams(a))
}

func (p pgEsc) InsertEscalationDelivery(ctx context.Context, a sqlitesqlc.InsertEscalationDeliveryParams) (int64, error) {
	return p.q.InsertEscalationDelivery(ctx, pgsqlc.InsertEscalationDeliveryParams(a))
}

func (p pgEsc) RetakeEscalationDelivery(ctx context.Context, a sqlitesqlc.RetakeEscalationDeliveryParams) (int64, error) {
	return p.q.RetakeEscalationDelivery(ctx, pgsqlc.RetakeEscalationDeliveryParams(a))
}

func (p pgEsc) FinishEscalationDelivery(ctx context.Context, a sqlitesqlc.FinishEscalationDeliveryParams) (int64, error) {
	return p.q.FinishEscalationDelivery(ctx, pgsqlc.FinishEscalationDeliveryParams(a))
}

func (p pgEsc) ListEscalationDeliveries(ctx context.Context, id string) ([]sqlitesqlc.IncidentEscalationDelivery, error) {
	rows, err := p.q.ListEscalationDeliveries(ctx, id)
	out := make([]sqlitesqlc.IncidentEscalationDelivery, len(rows))
	for i, r := range rows {
		out[i] = sqlitesqlc.IncidentEscalationDelivery(r)
	}
	return out, err
}

func (p pgEsc) ListEscalationRecoveriesDue(ctx context.Context, staleMs int64) ([]sqlitesqlc.ListEscalationRecoveriesDueRow, error) {
	rows, err := p.q.ListEscalationRecoveriesDue(ctx, staleMs)
	out := make([]sqlitesqlc.ListEscalationRecoveriesDueRow, len(rows))
	for i, r := range rows {
		out[i] = sqlitesqlc.ListEscalationRecoveriesDueRow(r)
	}
	return out, err
}

func (p pgEsc) FailInterruptedEscalationDeliveries(ctx context.Context, a sqlitesqlc.FailInterruptedEscalationDeliveriesParams) error {
	return p.q.FailInterruptedEscalationDeliveries(ctx, pgsqlc.FailInterruptedEscalationDeliveriesParams(a))
}

func (p pgEsc) CountEscalatedIncidentsSince(ctx context.Context, sinceMs int64) (int64, error) {
	return p.q.CountEscalatedIncidentsSince(ctx, sinceMs)
}

func (p pgEsc) ListAcknowledgementDelaysSince(ctx context.Context, sinceMs int64) ([]sqlitesqlc.ListAcknowledgementDelaysSinceRow, error) {
	rows, err := p.q.ListAcknowledgementDelaysSince(ctx, sinceMs)
	out := make([]sqlitesqlc.ListAcknowledgementDelaysSinceRow, len(rows))
	for i, r := range rows {
		out[i] = sqlitesqlc.ListAcknowledgementDelaysSinceRow(r)
	}
	return out, err
}

func (p pgEsc) InsertIncidentAcknowledgement(ctx context.Context, a sqlitesqlc.InsertIncidentAcknowledgementParams) (int64, error) {
	return p.q.InsertIncidentAcknowledgement(ctx, pgsqlc.InsertIncidentAcknowledgementParams(a))
}

func (p pgEsc) GetIncidentAcknowledgement(ctx context.Context, id string) (sqlitesqlc.IncidentAcknowledgement, error) {
	row, err := p.q.GetIncidentAcknowledgement(ctx, id)
	return sqlitesqlc.IncidentAcknowledgement(row), err
}

func (p pgEsc) ListIncidentAcknowledgementsByUser(ctx context.Context, userID string) ([]sqlitesqlc.IncidentAcknowledgement, error) {
	rows, err := p.q.ListIncidentAcknowledgementsByUser(ctx, userID)
	out := make([]sqlitesqlc.IncidentAcknowledgement, len(rows))
	for i, r := range rows {
		out[i] = sqlitesqlc.IncidentAcknowledgement(r)
	}
	return out, err
}
