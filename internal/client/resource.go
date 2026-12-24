package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

type Resource struct {
	Name                  *string         `json:"name,omitempty"`
	EmailWhitelistEnabled *bool           `json:"emailWhitelistEnabled,omitempty"`
	Subdomain             *string         `json:"subdomain,omitempty"`
	ApplyRules            *bool           `json:"applyRules,omitempty"`
	DomainID              *string         `json:"domainId,omitempty"`
	ID                    *int64          `json:"resourceId,omitempty"`
	OrgID                 *string         `json:"orgId,omitempty"`
	NiceID                *string         `json:"niceId,omitempty"`
	Ssl                   *bool           `json:"ssl,omitempty"`
	BlockAccess           *bool           `json:"blockAccess,omitempty"`
	Sso                   *bool           `json:"sso,omitempty"`
	ProxyPort             *int32          `json:"proxyPort,omitempty"`
	Enabled               *bool           `json:"enabled,omitempty"`
	StickySession         *bool           `json:"stickySession,omitempty"`
	TlsServerName         *string         `json:"tlsServerName,omitempty"`
	SetHostHeader         *string         `json:"setHostHeader,omitempty"`
	Headers               ResourceHeaders `json:"headers,omitempty"`
	ProxyProtocol         *bool           `json:"proxyProtocol,omitempty"`
	ProxyProtocolVersion  *int32          `json:"proxyProtocolVersion,omitempty"`
	PostAuthPath          *string         `json:"postAuthPath,omitempty"`
	Mode                  *string         `json:"mode,omitempty"`
	RequestHeaders        ResourceHeaders `json:"requestHeaders,omitempty"`
	// ResourcePolicyID is the id of the shared access policy attached to
	// the resource (openapi.yaml:6354-6359); it is null when the resource
	// uses its own inline policy instead. Response-only: assigning a
	// shared policy is out of scope for this provider.
	ResourcePolicyID *int64 `json:"resourcePolicyId,omitempty"`
	// DefaultResourcePolicyID is the id of the resource's own inline
	// access policy (openapi.yaml:6360-6363). The server creates it with
	// the resource (createResource.ts:543-552, 587) and GET merges its
	// sso/emailWhitelistEnabled/applyRules/skipToIdpId/mtlsEnabled into
	// the row it returns (getResource.ts:146-157,
	// inlinePolicyFields.ts:9-21). Response-only.
	DefaultResourcePolicyID *int64 `json:"defaultResourcePolicyId,omitempty"`
}

type ResourceHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type ResourceHeaders []ResourceHeader

// ResourceUpdate is the request body for POST /resource/{resourceId}
// (openapi.yaml:6712-6926, mirroring pangolin@1.28.3
// server/routers/resource/updateResource.ts:66-265). The body is a strict
// object, so it carries no resourceId, orgId or mode key even though
// Resource does for the create body and the response. All fields are
// optional and an omitted key leaves the field unchanged server-side:
// Drizzle's .set() only writes keys present in the parsed body
// (updateResource.ts:901-905).
//
// The nullable fields are three-state via Nullable/NullableList: a nil
// pointer omits the key (unchanged), a set value writes it, and
// &Nullable[T]{Null: true} sends an explicit JSON null, which clears the
// field — subdomain, tlsServerName, setHostHeader and postAuthPath are
// .nullable() in the update schema (updateResource.ts:78, :114, :115, :154;
// openapi.yaml:6728-6730, 6780-6785, 6873-6875). Headers and
// RequestHeaders are nullable lists: ClearNullableList sends [] and
// NullNullableList sends null; either way the server stores NULL when both
// header keys resolve empty, because it merges them and nulls the result
// (updateResource.ts:799-812). headers is the deprecated alias for
// requestHeaders (updateResource.ts:133).
//
// The boolean policy fields (ssl, sso, blockAccess, emailWhitelistEnabled,
// applyRules, enabled, stickySession) are optional but NOT nullable in the
// update schema (updateResource.ts:79-107), so they stay plain pointers and
// cannot be nulled. The schema also accepts keys the pangolin_resource
// construct does not model — matchBaseDomain, loadBalancingStrategy,
// responseHeaders, skipToIdpId, maintenanceMode*, maintenanceTitle,
// maintenanceMessage, maintenanceEstimatedTime, mtlsEnabled, pamMode,
// authDaemonMode, authDaemonPort, resourcePolicyId — and they are left off
// this body.
type ResourceUpdate struct {
	Name                  *string                       `json:"name,omitempty"`
	EmailWhitelistEnabled *bool                         `json:"emailWhitelistEnabled,omitempty"`
	Subdomain             *Nullable[string]             `json:"subdomain,omitempty"`
	ApplyRules            *bool                         `json:"applyRules,omitempty"`
	DomainID              *string                       `json:"domainId,omitempty"`
	NiceID                *string                       `json:"niceId,omitempty"`
	Ssl                   *bool                         `json:"ssl,omitempty"`
	BlockAccess           *bool                         `json:"blockAccess,omitempty"`
	Sso                   *bool                         `json:"sso,omitempty"`
	ProxyPort             *int32                        `json:"proxyPort,omitempty"`
	Enabled               *bool                         `json:"enabled,omitempty"`
	StickySession         *bool                         `json:"stickySession,omitempty"`
	TlsServerName         *Nullable[string]             `json:"tlsServerName,omitempty"`
	SetHostHeader         *Nullable[string]             `json:"setHostHeader,omitempty"`
	Headers               *NullableList[ResourceHeader] `json:"headers,omitempty"`
	ProxyProtocol         *bool                         `json:"proxyProtocol,omitempty"`
	ProxyProtocolVersion  *int32                        `json:"proxyProtocolVersion,omitempty"`
	PostAuthPath          *Nullable[string]             `json:"postAuthPath,omitempty"`
	RequestHeaders        *NullableList[ResourceHeader] `json:"requestHeaders,omitempty"`
}

type ResourceUsers struct {
	UserIds []string `json:"userIds"`
}

type ResourceRoles struct {
	RoleIds []int64 `json:"roleIds"`
}

const ADMIN_ID int64 = 1

// This is required because the `headers` property of the
// response during `PUT` is a stringified JSON array.
// This checks for that case and properly unmarshals it twice
// if it's a `string`.
func (th *ResourceHeaders) UnmarshalJSON(input []byte) error {
	if bytes.Equal(input, []byte("null")) {
		return nil
	}

	if len(input) > 1 {
		switch input[0] {
		case '"':
			var str string
			err := json.Unmarshal(input, &str)
			if err != nil {
				return err
			}

			err = readToResourceHeaders([]byte(str), th)
			if err != nil {
				return err
			}

			return nil
		case '[':
			err := readToResourceHeaders(input, th)
			if err != nil {
				return err
			}

			return nil
		default:
			break
		}
	}
	return fmt.Errorf("unable to read into ResourceHeader: %b", input)
}

func readToResourceHeaders(input []byte, th *ResourceHeaders) error {
	var headers []ResourceHeader
	err := json.Unmarshal(input, &headers)
	if err != nil {
		return err
	}

	*th = headers
	return nil
}

// decodeResource decodes the resource row returned by PUT /org/{orgId}/resource,
// GET /resource/{resourceId} and POST /resource/{resourceId}. Pangolin 1.26.0
// returns `mode` and `requestHeaders`/`responseHeaders` rather than the legacy
// `http`, `protocol` and `headers` keys, so on the response side only `headers`
// is mirrored from `requestHeaders`; the legacy pair is no longer sent on
// requests even though the wire still accepts it
// (server/routers/resource/createResource.ts:53-81 `resolveModeFromLegacyFields`).
// No member is dereferenced.
func decodeResource(data []byte) (*Resource, error) {
	var out Resource
	err := json.Unmarshal(data, &out)
	if err != nil {
		return &out, err
	}

	if len(out.Headers) == 0 && len(out.RequestHeaders) > 0 {
		out.Headers = out.RequestHeaders
	}

	return &out, nil
}

// CreateResource issues PUT /org/{orgId}/resource and decodes the returned row
// with decodeResource, which mirrors `requestHeaders` into `headers`.
func (c *Client) CreateResource(ctx context.Context, orgID string, res *Resource) (*Resource, error) {
	path := fmt.Sprintf("/org/%s/resource", orgID)
	data, err := c.doRequest(ctx, "PUT", path, res)
	if err != nil {
		return nil, err
	}
	return decodeResource(data)
}

// GetResource issues GET /resource/{resourceId} and decodes the returned row
// with decodeResource, which mirrors `requestHeaders` into `headers`.
func (c *Client) GetResource(ctx context.Context, resID int64) (*Resource, error) {
	path := fmt.Sprintf("/resource/%d", resID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	return decodeResource(data)
}

// UpdateResource issues POST /resource/{resourceId} with a ResourceUpdate
// body and decodes the returned row with decodeResource, which mirrors
// `requestHeaders` into `headers`. The body's nullable fields are
// three-state: an omitted key leaves the field unchanged, a value sets it,
// and the Nullable/NullableList null forms send an explicit JSON null that
// clears the field server-side.
func (c *Client) UpdateResource(ctx context.Context, resID int64, body *ResourceUpdate) (*Resource, error) {
	path := fmt.Sprintf("/resource/%d", resID)
	data, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return nil, err
	}
	return decodeResource(data)
}

func (c *Client) UpdateResourceUsers(ctx context.Context, resID int64, users []string) error {
	path := fmt.Sprintf("/resource/%d/users", resID)
	payload := ResourceUsers{
		UserIds: users,
	}
	_, err := c.doRequest(ctx, "POST", path, payload)
	if err != nil {
		return err
	}
	return nil
}

func (c *Client) UpdateResourceRoles(ctx context.Context, resID int64, roles []int64) error {
	path := fmt.Sprintf("/resource/%d/roles", resID)
	payload := ResourceRoles{
		RoleIds: roles,
	}
	_, err := c.doRequest(ctx, "POST", path, payload)
	if err != nil {
		return err
	}
	return nil
}

func (c *Client) GetResourceUsers(ctx context.Context, resID int64) ([]string, error) {
	path := fmt.Sprintf("/resource/%d/users", resID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	var out struct {
		Users []struct {
			UserId string `json:"userId"`
		} `json:"users"`
	}
	err = json.Unmarshal(data, &out)
	if err != nil {
		return nil, err
	}

	list := make([]string, len(out.Users))
	for i, value := range out.Users {
		list[i] = value.UserId
	}
	return list, nil
}

func (c *Client) GetResourceRoles(ctx context.Context, resID int64) ([]int64, error) {
	path := fmt.Sprintf("/resource/%d/roles", resID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var out struct {
		Roles []struct {
			RoleId int64 `json:"roleId"`
		} `json:"roles"`
	}
	err = json.Unmarshal(data, &out)
	if err != nil {
		return nil, err
	}

	list := make([]int64, 0, len(out.Roles))
	for _, value := range out.Roles {
		if value.RoleId != ADMIN_ID {
			list = append(list, value.RoleId)
		}
	}
	return list, nil
}

func (c *Client) DeleteResource(ctx context.Context, resID int64) error {
	path := fmt.Sprintf("/resource/%d", resID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}

func (c *Client) GetEmailWhiteList(ctx context.Context, resdID int64) ([]string, error) {
	path := fmt.Sprintf("/resource/%d/whitelist", resdID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	type email struct {
		Email string `json:"email"`
	}
	var wrapper struct {
		Whitelist []email `json:"whitelist"`
	}
	err = json.Unmarshal(data, &wrapper)

	if err != nil {
		return nil, err
	}

	list := make([]string, len(wrapper.Whitelist))

	for i, value := range wrapper.Whitelist {
		list[i] = value.Email
	}
	return list, nil
}

func (c *Client) UpdateEmailWhitelist(ctx context.Context, resID int64, emailAddresses []string) error {
	path := fmt.Sprintf("/resource/%d/whitelist", resID)
	var wrapper struct {
		Emails []string `json:"emails"`
	}
	wrapper.Emails = emailAddresses
	_, err := c.doRequest(ctx, "POST", path, wrapper)
	return err
}

// SetResourcePincode issues POST /resource/{resourceId}/pincode
// (openapi.yaml:10314-10370, mirroring pangolin@1.28.3
// server/routers/resource/setResourcePincode.ts:24-29, 69-161) to set the
// resource's PIN code, or to remove it when pincode is nil. The body is a
// strict object with the single required key "pincode": a string matching
// ^\d{6}$, or an explicit JSON null. The server deletes any stored PIN hash
// and re-inserts one only when the value is non-null
// (setResourcePincode.ts:116-146), so passing nil is the clear path. The key
// is always marshaled — the struct carries no omitempty and the three-state
// Nullable helper does not apply, because omission is not a valid state: the
// strict schema rejects a missing key — so the plain *string carries the
// two-state wire contract, with nil rendering as that null. An invalid shape
// answers 400 "Validation error: Invalid string: must match pattern
// /^\d{6}$/ at \"pincode\"" and an unknown resource 404 "Resource not found"
// (setResourcePincode.ts:106-110); both surface through doRequest. The PIN is
// write-only: no GET endpoint returns it and the 201 response carries empty
// data.
func (c *Client) SetResourcePincode(ctx context.Context, resID int64, pincode *string) error {
	path := fmt.Sprintf("/resource/%d/pincode", resID)
	body := struct {
		Pincode *string `json:"pincode"`
	}{Pincode: pincode}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}

// SetResourcePassword issues POST /resource/{resourceId}/password
// (openapi.yaml:10200-10256, mirroring pangolin@1.28.3
// server/routers/resource/setResourcePassword.ts:27-29, 69-159) to set the
// resource's passcode, or to remove it when password is nil. The body is a
// strict object with the single required key "password": a string of 4-100
// characters, or an explicit JSON null. The server deletes any stored password
// hash and re-inserts one only when the value is non-null
// (setResourcePassword.ts:116-144), so passing nil is the clear path. The key
// is always marshaled (no omitempty) because the strict schema rejects a
// missing key; a nil *string renders as that null. A too-short or too-long
// value answers 400 and an unknown resource 404 "Resource not found"
// (setResourcePassword.ts:100-110); both surface through doRequest. The
// passcode is write-only: no GET endpoint returns it and the 201 response
// carries empty data.
func (c *Client) SetResourcePassword(ctx context.Context, resID int64, password *string) error {
	path := fmt.Sprintf("/resource/%d/password", resID)
	body := struct {
		Password *string `json:"password"`
	}{Password: password}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}

// SetResourceHeaderAuth issues POST /resource/{resourceId}/header-auth
// (openapi.yaml:11656-11722, mirroring pangolin@1.28.3
// server/routers/resource/setResourceHeaderAuth.ts:27-31, 71-184) to set the
// resource's basic header-authentication credential, or to remove it. The body
// is a strict object with ALL THREE keys required and nullable: user and
// password (strings of 4-100 characters) and extendedCompatibility (boolean).
// The server stores the credential hash only when all three are non-null; any
// null takes the removal path and the call still answers 201
// (setResourceHeaderAuth.ts:118-177), so a set must carry real values for all
// three and a clear can send nulls. Every key is always marshaled (no
// omitempty) because the strict schema rejects a missing key, and a nil
// parameter renders as the explicit JSON null that clears. An invalid shape
// answers 400 and an unknown resource 404 "Resource not found"
// (setResourceHeaderAuth.ts:108-112); both surface through doRequest. The
// credential is write-only: no GET endpoint returns it and the 201 response
// carries empty data.
func (c *Client) SetResourceHeaderAuth(ctx context.Context, resID int64, user, password *string, extendedCompatibility *bool) error {
	path := fmt.Sprintf("/resource/%d/header-auth", resID)
	body := struct {
		User                  *string `json:"user"`
		Password              *string `json:"password"`
		ExtendedCompatibility *bool   `json:"extendedCompatibility"`
	}{
		User:                  user,
		Password:              password,
		ExtendedCompatibility: extendedCompatibility,
	}
	_, err := c.doRequest(ctx, "POST", path, body)
	return err
}
