package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// AiProviderHeader is one extra HTTP header the Pangolin relay forwards to
// the upstream AI provider (openapi.yaml:17537-17550). Values are returned in
// plaintext on read, so the provider layer decides on sensitivity.
type AiProviderHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// AiProvider is the AI provider object returned by every AI provider
// endpoint. The API id field is providerId.
//
// ApiKey is the plaintext upstream key and appears only on single GET, create
// and update responses (includeApiKey in the pinned reference,
// server/routers/aiProvider/getAiProvider.ts); the list response omits it.
// Timestamps are epoch milliseconds.
type AiProvider struct {
	ID                   int                `json:"providerId,omitempty"`
	OrgID                string             `json:"orgId,omitempty"`
	Name                 string             `json:"name"`
	NiceID               string             `json:"niceId,omitempty"`
	Type                 string             `json:"type,omitempty"`
	UpstreamURL          *string            `json:"upstreamUrl,omitempty"`
	AuthType             string             `json:"authType,omitempty"`
	RoutingMode          string             `json:"routingMode,omitempty"`
	Capabilities         []string           `json:"capabilities,omitempty"`
	Headers              []AiProviderHeader `json:"headers,omitempty"`
	SkipTlsVerification  *bool              `json:"skipTlsVerification,omitempty"`
	Enabled              *bool              `json:"enabled,omitempty"`
	ApiKey               string             `json:"apiKey,omitempty"`
	ApiKeyLastChars      string             `json:"apiKeyLastChars,omitempty"`
	EffectiveUpstreamUrl *string            `json:"effectiveUpstreamUrl,omitempty"`
	CreatedAt            int64              `json:"createdAt,omitempty"`
	UpdatedAt            int64              `json:"updatedAt,omitempty"`
}

// AiProviderCreate is the request body for PUT /org/{orgId}/ai-provider
// (openapi.yaml:17481-17558). The body is additionalProperties: false, so it
// carries no providerId/niceId key; niceId exists only on the update body.
// name and type are required. type is one of openai, anthropic,
// googleGemini, vertexAi, bedrock, microsoftFoundry, openRouter,
// vercelAiGateway, custom and cannot be changed after create.
type AiProviderCreate struct {
	Name                string             `json:"name"`
	Type                string             `json:"type"`
	UpstreamURL         *string            `json:"upstreamUrl,omitempty"`
	ApiKey              string             `json:"apiKey,omitempty"`
	AuthType            string             `json:"authType,omitempty"`
	RoutingMode         string             `json:"routingMode,omitempty"`
	Capabilities        []string           `json:"capabilities,omitempty"`
	Headers             []AiProviderHeader `json:"headers,omitempty"`
	SkipTlsVerification *bool              `json:"skipTlsVerification,omitempty"`
	Enabled             *bool              `json:"enabled,omitempty"`
}

// AiProviderUpdate is the request body for POST /ai-provider/{providerId}
// (openapi.yaml:17630-17697). Like the create body it is additionalProperties:
// false, but it drops type (immutable) and adds niceId (^[a-zA-Z0-9-]+$ up to
// 255 chars). All fields are optional; a nil pointer omits the key and leaves
// the field unchanged. The update schema marks upstreamUrl nullable, but the
// pinned reference validates the body with an all-optional object, so this
// struct cannot express an explicit-null "clear" for it; sending a new URL is
// the verified path.
//
// capabilities and headers are lists: a nil *NullableList omits the key (list
// unchanged), NewNullableList replaces it, and ClearNullableList sends [] —
// server/routers/aiProvider/updateAiProvider.ts:199-201 and :209-212 both apply
// the list when it is present, so [] empties it. headers is the one nullable
// list in this body (openapi.yaml:17679-17692), so NullNullableList is legal
// there too. Verified caveat for capabilities: the empty array passes the body
// schema, but the follow-up cross-field check rejects it as "At least one
// capability is required" for every provider type
// (updateAiProvider.ts:148-163 with server/routers/aiProvider/validation.ts:105-125),
// so the shape can express the clear even though the pinned server refuses it;
// the create schema is stricter still.
type AiProviderUpdate struct {
	Name                string                          `json:"name,omitempty"`
	NiceID              *string                         `json:"niceId,omitempty"`
	UpstreamURL         *string                         `json:"upstreamUrl,omitempty"`
	ApiKey              *string                         `json:"apiKey,omitempty"`
	AuthType            *string                         `json:"authType,omitempty"`
	RoutingMode         *string                         `json:"routingMode,omitempty"`
	Capabilities        *NullableList[string]           `json:"capabilities,omitempty"`
	Headers             *NullableList[AiProviderHeader] `json:"headers,omitempty"`
	SkipTlsVerification *bool                           `json:"skipTlsVerification,omitempty"`
	Enabled             *bool                           `json:"enabled,omitempty"`
}

// CreateAiProvider issues PUT /org/{orgId}/ai-provider (201). The response
// carries the plaintext apiKey.
func (c *Client) CreateAiProvider(ctx context.Context, orgID string, body *AiProviderCreate) (*AiProvider, error) {
	path := fmt.Sprintf("/org/%s/ai-provider", orgID)
	data, err := c.doRequest(ctx, "PUT", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Provider AiProvider `json:"provider"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Provider, err
}

// GetAiProvider issues GET /ai-provider/{providerId}. The response carries the
// plaintext apiKey; a missing provider yields a NotFoundError.
func (c *Client) GetAiProvider(ctx context.Context, providerID int) (*AiProvider, error) {
	path := fmt.Sprintf("/ai-provider/%d", providerID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Provider AiProvider `json:"provider"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Provider, err
}

// GetAiProviderByNiceID issues GET /org/{orgId}/ai-provider/{niceId}. niceId
// is unique per organization and the response has the same single-provider
// shape as GetAiProvider, including the plaintext apiKey.
func (c *Client) GetAiProviderByNiceID(ctx context.Context, orgID string, niceID string) (*AiProvider, error) {
	path := fmt.Sprintf("/org/%s/ai-provider/%s", orgID, url.PathEscape(niceID))
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Provider AiProvider `json:"provider"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Provider, err
}

// UpdateAiProvider issues POST /ai-provider/{providerId}. The response carries
// the plaintext apiKey.
func (c *Client) UpdateAiProvider(ctx context.Context, providerID int, body *AiProviderUpdate) (*AiProvider, error) {
	path := fmt.Sprintf("/ai-provider/%d", providerID)
	data, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Provider AiProvider `json:"provider"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Provider, err
}

// DeleteAiProvider issues DELETE /ai-provider/{providerId}. The endpoint takes
// no request body. A 404 arrives as a NotFoundError so the caller can treat an
// already-gone provider as deleted.
func (c *Client) DeleteAiProvider(ctx context.Context, providerID int) error {
	path := fmt.Sprintf("/ai-provider/%d", providerID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}

// ListAiProviders issues GET /org/{orgId}/ai-providers with the shared page/
// pageSize/query parameters. apiKey is absent from list items; use
// GetAiProvider for it.
func (c *Client) ListAiProviders(ctx context.Context, orgID string, opts *ListOptions) ([]AiProvider, *Pagination, error) {
	path := fmt.Sprintf("/org/%s/ai-providers%s", orgID, opts.query())
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}
	var wrapper struct {
		Providers  []AiProvider `json:"providers"`
		Pagination Pagination   `json:"pagination"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Providers, &wrapper.Pagination, err
}
