package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// Organization definitions
type Organization struct {
	OrgId                           string  `json:"orgId"`
	Name                            string  `json:"name"`
	Subnet                          string  `json:"subnet"`
	UtilitySubnet                   string  `json:"utilitySubnet"`
	CreatedAt                       *string `json:"createdAt,omitempty"`
	RequireTwoFactor                *bool   `json:"requireTwoFactor,omitempty"`
	MaxSessionLengthHours           *int    `json:"maxSessionLengthHours,omitempty"`
	PasswordExpiryDays              *int    `json:"passwordExpiryDays,omitempty"`
	SettingsLogRetentionDaysRequest *int    `json:"settingsLogRetentionDaysRequest,omitempty"`
	SettingsLogRetentionDaysAccess  *int    `json:"settingsLogRetentionDaysAccess,omitempty"`
	SettingsLogRetentionDaysAction  *int    `json:"settingsLogRetentionDaysAction,omitempty"`
	SshCaPrivateKey                 *string `json:"sshCaPrivateKey,omitempty"`
	SshCaPublicKey                  *string `json:"sshCaPublicKey,omitempty"`
	IsBillingOrg                    *bool   `json:"isBillingOrg,omitempty"`
	BillingOrgId                    *string `json:"billingOrgId,omitempty"`
}

func (c *Client) CreateOrganization(ctx context.Context, org *Organization) (*Organization, error) {
	data, err := c.doRequest(ctx, "PUT", "/org", org)

	if err != nil {
		return nil, err
	}

	var out Organization
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) GetOrganization(ctx context.Context, orgID string) (*Organization, error) {
	path := fmt.Sprintf("/org/%s", orgID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	var out Organization
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) DeleteOrganization(ctx context.Context, orgID string) error {
	path := fmt.Sprintf("/org/%s", orgID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}
	return nil
}

// ListOrganizations issues GET /orgs (200) and returns EVERY organization the
// token can list, so callers may rely on completeness (the api_key import
// lookup scans this list to discover a key's organization). It pages until
// the server runs out: each request carries limit and offset, the only
// accepted parameters — the handler parses the query with z.strictObject
// (server/routers/org/listOrgs.ts:16-29, openapi.yaml:5501-5513), so an
// unknown parameter is a 400 — and stops on the first empty page.
//
// The response data is {orgs, pagination{total, limit, offset}}
// (listOrgs.ts:31-34, 87-103; openapi.yaml:5632-5650), decoded through
// OffsetPagination (api_key.go). Unlike the API key list endpoints, GET
// /orgs reports a real org-wide Total (count(*) over orgs, listOrgs.ts:82-85),
// but this client deliberately does not rely on Total — orgs created or
// deleted mid-scan would make it stale — and follows the page-until-empty
// convention of ListApiKeys (api_key.go:56-58).
//
// Termination is guarded twice. The normal end is the empty page. The second
// guard covers a server that ignores offset: pages advance by the
// server-echoed pagination values, so when echoed offset plus limit does not
// move past the offset just requested, the server is returning the same page
// forever and the loop returns an error instead of spinning — or of handing
// back a silently partial list, which is what completeness-dependent callers
// cannot tolerate. A well-behaved server never trips it: the echo is the
// parsed request itself (listOrgs.ts:93-97) and limit is validated positive
// (listOrgs.ts:22), so each honest page advances by at least one.
func (c *Client) ListOrganizations(ctx context.Context) ([]Organization, error) {
	const pageSize = 1000 // the server's own default (listOrgs.ts:20)
	var out []Organization
	offset := 0
	for {
		v := url.Values{}
		v.Set("limit", strconv.Itoa(pageSize))
		v.Set("offset", strconv.Itoa(offset))
		data, err := c.doRequest(ctx, "GET", "/orgs"+encodeQuery(v), nil)
		if err != nil {
			return nil, err
		}

		var wrapper struct {
			Orgs       []Organization   `json:"orgs"`
			Pagination OffsetPagination `json:"pagination"`
		}
		if err := json.Unmarshal(data, &wrapper); err != nil {
			return nil, err
		}
		if len(wrapper.Orgs) == 0 {
			return out, nil
		}
		out = append(out, wrapper.Orgs...)

		next := wrapper.Pagination.Offset + wrapper.Pagination.Limit
		if next <= offset {
			return nil, fmt.Errorf(
				"GET /orgs did not advance pagination at offset %d (server echoed offset %d, limit %d)",
				offset, wrapper.Pagination.Offset, wrapper.Pagination.Limit)
		}
		offset = next
	}
}
