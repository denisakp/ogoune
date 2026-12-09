package cloudflare

import (
	"context"
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/denisakp/ogoune/internal/cloud"
	"github.com/denisakp/ogoune/internal/domain"
)

func unmarshal(raw json.RawMessage, v any) error {
	if len(raw) == 0 {
		return errEmpty
	}
	return json.Unmarshal(raw, v)
}

type emptyErr struct{}

func (emptyErr) Error() string { return "empty result" }

var errEmpty error = emptyErr{}

// run tracks the request budget of one discovery run.
type run struct {
	p        *Provider
	token    cloud.Secret
	max      int
	used     int
	exceeded bool
}

// pages walks a paginated endpoint. fn receives each page's raw result. It
// stops quietly (exceeded=true) when the request budget is spent.
func (r *run) pages(ctx context.Context, path string, perPage int, extra url.Values, fn func(json.RawMessage) error) error {
	for page := 1; ; page++ {
		if r.used >= r.max {
			r.exceeded = true
			return nil
		}
		q := url.Values{}
		for k, v := range extra {
			q[k] = v
		}
		q.Set("page", strconv.Itoa(page))
		q.Set("per_page", strconv.Itoa(perPage))
		r.used++
		env, _, err := r.p.get(ctx, r.token, path, q)
		if err != nil {
			return err
		}
		var arr []json.RawMessage
		if err := unmarshal(env.Result, &arr); err != nil {
			return perr(cloud.KindUnexpectedResponse)
		}
		if len(arr) == 0 {
			return nil
		}
		if err := fn(env.Result); err != nil {
			return err
		}
		if page >= env.ResultInfo.TotalPages {
			return nil
		}
	}
}

// Discover lists the hostnames of every zone the token can read.
func (p *Provider) Discover(ctx context.Context, token cloud.Secret, limits cloud.Limits) (cloud.Discovery, error) {
	if limits.MaxRequests <= 0 {
		limits.MaxRequests = cloud.DefaultLimits.MaxRequests
	}
	if limits.MaxItems <= 0 {
		limits.MaxItems = cloud.DefaultLimits.MaxItems
	}
	if limits.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, limits.Timeout)
		defer cancel()
	}
	r := &run{p: p, token: token, max: limits.MaxRequests}

	var zones []string
	if err := r.pages(ctx, "/zones", 50, nil, func(raw json.RawMessage) error {
		var z []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(raw, &z); err != nil {
			return perr(cloud.KindUnexpectedResponse)
		}
		for _, x := range z {
			if x.ID != "" {
				zones = append(zones, x.ID)
			}
		}
		return nil
	}); err != nil {
		return cloud.Discovery{}, err
	}

	out := cloud.Discovery{}
	wild := map[string]bool{}
	truncated := r.exceeded
zoneLoop:
	for _, zid := range zones {
		if r.exceeded {
			break
		}
		hosts := map[string]bool{}
		for _, typ := range []string{"A", "AAAA", "CNAME"} {
			err := r.pages(ctx, "/zones/"+url.PathEscape(zid)+"/dns_records", 100, url.Values{"type": {typ}}, func(raw json.RawMessage) error {
				var recs []struct {
					Name string `json:"name"`
				}
				if err := json.Unmarshal(raw, &recs); err != nil {
					return perr(cloud.KindUnexpectedResponse)
				}
				for _, rec := range recs {
					h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(rec.Name), "."))
					h = strings.TrimSpace(h)
					if h == "" {
						continue
					}
					if strings.HasPrefix(h, "*.") {
						wild[zid+":"+h] = true
						continue
					}
					hosts[h] = true
				}
				return nil
			})
			if err != nil {
				return cloud.Discovery{}, err
			}
			if r.exceeded {
				break
			}
		}
		names := make([]string, 0, len(hosts))
		for h := range hosts {
			names = append(names, h)
		}
		sort.Strings(names)
		for _, h := range names {
			if len(out.Items) >= limits.MaxItems {
				truncated = true
				break zoneLoop
			}
			out.Items = append(out.Items, domain.DiscoveredItem{
				Key:           "cloudflare:" + zid + ":" + h,
				Hostname:      h,
				ProposedTypes: cloud.ProposedTypes(),
				State:         domain.DiscoveryNew,
			})
		}
	}
	if r.exceeded {
		truncated = true
	}
	out.Truncated = truncated
	out.SkippedWildcards = len(wild)
	return out, nil
}
