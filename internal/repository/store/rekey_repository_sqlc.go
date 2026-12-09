package store

import (
	"context"
	"fmt"

	"github.com/denisakp/ogoune/internal/port"
	pgsqlc "github.com/denisakp/ogoune/internal/repository/sqlc/pg"
	sqlitesqlc "github.com/denisakp/ogoune/internal/repository/sqlc/sqlite"
)

// RekeyRepositorySQLC reads and compare-and-swaps raw encrypted values (spec 097).
type RekeyRepositorySQLC struct {
	pgQ     *pgsqlc.Queries
	sqliteQ *sqlitesqlc.Queries
}

func NewRekeyRepositorySQLC(rt SqlcRuntime) port.RekeyRepository {
	r := &RekeyRepositorySQLC{}
	if pool := rt.PgxPool(); pool != nil {
		r.pgQ = pgsqlc.New(pool)
	} else if db := rt.SQLiteDB(); db != nil {
		r.sqliteQ = sqlitesqlc.New(db)
	}
	return r
}

func (r *RekeyRepositorySQLC) ListEncrypted(ctx context.Context, target port.RekeyTarget, afterID string, limit int) ([]port.RekeyValue, error) {
	var out []port.RekeyValue
	switch {
	case r.pgQ != nil:
		switch target {
		case port.RekeyChannelConfig:
			rows, err := r.pgQ.ListChannelConfigsForRekey(ctx, pgsqlc.ListChannelConfigsForRekeyParams{AfterID: afterID, PageSize: int32(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				out = append(out, port.RekeyValue{ID: row.ID, Value: row.Config})
			}
		case port.RekeyCredentialPasswd, port.RekeyCredentialOptions:
			rows, err := r.pgQ.ListCredentialsForRekey(ctx, pgsqlc.ListCredentialsForRekeyParams{AfterID: afterID, PageSize: int32(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				v := row.Password
				if target == port.RekeyCredentialOptions {
					v = row.Options
				}
				out = append(out, port.RekeyValue{ID: row.ID, Value: v})
			}
		case port.RekeyTwoFactorSecret:
			rows, err := r.pgQ.ListUsersTwoFactorSecretForRekey(ctx, pgsqlc.ListUsersTwoFactorSecretForRekeyParams{AfterID: afterID, PageSize: int32(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				out = append(out, port.RekeyValue{ID: row.ID, Value: []byte(row.TwoFactorSecret)})
			}
		case port.RekeyCloudToken:
			rows, err := r.pgQ.ListCloudTokensForRekey(ctx, pgsqlc.ListCloudTokensForRekeyParams{AfterID: afterID, PageSize: int32(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				out = append(out, port.RekeyValue{ID: row.ID, Value: row.TokenEnc})
			}
		default:
			return nil, fmt.Errorf("rekey: unknown target %q", target)
		}
	case r.sqliteQ != nil:
		switch target {
		case port.RekeyChannelConfig:
			rows, err := r.sqliteQ.ListChannelConfigsForRekey(ctx, sqlitesqlc.ListChannelConfigsForRekeyParams{AfterID: afterID, PageSize: int64(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				out = append(out, port.RekeyValue{ID: row.ID, Value: row.Config})
			}
		case port.RekeyCredentialPasswd, port.RekeyCredentialOptions:
			rows, err := r.sqliteQ.ListCredentialsForRekey(ctx, sqlitesqlc.ListCredentialsForRekeyParams{AfterID: afterID, PageSize: int64(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				v := row.Password
				if target == port.RekeyCredentialOptions {
					v = row.Options
				}
				out = append(out, port.RekeyValue{ID: row.ID, Value: v})
			}
		case port.RekeyTwoFactorSecret:
			rows, err := r.sqliteQ.ListUsersTwoFactorSecretForRekey(ctx, sqlitesqlc.ListUsersTwoFactorSecretForRekeyParams{AfterID: afterID, PageSize: int64(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				out = append(out, port.RekeyValue{ID: row.ID, Value: []byte(row.TwoFactorSecret)})
			}
		case port.RekeyCloudToken:
			rows, err := r.sqliteQ.ListCloudTokensForRekey(ctx, sqlitesqlc.ListCloudTokensForRekeyParams{AfterID: afterID, PageSize: int64(limit)})
			if err != nil {
				return nil, fmt.Errorf("sqlc: list %s: %w", target, err)
			}
			for _, row := range rows {
				out = append(out, port.RekeyValue{ID: row.ID, Value: row.TokenEnc})
			}
		default:
			return nil, fmt.Errorf("rekey: unknown target %q", target)
		}
	default:
		return nil, fmt.Errorf("rekey_repository_sqlc: unconfigured runtime")
	}
	return out, nil
}

func (r *RekeyRepositorySQLC) SwapEncrypted(ctx context.Context, target port.RekeyTarget, id string, oldValue, newValue []byte) (bool, error) {
	var n int64
	var err error
	switch {
	case r.pgQ != nil:
		switch target {
		case port.RekeyChannelConfig:
			n, err = r.pgQ.SwapChannelConfigForRekey(ctx, pgsqlc.SwapChannelConfigForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		case port.RekeyCredentialPasswd:
			n, err = r.pgQ.SwapCredentialPasswordForRekey(ctx, pgsqlc.SwapCredentialPasswordForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		case port.RekeyCredentialOptions:
			n, err = r.pgQ.SwapCredentialOptionsForRekey(ctx, pgsqlc.SwapCredentialOptionsForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		case port.RekeyTwoFactorSecret:
			n, err = r.pgQ.SwapUserTwoFactorSecretForRekey(ctx, pgsqlc.SwapUserTwoFactorSecretForRekeyParams{NewValue: string(newValue), ID: id, OldValue: string(oldValue)})
		case port.RekeyCloudToken:
			n, err = r.pgQ.SwapCloudTokenForRekey(ctx, pgsqlc.SwapCloudTokenForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		default:
			return false, fmt.Errorf("rekey: unknown target %q", target)
		}
	case r.sqliteQ != nil:
		switch target {
		case port.RekeyChannelConfig:
			n, err = r.sqliteQ.SwapChannelConfigForRekey(ctx, sqlitesqlc.SwapChannelConfigForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		case port.RekeyCredentialPasswd:
			n, err = r.sqliteQ.SwapCredentialPasswordForRekey(ctx, sqlitesqlc.SwapCredentialPasswordForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		case port.RekeyCredentialOptions:
			n, err = r.sqliteQ.SwapCredentialOptionsForRekey(ctx, sqlitesqlc.SwapCredentialOptionsForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		case port.RekeyTwoFactorSecret:
			n, err = r.sqliteQ.SwapUserTwoFactorSecretForRekey(ctx, sqlitesqlc.SwapUserTwoFactorSecretForRekeyParams{NewValue: string(newValue), ID: id, OldValue: string(oldValue)})
		case port.RekeyCloudToken:
			n, err = r.sqliteQ.SwapCloudTokenForRekey(ctx, sqlitesqlc.SwapCloudTokenForRekeyParams{NewValue: newValue, ID: id, OldValue: oldValue})
		default:
			return false, fmt.Errorf("rekey: unknown target %q", target)
		}
	default:
		return false, fmt.Errorf("rekey_repository_sqlc: unconfigured runtime")
	}
	if err != nil {
		return false, fmt.Errorf("sqlc: swap %s: %w", target, err)
	}
	return n == 1, nil
}
