package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// Target definitions. Target decodes every shape the target family returns:
// the create response (the merged target and health-check row,
// openapi.yaml:2588-2800), GET /target/{targetId}, and the list items of
// GET /resource/{resourceId}/targets and GET /ai-provider/{providerId}/targets
// (openapi.yaml:3419-3628, a subset plus siteType/siteName). It doubles as the
// create request body, whose schema is additionalProperties false
// (openapi.yaml:2452-2587): only the fields the body schema carries may be set
// on a body, or the server's strictObject rejects the request; the
// POST /target/{targetId} update body is TargetUpdate.
//
// The response-only fields, which no request body schema carries, are
// ProviderID, InternalPort, AuthToken, TargetHealthCheckID, OrgID, Name (the
// health-check name), SiteType, SiteName and HCHealth. Mode is not
// response-only: it is legal on both the create body (openapi.yaml:2464-2472)
// and the update body (updateTarget.ts:39-42), but for provider targets it is
// forced to "http" whatever is sent (createTarget.ts:318-320,
// updateTarget.ts:297-303), so it carries no meaning there. The list
// endpoints return all the response-only fields except InternalPort,
// AuthToken, TargetHealthCheckID, OrgID and Name (listTargets.ts:104-157),
// and the create response omits SiteType and SiteName.
type Target struct {
	ID                   *int64        `json:"targetId,omitempty"`
	SiteID               *int64        `json:"siteId,omitempty"`
	ResourceID           *int64        `json:"resourceId,omitempty"`
	ProviderID           *int64        `json:"providerId,omitempty"`
	IP                   *string       `json:"ip,omitempty"`
	Port                 *int32        `json:"port,omitempty"`
	InternalPort         *int32        `json:"internalPort,omitempty"`
	Method               *string       `json:"method,omitempty"`
	Mode                 *string       `json:"mode,omitempty"`
	Enabled              *bool         `json:"enabled,omitempty"`
	AuthToken            *string       `json:"authToken,omitempty"`
	TargetHealthCheckID  *int64        `json:"targetHealthCheckId,omitempty"`
	OrgID                *string       `json:"orgId,omitempty"`
	Name                 *string       `json:"name,omitempty"`
	SiteType             *string       `json:"siteType,omitempty"`
	SiteName             *string       `json:"siteName,omitempty"`
	HCEnabled            *bool         `json:"hcEnabled,omitempty"`
	HCPath               *string       `json:"hcPath,omitempty"`
	HCScheme             *string       `json:"hcScheme,omitempty"`
	HCMode               *string       `json:"hcMode,omitempty"`
	HCHostname           *string       `json:"hcHostname,omitempty"`
	HCPort               *int32        `json:"hcPort,omitempty"`
	HCInterval           *int32        `json:"hcInterval,omitempty"`
	HCUnhealthyInterval  *int32        `json:"hcUnhealthyInterval,omitempty"`
	HCTimeout            *int32        `json:"hcTimeout,omitempty"`
	HCHeaders            TargetHeaders `json:"hcHeaders,omitempty"`
	HCFollowRedirects    *bool         `json:"hcFollowRedirects,omitempty"`
	HCMethod             *string       `json:"hcMethod,omitempty"`
	HCStatus             *int32        `json:"hcStatus,omitempty"`
	HCHealth             *string       `json:"hcHealth,omitempty"`
	HCTlsServerName      *string       `json:"hcTlsServerName,omitempty"`
	HCHealthyThreshold   *int32        `json:"hcHealthyThreshold,omitempty"`
	HCUnhealthyThreshold *int32        `json:"hcUnhealthyThreshold,omitempty"`
	Path                 *string       `json:"path,omitempty"`
	PathMatchType        *string       `json:"pathMatchType,omitempty"`
	RewritePath          *string       `json:"rewritePath,omitempty"`
	RewritePathType      *string       `json:"rewritePathType,omitempty"`
	Priority             *int32        `json:"priority,omitempty"`
}

type TargetHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type TargetHeaders []TargetHeader

// This is required because the `hcHeaders` property of the
// response during `PUT` is a stringified JSON array.
// This checks for that case and properly unmarshals it twice
// if it's a `string`.
func (th *TargetHeaders) UnmarshalJSON(input []byte) error {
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

			err = readToTargetHeaders([]byte(str), th)
			if err != nil {
				return err
			}

			return nil
		case '[':
			err := readToTargetHeaders(input, th)
			if err != nil {
				return err
			}

			return nil
		default:
			break
		}
	}
	return fmt.Errorf("unable to read into TargetHeaders: %b", input)
}

func readToTargetHeaders(input []byte, th *TargetHeaders) error {
	var headers []TargetHeader
	err := json.Unmarshal(input, &headers)
	if err != nil {
		return err
	}

	*th = headers
	return nil
}

// TargetUpdate is the request body for POST /target/{targetId}
// (openapi.yaml:1315-1452, mirroring pangolin@1.28.3
// server/routers/target/updateTarget.ts:35-79). The body is a strict object,
// so it carries no targetId, resourceId, providerId or orgId key; siteId and
// ip are required, and the route is shared by resource targets and AI-provider
// targets.
//
// An omitted key RETAINS the stored value: Drizzle's .set() skips keys the
// parsed body does not carry (updateTarget.ts:308-332, :361-384), so a
// Terraform config that drops a field would otherwise leave server-side
// residue and a permanent diff. Two health-check fields are exceptions:
// hcEnabled is coerced with `|| false`, so omitting it disables the check
// rather than preserving it (updateTarget.ts:365), and hcHeaders is written
// as NULL when the key is absent, so omitting it clears the headers
// (updateTarget.ts:334-337, :374). HCEnabled therefore stays a plain *bool:
// its null form could only ever coerce to false, and the DB column is NOT
// NULL (server/db/sqlite/schema/schema.ts:509-511), so Nullable would
// advertise a clear the server cannot perform.
//
// The remaining nullable fields are three-state via Nullable/NullableList: a
// nil pointer omits the key (field unchanged), a set value writes it, and
// &Nullable[T]{Null: true} sends an explicit JSON null. For the hc fields and
// the path fields that null clears the column server-side — each is
// .nullable() in the update schema (updateTarget.ts:39-74) and a nullable
// column (server/db/sqlite/schema/schema.ts:474-477, :512-531).
// HCHeaders is a nullable list: NewNullableList replaces it, NullNullableList
// and an omitted key both clear it, and ClearNullableList sends [], which the
// server stores as the stringified empty array (updateTarget.ts:334-337).
// Mode and Method have special treatment, noted below.
//
// Field-specific treatment verified against the pinned reference:
//
//   - Mode is body-legal but forced to "http" for provider targets whatever
//     is sent, including null; for resource targets a null mode is skipped,
//     leaving the stored mode untouched (updateTarget.ts:297-303), and the
//     column is NOT NULL (schema.ts:479-482).
//   - Method: null clears it for resource targets (the column is nullable,
//     schema.ts:468), but a provider target rejects a null or non-http/https
//     method with 400 "AI provider target method must be http or https"
//     (updateTarget.ts:191-205).
//   - A null pathMatchType forces rewritePath and rewritePathType to null
//     whatever the body carries (updateTarget.ts:296, :324-329); otherwise
//     each of the four path fields is written as-is. Path itself rejects
//     backticks and control characters (server/lib/schemas.ts:71-75).
//   - hcEnabled true, resolved against the stored value, requires a non-blank
//     hcHostname (updateTarget.ts:279-294).
//   - siteId must belong to the same organization as the owning resource or
//     provider (updateTarget.ts:222-234).
//
// Port, Enabled and Priority are optional but NOT nullable in the update
// schema (updateTarget.ts:44-45, :75), so they stay plain pointers.
type TargetUpdate struct {
	SiteID               int64                       `json:"siteId"`
	IP                   string                      `json:"ip"`
	Mode                 *Nullable[string]           `json:"mode,omitempty"`
	Method               *Nullable[string]           `json:"method,omitempty"`
	Port                 *int32                      `json:"port,omitempty"`
	Enabled              *bool                       `json:"enabled,omitempty"`
	HCEnabled            *bool                       `json:"hcEnabled,omitempty"`
	HCPath               *Nullable[string]           `json:"hcPath,omitempty"`
	HCScheme             *Nullable[string]           `json:"hcScheme,omitempty"`
	HCMode               *Nullable[string]           `json:"hcMode,omitempty"`
	HCHostname           *Nullable[string]           `json:"hcHostname,omitempty"`
	HCPort               *Nullable[int32]            `json:"hcPort,omitempty"`
	HCInterval           *Nullable[int32]            `json:"hcInterval,omitempty"`
	HCUnhealthyInterval  *Nullable[int32]            `json:"hcUnhealthyInterval,omitempty"`
	HCTimeout            *Nullable[int32]            `json:"hcTimeout,omitempty"`
	HCHeaders            *NullableList[TargetHeader] `json:"hcHeaders,omitempty"`
	HCFollowRedirects    *Nullable[bool]             `json:"hcFollowRedirects,omitempty"`
	HCMethod             *Nullable[string]           `json:"hcMethod,omitempty"`
	HCStatus             *Nullable[int32]            `json:"hcStatus,omitempty"`
	HCTlsServerName      *Nullable[string]           `json:"hcTlsServerName,omitempty"`
	HCHealthyThreshold   *Nullable[int32]            `json:"hcHealthyThreshold,omitempty"`
	HCUnhealthyThreshold *Nullable[int32]            `json:"hcUnhealthyThreshold,omitempty"`
	Path                 *Nullable[string]           `json:"path,omitempty"`
	PathMatchType        *Nullable[string]           `json:"pathMatchType,omitempty"`
	RewritePath          *Nullable[string]           `json:"rewritePath,omitempty"`
	RewritePathType      *Nullable[string]           `json:"rewritePathType,omitempty"`
	Priority             *int32                      `json:"priority,omitempty"`
}

func (c *Client) CreateTarget(ctx context.Context, resID int64, target *Target) (*Target, error) {
	path := fmt.Sprintf("/resource/%d/target", resID)
	// Add other optional fields if needed...
	data, err := c.doRequest(ctx, "PUT", path, target)
	if err != nil {
		return nil, err
	}
	var out Target
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) GetTarget(ctx context.Context, targetID int64) (*Target, error) {
	path := fmt.Sprintf("/target/%d", targetID)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var out Target
	err = json.Unmarshal(data, &out)
	return &out, err
}

// UpdateTarget issues POST /target/{targetId} with a TargetUpdate body and
// decodes the merged target and health-check row it returns. The route is
// shared by resource targets and AI-provider targets. The body's nullable
// fields are three-state: an omitted key leaves the field unchanged, a value
// sets it, and the Nullable/NullableList null forms send an explicit JSON
// null that clears the field server-side — see TargetUpdate for the
// per-field treatment, including the hcEnabled and hcHeaders exceptions.
func (c *Client) UpdateTarget(ctx context.Context, targetID int64, body *TargetUpdate) (*Target, error) {
	path := fmt.Sprintf("/target/%d", targetID)
	data, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return nil, err
	}
	var out Target
	err = json.Unmarshal(data, &out)
	return &out, err
}

func (c *Client) DeleteTarget(ctx context.Context, targetID int64) error {
	path := fmt.Sprintf("/target/%d", targetID)
	_, err := c.doRequest(ctx, "DELETE", path, nil)
	return err
}
