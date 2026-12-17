package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// ResourceAiModel is one model-selection row on an inference resource, as
// returned by GET /resource/{resourceId}/ai-models (openapi.yaml:14564-
// 14646). All six fields are required in the response schema. ListType is
// "allow" or "block": which of the owning provider's lists the resource
// selected the model onto. Enabled is the catalog model's own enabled flag
// (listResourceAiModels.ts:18-31 selects it from the ai_models row).
type ResourceAiModel struct {
	ModelID    int    `json:"modelId"`
	ListType   string `json:"listType"`
	ModelKey   string `json:"modelKey"`
	Name       string `json:"name"`
	ProviderID int    `json:"providerId"`
	Enabled    bool   `json:"enabled"`
}

// ResourceAiModelEntry is one entry of the POST /resource/{resourceId}/
// ai-models body (openapi.yaml:14672-14692). Both keys are required per
// entry with no server-side defaults — unlike the add endpoint, whose
// listType is optional and defaults to "allow" (openapi.yaml:14748-14753) —
// because the set body's resourceAiModelEntrySchema has none
// (aiInferenceResource.ts:40-43). ListType is "allow" or "block" and must
// match the model's catalog entry on the owning provider.
type ResourceAiModelEntry struct {
	ModelID  int    `json:"modelId"`
	ListType string `json:"listType"`
}

// ListResourceAiModels issues GET /resource/{resourceId}/ai-models
// (openapi.yaml:14564-14646, 200) and returns the resource's model
// selections. The route inner-joins the resource's selection rows against
// the ai_models catalog (listResourceAiModels.ts:18-31), so a selection
// whose catalog model was deleted simply disappears from the list. There is
// no inference-mode or select-mode eligibility check on this route, and a
// missing resource yields a NotFoundError ("Resource not found",
// listResourceAiModels.ts:79-83). The endpoint does not paginate and takes
// no query parameters.
func (c *Client) ListResourceAiModels(ctx context.Context, resourceID int64) ([]ResourceAiModel, error) {
	path := fmt.Sprintf("/resource/%d/ai-models", resourceID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Models []ResourceAiModel `json:"models"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Models, err
}

// SetResourceAiModels issues POST /resource/{resourceId}/ai-models
// (openapi.yaml:14647-14718, 201) and REPLACES the resource's whole model
// selection with models; an empty list clears it. A nil slice is normalized
// to an empty one so the body always carries "models": [] rather than null,
// which the server's z.array would reject. The body is a strictObject with
// additionalProperties: false (setResourceAiModels.ts:21-23).
//
// The eligibility checks run even for an empty list
// (assertPublicModelListApiEligible, aiInferenceResource.ts:526-549): the
// resource must use mode "inference" (else 400 "AI model lists are only
// supported on inference-mode resources") and hold at least one attached
// provider in select mode (else 400 "Set at least one attached AI provider
// to select mode before managing model lists").
//
// Entry validation (assertPublicResourceModelEntriesValid,
// aiInferenceResource.ts:583-617,670-721; all 400): every modelId must
// exist and belong to a select-mode provider attached to this resource
// ("One or more model IDs do not exist or do not belong to a select-mode
// provider on this resource"), each listType must match the model's catalog
// entry (`Model %d must use listType "%s" to match the provider catalog
// entry`), and no model may be disabled on its provider
// (`Model %d is disabled on its provider`). Duplicate modelIds are not an
// error: the handler keeps the last entry per model
// (setResourceAiModels.ts:97-102).
//
// The response data is empty; re-list with ListResourceAiModels to read
// back the settled state.
//
// The add/remove model endpoints (POST .../ai-models/add,
// .../ai-models/remove, openapi.yaml:14719-14838) are deliberately NOT
// wrapped: add is insert-only (409 "Model already assigned to resource",
// addAiModelToResource.ts:120-121) and remove is single-row — neither fits
// the whole-list write the ai_models attribute performs through this set.
// Do not re-add them reflexively.
//
// Pruning interaction: the server deletes a resource's model rows when its
// attachments lose select mode (setPublicResourceAiProviders →
// prunePublicResourceModelsToSelectProviders, aiInferenceResource.ts:193-
// 197,230-270), so rows can vanish between writes; ListResourceAiModels
// surfacing a miss as ordinary drift rather than an error matches that
// behavior.
func (c *Client) SetResourceAiModels(ctx context.Context, resourceID int64, models []ResourceAiModelEntry) error {
	if models == nil {
		models = []ResourceAiModelEntry{}
	}
	path := fmt.Sprintf("/resource/%d/ai-models", resourceID)
	body := struct {
		Models []ResourceAiModelEntry `json:"models"`
	}{Models: models}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}
