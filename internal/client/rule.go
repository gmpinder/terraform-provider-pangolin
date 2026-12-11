package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// Rule definitions
type Rule struct {
	ID         *int64 `json:"ruleId,omitempty"`
	ResourceID *int64 `json:"resourceId,omitempty"`
	Action     string `json:"action"`
	Match      string `json:"match"`
	Value      string `json:"value"`
	Priority   int32  `json:"priority"`
	Enabled    bool   `json:"enabled"`
}

// RULE_PAGE_SIZE is the page size ListRules requests; exported so test
// packages can mirror it without drift.
const RULE_PAGE_SIZE = 100

func (c *Client) CreateRule(ctx context.Context, resourceID int64, rule *Rule) (*Rule, error) {
	path := fmt.Sprintf("/resource/%d/rule", resourceID)
	data, err := c.doRequest(ctx, "PUT", path, rule)
	if err != nil {
		return nil, err
	}
	var out Rule
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) UpdateRule(ctx context.Context, resourceID int64, ruleID int64, rule *Rule) (*Rule, error) {
	path := fmt.Sprintf("/resource/%d/rule/%d", resourceID, ruleID)
	data, err := c.doRequest(ctx, "POST", path, rule)
	if err != nil {
		return nil, err
	}
	var out Rule
	err = json.Unmarshal(data, &out)
	return &out, err
}

// ListRules fetches every rule of a resource via GET /resource/{resourceId}/rules.
// The endpoint paginates with optional string query params limit (default "1000")
// and offset (default "0"), so a single request only returns the first page;
// loop with explicit limit/offset until a page comes back empty. Advance the
// offset by the number of items the page actually returned, not by the
// requested page size: a server-side clamp of limit below the requested size
// would otherwise skip items. Terminate only on an empty page.
func (c *Client) ListRules(ctx context.Context, resourceID int64) ([]Rule, error) {
	path := fmt.Sprintf("/resource/%d/rules", resourceID)

	var rules []Rule
	seen := 0
	var prevData []byte
	for {
		query := fmt.Sprintf("%s?limit=%d&offset=%d", path, RULE_PAGE_SIZE, seen)
		data, err := c.doRequest(ctx, "GET", query, nil)
		if err != nil {
			return nil, err
		}
		// A supported Pangolin version that ignores the offset param would
		// return the same page every time; fail loudly rather than loop
		// unbounded and accumulate duplicates.
		if seen > 0 && string(data) == string(prevData) {
			return nil, fmt.Errorf("rules endpoint ignored the offset param")
		}
		var page struct {
			Rules []Rule `json:"rules"`
		}
		err = json.Unmarshal(data, &page)
		if err != nil {
			return nil, err
		}
		if len(page.Rules) == 0 {
			break
		}
		// Terminate only on an empty page, never on a short page: a server-side
		// clamp of limit below the requested page size would otherwise truncate.
		// The offset advances by the items actually returned, so a short page
		// that is not empty is still followed by another request.
		rules = append(rules, page.Rules...)
		seen += len(page.Rules)
		prevData = data
	}
	return rules, nil
}

func (c *Client) GetRule(ctx context.Context, resourceID int64, ruleID int64) (*Rule, error) {
	rules, err := c.ListRules(ctx, resourceID)
	if err != nil {
		return nil, err
	}

	for _, rule := range rules {
		if rule.ID != nil && *rule.ID == ruleID {
			return &rule, nil
		}
	}
	return nil, &NotFoundError{Body: fmt.Sprintf("failed to get rule %d on resource %d", ruleID, resourceID)}
}

func (c *Client) DeleteRule(ctx context.Context, resourceID int64, ruleID int64) error {
	path := fmt.Sprintf("/resource/%d/rule/%d", resourceID, ruleID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}
