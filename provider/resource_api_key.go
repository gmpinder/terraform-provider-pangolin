package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &apiKeyResource{}
var _ resource.ResourceWithImportState = &apiKeyResource{}
var _ resource.ResourceWithValidateConfig = &apiKeyResource{}

func NewApiKeyResource() resource.Resource {
	return &apiKeyResource{}
}

type apiKeyResource struct {
	client *client.Client
}

// apiKeyResourceModel is one organization Integration API key. ApiKey holds
// the composite bearer token <apiKeyId>.<secret> the server authenticates
// Integration API requests with, assembled at create from the response's two
// halves — the only place both are ever handed out: Read keeps the stored
// value, self-healing a pre-fix bare secret, and an imported key records
// null.
// Actions is Optional+Computed and the only mutable attribute: omitted at
// create it settles to the empty set the server holds, and removing it from
// an existing key's config is a no-op that keeps the stored grant, because
// the API rejects an empty action set and cannot revoke every action.
type apiKeyResourceModel struct {
	ID        types.String `tfsdk:"id"`
	OrgID     types.String `tfsdk:"org_id"`
	Name      types.String `tfsdk:"name"`
	Actions   types.Set    `tfsdk:"actions"`
	ApiKey    types.String `tfsdk:"api_key"`
	LastChars types.String `tfsdk:"last_chars"`
	CreatedAt types.String `tfsdk:"created_at"`
}

// apiKeyPageSize is the page size requested from the two offset-paged key
// listings. The server default is the same 1000 and it caps limit only at
// "positive", but the scans still page until a page comes back empty rather
// than trust a short page: OffsetPagination.Total counts the returned page,
// never the org-wide count, so it cannot signal the end of the listing.
const apiKeyPageSize = 1000

// findApiKey looks one key up in the organization's listing. The Integration
// API has no single-key GET, so the listing is the only read path: it is
// paged until a page comes back empty and filtered by id. found is false when
// the scan runs out without the key; err is only ever a failed request.
func findApiKey(ctx context.Context, c *client.Client, orgID string, id string) (*client.ApiKey, bool, error) {
	offset := 0
	for {
		keys, _, err := c.ListApiKeys(ctx, orgID, &client.ApiKeyListOptions{
			Limit:  apiKeyPageSize,
			Offset: offset,
		})
		if err != nil {
			return nil, false, err
		}
		for i := range keys {
			if keys[i].ID == id {
				return &keys[i], true, nil
			}
		}
		if len(keys) == 0 {
			return nil, false, nil
		}
		offset += len(keys)
	}
}

// findApiKeyInAnyOrg is findApiKey for an organization that is not known yet:
// an imported key carries only its apiKeyId, and the API has no cross-org key
// listing, so every organization the token can list is scanned in turn. The
// first hit wins; a key attached to several organizations resolves to the
// first one the org listing returns.
func findApiKeyInAnyOrg(ctx context.Context, c *client.Client, id string) (*client.ApiKey, bool, error) {
	orgs, err := c.ListOrganizations(ctx)
	if err != nil {
		return nil, false, err
	}
	for _, org := range orgs {
		key, found, err := findApiKey(ctx, c, org.OrgId, id)
		if err != nil {
			return nil, false, err
		}
		if found {
			return key, true, nil
		}
	}
	return nil, false, nil
}

// listApiKeyActionIDs gathers every action id granted to the key, paging the
// actions listing until a page comes back empty for the same reason findApiKey
// does. A zero-action key answers the first page with an empty array rather
// than 404, so the result is an empty, non-nil slice: callers record it as an
// empty set, never null.
func listApiKeyActionIDs(ctx context.Context, c *client.Client, orgID string, apiKeyID string) ([]string, error) {
	actionIDs := []string{}
	offset := 0
	for {
		actions, _, err := c.ListApiKeyActions(ctx, orgID, apiKeyID, &client.ApiKeyListOptions{
			Limit:  apiKeyPageSize,
			Offset: offset,
		})
		if err != nil {
			return nil, err
		}
		for _, action := range actions {
			actionIDs = append(actionIDs, action.ActionID)
		}
		if len(actions) == 0 {
			return actionIDs, nil
		}
		offset += len(actions)
	}
}

// normalizeApiKeyBearerToken normalizes a stored api_key value to the
// composite bearer form "<apiKeyId>.<secret>": a bare secret — state recorded
// before the provider stored the composite — gains the apiKeyId prefix, an
// already-composite value passes through untouched, and an empty value (an
// imported key records null) passes through empty. Pure string function: the
// null-versus-unknown decision and the no-replacement consequence stay in
// Read.
func normalizeApiKeyBearerToken(apiKeyID string, stored string) string {
	if stored == "" {
		return ""
	}
	if strings.Contains(stored, ".") {
		return stored
	}
	return client.ApiKeyBearerToken(apiKeyID, stored)
}

func (r *apiKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_key"
}

func (r *apiKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin Integration API key: an organization-scoped credential that authenticates requests against the Pangolin Integration API. Managing keys requires a root token, and the org key listing hides root keys, so this credential is typically bootstrapped once and then used to run everything else.\n\nCreating a key sends its name; the server generates the key id and the secret, stores only a hash of the secret, and returns the plaintext exactly once — in that single create call. The provider records the composite bearer the platform authenticates with, key id and secret joined by a dot, in state. When actions are configured, the provider then grants them in a follow-up call that replaces the whole grant; a key with no actions is inert, and a failed grant rolls the new key back by deleting it.\n\nOnly actions updates in place, and only as a whole-set replacement: every id left out of the next apply is revoked. There is no rename or move endpoint, so the name and the organization force replacement.\n\nReads page the org key list — there is no single-key endpoint — and self-heal a bare secret recorded by older versions into the composite form. Reads also surface the last characters of the secret and the creation time, and the grant listing answers empty for a key with zero actions rather than failing. The delete endpoint is not organization-scoped and deletes the key outright.\n\nAn imported key records the bearer null: no endpoint returns it after create, so an imported key has no usable bearer and consumers must mint a new one.\n\nSee [Integration API](https://docs.pangolin.net/manage/integration-api) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The ID of the Integration API key, assigned by the server. It is also the import identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The ID of the organization the key belongs to. There is no endpoint to move a key between organizations, so changing it replaces the key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the Integration API key. Must be between 1 and 255 characters. Changing the name replaces the key.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"actions": schema.SetAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The action ids granted to the key. The whole set is replaced on every change, so any id left out is revoked; at least one id is required.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"api_key": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "The composite bearer token `<apiKeyId>.<secret>` for Integration API requests. It is handed out exactly once, at create; an imported key records it null and has no usable bearer.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_chars": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The last four characters of the plaintext key, for recognizing it without exposing it.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The creation time of the key, as the ISO-8601 string the server returns.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *apiKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
		return
	}

	r.client = c
}

func (r *apiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data apiKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Decode the configured actions before the key exists: a plan value the
	// model cannot decode must not orphan an already-created key. An omitted
	// actions attribute is UNKNOWN in the plan (Optional+Computed with a null
	// config), so only a known set is decoded; an explicitly empty set never
	// reaches here, ValidateConfig rejects it.
	var actionIDs []string
	if !data.Actions.IsUnknown() && !data.Actions.IsNull() {
		diags := data.Actions.ElementsAs(ctx, &actionIDs, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	created, err := r.client.CreateApiKey(ctx, data.OrgID.ValueString(), &client.ApiKeyCreate{
		Name: data.Name.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating API key", err.Error())
		return
	}

	// Grant the configured actions. The POST replaces the key's whole grant,
	// and a fresh key holds none, so this is the only writer of the grant. A
	// failure here would leave a created key with no state entry behind, so
	// the key is rolled back before the error is reported.
	if len(actionIDs) > 0 {
		if err := r.client.SetApiKeyActions(ctx, data.OrgID.ValueString(), created.ID, actionIDs); err != nil {
			detail := fmt.Sprintf("setting actions on the newly created API key %s: %s", created.ID, err.Error())
			if delErr := r.client.DeleteApiKey(ctx, data.OrgID.ValueString(), created.ID); delErr != nil && !client.IsNotFound(delErr) {
				detail += fmt.Sprintf("; the rollback delete of API key %s also failed (%s), so the key was left in organization %s", created.ID, delErr.Error(), data.OrgID.ValueString())
			}
			resp.Diagnostics.AddError("Error granting API key actions", detail)
			return
		}
	}

	data.ID = types.StringValue(created.ID)
	// The create response is the only place both halves of the composite
	// bearer token are ever handed out, and this is where the composite
	// "<apiKeyId>.<secret>" the server authenticates with is recorded; the
	// bare secret half alone cannot authenticate.
	data.ApiKey = types.StringValue(created.BearerToken())
	data.LastChars = types.StringValue(created.LastChars)
	data.CreatedAt = types.StringValue(created.CreatedAt)
	// The API does not answer the grant at create. A configured set is already
	// known in the plan and stays as configured; an omitted attribute plans
	// UNKNOWN and settles to the empty set the server holds, since no actions
	// POST was sent and a fresh key grants nothing.
	if data.Actions.IsUnknown() {
		emptyActions, diags := types.SetValueFrom(ctx, types.StringType, []string{})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.Actions = emptyActions
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *apiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data apiKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// There is no single-key GET for Integration API keys, so the listing is
	// the only read path. A normal Read knows the organization from state; an
	// imported key does not yet, because the passthrough identifier is the
	// apiKeyId alone, so its organization is discovered by scanning every
	// organization the token can list.
	var key *client.ApiKey
	var found bool
	var err error
	if orgID := data.OrgID.ValueString(); orgID != "" {
		key, found, err = findApiKey(ctx, r.client, orgID, data.ID.ValueString())
	} else {
		key, found, err = findApiKeyInAnyOrg(ctx, r.client, data.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading API key", err.Error())
		return
	}
	if !found {
		// The key was deleted out-of-band, so drop it from state and let the
		// next plan recreate it.
		ids := map[string]any{
			"api_key_id": data.ID.ValueString(),
		}
		// Log the removal at warn level so users see why the API key vanished.
		// The id is also interpolated into the message, since some log sinks
		// only surface the message text.
		tflog.Warn(
			ctx,
			fmt.Sprintf(
				"Integration API key %s was deleted out-of-band, removing it from state",
				data.ID.ValueString(),
			),
			ids,
		)
		resp.State.RemoveResource(ctx)
		return
	}

	if key.OrgID != "" {
		data.OrgID = types.StringValue(key.OrgID)
	}
	data.Name = types.StringValue(key.Name)
	data.LastChars = types.StringValue(key.LastChars)
	data.CreatedAt = types.StringValue(key.CreatedAt)

	// The grant is refreshed as a set: a zero-action key answers the actions
	// listing with an empty array, never 404, so the empty grant is recorded
	// as an empty set rather than null.
	actionIDs, err := listApiKeyActionIDs(ctx, r.client, data.OrgID.ValueString(), data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading API key actions", err.Error())
		return
	}
	actions, diags := types.SetValueFrom(ctx, types.StringType, actionIDs)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Actions = actions

	// The composite bearer is never returned after create, so the stored
	// value is kept across refreshes: a still-unknown value settles to null,
	// the value an imported key records. A known value is normalized to the
	// composite "<apiKeyId>.<secret>" form, which self-heals state recorded
	// before the provider stored the bare secret — the existing key keeps
	// working, no replacement — while an already-composite value passes
	// through untouched.
	if data.ApiKey.IsUnknown() {
		data.ApiKey = types.StringNull()
	} else if !data.ApiKey.IsNull() {
		data.ApiKey = types.StringValue(normalizeApiKeyBearerToken(data.ID.ValueString(), data.ApiKey.ValueString()))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *apiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state apiKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A set whose value resolves only during apply cannot be measured for
	// emptiness at plan time, so ValidateConfig lets it through. If such a
	// value resolves to an empty set here, no POST can satisfy it (the server
	// 400s on an empty set), and recording it in state would claim a grant the
	// API says is unexpressible — the divergence would then propagate through
	// UseStateForUnknown on later plans. Fail instead: state keeps the old
	// grant, and the fix is to remove the attribute or list real actions.
	if !plan.Actions.IsUnknown() && !plan.Actions.IsNull() && len(plan.Actions.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("actions"),
			"Invalid API Key Actions",
			"actions resolved to an empty set during apply, which the API cannot hold: the server rejects an empty action set with 400. Remove the attribute to keep the key's existing grant, or list the actions the key should hold.",
		)
		return
	}

	// Only actions can change: name and org_id force replacement, and the API
	// has no update endpoint for the key itself. A known, non-empty planned
	// set that differs from the stored grant replaces it whole. An UNKNOWN
	// planned set is never posted, and the attribute removed from the config
	// is the documented no-op that keeps the stored grant.
	if !plan.Actions.IsUnknown() && !plan.Actions.IsNull() && !plan.Actions.Equal(state.Actions) && len(plan.Actions.Elements()) > 0 {
		actionIDs := make([]string, 0, len(plan.Actions.Elements()))
		diags := plan.Actions.ElementsAs(ctx, &actionIDs, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := r.client.SetApiKeyActions(ctx, state.OrgID.ValueString(), state.ID.ValueString(), actionIDs); err != nil {
			resp.Diagnostics.AddError("Error updating API key actions", err.Error())
			return
		}
	}

	// The actions POST answers data {} — nothing to map back — and name and
	// org_id force replacement, so the state is the plan itself. The
	// UseStateForUnknown plan modifiers already carried the stored id, api_key,
	// last_chars and created_at into the plan, and actions stays as configured
	// or as carried forward, so no computed value is left unknown to settle.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *apiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data apiKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteApiKey(ctx, data.OrgID.ValueString(), data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			// The API key is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting API key", err.Error())
		return
	}
}

func (r *apiKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import identifier is the key's own apiKeyId, so the import string
	// passes straight into the String id attribute. The passthrough leaves
	// org_id null, so Read discovers the organization by scanning the org
	// listings and fills the rest from the key listing and the actions
	// listing; api_key stays null because no endpoint returns the composite
	// bearer after create, so an imported key yields no usable bearer and
	// consumers must mint a new key to authenticate with it.
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ValidateConfig rejects an explicitly configured empty actions set before
// any request goes out. The server answers the actions POST with 400 on an
// empty array, and a key's grant can never be emptied through this provider:
// revoking every action is not expressible, so the empty set is a config
// error rather than a state the API can hold. Leaving the attribute out is
// the documented no-op — it creates the key inert and keeps an existing
// grant — so only a known, configured, empty set is rejected. A set whose
// value resolves only during apply cannot be measured for emptiness and
// passes as well; Update re-checks for that case and fails the apply with a
// diagnostic rather than record an empty set the server does not hold.
func (r *apiKeyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if req.Config.Raw.IsNull() {
		// The whole config is unknown, for example under an unknown count, so
		// there is nothing to compare yet.
		return
	}

	var data apiKeyResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Actions.IsNull() || data.Actions.IsUnknown() || len(data.Actions.Elements()) > 0 {
		return
	}

	resp.Diagnostics.AddAttributeError(
		path.Root("actions"),
		"Invalid API Key Actions",
		"actions must list at least one action id: the server rejects an empty action set with 400, and a key cannot be emptied of its actions through this provider. Remove the attribute to keep the key's existing grant, or list the actions the key should hold.",
	)
}
