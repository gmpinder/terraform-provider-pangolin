package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// ApiKey is an organization Integration API key, decoded both from the items
// of GET /org/{orgId}/api-keys and from the bare key object that
// PUT /org/{orgId}/api-key returns as data (no wrapper; openapi.yaml:30346-30365).
// OrgID is present on list items only. ID is the server-generated apiKeyId
// (server/routers/apiKeys/createOrgApiKey.ts:99). Every route in this family
// is root-key gated server-side (verifyApiKeyIsRoot,
// server/routers/integration.ts:1395-1433), which the client does not model.
//
// Secret is the plaintext key — the wire field is apiKey — and is returned
// ONLY by the create call (createOrgApiKey.ts:121-128); the server stores a
// hash alone (createOrgApiKey.ts:101) and no other endpoint ever returns it,
// so callers must persist it at create time. It is only the secret half of
// the composite bearer token <apiKeyId>.<secret> the Integration API
// authenticates with: the server splits the Bearer token on "." and
// argon2-verifies the second half against the stored hash
// (server/middlewares/integration/verifyApiKey.ts:24-46,
// server/auth/password.ts:3-14), so the bare Secret
// alone cannot authenticate — pair it with ID via BearerToken. CreatedAt is
// an ISO-8601 string (moment().toISOString(), createOrgApiKey.ts:103, e.g.
// "2026-12-15T05:12:17.820Z"), not the epoch milliseconds VirtualApiKey uses.
// There is no update endpoint for the key itself: name is immutable and only
// the granted actions are mutable (SetApiKeyActions). A newly created key
// holds zero granted actions (createOrgApiKey.ts:105-118 inserts the key and
// its org association only).
type ApiKey struct {
	ID        string `json:"apiKeyId,omitempty"`
	OrgID     string `json:"orgId,omitempty"`
	Name      string `json:"name,omitempty"`
	LastChars string `json:"lastChars,omitempty"`
	Secret    string `json:"apiKey,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// BearerToken returns the composite bearer token the Integration API
// authenticates with: ID + "." + Secret, i.e. "<apiKeyId>.<secret>". The
// server splits the Bearer token on "." — looking the first half up as
// apiKeys.apiKeyId and argon2-verifying the second half against apiKeyHash,
// answering 401 "Invalid API key" on either miss
// (server/middlewares/integration/verifyApiKey.ts:24-46,
// server/auth/password.ts:3-14) — so the bare
// Secret alone cannot authenticate. Only the create response ever hands out
// both halves (createOrgApiKey.ts:121-128); list items carry ID but never
// Secret (openapi.yaml:30261-30281), so calling this on a listed key yields
// an unusable token. Neither half can contain the separator: the id is
// generateId(15) over the alphabet a-z0-9 and the secret is
// generateIdFromEntropySize(25), base32 lowercase without padding
// (createOrgApiKey.ts:99-100, server/auth/sessions/app.ts:220-228).
func (k ApiKey) BearerToken() string {
	return ApiKeyBearerToken(k.ID, k.Secret)
}

// ApiKeyBearerToken assembles the composite bearer token <apiKeyId>.<secret>
// from the two halves the server generates and returns separately
// (createOrgApiKey.ts:99-100, :121-128). This is the single definition of
// the wire format; ApiKey.BearerToken is the convenience method for a key
// carrying both halves, and callers holding only the id and a bare secret
// (e.g. normalizing a stored credential) use this directly.
func ApiKeyBearerToken(apiKeyID, secret string) string {
	return apiKeyID + "." + secret
}

// ApiKeyCreate is the request body for PUT /org/{orgId}/api-key
// (openapi.yaml:30326-30337). Name is the only field and is required; the
// server enforces 1-255 characters (z.string().min(1).max(255),
// server/routers/apiKeys/createOrgApiKey.ts:23-25).
type ApiKeyCreate struct {
	Name string `json:"name"`
}

// ApiKeyAction is one action granted to an API key, decoded from the items of
// GET /org/{orgId}/api-key/{apiKeyId}/actions (openapi.yaml:30126-30134).
type ApiKeyAction struct {
	ActionID string `json:"actionId"`
}

// OffsetPagination is the {total,limit,offset} block the two API key list
// endpoints return (openapi.yaml:30135-30147, 30282-30294). It is not the
// {total,pageSize,page} block Pagination models, so it gets its own type.
// Total counts the items the page actually returned, not an org-wide count
// (listOrgApiKeys.ts:127-131 and listApiKeyActions.ts:119-123 both compute it
// from the page), so a caller paging for completeness must iterate until a
// page comes back empty rather than trust Total.
type OffsetPagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// ApiKeyListOptions are the query parameters of GET /org/{orgId}/api-keys and
// GET /org/{orgId}/api-key/{apiKeyId}/actions. Both endpoints parse the query
// with z.strictObject (server/routers/apiKeys/listOrgApiKeys.ts:14-27,
// listApiKeyActions.ts:18-31), so limit and offset are the only accepted
// parameters; zero values are left out to let the server defaults apply
// (limit 1000, offset 0).
type ApiKeyListOptions struct {
	Limit  int
	Offset int
}

// query renders opts as a "?a=b" suffix, or "" when nothing is set.
func (opts *ApiKeyListOptions) query() string {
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

// CreateApiKey issues PUT /org/{orgId}/api-key. The response data is the bare
// key object, with no wrapper. The server answers 201 (HttpCode.CREATED,
// createOrgApiKey.ts:132, sent via server/lib/response.ts:8) although
// openapi.yaml:30339 records 200; doRequest accepts either. Secret carries
// the plaintext key and no other endpoint ever returns it again, so the
// create response is the only place both halves of the composite bearer
// token <apiKeyId>.<secret> are ever handed out — assemble the credential
// that can authenticate with BearerToken (or ApiKeyBearerToken).
func (c *Client) CreateApiKey(ctx context.Context, orgID string, body *ApiKeyCreate) (*ApiKey, error) {
	path := fmt.Sprintf("/org/%s/api-key", orgID)
	data, err := c.doRequest(ctx, "PUT", path, body)
	if err != nil {
		return nil, err
	}
	var out ApiKey
	err = json.Unmarshal(data, &out)
	return &out, err
}

// ListApiKeys issues GET /org/{orgId}/api-keys (200). Only non-root keys are
// listed (the isRoot=false filter, listOrgApiKeys.ts:43). The Integration API
// has no single-key GET, so this list is the only read path: list and filter
// by ID to look one key up. Total counts the returned page only, so page
// until a page comes back empty.
func (c *Client) ListApiKeys(ctx context.Context, orgID string, opts *ApiKeyListOptions) ([]ApiKey, *OffsetPagination, error) {
	path := fmt.Sprintf("/org/%s/api-keys%s", orgID, opts.query())
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}
	var wrapper struct {
		ApiKeys    []ApiKey         `json:"apiKeys"`
		Pagination OffsetPagination `json:"pagination"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.ApiKeys, &wrapper.Pagination, err
}

// ListApiKeyActions issues GET /org/{orgId}/api-key/{apiKeyId}/actions (200),
// listing the actions granted to the key. A key with no granted actions
// answers an empty actions array, not 404 — the handler has no miss path
// (listApiKeyActions.ts:112-129 queries by apiKeyId and returns whatever rows
// exist). Total counts the returned page only, so page until a page comes
// back empty for completeness.
func (c *Client) ListApiKeyActions(ctx context.Context, orgID string, apiKeyID string, opts *ApiKeyListOptions) ([]ApiKeyAction, *OffsetPagination, error) {
	path := fmt.Sprintf("/org/%s/api-key/%s/actions%s", orgID, url.PathEscape(apiKeyID), opts.query())
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}
	var wrapper struct {
		Actions    []ApiKeyAction   `json:"actions"`
		Pagination OffsetPagination `json:"pagination"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Actions, &wrapper.Pagination, err
}

// SetApiKeyActions issues POST /org/{orgId}/api-key/{apiKeyId}/actions (200,
// data {} — nothing to decode). This REPLACES the key's whole action set: the
// server diffs the posted ids against the granted ones, removing those no
// longer listed and adding the rest (setApiKeyActions.ts:142-186), so a
// partial list revokes everything not listed. actionIDs must be non-empty:
// the checked-in openapi.yaml caps the body at minItems: 1, maxItems: 1
// (openapi.yaml:30189-30194), but the running server accepts any non-empty
// array of strings (z.tuple([z.string()], z.string()), setApiKeyActions.ts:51-55,
// deduplicated). An empty array is rejected 400 ("expected string, received
// undefined at actionIds[0]"); an unknown id is rejected 400 "One or more
// actions do not exist" (setApiKeyActions.ts:110-122).
func (c *Client) SetApiKeyActions(ctx context.Context, orgID string, apiKeyID string, actionIDs []string) error {
	path := fmt.Sprintf("/org/%s/api-key/%s/actions", orgID, url.PathEscape(apiKeyID))
	payload := struct {
		ActionIDs []string `json:"actionIds"`
	}{ActionIDs: actionIDs}
	_, err := c.doRequest(ctx, "POST", path, payload)
	return err
}

// DeleteApiKey issues DELETE /org/{orgId}/api-key/{apiKeyId} (200, data null).
// A missing key yields a NotFoundError ("API Key with ID ... not found",
// deleteApiKey.ts:56-63) that doRequest maps for you, so callers can treat an
// already-gone key as deleted. Note this route deletes the key outright and
// does not scope the delete by orgId (deleteApiKey.ts:48-65); the UI-route
// handler deleteOrgApiKey.ts instead detaches the key from one org and deletes
// it only once no org references it (deleteOrgApiKey.ts:66-84).
func (c *Client) DeleteApiKey(ctx context.Context, orgID string, apiKeyID string) error {
	path := fmt.Sprintf("/org/%s/api-key/%s", orgID, url.PathEscape(apiKeyID))
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}
