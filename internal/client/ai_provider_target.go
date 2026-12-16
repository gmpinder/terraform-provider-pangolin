package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// TargetListOptions are the query parameters of the limit/offset paged target
// list endpoints (GET /ai-provider/{providerId}/targets and
// GET /resource/{resourceId}/targets). Both parse the query with a strict
// schema (server/routers/target/listTargets.ts:33-46), so limit and offset are
// the only accepted parameters; zero values are left out to let the server
// defaults apply (limit 1000, offset 0).
type TargetListOptions struct {
	Limit  int
	Offset int
}

// query renders opts as a "?a=b" suffix, or "" when nothing is set.
func (opts *TargetListOptions) query() string {
	if opts == nil {
		return ""
	}
	v := url.Values{}
	if opts.Limit != 0 {
		v.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Offset != 0 {
		v.Set("offset", strconv.Itoa(opts.Offset))
	}
	return encodeQuery(v)
}

// CreateAiProviderTarget issues PUT /ai-provider/{providerId}/target (201).
// The response data is the merged target and health-check row: ID is the new
// targetId, ProviderID echoes the provider, and ResourceID is null for
// provider targets. Server-side preconditions and coercions, verified against
// pangolin@1.28.3 (server/routers/target/createTarget.ts):
//
//   - The provider must already exist and use routingMode "target" (else 400
//     "AI provider must use target routing mode") and type "custom" (else 400
//     "Only custom AI providers support targets").
//   - The site must belong to the provider's organization (else 400 "Site must
//     belong to the AI provider organization").
//   - Method is coerced to lowercase and defaults to "https"; a method outside
//     http/https is rejected 400 "AI provider target method must be http or
//     https" (createTarget.ts:239-249, :321-323).
//   - Mode is forced to "http" for provider targets (createTarget.ts:318-320);
//     sending another mode is accepted but ignored.
//   - Multiple targets per provider are allowed: a duplicate (same ip, port,
//     method, siteId) only logs a server-side warning and still inserts
//     (createTarget.ts:344-357).
//   - hcEnabled true requires a non-blank HcHostname (createTarget.ts:99-112).
//
// On the body, set only fields the create schema carries (openapi.yaml:2452-
// 2587); the server validates it with a strictObject and rejects unknown keys.
// The response's hcHeaders is a stringified JSON array, which the shared
// TargetHeaders unmarshaler decodes.
func (c *Client) CreateAiProviderTarget(ctx context.Context, providerID int64, target *Target) (*Target, error) {
	path := fmt.Sprintf("/ai-provider/%d/target", providerID)
	data, err := c.doRequest(ctx, "PUT", path, target)
	if err != nil {
		return nil, err
	}
	var out Target
	err = json.Unmarshal(data, &out)
	return &out, err
}

// ListAiProviderTargets issues GET /ai-provider/{providerId}/targets (200) and
// returns one page of the provider's targets. Unlike ListApiKeys, Pagination
// .Total here counts every target of the provider (the count query runs
// unpaginated, listTargets.ts:234-241), so it can be trusted for completeness;
// page until a page comes back empty. List items are a subset of the create
// response (no internalPort, authToken, targetHealthCheckId, orgId or health-
// check name) plus SiteType and SiteName; hcHeaders arrives as a real JSON
// array, which the shared TargetHeaders unmarshaler also handles. The action
// gating this route is listTargets (server/routers/integration.ts:1765-1770).
func (c *Client) ListAiProviderTargets(ctx context.Context, providerID int64, opts *TargetListOptions) ([]Target, *OffsetPagination, error) {
	path := fmt.Sprintf("/ai-provider/%d/targets%s", providerID, opts.query())
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}
	var wrapper struct {
		Targets    []Target         `json:"targets"`
		Pagination OffsetPagination `json:"pagination"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Targets, &wrapper.Pagination, err
}
