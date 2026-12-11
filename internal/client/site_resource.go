package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// SiteResource definitions
type SiteResource struct {
	ID                 *int64   `json:"siteResourceId,omitempty"`
	NiceID             *string  `json:"niceId,omitempty"`
	OrgID              *string  `json:"orgId,omitempty"`
	Name               *string  `json:"name,omitempty"`
	Mode               *string  `json:"mode,omitempty"`
	SiteIDs            []int64  `json:"siteIds"`
	Destination        *string  `json:"destination,omitempty"`
	Enabled            *bool    `json:"enabled,omitempty"`
	Alias              *string  `json:"alias,omitempty"`
	UserIDs            []string `json:"userIds"`
	RoleIDs            []int64  `json:"roleIds"`
	ClientIDs          []int64  `json:"clientIds"`
	TCPPortRangeString *string  `json:"tcpPortRangeString,omitempty"`
	UDPPortRangeString *string  `json:"udpPortRangeString,omitempty"`
	DisableIcmp        *bool    `json:"disableIcmp,omitempty"`
}

// SiteResourceCreate is the request body for PUT /org/{orgId}/site-resource
// (openapi.yaml:11546-11672). That body admits no "enabled" key — enabled is
// absent from the create body and unverified there; the pinned reference
// validates it with z.strictObject (createSiteResource.ts:51, .strict() at
// :93), so sending enabled yields "Unrecognized key: \"enabled\"". It also
// admits no "siteResourceId" key. Update (POST /site-resource/{siteResourceId})
// does accept enabled (openapi.yaml:12017).
type SiteResourceCreate struct {
	Name               *string  `json:"name,omitempty"`
	Mode               *string  `json:"mode,omitempty"`
	SiteIDs            []int64  `json:"siteIds"`
	Destination        *string  `json:"destination,omitempty"`
	Alias              *string  `json:"alias,omitempty"`
	UserIDs            []string `json:"userIds"`
	RoleIDs            []int64  `json:"roleIds"`
	ClientIDs          []int64  `json:"clientIds"`
	TCPPortRangeString *string  `json:"tcpPortRangeString,omitempty"`
	UDPPortRangeString *string  `json:"udpPortRangeString,omitempty"`
	DisableIcmp        *bool    `json:"disableIcmp,omitempty"`
}

// CreateSiteResource issues PUT /org/{orgId}/site-resource.
func (c *Client) CreateSiteResource(ctx context.Context, orgID string, res *SiteResource) (*SiteResource, error) {
	// Project res onto the create-only shape: the provider sets Enabled
	// (provider/resource_site_resource.go:357), but the create body rejects
	// it. The response is the DB row and does carry enabled, so decode into
	// SiteResource as before.
	body := SiteResourceCreate{
		Name:               res.Name,
		Mode:               res.Mode,
		SiteIDs:            res.SiteIDs,
		Destination:        res.Destination,
		Alias:              res.Alias,
		UserIDs:            res.UserIDs,
		RoleIDs:            res.RoleIDs,
		ClientIDs:          res.ClientIDs,
		TCPPortRangeString: res.TCPPortRangeString,
		UDPPortRangeString: res.UDPPortRangeString,
		DisableIcmp:        res.DisableIcmp,
	}
	path := fmt.Sprintf("/org/%s/site-resource", orgID)
	data, err := c.doRequest(ctx, "PUT", path, body)
	if err != nil {
		return nil, err
	}
	var out SiteResource
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) ListSiteResources(ctx context.Context, orgID string) ([]SiteResource, error) {
	path := fmt.Sprintf("/org/%s/site-resources", orgID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var out struct {
		SiteResources []SiteResource `json:"siteResources"`
	}
	err = json.Unmarshal(data, &out)
	return out.SiteResources, err
}

func (c *Client) GetSiteResource(ctx context.Context, orgID string, resID int64) (*SiteResource, error) {
	srList, err := c.ListSiteResources(ctx, orgID)
	if err != nil {
		return nil, err
	}

	for _, sr := range srList {
		if sr.ID != nil && *sr.ID == resID {
			return &sr, nil
		}
	}
	return nil, &NotFoundError{Body: fmt.Sprintf("failed to find site resource %d for org %s", resID, orgID)}
}

func (c *Client) UpdateSiteResource(ctx context.Context, resID int64, res *SiteResource) (*SiteResource, error) {
	path := fmt.Sprintf("/site-resource/%d", resID)
	data, err := c.doRequest(ctx, "POST", path, res)
	if err != nil {
		return nil, err
	}
	var out SiteResource
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) DeleteSiteResource(ctx context.Context, resID int64) error {
	path := fmt.Sprintf("/site-resource/%d", resID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}

func (c *Client) GetSiteResourceRoles(ctx context.Context, resID int64) ([]int, error) {
	path := fmt.Sprintf("/site-resource/%d/roles", resID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Roles []struct {
			RoleID int `json:"roleId"`
		} `json:"roles"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(wrapper.Roles))
	seen := make(map[int]bool)
	for _, r := range wrapper.Roles {
		if !seen[r.RoleID] {
			ids = append(ids, r.RoleID)
			seen[r.RoleID] = true
		}
	}
	return ids, nil
}

func (c *Client) GetSiteResourceUsers(ctx context.Context, resID int64) ([]string, error) {
	path := fmt.Sprintf("/site-resource/%d/users", resID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Users []struct {
			UserID string `json:"userId"`
		} `json:"users"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}
	ids := make([]string, len(wrapper.Users))
	for i, u := range wrapper.Users {
		ids[i] = u.UserID
	}
	return ids, nil
}

func (c *Client) GetSiteResourceClients(ctx context.Context, resID int64) ([]int, error) {
	path := fmt.Sprintf("/site-resource/%d/clients", resID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Clients []struct {
			ClientID int `json:"clientId"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}
	ids := make([]int, len(wrapper.Clients))
	for i, cl := range wrapper.Clients {
		ids[i] = cl.ClientID
	}
	return ids, nil
}
