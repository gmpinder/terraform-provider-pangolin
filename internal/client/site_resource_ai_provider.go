package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// ListSiteResourceAiProviders issues GET /site-resource/{siteResourceId}/
// ai-providers (openapi.yaml:27824-27922, 200) and returns every AI
// provider attached to the site resource. The response item shape is
// IDENTICAL to the public resource list — the same seven required fields
// (openapi.yaml:27853-27908; the lib query selects the same columns from the
// site attachment joined against the provider, aiInferenceResource.ts:357-
// 374) — so ResourceAiProvider is reused rather than duplicated. A missing
// site resource yields a NotFoundError ("Site resource not found",
// listSiteResourceAiProviders.ts:67-71 — note the different string from the
// public list's "Resource not found"). Like the public list route there is
// no inference-mode check: a non-inference site resource simply holds no
// attachments, so it lists as empty.
func (c *Client) ListSiteResourceAiProviders(ctx context.Context, siteResourceID int64) ([]ResourceAiProvider, error) {
	path := fmt.Sprintf("/site-resource/%d/ai-providers", siteResourceID)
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

// SetSiteResourceAiProviders issues POST /site-resource/{siteResourceId}/
// ai-providers (openapi.yaml:27923-27997, 201) and REPLACES the site
// resource's whole attachment list with attachments; an empty list clears
// every attachment (setSiteResourceAiProviders.ts:104-113 passes
// requireAtLeastOne: false, so the clear is accepted). The body is the same
// resourceAiProviderAttachmentSchema as the public set
// (aiInferenceResource.ts:24-28), so ResourceAiProviderAttachment is shared
// too. A nil slice is normalized to an empty one so the body always carries
// "providers": [] rather than null, which the server's z.array would reject.
//
// Server-side validations, verified against pangolin@1.28.3 (all 400 unless
// noted):
//
//   - The site resource must exist (else 404 "Site resource not found") and
//     use mode "inference" (else 400 "AI providers can only be attached to
//     inference-mode resources") (setSiteResourceAiProviders.ts:89-102).
//   - Every providerId must exist in the site resource's organization (else
//     400 "One or more AI providers were not found in this organization"),
//     and no attached provider may be disabled (else 400 "AI provider with
//     ID %d is disabled") (resolveProviderAttachments,
//     aiInferenceResource.ts:137-148).
//   - Duplicate providerIds are not an error: normalizeAttachments keeps the
//     last entry per provider (aiInferenceResource.ts:80-100).
//
// The site add/remove endpoints (…/ai-providers/add, …/ai-providers/remove,
// openapi.yaml:27998-28110) are deliberately NOT wrapped, for the same
// whole-list reasoning as the public pair: the ai_providers attribute writes
// whole-list through this set.
//
// Why this is the only write path that honors access_mode/enabled: the
// create body for site resources (PUT /org/{orgId}/site-resource) DOES
// accept an aiProviders array, but the server coerces every entry to
// accessMode "inherit" and enabled true — "A new site resource has no model
// selections yet, so providers always start in inherit mode; select can be
// enabled afterwards" (createSiteResource.ts:334-352) — so create-time
// attachments can never produce select/disabled state. The update body is a
// strict object with no aiProviders key (updateSiteResource.ts:45,97), so
// this set endpoint is the only way to write real accessMode/enabled values,
// which is why the provider always sets the whole list here.
//
// The response data is empty; re-list with ListSiteResourceAiProviders to
// read back the settled state. As on the public side, replacing the
// attachments prunes the site resource's model rows down to its remaining
// select-mode providers (aiInferenceResource.ts:220-224,272-312).
func (c *Client) SetSiteResourceAiProviders(ctx context.Context, siteResourceID int64, attachments []ResourceAiProviderAttachment) error {
	if attachments == nil {
		attachments = []ResourceAiProviderAttachment{}
	}
	path := fmt.Sprintf("/site-resource/%d/ai-providers", siteResourceID)
	body := struct {
		Providers []ResourceAiProviderAttachment `json:"providers"`
	}{Providers: attachments}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}
