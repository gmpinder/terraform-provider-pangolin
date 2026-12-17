package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// ResourcePolicy is the detail block returned by
// GET /resource-policy/{resourcePolicyId} (openapi.yaml:12771-12996). The
// handler selects exactly these keys from the policy row left-joined against
// its password, pincode, header-auth, role, user, whitelist and rule
// attachments (getResourcePolicy.ts:60-163), typed by
// ResourcePolicyDetailSchema (types.ts:167-257). Every key is required in
// the response; IdpID, PasswordID, PincodeID and HeaderAuth arrive as JSON
// null when unset, and Roles, Users, EmailWhitelist and Rules are always
// present, empty arrays included.
type ResourcePolicy struct {
	ID                    *int64                         `json:"resourcePolicyId,omitempty"`
	NiceID                *string                        `json:"niceId,omitempty"`
	Name                  *string                        `json:"name,omitempty"`
	Sso                   *bool                          `json:"sso,omitempty"`
	ApplyRules            *bool                          `json:"applyRules,omitempty"`
	EmailWhitelistEnabled *bool                          `json:"emailWhitelistEnabled,omitempty"`
	MtlsEnabled           *bool                          `json:"mtlsEnabled,omitempty"`
	IdpID                 *int64                         `json:"idpId,omitempty"`
	PasswordID            *int64                         `json:"passwordId,omitempty"`
	PincodeID             *int64                         `json:"pincodeId,omitempty"`
	HeaderAuth            *ResourcePolicyHeaderAuth      `json:"headerAuth,omitempty"`
	Roles                 []ResourcePolicyRole           `json:"roles"`
	Users                 []ResourcePolicyUser           `json:"users"`
	EmailWhitelist        []ResourcePolicyWhitelistEmail `json:"emailWhiteList"`
	Rules                 []ResourcePolicyRule           `json:"rules"`
}

// ResourcePolicyHeaderAuth is the header-authentication credential attached
// to a policy, null on the wire when none is set. The wire key
// "extendedCompability" is the server's own spelling of the DB column
// extendedCompatibility (getResourcePolicy.ts:72-76, types.ts:188), not a
// typo in this client.
type ResourcePolicyHeaderAuth struct {
	ID                  *int64 `json:"id,omitempty"`
	ExtendedCompability *bool  `json:"extendedCompability,omitempty"`
}

// ResourcePolicyRole is one role granted access through the policy.
type ResourcePolicyRole struct {
	RoleID *int64  `json:"roleId,omitempty"`
	Name   *string `json:"name,omitempty"`
}

// ResourcePolicyUser is one user granted access through the policy. Email,
// Name and IdpName are nullable on the wire.
type ResourcePolicyUser struct {
	UserID   *string `json:"userId,omitempty"`
	Email    *string `json:"email,omitempty"`
	Name     *string `json:"name,omitempty"`
	Username *string `json:"username,omitempty"`
	Type     *string `json:"type,omitempty"`
	IdpName  *string `json:"idpName,omitempty"`
}

// ResourcePolicyWhitelistEmail is one one-time-password email allowed on the
// policy (wire key "emailWhiteList", openapi.yaml:12904-12920).
type ResourcePolicyWhitelistEmail struct {
	WhiteListID *int64  `json:"whiteListId,omitempty"`
	Email       *string `json:"email,omitempty"`
}

// ResourcePolicyRule is one access rule of a resource policy. It serves both
// directions: GetResourcePolicy decodes it from the response, where all six
// keys are required (openapi.yaml:12921-12966), and SetResourcePolicyRules
// encodes it into the request body, where ruleId and enabled are optional
// (openapi.yaml:16988-17029) — hence the pointers with omitempty.
//
// Action is one of ACCEPT, DROP, PASS and Match one of ASN, CIDR, COUNTRY,
// COUNTRY_IS_NOT, IP, METHOD, PATH, REGION (openapi.yaml:12937-12955).
type ResourcePolicyRule struct {
	RuleID   *int64 `json:"ruleId,omitempty"`
	Enabled  *bool  `json:"enabled,omitempty"`
	Priority int32  `json:"priority"`
	Action   string `json:"action"`
	Match    string `json:"match"`
	Value    string `json:"value"`
}

// GetResourcePolicy issues GET /resource-policy/{resourcePolicyId}
// (openapi.yaml:12771-12996) and decodes the policy detail, including its
// rules. A missing policy yields a NotFoundError: the server answers 404
// "Resource policy not found" (getResourcePolicy.ts:228-232).
func (c *Client) GetResourcePolicy(ctx context.Context, policyID int64) (*ResourcePolicy, error) {
	path := fmt.Sprintf("/resource-policy/%d", policyID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var out ResourcePolicy
	err = json.Unmarshal(data, &out)
	return &out, err
}

// SetResourcePolicyRules issues POST /resource-policy/{resourcePolicyId}/rules
// (openapi.yaml:16965-17059) and REPLACES the policy's whole rule set: it
// writes applyRules and then, in one transaction, updates the incoming rules
// that carry a ruleId, inserts the ones without, and deletes every existing
// rule whose ruleId is absent from the body
// (setResourcePolicyRules.ts:182-259). An empty rules list therefore clears
// all rules while applyRules still lands; a nil rules slice is normalized to
// [] because the body schema requires an array (z.array rejects null).
//
// The body is a strict object admitting only applyRules and rules, and each
// rule only ruleId, action, match, value, priority and enabled
// (setResourcePolicyRules.ts:20-43; additionalProperties: false at
// openapi.yaml:17024-17033). action/match/value/priority are required per
// rule and value must be non-empty; ruleId must be positive when present. An
// omitted enabled inserts a new rule with the DB default true (sqlite
// schema.ts:1600) and leaves an updated rule's stored value untouched, since
// drizzle skips undefined keys in .set() (setResourcePolicyRules.ts:224-243).
//
// Each rule's value is validated server-side against its match type and a
// mismatch answers 400 (e.g. "Invalid region ID provided" for a bogus REGION
// value, setResourcePolicyRules.ts:170-180); a missing policy answers 404
// (setResourcePolicyRules.ts:164-168). Both surface through doRequest as
// ordinary API errors. The PUT variant is deprecated (openapi.yaml:17060-17064),
// so only POST is wrapped. The response data is empty; re-read the settled
// state with GetResourcePolicy.
func (c *Client) SetResourcePolicyRules(ctx context.Context, policyID int64, applyRules bool, rules []ResourcePolicyRule) error {
	if rules == nil {
		rules = []ResourcePolicyRule{}
	}
	path := fmt.Sprintf("/resource-policy/%d/rules", policyID)
	body := struct {
		ApplyRules bool                 `json:"applyRules"`
		Rules      []ResourcePolicyRule `json:"rules"`
	}{ApplyRules: applyRules, Rules: rules}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}
