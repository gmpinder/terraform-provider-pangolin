package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// Role definitions
type Role struct {
	ID          int    `json:"roleId,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (c *Client) CreateRole(ctx context.Context, orgID string, role *Role) (*Role, error) {
	path := fmt.Sprintf("/org/%s/role", orgID)
	data, err := c.doRequest(ctx, "PUT", path, role)
	if err != nil {
		return nil, err
	}
	var out Role
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) GetRole(ctx context.Context, orgID string, roleID int) (*Role, error) {
	path := fmt.Sprintf("/role/%d", roleID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var out Role
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) UpdateRole(ctx context.Context, orgID string, roleID int, role *Role) (*Role, error) {
	path := fmt.Sprintf("/role/%d", roleID)
	body := map[string]interface{}{
		"name":        role.Name,
		"description": role.Description,
	}
	data, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return nil, err
	}
	var out Role
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) DeleteRole(ctx context.Context, orgID string, roleID int) error {
	// Pangolin requires a replacement role ID for users in the deleted role
	// (DELETE /role/{roleId} takes {roleId} in the body). Look it up per-org
	// instead of hardcoding an ID: prefer the role named "Member", otherwise
	// fall back to the lowest roleId that is not the role being deleted.
	roles, err := c.ListRoles(ctx, orgID)
	if err != nil {
		// A failed lookup must not masquerade as "role gone": the provider's
		// Delete handler swallows any NotFoundError, so only the DELETE's own
		// 404 may stay typed as NotFoundError.
		return fmt.Errorf("role lookup failed: %s", err.Error())
	}

	// roleId is a positive integer per the API, so 0 is a safe "not found" sentinel.
	// Prefer benign roles by name (Member, then Guest) before any id-based fallback.
	// The id-based fallback enforces that privileged roles (Owner, Admin) are
	// never chosen by id: reassigning users to either is a privilege change,
	// not a neutral demotion.
	replacementID := 0
	for _, name := range []string{"Member", "Guest"} {
		for _, r := range roles {
			if r.ID == roleID {
				// The replacement must not be the role being deleted.
				continue
			}
			if r.Name == name {
				replacementID = r.ID
				break
			}
		}
		if replacementID != 0 {
			break
		}
	}
	if replacementID == 0 {
		// Fall back to the lowest roleId whose name is not Owner or Admin.
		for _, r := range roles {
			if r.ID == roleID || r.Name == "Owner" || r.Name == "Admin" {
				// Skip the role being deleted and privileged roles.
				continue
			}
			if replacementID == 0 || r.ID < replacementID {
				replacementID = r.ID
			}
		}
	}
	if replacementID == 0 {
		return fmt.Errorf("no replacement role found in organization %s; cannot delete role %d without one", orgID, roleID)
	}

	path := fmt.Sprintf("/role/%d", roleID)
	// The spec declares the DELETE /role/{roleId} body as roleId: type integer
	// with additionalProperties: false, so send the id as a JSON integer.
	body := map[string]interface{}{
		"roleId": replacementID,
	}
	_, err = c.doRequest(ctx, "DELETE", path, body)
	return err
}

func (c *Client) ListRoles(ctx context.Context, orgID string) ([]Role, error) {
	path := fmt.Sprintf("/org/%s/roles", orgID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Roles []Role `json:"roles"`
	}
	err = json.Unmarshal(data, &wrapper)
	return wrapper.Roles, err
}
