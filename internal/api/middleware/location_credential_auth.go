package middleware

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/denisakp/ogoune/internal/domain"
	"github.com/denisakp/ogoune/internal/service"
	"github.com/denisakp/ogoune/pkg/locationcred"
	"github.com/denisakp/ogoune/pkg/problemdetail"
)

type ctxKeyLocation struct{}

// LocationCredentialAuth authenticates a remote probe by its location
// credential (spec 099, FR-015). A refusal is logged as a security event with
// the credential's public prefix only, never the credential or any body.
func LocationCredentialAuth(svc *service.LocationService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := extractBearer(r)
			refuse := func(reason string) {
				slog.Warn("probe request refused", "reason", reason, "credential_prefix", locationcred.ExtractPrefix(raw), "route", r.URL.Path)
				problemdetail.Write(w, problemdetail.New(problemUnauthorized, "Unauthorized", http.StatusUnauthorized, "invalid or revoked location credential"))
			}
			if raw == "" || svc == nil {
				refuse("missing_credential")
				return
			}
			loc, err := svc.Authenticate(r.Context(), raw)
			if err != nil {
				refuse("invalid_or_revoked")
				return
			}
			ctx := context.WithValue(r.Context(), ctxKeyLocation{}, loc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// LocationFromContext returns the authenticated probe location.
func LocationFromContext(ctx context.Context) (*domain.Location, bool) {
	l, ok := ctx.Value(ctxKeyLocation{}).(*domain.Location)
	return l, ok && l != nil
}
