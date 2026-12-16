package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// ResourceAiProvider is one AI provider attachment on an inference resource,
// as returned by GET /resource/{resourceId}/ai-providers (openapi.yaml:14868-
// 14921). All seven fields are required in the response schema. AccessMode is
// "inherit" (the attachment uses the provider's own allow/block model lists)
// or "select" (the attachment uses the models chosen on this resource).
// Enabled is the attachment's own enabled flag; ProviderEnabled is whether the
// provider itself is enabled (aiInferenceResource.ts:338-355 selects both).
// This is a read-only shape: it carries the provider's niceId/name/type, which
// the set body below rejects.
type ResourceAiProvider struct {
	ProviderID      int    `json:"providerId"`
	Enabled         bool   `json:"enabled"`
	AccessMode      string `json:"accessMode"`
	NiceID          string `json:"niceId"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	ProviderEnabled bool   `json:"providerEnabled"`
}

// ResourceAiProviderAttachment is one entry of the POST /resource/{resourceId}/
// ai-providers body (openapi.yaml:14963-14983). The body is a strictObject
// with additionalProperties: false, so it carries only these three keys — the
// response-only fields of ResourceAiProvider (niceId, name, type,
// providerEnabled) must not ride it. providerId is required and must be a
// positive integer. accessMode ("inherit" or "select") and enabled are
// optional with server-side defaults (inherit, true), expressed here as
// omitempty pointers: nil omits the key and lets the server default apply,
// a set pointer sends the explicit value (resourceAiProviderAttachmentSchema,
// aiInferenceResource.ts:24-28).
type ResourceAiProviderAttachment struct {
	ProviderID int     `json:"providerId"`
	AccessMode *string `json:"accessMode,omitempty"`
	Enabled    *bool   `json:"enabled,omitempty"`
}

// ListResourceAiProviders issues GET /resource/{resourceId}/ai-providers
// (openapi.yaml:14839-14937, 200) and returns every AI provider attached to
// the resource. The endpoint does not paginate and takes no query
// parameters. A missing resource yields a NotFoundError ("Resource not
// found"); there is no inference-mode check on this route, so listing a
// non-inference resource returns an empty list rather than an error
// (listResourceAiProviders.ts:61-73).
func (c *Client) ListResourceAiProviders(ctx context.Context, resourceID int64) ([]ResourceAiProvider, error) {
	path := fmt.Sprintf("/resource/%d/ai-providers", resourceID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Providers []ResourceAiProvider `json:"providers"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Providers, err
}

// SetResourceAiProviders issues POST /resource/{resourceId}/ai-providers
// (openapi.yaml:14938-15012, 201) and REPLACES the resource's whole
// attachment list with attachments; an empty list clears every attachment
// (setResourceAiProviders.ts:102-113 passes requireAtLeastOne: false, so the
// clear is accepted). A nil slice is normalized to an empty one so the body
// always carries "providers": [] rather than null, which the server's
// z.array would reject.
//
// Server-side validations, verified against pangolin@1.28.3 (all 400 unless
// noted):
//
//   - The resource must exist (else 404 "Resource not found") and use mode
//     "inference" (else 400 "AI providers can only be attached to inference-
//     mode resources") (setResourceAiProviders.ts:87-100).
//   - Every providerId must exist in the resource's organization (else 400
//     "One or more AI providers were not found in this organization"), and no
//     attached provider may be disabled (else 400 "AI provider with ID %d is
//     disabled") (resolveProviderAttachments, aiInferenceResource.ts:137-148).
//   - Duplicate providerIds are not an error: normalizeAttachments keeps the
//     last entry per provider (aiInferenceResource.ts:80-100).
//
// The response data is empty; re-list with ListResourceAiProviders to read
// back the settled state.
func (c *Client) SetResourceAiProviders(ctx context.Context, resourceID int64, attachments []ResourceAiProviderAttachment) error {
	if attachments == nil {
		attachments = []ResourceAiProviderAttachment{}
	}
	path := fmt.Sprintf("/resource/%d/ai-providers", resourceID)
	body := struct {
		Providers []ResourceAiProviderAttachment `json:"providers"`
	}{Providers: attachments}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}

// AddResourceAiProvider issues POST /resource/{resourceId}/ai-providers/add
// (openapi.yaml:15013-15069, 201) with body {providerId} and attaches, or
// re-attaches, that ONE provider: the handler rewrites the whole list around
// it, keeping every other attachment's accessMode/enabled but forcing the
// target provider to accessMode "inherit" and enabled true
// (addAiProviderToResource.ts:104-118). It therefore cannot express a select
// attachment or enabled=false — a caller needing those must use
// SetResourceAiProviders read-modify-write instead. The shipped
// pangolin_resource_ai_provider resource does exactly that (add cannot
// express access_mode/enabled); this method mirrors the API surface for
// parity and is deliberately unwired (a provider-defects ledger row records
// the gap).
//
// The same 404/400 validations as SetResourceAiProviders apply (missing
// resource 404 "Resource not found"; non-inference resource 400 "AI providers
// can only be attached to inference-mode resources"; unknown or disabled
// provider 400, resolveProviderAttachments runs with requireAtLeastOne: true
// but the rewritten list always holds at least the added provider). The
// response data is empty.
func (c *Client) AddResourceAiProvider(ctx context.Context, resourceID int64, providerID int) error {
	path := fmt.Sprintf("/resource/%d/ai-providers/add", resourceID)
	body := struct {
		ProviderID int `json:"providerId"`
	}{ProviderID: providerID}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}

// RemoveResourceAiProvider issues POST /resource/{resourceId}/ai-providers/
// remove (openapi.yaml:15070-15125, 200) with body {providerId} and removes
// that one attachment. An absent attachment yields a NotFoundError
// ("AI provider is not attached to this resource",
// removeAiProviderFromResource.ts:104-113), which doRequest maps to a
// NotFoundError, so an already-gone attachment is treated as deleted.
//
// Spec drift to note: the endpoint description says "At least one provider
// must remain", but the handler calls resolveProviderAttachments with
// requireAtLeastOne: false (removeAiProviderFromResource.ts:123-127), so the
// last attachment CAN be removed and the resource left with none. The non-
// inference and unknown/disabled-provider 400s of SetResourceAiProviders also
// apply to the remaining list. The response data is empty.
func (c *Client) RemoveResourceAiProvider(ctx context.Context, resourceID int64, providerID int) error {
	path := fmt.Sprintf("/resource/%d/ai-providers/remove", resourceID)
	body := struct {
		ProviderID int `json:"providerId"`
	}{ProviderID: providerID}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}
