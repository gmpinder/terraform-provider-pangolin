package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &aiProviderResource{}
var _ resource.ResourceWithImportState = &aiProviderResource{}

func NewAiProviderResource() resource.Resource {
	return &aiProviderResource{}
}

type aiProviderResource struct {
	client *client.Client
}

type aiProviderResourceModel struct {
	ID                   types.Int64  `tfsdk:"id"`
	OrgID                types.String `tfsdk:"org_id"`
	Name                 types.String `tfsdk:"name"`
	NiceID               types.String `tfsdk:"nice_id"`
	Type                 types.String `tfsdk:"type"`
	UpstreamURL          types.String `tfsdk:"upstream_url"`
	ApiKey               types.String `tfsdk:"api_key"`
	AuthType             types.String `tfsdk:"auth_type"`
	RoutingMode          types.String `tfsdk:"routing_mode"`
	Capabilities         types.List   `tfsdk:"capabilities"`
	Headers              types.List   `tfsdk:"headers"`
	SkipTlsVerification  types.Bool   `tfsdk:"skip_tls_verification"`
	Enabled              types.Bool   `tfsdk:"enabled"`
	ApiKeyLastChars      types.String `tfsdk:"api_key_last_chars"`
	EffectiveUpstreamURL types.String `tfsdk:"effective_upstream_url"`
	CreatedAt            types.Int64  `tfsdk:"created_at"`
	UpdatedAt            types.Int64  `tfsdk:"updated_at"`
}

// aiProviderHeaderModel is one entry of the headers list. The API returns
// header values in plaintext on read, so the value is marked Sensitive.
type aiProviderHeaderModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// aiProviderHeaderObjectType is the element object type of the headers list.
var aiProviderHeaderObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"name":  types.StringType,
		"value": types.StringType,
	},
}

// aiProviderHeadersList renders the API's header list as a terraform list,
// mapping an empty or absent API list to a null list so state stays consistent
// with a config that omits headers.
func aiProviderHeadersList(ctx context.Context, headers []client.AiProviderHeader) (types.List, diag.Diagnostics) {
	if len(headers) == 0 {
		return types.ListNull(aiProviderHeaderObjectType), nil
	}
	elems := make([]aiProviderHeaderModel, 0, len(headers))
	for _, h := range headers {
		elems = append(elems, aiProviderHeaderModel{
			Name:  types.StringValue(h.Name),
			Value: types.StringValue(h.Value),
		})
	}
	return types.ListValueFrom(ctx, aiProviderHeaderObjectType, elems)
}

// aiProviderCapabilitiesList renders the API's capability strings as a
// terraform list of strings, mapping an absent list to a null list.
func aiProviderCapabilitiesList(ctx context.Context, capabilities []string) (types.List, diag.Diagnostics) {
	if len(capabilities) == 0 {
		return types.ListNull(types.StringType), nil
	}
	return types.ListValueFrom(ctx, types.StringType, capabilities)
}

// aiProviderStringList extracts a terraform list of strings into a Go slice,
// reporting nil for a null or unknown list so callers can omit the field.
func aiProviderStringList(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	elems := make([]string, 0, len(list.Elements()))
	diags := list.ElementsAs(ctx, &elems, false)
	return elems, diags
}

// aiProviderHeaderModels extracts the headers list into client structs,
// reporting nil for a null or unknown list so callers can omit the field.
func aiProviderHeaderModels(ctx context.Context, list types.List) ([]client.AiProviderHeader, diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	var elems []aiProviderHeaderModel
	diags := list.ElementsAs(ctx, &elems, false)
	if diags.HasError() {
		return nil, diags
	}
	headers := make([]client.AiProviderHeader, 0, len(elems))
	for _, e := range elems {
		headers = append(headers, client.AiProviderHeader{
			Name:  e.Name.ValueString(),
			Value: e.Value.ValueString(),
		})
	}
	return headers, diags
}

func (r *aiProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_provider"
}

func (r *aiProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin organization AI provider: an upstream language-model endpoint — a hosted service or a custom one — that inference resources attach to and the AI gateway routes model traffic through. A provider declares its type, upstream URL, credentials, the API capabilities it exposes, and how requests are routed: to the upstream URL, or to a list of targets for a locally hosted model. The routing mode also decides which targets may be attached.\n\nCreating a provider registers it in the organization; the server generates the human-readable nice id, resolves the default capability set for known provider types, and requires an upstream URL for every URL-routed type. The API key is sent once and echoed back by the server in plaintext on create and single reads, while the key listing omits it; the provider treats the configuration as the owner of the key, so removing it from configuration forgets the key in state without touching the stored one.\n\nUpdates change the provider in place, including key rotation — only a changed, known key is sent, never a blank. The organization and the type force replacement: Pangolin has no endpoint to retype a provider or move one between organizations.\n\nReads re-fetch the provider row, including the last characters of the stored key for recognition and the effective upstream URL the relay actually uses; import seeds the API key through a single read, and headers cleared out of band keep their recorded values in state until the configuration changes. Attachments on resources and site resources must name an enabled provider in the same organization.\n\nSee [AI Providers](https://docs.pangolin.net/manage/ai/providers/overview) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the AI provider.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The ID of the organization this AI provider belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the AI provider. Must not be empty.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"nice_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The human-readable ID of the AI provider, auto-generated by the server.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The type of the AI provider. Changing the type replaces the provider.",
				Validators: []validator.String{
					stringvalidator.OneOf("openai", "anthropic", "googleGemini", "vertexAi", "bedrock", "microsoftFoundry", "openRouter", "vercelAiGateway", "custom"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"upstream_url": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The upstream URL of the AI provider. Known provider types resolve to their default endpoint when unset; a target-mode provider stores no URL — the server clears the stored value.",
			},
			"api_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "The upstream API key. The configuration owns this attribute: removing it forgets the key in state while leaving the stored key on the server.",
			},
			"auth_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "How the relay authenticates to the upstream provider. Resolved from the provider type when unset.",
				Validators: []validator.String{
					stringvalidator.OneOf("bearer", "x-api-key", "x-goog-api-key", "hec", "cf-aig-authorization", "none", "passthrough"),
				},
			},
			"routing_mode": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "How requests are routed (url or target). Only custom providers may use target.",
				Validators: []validator.String{
					stringvalidator.OneOf("url", "target"),
				},
			},
			"capabilities": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The API capabilities the provider exposes; known provider types resolve to a default set when unset. Must carry at least one capability.",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"headers": schema.ListNestedAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Extra HTTP headers the relay forwards to the upstream provider. Values are returned in plaintext on read, so they are marked sensitive.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "The header name.",
						},
						"value": schema.StringAttribute{
							Required:            true,
							Sensitive:           true,
							MarkdownDescription: "The header value.",
						},
					},
				},
			},
			"skip_tls_verification": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether the relay skips TLS verification of the upstream provider. Defaults to false.",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the AI provider is enabled. Defaults to true.",
			},
			"api_key_last_chars": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The last characters of the stored API key, for display.",
			},
			"effective_upstream_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The upstream URL the relay actually uses.",
			},
			"created_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Creation time of the AI provider, in epoch milliseconds.",
			},
			"updated_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Last update time of the AI provider, in epoch milliseconds.",
			},
		},
	}
}

func (r *aiProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// applyAiProvider copies the API object into the model. It only overwrites a
// field when the API actually answers one, so a null config value the server
// resolved (for example upstream_url) keeps the model's current value instead
// of churning it to an empty string.
//
// An Optional+Computed attribute with a null config is UNKNOWN in the plan,
// and the server answers null for headers, capabilities, and the enum fields
// when nothing is stored, which would leave the unknown plan value in state
// and fail the apply-consistency check. So every attribute the API did not
// answer is explicitly settled: a known value already in the model is kept
// (overwriting a value the plan committed to with null is an inconsistent
// apply), and a still-unknown value is resolved to null, the same value a
// later Read records for an absent attribute, so imported state matches
// applied state.
//
// api_key is config-authoritative and takes the strictest form of that rule.
// The server echoes the stored plaintext key on create, read, and update, so
// letting the response refill an already-settled value breaks "inconsistent
// result after apply" on every apply whose config omits the attribute, the
// refresh immediately after an import included. Only a still-unknown value is
// settled here: from the response when the API answered one, which is Create
// seeding the key it just sent or an unknown config value resolving, and to
// null otherwise.
func (d *aiProviderResourceModel) applyAiProvider(ctx context.Context, provider *client.AiProvider, diags *diag.Diagnostics) {
	d.ID = types.Int64Value(int64(provider.ID))
	if provider.OrgID != "" {
		d.OrgID = types.StringValue(provider.OrgID)
	} else if d.OrgID.IsUnknown() {
		d.OrgID = types.StringNull()
	}
	d.Name = types.StringValue(provider.Name)
	d.NiceID = types.StringValue(provider.NiceID)
	d.Type = types.StringValue(provider.Type)
	if provider.UpstreamURL != nil {
		d.UpstreamURL = types.StringPointerValue(provider.UpstreamURL)
	} else if d.UpstreamURL.IsUnknown() {
		d.UpstreamURL = types.StringNull()
	}
	// A key the model already settled, including the null that a config which
	// omits api_key plans, is never replaced by the key the server echoes
	// back; see the method comment above.
	if d.ApiKey.IsUnknown() {
		if provider.ApiKey != "" {
			d.ApiKey = types.StringValue(provider.ApiKey)
		} else {
			d.ApiKey = types.StringNull()
		}
	}
	if provider.AuthType != "" {
		d.AuthType = types.StringValue(provider.AuthType)
	} else if d.AuthType.IsUnknown() {
		d.AuthType = types.StringNull()
	}
	if provider.RoutingMode != "" {
		d.RoutingMode = types.StringValue(provider.RoutingMode)
	} else if d.RoutingMode.IsUnknown() {
		d.RoutingMode = types.StringNull()
	}
	if len(provider.Capabilities) > 0 {
		capabilities, ds := aiProviderCapabilitiesList(ctx, provider.Capabilities)
		diags.Append(ds...)
		d.Capabilities = capabilities
	} else if d.Capabilities.IsUnknown() {
		d.Capabilities = types.ListNull(types.StringType)
	}
	if len(provider.Headers) > 0 {
		headers, ds := aiProviderHeadersList(ctx, provider.Headers)
		diags.Append(ds...)
		d.Headers = headers
	} else if d.Headers.IsUnknown() {
		d.Headers = types.ListNull(aiProviderHeaderObjectType)
	}
	if provider.SkipTlsVerification != nil {
		d.SkipTlsVerification = types.BoolPointerValue(provider.SkipTlsVerification)
	} else if d.SkipTlsVerification.IsUnknown() {
		d.SkipTlsVerification = types.BoolNull()
	}
	if provider.Enabled != nil {
		d.Enabled = types.BoolPointerValue(provider.Enabled)
	} else if d.Enabled.IsUnknown() {
		d.Enabled = types.BoolNull()
	}
	d.ApiKeyLastChars = types.StringValue(provider.ApiKeyLastChars)
	d.EffectiveUpstreamURL = types.StringPointerValue(provider.EffectiveUpstreamUrl)
	d.CreatedAt = types.Int64Value(provider.CreatedAt)
	d.UpdatedAt = types.Int64Value(provider.UpdatedAt)
}

func (r *aiProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data aiProviderResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	capabilities, diags := aiProviderStringList(ctx, data.Capabilities)
	resp.Diagnostics.Append(diags...)
	headers, diags := aiProviderHeaderModels(ctx, data.Headers)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := &client.AiProviderCreate{
		Name:                data.Name.ValueString(),
		Type:                data.Type.ValueString(),
		ApiKey:              data.ApiKey.ValueString(),
		AuthType:            data.AuthType.ValueString(),
		RoutingMode:         data.RoutingMode.ValueString(),
		Capabilities:        capabilities,
		Headers:             headers,
		SkipTlsVerification: data.SkipTlsVerification.ValueBoolPointer(),
		Enabled:             data.Enabled.ValueBoolPointer(),
	}
	// upstream_url is Optional+Computed, so a config that omits it plans an
	// unknown value, and ValueStringPointer turns unknown into a pointer to
	// the empty string, which omitempty keeps and the server rejects as an
	// invalid URL. A custom provider in target routing mode is not required
	// to carry one, so omit the key for an unknown or null value and let the
	// server resolve it, the same unknown guard the update body applies.
	if !data.UpstreamURL.IsUnknown() && !data.UpstreamURL.IsNull() {
		body.UpstreamURL = data.UpstreamURL.ValueStringPointer()
	}

	created, err := r.client.CreateAiProvider(ctx, data.OrgID.ValueString(), body)
	if err != nil {
		resp.Diagnostics.AddError("Error creating AI provider", err.Error())
		return
	}

	data.applyAiProvider(ctx, created, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data aiProviderResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	provider, err := r.client.GetAiProvider(ctx, int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The AI provider was deleted out-of-band, so drop it from state
			// and let the next plan recreate it.
			ids := map[string]any{
				"ai_provider_id": data.ID.ValueInt64(),
			}
			// Log the removal at warn level so users see why the AI provider
			// vanished. The id is also interpolated into the message, since
			// some log sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"AI provider %d was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading AI provider", err.Error())
		return
	}

	data.applyAiProvider(ctx, provider, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// aiProviderUpdateBody builds the update body from the fields that actually
// changed; the body omits nil pointers and empty strings, leaving the rest
// untouched server-side. Optional+Computed attributes are UNKNOWN in the plan
// when the config leaves them out, so require a known plan value too: an
// unknown value decodes to the empty string, and the API rejects an empty
// authType or routingMode with "Invalid option".
func aiProviderUpdateBody(ctx context.Context, data, state aiProviderResourceModel) (*client.AiProviderUpdate, diag.Diagnostics) {
	var diags diag.Diagnostics
	body := &client.AiProviderUpdate{}

	if !data.Name.IsUnknown() && !data.Name.Equal(state.Name) {
		body.Name = data.Name.ValueString()
	}
	if !data.UpstreamURL.IsUnknown() && !data.UpstreamURL.Equal(state.UpstreamURL) && !data.UpstreamURL.IsNull() {
		body.UpstreamURL = data.UpstreamURL.ValueStringPointer()
	}
	if !data.ApiKey.IsUnknown() && !data.ApiKey.Equal(state.ApiKey) && !data.ApiKey.IsNull() {
		// Rotating the key means sending the new plaintext key. An absent key
		// (null config) must never rotate the stored key to blank.
		body.ApiKey = data.ApiKey.ValueStringPointer()
	}
	if !data.AuthType.IsUnknown() && !data.AuthType.Equal(state.AuthType) && !data.AuthType.IsNull() {
		body.AuthType = data.AuthType.ValueStringPointer()
	}
	if !data.RoutingMode.IsUnknown() && !data.RoutingMode.Equal(state.RoutingMode) && !data.RoutingMode.IsNull() {
		body.RoutingMode = data.RoutingMode.ValueStringPointer()
	}
	aiProviderUpdateCapabilities(ctx, data.Capabilities, state.Capabilities, body, &diags)
	aiProviderUpdateHeaders(ctx, data.Headers, state.Headers, body, &diags)
	if !data.SkipTlsVerification.IsUnknown() && !data.SkipTlsVerification.Equal(state.SkipTlsVerification) {
		body.SkipTlsVerification = data.SkipTlsVerification.ValueBoolPointer()
	}
	if !data.Enabled.IsUnknown() && !data.Enabled.Equal(state.Enabled) {
		body.Enabled = data.Enabled.ValueBoolPointer()
	}
	return body, diags
}

// aiProviderUpdateCapabilities applies a changed capabilities list to the
// update body. capabilities and headers are nullable lists on the update
// body: a nil pointer omits the key and leaves the list alone, NewNullableList
// replaces it, and ClearNullableList sends [] so the server empties it
// (updateAiProvider.ts:199-212 applies either list as soon as the key is
// present), which a plain slice with omitempty cannot express.
func aiProviderUpdateCapabilities(ctx context.Context, current, stored types.List, body *client.AiProviderUpdate, diags *diag.Diagnostics) {
	if current.IsUnknown() || current.Equal(stored) {
		return
	}
	if current.IsNull() || len(current.Elements()) == 0 {
		// Backstop: the schema's listvalidator.SizeAtLeast(1) already
		// rejects an empty list set in the config at plan time, so this
		// only fires for a value that was unknown until apply. The server
		// re-validates the merged row and rejects an empty effective
		// capability set for every provider type
		// (updateAiProvider.ts:148-163), so emptying the list is not a
		// change the API can apply. Say so rather than send a request
		// that answers 400 "At least one capability is required".
		diags.AddAttributeError(
			path.Root("capabilities"),
			"Invalid AI Provider Capabilities",
			"capabilities cannot be emptied; at least one capability is required.",
		)
		return
	}
	capabilities, ds := aiProviderStringList(ctx, current)
	diags.Append(ds...)
	if !diags.HasError() {
		body.Capabilities = client.NewNullableList(capabilities)
	}
}

// aiProviderUpdateHeaders applies a changed headers list to the update body.
// headers is the nullable list of this body, so [] (never null) is what
// empties the stored set; the plan's empty list then settles state to match
// it.
func aiProviderUpdateHeaders(ctx context.Context, current, stored types.List, body *client.AiProviderUpdate, diags *diag.Diagnostics) {
	if current.IsUnknown() || current.Equal(stored) {
		return
	}
	if current.IsNull() || len(current.Elements()) == 0 {
		body.Headers = client.ClearNullableList[client.AiProviderHeader]()
		return
	}
	headers, ds := aiProviderHeaderModels(ctx, current)
	diags.Append(ds...)
	if !diags.HasError() {
		body.Headers = client.NewNullableList(headers)
	}
}

func (r *aiProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state aiProviderResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body, diags := aiProviderUpdateBody(ctx, data, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateAiProvider(ctx, int(state.ID.ValueInt64()), body)
	if err != nil {
		resp.Diagnostics.AddError("Error updating AI provider", err.Error())
		return
	}

	data.applyAiProvider(ctx, updated, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	data.ID = state.ID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data aiProviderResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteAiProvider(ctx, int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The AI provider is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting AI provider", err.Error())
		return
	}
}

func (r *aiProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import identifier is the numeric AI provider id; Read fills the
	// remaining attributes from the API, except api_key, which is read here
	// because Read never refills it. The id attribute is Int64, so the import
	// string is parsed and set as a number rather than passed through.
	aiProviderID, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected id to be an integer. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(aiProviderID))...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		return
	}

	// api_key is config-authoritative and Read never refills it (see
	// applyAiProvider), so the import itself has to seed the key the API does
	// hand back, or the imported state would forget it. A failed lookup is
	// not fatal here: the Read that follows an import reports it.
	imported, err := r.client.GetAiProvider(ctx, int(aiProviderID))
	if err != nil {
		resp.Diagnostics.AddWarning(
			"Unable to read AI provider API key during import",
			fmt.Sprintf("Imported AI provider %d without its api_key: %s", aiProviderID, err),
		)
		return
	}
	if imported.ApiKey != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("api_key"), types.StringValue(imported.ApiKey))...)
	}
}
