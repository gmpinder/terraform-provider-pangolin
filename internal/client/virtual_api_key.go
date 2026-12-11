package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// VirtualApiKey is a manual virtual API key, decoded from the {virtualApiKey}
// wrapper the key endpoints return. The API id field is virtualApiKeyId, an
// 8-character string. ResourceIDs carries the resource assignments the API
// nests inside the key object (server/routers/virtualApiKey/getVirtualApiKey.ts:79-84).
//
// Secret is the plaintext key. It is present only on create and single GET
// responses (toPublicVirtualApiKey with includeSecret,
// server/lib/virtualApiKey.ts); update and list responses omit it. ExpiresAt
// and LastUsedAt are epoch milliseconds or null.
type VirtualApiKey struct {
	ID              string  `json:"virtualApiKeyId,omitempty"`
	OrgID           string  `json:"orgId,omitempty"`
	Kind            string  `json:"kind,omitempty"`
	UserID          *string `json:"userId,omitempty"`
	Name            string  `json:"name,omitempty"`
	Description     *string `json:"description,omitempty"`
	LastChars       string  `json:"lastChars,omitempty"`
	AllResources    bool    `json:"allResources,omitempty"`
	ResourceIDs     []int   `json:"resourceIds,omitempty"`
	Secret          string  `json:"secret,omitempty"`
	ExpiresAt       *int64  `json:"expiresAt,omitempty"`
	LastUsedAt      *int64  `json:"lastUsedAt,omitempty"`
	CreatedAt       int64   `json:"createdAt,omitempty"`
	CreatedByUserID string  `json:"createdByUserId,omitempty"`
}

// VirtualApiKeyCreate is the request body for PUT /org/{orgId}/virtual-api-key
// (openapi.yaml:18632-18675). The body is additionalProperties: false, so it
// carries no virtualApiKeyId key. name is required; allResources defaults to
// false server-side and emails to []. emails accepts at most 20 entries.
// The pinned server rejects allResources=false with no resourceIds: "Select
// at least one public inference resource, or enable all public inference
// resources" (server/routers/virtualApiKey/validation.ts:54-61). While
// allResources is true it ignores resourceIds and stores []
// (server/routers/virtualApiKey/createVirtualApiKey.ts:119).
// SendEmail/SendToAttributedUser trigger outbound mail on create, so callers
// that only manage state should leave them at the default.
type VirtualApiKeyCreate struct {
	Name                 string   `json:"name"`
	Description          *string  `json:"description,omitempty"`
	UserID               *string  `json:"userId,omitempty"`
	AllResources         *bool    `json:"allResources,omitempty"`
	ResourceIDs          []int    `json:"resourceIds,omitempty"`
	ValidForSeconds      *int     `json:"validForSeconds,omitempty"`
	SendEmail            *bool    `json:"sendEmail,omitempty"`
	SendToAttributedUser *bool    `json:"sendToAttributedUser,omitempty"`
	Emails               []string `json:"emails,omitempty"`
}

// VirtualApiKeyUpdate is the request body for
// POST /virtual-api-key/{virtualApiKeyId} (openapi.yaml:18784-18825). All
// fields are optional. description, userId and validForSeconds are nullable
// there: a nil *Nullable omits the key (field unchanged) while
// &Nullable[T]{Null: true} sends null and clears the field (clears the
// attribution or the expiry). resourceIds and emails are lists: a nil
// *NullableList omits the key (assignments unchanged), &NullableList[int]{}
// sends [] and clears them, which a plain []int `json:"resourceIds,omitempty"`
// cannot express. The pinned reference consults `body.resourceIds !==
// undefined` only when allResources resolves false
// (server/routers/virtualApiKey/updateVirtualApiKey.ts:135-140), so []
// really does empty the assignments; while allResources is true the server
// ignores body.resourceIds entirely and stores []
// (updateVirtualApiKey.ts:135-137). Sending an empty resourceIds while
// allResources resolves false is rejected in the pinned tree with "Select
// at least one public inference resource, or enable all public inference
// resources" (server/lib/virtualApiKey.ts:78-83, assertManualKeyResourcesInOrg
// called at updateVirtualApiKey.ts:143-147). null is rejected for both lists:
// resourceIds by the shared schema (server/routers/virtualApiKey/validation.ts:3-5,
// optional but not nullable), emails by its field at validation.ts:10
// (optional with a [] default, not nullable) — use ClearNullableList, never
// NullNullableList. emails are recipients for the
// optional outbound mail rather than stored state
// (updateVirtualApiKey.ts:157-162). The response omits the secret.
type VirtualApiKeyUpdate struct {
	Name                 *string               `json:"name,omitempty"`
	Description          *Nullable[string]     `json:"description,omitempty"`
	UserID               *Nullable[string]     `json:"userId,omitempty"`
	AllResources         *bool                 `json:"allResources,omitempty"`
	ResourceIDs          *NullableList[int]    `json:"resourceIds,omitempty"`
	ValidForSeconds      *Nullable[int]        `json:"validForSeconds,omitempty"`
	SendEmail            *bool                 `json:"sendEmail,omitempty"`
	SendToAttributedUser *bool                 `json:"sendToAttributedUser,omitempty"`
	Emails               *NullableList[string] `json:"emails,omitempty"`
}

// VirtualApiKeyListOptions are the query parameters of
// GET /org/{orgId}/virtual-api-keys. page is 1-based and pageSize defaults to
// 20 server-side. Unlike the AI list endpoints the free-text filter is named
// search; userId and resourceId narrow to attributed keys and keys bound to
// one resource.
type VirtualApiKeyListOptions struct {
	Page       int
	PageSize   int
	Search     string
	UserID     string
	ResourceID int
}

// query renders opts as a "?a=b" suffix, or "" when nothing is set.
func (opts *VirtualApiKeyListOptions) query() string {
	if opts == nil {
		return ""
	}
	v := pageValues(opts.Page, opts.PageSize)
	if opts.Search != "" {
		v.Set("search", opts.Search)
	}
	if opts.UserID != "" {
		v.Set("userId", opts.UserID)
	}
	if opts.ResourceID != 0 {
		v.Set("resourceId", strconv.Itoa(opts.ResourceID))
	}
	return encodeQuery(v)
}

// CreateVirtualApiKey issues PUT /org/{orgId}/virtual-api-key (201). The
// response carries the plaintext secret under Secret; later reads of the same
// shape carry it too, but update and list responses do not.
func (c *Client) CreateVirtualApiKey(ctx context.Context, orgID string, body *VirtualApiKeyCreate) (*VirtualApiKey, error) {
	path := fmt.Sprintf("/org/%s/virtual-api-key", orgID)
	data, err := c.doRequest(ctx, "PUT", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		VirtualApiKey VirtualApiKey `json:"virtualApiKey"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.VirtualApiKey, err
}

// GetVirtualApiKey issues GET /virtual-api-key/{virtualApiKeyId}, including
// the decrypted secret. A missing key yields a NotFoundError.
func (c *Client) GetVirtualApiKey(ctx context.Context, virtualAPIKeyID string) (*VirtualApiKey, error) {
	path := fmt.Sprintf("/virtual-api-key/%s", url.PathEscape(virtualAPIKeyID))
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		VirtualApiKey VirtualApiKey `json:"virtualApiKey"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.VirtualApiKey, err
}

// UpdateVirtualApiKey issues POST /virtual-api-key/{virtualApiKeyId}. The
// response omits the secret; the previously read Secret value must be kept.
func (c *Client) UpdateVirtualApiKey(ctx context.Context, virtualAPIKeyID string, body *VirtualApiKeyUpdate) (*VirtualApiKey, error) {
	path := fmt.Sprintf("/virtual-api-key/%s", url.PathEscape(virtualAPIKeyID))
	data, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		VirtualApiKey VirtualApiKey `json:"virtualApiKey"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.VirtualApiKey, err
}

// DeleteVirtualApiKey issues DELETE /virtual-api-key/{virtualApiKeyId} (a
// hard delete). A 404 arrives as a NotFoundError so the caller can treat an
// already-gone key as deleted.
func (c *Client) DeleteVirtualApiKey(ctx context.Context, virtualAPIKeyID string) error {
	path := fmt.Sprintf("/virtual-api-key/%s", url.PathEscape(virtualAPIKeyID))
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}

// ListVirtualApiKeys issues GET /org/{orgId}/virtual-api-keys. Only manual
// keys are listed and no response item carries the secret.
func (c *Client) ListVirtualApiKeys(ctx context.Context, orgID string, opts *VirtualApiKeyListOptions) ([]VirtualApiKey, *Pagination, error) {
	path := fmt.Sprintf("/org/%s/virtual-api-keys%s", orgID, opts.query())
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}
	var wrapper struct {
		VirtualApiKeys []VirtualApiKey `json:"virtualApiKeys"`
		Pagination     Pagination      `json:"pagination"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.VirtualApiKeys, &wrapper.Pagination, err
}
