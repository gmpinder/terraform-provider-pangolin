package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// AiModel is an AI model allow/block-list entry under an AI provider, decoded
// from the raw {model} row every AI model endpoint returns. The API id field
// is modelId. Timestamps are epoch milliseconds.
type AiModel struct {
	ID         int    `json:"modelId,omitempty"`
	ProviderID int    `json:"providerId,omitempty"`
	ModelKey   string `json:"modelKey,omitempty"`
	Name       string `json:"name,omitempty"`
	ListType   string `json:"listType,omitempty"`
	Enabled    *bool  `json:"enabled,omitempty"`
	CreatedAt  int64  `json:"createdAt,omitempty"`
	UpdatedAt  int64  `json:"updatedAt,omitempty"`
}

// AiModelCreate is the request body for PUT /ai-provider/{providerId}/model
// (openapi.yaml:17756-17779). The body is additionalProperties: false, so it
// carries no modelId key. modelKey and name are required; listType defaults
// to "allow" server-side.
type AiModelCreate struct {
	ModelKey string `json:"modelKey"`
	Name     string `json:"name"`
	Enabled  *bool  `json:"enabled,omitempty"`
	ListType string `json:"listType,omitempty"`
}

// AiModelUpdate is the request body for POST /ai-model/{modelId}
// (openapi.yaml:17918-17937). All fields are optional and a nil pointer or
// empty value omits the key, leaving the field unchanged.
type AiModelUpdate struct {
	ModelKey *string `json:"modelKey,omitempty"`
	Name     *string `json:"name,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty"`
	ListType *string `json:"listType,omitempty"`
}

// CreateAiModel issues PUT /ai-provider/{providerId}/model (201).
func (c *Client) CreateAiModel(ctx context.Context, providerID int, body *AiModelCreate) (*AiModel, error) {
	path := fmt.Sprintf("/ai-provider/%d/model", providerID)
	data, err := c.doRequest(ctx, "PUT", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Model AiModel `json:"model"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Model, err
}

// GetAiModel issues GET /ai-model/{modelId}. A missing model yields a
// NotFoundError.
func (c *Client) GetAiModel(ctx context.Context, modelID int) (*AiModel, error) {
	path := fmt.Sprintf("/ai-model/%d", modelID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Model AiModel `json:"model"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Model, err
}

// UpdateAiModel issues POST /ai-model/{modelId}.
func (c *Client) UpdateAiModel(ctx context.Context, modelID int, body *AiModelUpdate) (*AiModel, error) {
	path := fmt.Sprintf("/ai-model/%d", modelID)
	data, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Model AiModel `json:"model"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Model, err
}

// DeleteAiModel issues DELETE /ai-model/{modelId}. A 404 arrives as a
// NotFoundError so the caller can treat an already-gone model as deleted.
func (c *Client) DeleteAiModel(ctx context.Context, modelID int) error {
	path := fmt.Sprintf("/ai-model/%d", modelID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}

// ListAiModels issues GET /ai-provider/{providerId}/models with the shared
// page/pageSize/query parameters.
func (c *Client) ListAiModels(ctx context.Context, providerID int, opts *ListOptions) ([]AiModel, *Pagination, error) {
	path := fmt.Sprintf("/ai-provider/%d/models%s", providerID, opts.query())
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}
	var wrapper struct {
		Models     []AiModel  `json:"models"`
		Pagination Pagination `json:"pagination"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Models, &wrapper.Pagination, err
}
