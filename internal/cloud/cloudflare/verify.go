package cloudflare

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/denisakp/ogoune/internal/cloud"
)

// Verify checks the token is active, then tries to read its own policies to
// prove it is read-only (R2). A token that cannot read itself is accepted with
// ReadOnlyVerified=false.
func (p *Provider) Verify(ctx context.Context, token cloud.Secret) (cloud.VerifyResult, error) {
	env, _, err := p.get(ctx, token, "/user/tokens/verify", nil)
	if err != nil {
		return cloud.VerifyResult{}, err
	}
	var v struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := unmarshal(env.Result, &v); err != nil || v.ID == "" {
		return cloud.VerifyResult{}, perr(cloud.KindUnexpectedResponse)
	}
	if v.Status != "active" {
		return cloud.VerifyResult{}, perr(cloud.KindInvalidToken)
	}

	env, st, err := p.get(ctx, token, "/user/tokens/"+url.PathEscape(v.ID), nil)
	if err != nil {
		if st == http.StatusForbidden || st == http.StatusNotFound {
			return cloud.VerifyResult{ReadOnlyVerified: false}, nil
		}
		return cloud.VerifyResult{}, err
	}
	var t struct {
		Policies []struct {
			PermissionGroups []struct {
				Name string `json:"name"`
			} `json:"permission_groups"`
		} `json:"policies"`
	}
	if err := unmarshal(env.Result, &t); err != nil {
		return cloud.VerifyResult{}, perr(cloud.KindUnexpectedResponse)
	}
	seen := map[string]bool{}
	var groups []string
	for _, pol := range t.Policies {
		for _, g := range pol.PermissionGroups {
			l := strings.ToLower(g.Name)
			if (strings.Contains(l, "write") || strings.Contains(l, "edit")) && !seen[g.Name] {
				seen[g.Name] = true
				groups = append(groups, g.Name)
			}
		}
	}
	if len(groups) > 0 {
		sort.Strings(groups)
		return cloud.VerifyResult{}, &cloud.ProviderError{Kind: cloud.KindWriteAccess, WriteGroups: groups}
	}
	return cloud.VerifyResult{ReadOnlyVerified: true}, nil
}
