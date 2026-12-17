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
// Why this is the only write path that honors access_mode/enabled: the
// create body for resources (PUT /org/{orgId}/resource) DOES accept an
// aiProviders array, but the server coerces every entry to accessMode
// "inherit" and enabled true — "A new resource has no model selections yet,
// so providers always start in inherit mode; select can be enabled
// afterwards" (createResource.ts:372-384) — so create-time attachments can
// never produce select/disabled state. The update body is a strict object
// with no aiProviders key, so this set endpoint is the only way to write
// real accessMode/enabled values, which is why the provider always sets the
// whole list here.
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
