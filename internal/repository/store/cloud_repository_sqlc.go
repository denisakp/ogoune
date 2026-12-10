package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/repository"
	pgsqlc "github.com/denisakp/ogoune/internal/repository/sqlc/pg"
	sqlitesqlc "github.com/denisakp/ogoune/internal/repository/sqlc/sqlite"
)

// CloudConnectionRepositorySQLC implements port.CloudConnectionRepository
// (spec 100). Both dialects expose structurally identical row and parameter
// types (strings, int64 epoch milliseconds, []byte), so the sqlite types are
// built by converting the pg ones and the logic is written once per method.
type CloudConnectionRepositorySQLC struct {
	pool *pgxpool.Pool
	db   *sql.DB
	pgQ  *pgsqlc.Queries
	slQ  *sqlitesqlc.Queries
}

func NewCloudConnectionRepositorySQLC(rt SqlcRuntime) port.CloudConnectionRepository {
	r := &CloudConnectionRepositorySQLC{}
	if pool := rt.PgxPool(); pool != nil {
		r.pool, r.pgQ = pool, pgsqlc.New(pool)
	} else if db := rt.SQLiteDB(); db != nil {
		r.db, r.slQ = db, sqlitesqlc.New(db)
	}
	return r
}

func (r *CloudConnectionRepositorySQLC) unconfigured() error {
	return fmt.Errorf("cloud_connection_repository_sqlc: unconfigured runtime")
}

func mapCloudErr(err error, op string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return repository.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return repository.ErrDuplicate
	}
	low := strings.ToLower(err.Error())
	if strings.Contains(low, "unique") || strings.Contains(low, "duplicate") {
		return repository.ErrDuplicate
	}
	return fmt.Errorf("sqlc: %s: %w", op, err)
}

func msToTimePtr(ms int64) *time.Time {
	if ms <= 0 {
		return nil
	}
	t := time.UnixMilli(ms).UTC()
	return &t
}

func timePtrToMs(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.UnixMilli()
}

type cloudConnRow = pgsqlc.FindCloudConnectionByIDRow

func cloudConnFromRow(row cloudConnRow) *domain.CloudConnection {
	return &domain.CloudConnection{
		ID:               row.ID,
		Provider:         domain.CloudProvider(row.Provider),
		Name:             row.Name,
		Status:           domain.CloudConnectionStatus(row.Status),
		StatusReason:     domain.CloudStatusReason(row.StatusReason),
		ReadOnlyVerified: row.ReadOnlyVerified != 0,
		LastUsedAt:       msToTimePtr(row.LastUsedMs),
		CreatedBy:        row.CreatedBy,
		CreatedAt:        time.UnixMilli(row.CreatedMs).UTC(),
		UpdatedAt:        time.UnixMilli(row.UpdatedMs).UTC(),
	}
}

func (r *CloudConnectionRepositorySQLC) Create(ctx context.Context, c *domain.CloudConnection) error {
	if c.ID == "" {
		c.ID = domain.NewULID()
	}
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if c.Status == "" {
		c.Status = domain.CloudConnected
	}
	p := pgsqlc.CreateCloudConnectionParams{
		ID: c.ID, Provider: string(c.Provider), Name: c.Name,
		TokenEnc: c.TokenEnc, TokenFingerprint: c.TokenFingerprint,
		Status: string(c.Status), StatusReason: string(c.StatusReason),
		ReadOnlyVerified: b2i(c.ReadOnlyVerified), LastUsedMs: timePtrToMs(c.LastUsedAt),
		CreatedBy: c.CreatedBy, CreatedMs: c.CreatedAt.UnixMilli(), UpdatedMs: c.UpdatedAt.UnixMilli(),
	}
	switch {
	case r.pgQ != nil:
		return mapCloudErr(r.pgQ.CreateCloudConnection(ctx, p), "create cloud connection")
	case r.slQ != nil:
		return mapCloudErr(r.slQ.CreateCloudConnection(ctx, sqlitesqlc.CreateCloudConnectionParams(p)), "create cloud connection")
	}
	return r.unconfigured()
}

func (r *CloudConnectionRepositorySQLC) FindByID(ctx context.Context, id string) (*domain.CloudConnection, error) {
	switch {
	case r.pgQ != nil:
		row, err := r.pgQ.FindCloudConnectionByID(ctx, id)
		if err != nil {
			return nil, mapCloudErr(err, "find cloud connection")
		}
		return cloudConnFromRow(row), nil
	case r.slQ != nil:
		row, err := r.slQ.FindCloudConnectionByID(ctx, id)
		if err != nil {
			return nil, mapCloudErr(err, "find cloud connection")
		}
		return cloudConnFromRow(cloudConnRow(row)), nil
	}
	return nil, r.unconfigured()
}

func (r *CloudConnectionRepositorySQLC) List(ctx context.Context) ([]*domain.CloudConnection, error) {
	var out []*domain.CloudConnection
	switch {
	case r.pgQ != nil:
		rows, err := r.pgQ.ListCloudConnections(ctx)
		if err != nil {
			return nil, mapCloudErr(err, "list cloud connections")
		}
		for _, row := range rows {
			out = append(out, cloudConnFromRow(cloudConnRow(row)))
		}
	case r.slQ != nil:
		rows, err := r.slQ.ListCloudConnections(ctx)
		if err != nil {
			return nil, mapCloudErr(err, "list cloud connections")
		}
		for _, row := range rows {
			out = append(out, cloudConnFromRow(cloudConnRow(row)))
		}
	default:
		return nil, r.unconfigured()
	}
	return out, nil
}

func (r *CloudConnectionRepositorySQLC) ListByCreator(ctx context.Context, userID string) ([]*domain.CloudConnection, error) {
	var out []*domain.CloudConnection
	switch {
	case r.pgQ != nil:
		rows, err := r.pgQ.ListCloudConnectionsByCreator(ctx, userID)
		if err != nil {
			return nil, mapCloudErr(err, "list cloud connections by creator")
		}
		for _, row := range rows {
			out = append(out, cloudConnFromRow(cloudConnRow(row)))
		}
	case r.slQ != nil:
		rows, err := r.slQ.ListCloudConnectionsByCreator(ctx, userID)
		if err != nil {
			return nil, mapCloudErr(err, "list cloud connections by creator")
		}
		for _, row := range rows {
			out = append(out, cloudConnFromRow(cloudConnRow(row)))
		}
	default:
		return nil, r.unconfigured()
	}
	return out, nil
}

func (r *CloudConnectionRepositorySQLC) GetToken(ctx context.Context, id string) ([]byte, error) {
	switch {
	case r.pgQ != nil:
		b, err := r.pgQ.GetCloudConnectionToken(ctx, id)
		return b, mapCloudErr(err, "get cloud token")
	case r.slQ != nil:
		b, err := r.slQ.GetCloudConnectionToken(ctx, id)
		return b, mapCloudErr(err, "get cloud token")
	}
	return nil, r.unconfigured()
}

func (r *CloudConnectionRepositorySQLC) FindIDByFingerprint(ctx context.Context, provider domain.CloudProvider, fingerprint string) (string, error) {
	p := pgsqlc.CloudConnectionIDByFingerprintParams{Provider: string(provider), TokenFingerprint: fingerprint}
	switch {
	case r.pgQ != nil:
		id, err := r.pgQ.CloudConnectionIDByFingerprint(ctx, p)
		return id, mapCloudErr(err, "find cloud connection by fingerprint")
	case r.slQ != nil:
		id, err := r.slQ.CloudConnectionIDByFingerprint(ctx, sqlitesqlc.CloudConnectionIDByFingerprintParams(p))
		return id, mapCloudErr(err, "find cloud connection by fingerprint")
	}
	return "", r.unconfigured()
}

func cloudAffected(n int64, err error, op string) error {
	if err != nil {
		return mapCloudErr(err, op)
	}
	if n == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *CloudConnectionRepositorySQLC) Rename(ctx context.Context, id, name string) error {
	p := pgsqlc.RenameCloudConnectionParams{ID: id, Name: name, UpdatedMs: time.Now().UnixMilli()}
	switch {
	case r.pgQ != nil:
		n, err := r.pgQ.RenameCloudConnection(ctx, p)
		return cloudAffected(n, err, "rename cloud connection")
	case r.slQ != nil:
		n, err := r.slQ.RenameCloudConnection(ctx, sqlitesqlc.RenameCloudConnectionParams(p))
		return cloudAffected(n, err, "rename cloud connection")
	}
	return r.unconfigured()
}

func (r *CloudConnectionRepositorySQLC) ReplaceToken(ctx context.Context, c *domain.CloudConnection) error {
	p := pgsqlc.ReplaceCloudConnectionTokenParams{
		ID: c.ID, TokenEnc: c.TokenEnc, TokenFingerprint: c.TokenFingerprint,
		ReadOnlyVerified: b2i(c.ReadOnlyVerified), Status: string(c.Status),
		StatusReason: string(c.StatusReason), LastUsedMs: timePtrToMs(c.LastUsedAt),
		UpdatedMs: time.Now().UnixMilli(),
	}
	switch {
	case r.pgQ != nil:
		n, err := r.pgQ.ReplaceCloudConnectionToken(ctx, p)
		return cloudAffected(n, err, "replace cloud token")
	case r.slQ != nil:
		n, err := r.slQ.ReplaceCloudConnectionToken(ctx, sqlitesqlc.ReplaceCloudConnectionTokenParams(p))
		return cloudAffected(n, err, "replace cloud token")
	}
	return r.unconfigured()
}

func (r *CloudConnectionRepositorySQLC) SetStatus(ctx context.Context, c *domain.CloudConnection) error {
	p := pgsqlc.SetCloudConnectionStatusParams{
		ID: c.ID, Status: string(c.Status), StatusReason: string(c.StatusReason),
		ReadOnlyVerified: b2i(c.ReadOnlyVerified), LastUsedMs: timePtrToMs(c.LastUsedAt),
		UpdatedMs: time.Now().UnixMilli(),
	}
	switch {
	case r.pgQ != nil:
		n, err := r.pgQ.SetCloudConnectionStatus(ctx, p)
		return cloudAffected(n, err, "set cloud connection status")
	case r.slQ != nil:
		n, err := r.slQ.SetCloudConnectionStatus(ctx, sqlitesqlc.SetCloudConnectionStatusParams(p))
		return cloudAffected(n, err, "set cloud connection status")
	}
	return r.unconfigured()
}

func (r *CloudConnectionRepositorySQLC) Delete(ctx context.Context, id string) error {
	switch {
	case r.pool != nil:
		tx, err := r.pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		q := pgsqlc.New(r.pool).WithTx(tx)
		if _, err := q.ClearResourceOriginsConnection(ctx, id); err != nil {
			return mapCloudErr(err, "clear origins")
		}
		if err := func() error {
			n, e := q.DeleteCloudConnection(ctx, id)
			return cloudAffected(n, e, "delete cloud connection")
		}(); err != nil {
			return err
		}
		return tx.Commit(ctx)
	case r.db != nil:
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		q := sqlitesqlc.New(r.db).WithTx(tx)
		if _, err := q.ClearResourceOriginsConnection(ctx, id); err != nil {
			return mapCloudErr(err, "clear origins")
		}
		if err := func() error {
			n, e := q.DeleteCloudConnection(ctx, id)
			return cloudAffected(n, e, "delete cloud connection")
		}(); err != nil {
			return err
		}
		return tx.Commit()
	}
	return r.unconfigured()
}

// ---- origins ----

type ResourceOriginRepositorySQLC struct {
	pgQ *pgsqlc.Queries
	slQ *sqlitesqlc.Queries
}

func NewResourceOriginRepositorySQLC(rt SqlcRuntime) port.ResourceOriginRepository {
	r := &ResourceOriginRepositorySQLC{}
	if pool := rt.PgxPool(); pool != nil {
		r.pgQ = pgsqlc.New(pool)
	} else if db := rt.SQLiteDB(); db != nil {
		r.slQ = sqlitesqlc.New(db)
	}
	return r
}

type originRow = pgsqlc.ResourceOrigin

func originFromRow(row originRow) *domain.ResourceOrigin {
	return &domain.ResourceOrigin{
		ResourceID: row.ResourceID, Provider: domain.CloudProvider(row.Provider),
		ExternalKey: row.ExternalKey, ConnectionID: row.ConnectionID,
		ConnectionName: row.ConnectionName, CreatedAt: time.UnixMilli(row.CreatedMs).UTC(),
	}
}

func (r *ResourceOriginRepositorySQLC) Insert(ctx context.Context, o *domain.ResourceOrigin) error {
	if o.CreatedAt.IsZero() {
		o.CreatedAt = time.Now().UTC()
	}
	ip := pgsqlc.InsertResourceOriginParams{
		ResourceID: o.ResourceID, Provider: string(o.Provider), ExternalKey: o.ExternalKey,
		ConnectionID: o.ConnectionID, ConnectionName: o.ConnectionName, CreatedMs: o.CreatedAt.UnixMilli(),
	}
	sp := pgsqlc.DeleteStaleResourceOriginParams{Provider: string(o.Provider), ExternalKey: o.ExternalKey}
	switch {
	case r.pgQ != nil:
		if _, err := r.pgQ.DeleteStaleResourceOrigin(ctx, sp); err != nil {
			return mapCloudErr(err, "free stale origin")
		}
		return mapCloudErr(r.pgQ.InsertResourceOrigin(ctx, ip), "insert resource origin")
	case r.slQ != nil:
		if _, err := r.slQ.DeleteStaleResourceOrigin(ctx, sqlitesqlc.DeleteStaleResourceOriginParams(sp)); err != nil {
			return mapCloudErr(err, "free stale origin")
		}
		return mapCloudErr(r.slQ.InsertResourceOrigin(ctx, sqlitesqlc.InsertResourceOriginParams(ip)), "insert resource origin")
	}
	return fmt.Errorf("resource_origin_repository_sqlc: unconfigured runtime")
}

func (r *ResourceOriginRepositorySQLC) ListLive(ctx context.Context, provider domain.CloudProvider) ([]*domain.ResourceOrigin, error) {
	var out []*domain.ResourceOrigin
	switch {
	case r.pgQ != nil:
		rows, err := r.pgQ.ListLiveResourceOrigins(ctx, string(provider))
		if err != nil {
			return nil, mapCloudErr(err, "list origins")
		}
		for _, row := range rows {
			out = append(out, originFromRow(row))
		}
	case r.slQ != nil:
		rows, err := r.slQ.ListLiveResourceOrigins(ctx, string(provider))
		if err != nil {
			return nil, mapCloudErr(err, "list origins")
		}
		for _, row := range rows {
			out = append(out, originFromRow(originRow(row)))
		}
	default:
		return nil, fmt.Errorf("resource_origin_repository_sqlc: unconfigured runtime")
	}
	return out, nil
}

func (r *ResourceOriginRepositorySQLC) CountLiveByConnection(ctx context.Context, connectionID string) (int, error) {
	switch {
	case r.pgQ != nil:
		n, err := r.pgQ.CountLiveOriginsForConnection(ctx, connectionID)
		return int(n), mapCloudErr(err, "count origins")
	case r.slQ != nil:
		n, err := r.slQ.CountLiveOriginsForConnection(ctx, connectionID)
		return int(n), mapCloudErr(err, "count origins")
	}
	return 0, fmt.Errorf("resource_origin_repository_sqlc: unconfigured runtime")
}

func (r *ResourceOriginRepositorySQLC) FindByResource(ctx context.Context, resourceID string) (*domain.ResourceOrigin, error) {
	switch {
	case r.pgQ != nil:
		row, err := r.pgQ.FindResourceOriginByResource(ctx, resourceID)
		if err != nil {
			return nil, mapCloudErr(err, "find origin")
		}
		return originFromRow(originRow(row)), nil
	case r.slQ != nil:
		row, err := r.slQ.FindResourceOriginByResource(ctx, resourceID)
		if err != nil {
			return nil, mapCloudErr(err, "find origin")
		}
		return originFromRow(originRow(row)), nil
	}
	return nil, fmt.Errorf("resource_origin_repository_sqlc: unconfigured runtime")
}
