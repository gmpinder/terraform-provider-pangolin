package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// AiBudget is an AI spend budget, decoded from the raw {budget} row every AI
// budget endpoint returns. The API id field is budgetId. The six scope
// columns are the nullable target the budget applies to; all null (and an
// all-zero create body) means an org-wide budget. Timestamps are epoch
// milliseconds.
type AiBudget struct {
	ID              int     `json:"budgetId,omitempty"`
	OrgID           string  `json:"orgId,omitempty"`
	ProviderID      *int    `json:"providerId,omitempty"`
	ModelID         *int    `json:"modelId,omitempty"`
	ResourceID      *int    `json:"resourceId,omitempty"`
	SiteResourceID  *int    `json:"siteResourceId,omitempty"`
	RoleID          *int    `json:"roleId,omitempty"`
	VirtualAPIKeyID *string `json:"virtualApiKeyId,omitempty"`
	Amount          float64 `json:"amount"`
	Unit            string  `json:"unit,omitempty"`
	Period          string  `json:"period,omitempty"`
	Enforcement     string  `json:"enforcement,omitempty"`
	Enabled         *bool   `json:"enabled,omitempty"`
	CreatedAt       int64   `json:"createdAt,omitempty"`
	UpdatedAt       int64   `json:"updatedAt,omitempty"`
}

// AiBudgetCreate is the request body for PUT /org/{orgId}/ai-budget
// (openapi.yaml:18302-18361). The body is additionalProperties: false, so it
// carries no budgetId key. amount (>0) and unit (usd|tokens) are required;
// period defaults to monthly and enforcement to hard. At most one scope id
// may be set: providerId, modelId, resourceId, siteResourceId, roleId (ints)
// or virtualApiKeyId (string); sending more is rejected.
type AiBudgetCreate struct {
	ProviderID      *int    `json:"providerId,omitempty"`
	ModelID         *int    `json:"modelId,omitempty"`
	ResourceID      *int    `json:"resourceId,omitempty"`
	SiteResourceID  *int    `json:"siteResourceId,omitempty"`
	RoleID          *int    `json:"roleId,omitempty"`
	VirtualAPIKeyID *string `json:"virtualApiKeyId,omitempty"`
	Amount          float64 `json:"amount"`
	Unit            string  `json:"unit"`
	Period          string  `json:"period,omitempty"`
	Enforcement     string  `json:"enforcement,omitempty"`
	Enabled         *bool   `json:"enabled,omitempty"`
}

// AiBudgetUpdate is the request body for POST /ai-budget/{budgetId}
// (openapi.yaml:18537-18597). All fields are optional. The scope ids are
// additionally nullable there: a nil *Nullable omits the key (field
// unchanged), &Nullable[T]{Null: true} sends null and clears the scope back
// toward org-wide, and a set value re-points the budget.
type AiBudgetUpdate struct {
	ProviderID      *Nullable[int]    `json:"providerId,omitempty"`
	ModelID         *Nullable[int]    `json:"modelId,omitempty"`
	ResourceID      *Nullable[int]    `json:"resourceId,omitempty"`
	SiteResourceID  *Nullable[int]    `json:"siteResourceId,omitempty"`
	RoleID          *Nullable[int]    `json:"roleId,omitempty"`
	VirtualAPIKeyID *Nullable[string] `json:"virtualApiKeyId,omitempty"`
	Amount          *float64          `json:"amount,omitempty"`
	Unit            *string           `json:"unit,omitempty"`
	Period          *string           `json:"period,omitempty"`
	Enforcement     *string           `json:"enforcement,omitempty"`
	Enabled         *bool             `json:"enabled,omitempty"`
}

// CreateAiBudget issues PUT /org/{orgId}/ai-budget (201).
func (c *Client) CreateAiBudget(ctx context.Context, orgID string, body *AiBudgetCreate) (*AiBudget, error) {
	path := fmt.Sprintf("/org/%s/ai-budget", orgID)
	data, err := c.doRequest(ctx, "PUT", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Budget AiBudget `json:"budget"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Budget, err
}

// GetAiBudget issues GET /ai-budget/{budgetId}. A missing budget yields a
// NotFoundError.
func (c *Client) GetAiBudget(ctx context.Context, budgetID int) (*AiBudget, error) {
	path := fmt.Sprintf("/ai-budget/%d", budgetID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Budget AiBudget `json:"budget"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Budget, err
}

// UpdateAiBudget issues POST /ai-budget/{budgetId}.
func (c *Client) UpdateAiBudget(ctx context.Context, budgetID int, body *AiBudgetUpdate) (*AiBudget, error) {
	path := fmt.Sprintf("/ai-budget/%d", budgetID)
	data, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Budget AiBudget `json:"budget"`
	}
	err = json.Unmarshal(data, &wrapper)
	return &wrapper.Budget, err
}

// DeleteAiBudget issues DELETE /ai-budget/{budgetId}. A 404 arrives as a
// NotFoundError so the caller can treat an already-gone budget as deleted.
func (c *Client) DeleteAiBudget(ctx context.Context, budgetID int) error {
	path := fmt.Sprintf("/ai-budget/%d", budgetID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}

// ListAiBudgets issues GET /org/{orgId}/ai-budgets with the shared page/
// pageSize parameters (that endpoint declares no query filter).
func (c *Client) ListAiBudgets(ctx context.Context, orgID string, opts *ListOptions) ([]AiBudget, *Pagination, error) {
	path := fmt.Sprintf("/org/%s/ai-budgets%s", orgID, opts.query())
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}
	var wrapper struct {
		Budgets    []AiBudget `json:"budgets"`
		Pagination Pagination `json:"pagination"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Budgets, &wrapper.Pagination, err
}
