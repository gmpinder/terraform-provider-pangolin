package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &aiProviderTargetResource{}
var _ resource.ResourceWithImportState = &aiProviderTargetResource{}

func NewAiProviderTargetResource() resource.Resource {
	return &aiProviderTargetResource{}
}

type aiProviderTargetResource struct {
	client *client.Client
}

type aiProviderTargetResourceModel struct {
	ID              types.Int64  `tfsdk:"id"`
	ProviderID      types.Int64  `tfsdk:"provider_id"`
	SiteID          types.Int64  `tfsdk:"site_id"`
	IP              types.String `tfsdk:"ip"`
	Port            types.Int32  `tfsdk:"port"`
	Method          types.String `tfsdk:"method"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	Path            types.String `tfsdk:"path"`
	PathMatchType   types.String `tfsdk:"path_match_type"`
	RewritePath     types.String `tfsdk:"rewrite_path"`
	RewritePathType types.String `tfsdk:"rewrite_path_type"`
	Priority        types.Int32  `tfsdk:"priority"`
	InternalPort    types.Int32  `tfsdk:"internal_port"`
	HCHealth        types.String `tfsdk:"hc_health"`
	HealthCheck     types.Object `tfsdk:"health_check"`
}

func (r *aiProviderTargetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_provider_target"
}

func (r *aiProviderTargetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a target of a Pangolin AI provider in target-routing mode: one upstream endpoint behind a custom provider whose targets are the upstreams themselves — the shape a locally hosted model uses. A target names an IP and port behind a site, the protocol and priority used to reach it, optional path and rewrite rules, and an optional health check. The method is the protocol used to reach the target and defaults to https; priority runs from 1 to 1000 and the higher value wins when several targets match a request. Multiple targets per provider get distinct ids; there is no upsert, and enabling a health check requires a non-blank hostname.\n\nCreating a target is gated by the provider: it must exist, use target routing mode, and be of type custom, and the site must belong to the provider organization. The server allocates the port the target is reached on at the site — null for local sites — and seeds the health status, which probes move later.\n\nUpdates replace the target through a body that sends explicit nulls for every optional value the server would otherwise retain, so removals from configuration are honored; the health status and the allocated port are refreshed from the response. The provider and the site force replacement, because Pangolin has no endpoint to re-parent a target.\n\nReads re-fetch the target row, including the allocated port and the current health; a target that disappears out of band leaves state with a warning. Deleting the target removes one endpoint from the provider rotation; deleting a target that is already gone is not an error.\n\nSee [Provider Configuration](https://docs.pangolin.net/manage/ai/providers/configuration) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the target.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"provider_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The ID of the AI provider this target belongs to. The provider must use target routing mode and be of type `custom`.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"site_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The ID of the site that connects to the target. The site must belong to the AI provider's organization.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"ip": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The IP address or hostname of the target.",
			},
			"port": schema.Int32Attribute{
				Required:            true,
				MarkdownDescription: "The port of the target.",
				Validators: []validator.Int32{
					int32validator.Between(1, 65535),
				},
			},
			"method": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("https"),
				MarkdownDescription: "The protocol used to reach the target. The server defaults provider targets to https.",
				Validators: []validator.String{
					stringvalidator.OneOf("http", "https"),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the target is enabled.",
			},
			"path": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The path for the target.",
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.MatchRoot("path_match_type")),
				},
			},
			"path_match_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The path match type.",
				Validators: []validator.String{
					stringvalidator.OneOf("prefix", "exact", "regex"),
					stringvalidator.AlsoRequires(path.MatchRoot("path")),
				},
			},
			"rewrite_path": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The rewrite path.",
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.MatchRoot("rewrite_path_type")),
				},
			},
			"rewrite_path_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The rewrite path type.",
				Validators: []validator.String{
					stringvalidator.OneOf("prefix", "exact", "regex", "stripPrefix"),
					stringvalidator.AlsoRequires(path.MatchRoot("rewrite_path")),
				},
			},
			"priority": schema.Int32Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The priority of the target. Higher wins when several targets match a request. Provider targets allow 1-1000; the server defaults to 100.",
				Default:             int32default.StaticInt32(100),
				Validators: []validator.Int32{
					int32validator.Between(1, 1000),
				},
			},
			"internal_port": schema.Int32Attribute{
				Computed:            true,
				MarkdownDescription: "The port allocated on the site for the target. Assigned by the server at create and reassigned on update; null for local sites.",
			},
			"hc_health": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The current health of the target's health check: healthy, unhealthy, or unknown.",
			},
			"health_check": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(false),
						MarkdownDescription: "Whether health checks are enabled.",
					},
					"path": schema.StringAttribute{
						Optional: true,
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(1),
						},
						MarkdownDescription: "The health check path.",
					},
					"scheme": schema.StringAttribute{
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("http"),
						MarkdownDescription: "The health check scheme (http or https).",
						Validators: []validator.String{
							stringvalidator.OneOf("http", "https"),
						},
					},
					"mode": schema.StringAttribute{
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("http"),
						MarkdownDescription: "The health check mode.",
						Validators: []validator.String{
							stringvalidator.OneOf("http"),
						},
					},
					"hostname": schema.StringAttribute{
						Required:            true,
						MarkdownDescription: "The health check hostname or IP.",
					},
					"port": schema.Int32Attribute{
						Required:            true,
						MarkdownDescription: "The health check port.",
						Validators: []validator.Int32{
							int32validator.Between(1, 65535),
						},
					},
					"interval": schema.Int32Attribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "The health check interval.",
						Default:             int32default.StaticInt32(5),
						Validators: []validator.Int32{
							int32validator.AtLeast(5),
						},
					},
					"unhealthy_interval": schema.Int32Attribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "The health check unhealthy interval.",
						Default:             int32default.StaticInt32(5),
						Validators: []validator.Int32{
							int32validator.AtLeast(5),
						},
					},
					"timeout": schema.Int32Attribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "The health check timeout.",
						Default:             int32default.StaticInt32(1),
						Validators: []validator.Int32{
							int32validator.AtLeast(1),
						},
					},
					"follow_redirects": schema.BoolAttribute{
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(true),
						MarkdownDescription: "Whether to follow redirects during health checks.",
					},
					"method": schema.StringAttribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "The health check method.",
						Default:             stringdefault.StaticString("GET"),
						Validators: []validator.String{
							stringvalidator.OneOf("GET", "PUT", "POST", "HEAD", "DELETE"),
						},
					},
					"status": schema.Int32Attribute{
						Optional:            true,
						MarkdownDescription: "The expected health check status code.",
						Validators: []validator.Int32{
							int32validator.AtLeast(1),
						},
					},
					"tls_server_name": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "The TLS server name for health checks.",
					},
					"headers": schema.ListNestedAttribute{
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Required:            true,
									MarkdownDescription: "Header name.",
								},
								"value": schema.StringAttribute{
									Required:            true,
									MarkdownDescription: "Header value.",
								},
							},
						},
						Optional:            true,
						MarkdownDescription: "List of headers to set when forwarding requests.",
					},
				},
				Optional:            true,
				MarkdownDescription: "Health Check options",
			},
		},
	}
}

func (r *aiProviderTargetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// aiProviderTargetBody builds the create body from the plan. The server
// validates the body with a strictObject, so only the fields the body schema
// carries are set: the create route keys the row by provider id, and the
// response-only fields (ProviderID, InternalPort, AuthToken, HCHealth, ...)
// stay off the body. The whole health-check block is submitted whenever it is
// configured. Updates use aiProviderTargetUpdateBody instead, because the
// update route retains every omitted nullable field.
func aiProviderTargetBody(ctx context.Context, diags *diag.Diagnostics, data aiProviderTargetResourceModel) *client.Target {
	var healthcheck *targetHealthCheck
	var hcHeaders []client.TargetHeader
	diags.Append(data.HealthCheck.As(ctx, &healthcheck, basetypes.ObjectAsOptions{})...)

	if healthcheck != nil && !healthcheck.Headers.IsNull() {
		h := make([]targetHCHeader, len(healthcheck.Headers.Elements()))
		diags.Append(healthcheck.Headers.ElementsAs(ctx, &h, false)...)

		hcHeaders = make([]client.TargetHeader, len(h))

		for i, header := range h {
			hcHeaders[i] = client.TargetHeader{
				Name:  header.Name.ValueString(),
				Value: header.Value.ValueString(),
			}
		}
	}

	target := &client.Target{
		SiteID:          data.SiteID.ValueInt64Pointer(),
		IP:              data.IP.ValueStringPointer(),
		Port:            data.Port.ValueInt32Pointer(),
		Method:          data.Method.ValueStringPointer(),
		Enabled:         data.Enabled.ValueBoolPointer(),
		Path:            data.Path.ValueStringPointer(),
		PathMatchType:   data.PathMatchType.ValueStringPointer(),
		RewritePath:     data.RewritePath.ValueStringPointer(),
		RewritePathType: data.RewritePathType.ValueStringPointer(),
		Priority:        data.Priority.ValueInt32Pointer(),
	}

	if healthcheck != nil {
		target.HCEnabled = healthcheck.Enabled.ValueBoolPointer()
		target.HCPath = healthcheck.Path.ValueStringPointer()
		target.HCScheme = healthcheck.Scheme.ValueStringPointer()
		target.HCMode = healthcheck.Mode.ValueStringPointer()
		target.HCHostname = healthcheck.Hostname.ValueStringPointer()
		target.HCPort = healthcheck.Port.ValueInt32Pointer()
		target.HCInterval = healthcheck.Interval.ValueInt32Pointer()
		target.HCUnhealthyInterval = healthcheck.UnhealthyInterval.ValueInt32Pointer()
		target.HCTimeout = healthcheck.Timeout.ValueInt32Pointer()
		target.HCHeaders = hcHeaders
		target.HCFollowRedirects = healthcheck.FollowRedirects.ValueBoolPointer()
		target.HCMethod = healthcheck.Method.ValueStringPointer()
		target.HCStatus = healthcheck.Status.ValueInt32Pointer()
		target.HCTlsServerName = healthcheck.TlsServerName.ValueStringPointer()
	}

	return target
}

// aiProviderTargetUpdateBody builds the POST /target/{targetId} body from
// the plan and the prior state. Unlike the create body, the update route
// RETAINS every omitted nullable field (updateTarget.ts:308-332, :361-384;
// only hcEnabled and hcHeaders get clear-on-omission), so each field the
// plan nulls but the prior state held non-null is sent as an explicit null,
// following the resourceClearableString discipline in resource_resource.go:
// otherwise server residue would re-seed the attribute on the next Read
// through the health-check rebuild gate (hcHostname/hcPort non-null) and
// leave a permanent diff. Fields the plan retains keep sending their values.
// HCEnabled stays a plain *bool because its null form could only coerce to
// false, and a null Method is rejected for provider targets
// (updateTarget.ts:191-205), so a null or unknown planned method omits the
// key.
func aiProviderTargetUpdateBody(ctx context.Context, diags *diag.Diagnostics, plan, state aiProviderTargetResourceModel) *client.TargetUpdate {
	update := &client.TargetUpdate{
		SiteID:   plan.SiteID.ValueInt64(),
		IP:       plan.IP.ValueString(),
		Port:     plan.Port.ValueInt32Pointer(),
		Enabled:  plan.Enabled.ValueBoolPointer(),
		Priority: plan.Priority.ValueInt32Pointer(),
	}

	// The schema's default makes the planned method always known; a null or
	// unknown value omits the key rather than sending a null the server
	// rejects for provider targets.
	if !plan.Method.IsNull() && !plan.Method.IsUnknown() {
		update.Method = &client.Nullable[string]{Value: plan.Method.ValueString()}
	}

	// A null pathMatchType forces the server to null the rewrite pair too
	// (updateTarget.ts:296, :324-329), so the four path fields are cleared
	// independently by the state-aware discipline below.
	update.Path = aiTargetNullableString(plan.Path, state.Path)
	update.PathMatchType = aiTargetNullableString(plan.PathMatchType, state.PathMatchType)
	update.RewritePath = aiTargetNullableString(plan.RewritePath, state.RewritePath)
	update.RewritePathType = aiTargetNullableString(plan.RewritePathType, state.RewritePathType)

	var planHC, stateHC *targetHealthCheck
	diags.Append(plan.HealthCheck.As(ctx, &planHC, basetypes.ObjectAsOptions{})...)
	diags.Append(state.HealthCheck.As(ctx, &stateHC, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return update
	}

	// The zero value of the block struct is all-null, so it doubles as the
	// prior for an absent state block: a plan-null subfield then omits its
	// key.
	var priorHC targetHealthCheck
	if stateHC != nil {
		priorHC = *stateHC
	}

	if planHC == nil {
		// The block is gone from the plan. When the prior state held one,
		// send hcEnabled false plus explicit nulls for every hc field the
		// server would retain — notably hcHostname and hcPort, which gate
		// the Read rebuild — and the null form of the headers list, so the
		// stored row converges to the absent block. When the prior state
		// also lacked the block, omit every hc key instead: the server
		// coerces an omitted hcEnabled to false, which is already its
		// value, and there is no residue to clear.
		if stateHC != nil {
			hcEnabledOff := false
			update.HCEnabled = &hcEnabledOff
			update.HCPath = &client.Nullable[string]{Null: true}
			update.HCScheme = &client.Nullable[string]{Null: true}
			update.HCMode = &client.Nullable[string]{Null: true}
			update.HCHostname = &client.Nullable[string]{Null: true}
			update.HCPort = &client.Nullable[int32]{Null: true}
			update.HCInterval = &client.Nullable[int32]{Null: true}
			update.HCUnhealthyInterval = &client.Nullable[int32]{Null: true}
			update.HCTimeout = &client.Nullable[int32]{Null: true}
			update.HCHeaders = client.NullNullableList[client.TargetHeader]()
			update.HCFollowRedirects = &client.Nullable[bool]{Null: true}
			update.HCMethod = &client.Nullable[string]{Null: true}
			update.HCStatus = &client.Nullable[int32]{Null: true}
			update.HCTlsServerName = &client.Nullable[string]{Null: true}
		}
		return update
	}

	update.HCEnabled = planHC.Enabled.ValueBoolPointer()
	update.HCPath = aiTargetNullableString(planHC.Path, priorHC.Path)
	update.HCScheme = aiTargetNullableString(planHC.Scheme, priorHC.Scheme)
	update.HCMode = aiTargetNullableString(planHC.Mode, priorHC.Mode)
	update.HCHostname = aiTargetNullableString(planHC.Hostname, priorHC.Hostname)
	update.HCPort = aiTargetNullableInt32(planHC.Port, priorHC.Port)
	update.HCInterval = aiTargetNullableInt32(planHC.Interval, priorHC.Interval)
	update.HCUnhealthyInterval = aiTargetNullableInt32(planHC.UnhealthyInterval, priorHC.UnhealthyInterval)
	update.HCTimeout = aiTargetNullableInt32(planHC.Timeout, priorHC.Timeout)
	update.HCHeaders = aiTargetHeaders(ctx, diags, planHC.Headers, priorHC.Headers)
	update.HCFollowRedirects = aiTargetNullableBool(planHC.FollowRedirects, priorHC.FollowRedirects)
	update.HCMethod = aiTargetNullableString(planHC.Method, priorHC.Method)
	update.HCStatus = aiTargetNullableInt32(planHC.Status, priorHC.Status)
	update.HCTlsServerName = aiTargetNullableString(planHC.TlsServerName, priorHC.TlsServerName)

	return update
}

// aiTargetNullableString maps a planned string plus its prior state value
// into the three-state TargetUpdate body, following the
// resourceClearableString discipline in resource_resource.go: a set planned
// value writes the string; a null planned value sends an explicit JSON null
// only when the prior state held a non-null value, so the server clears the
// column instead of retaining residue the next Read would resurrect; a null
// planned value over a null or unknown prior state omits the key. An
// unknown planned value cannot reach these attributes; omit the key if one
// ever does.
func aiTargetNullableString(planned, prior types.String) *client.Nullable[string] {
	if planned.IsUnknown() {
		return nil
	}
	if planned.IsNull() {
		if prior.IsNull() || prior.IsUnknown() {
			return nil
		}
		return &client.Nullable[string]{Null: true}
	}
	return &client.Nullable[string]{Value: planned.ValueString()}
}

// aiTargetNullableInt32 is aiTargetNullableString for an int32 field.
func aiTargetNullableInt32(planned, prior types.Int32) *client.Nullable[int32] {
	if planned.IsUnknown() {
		return nil
	}
	if planned.IsNull() {
		if prior.IsNull() || prior.IsUnknown() {
			return nil
		}
		return &client.Nullable[int32]{Null: true}
	}
	return &client.Nullable[int32]{Value: planned.ValueInt32()}
}

// aiTargetNullableBool is aiTargetNullableString for a bool field.
func aiTargetNullableBool(planned, prior types.Bool) *client.Nullable[bool] {
	if planned.IsUnknown() {
		return nil
	}
	if planned.IsNull() {
		if prior.IsNull() || prior.IsUnknown() {
			return nil
		}
		return &client.Nullable[bool]{Null: true}
	}
	return &client.Nullable[bool]{Value: planned.ValueBool()}
}

// aiTargetHeaders maps the planned headers list plus its prior state list
// into the three-state TargetUpdate body. hcHeaders is a nullable list the
// server clears when the key is omitted (updateTarget.ts:334-337, :374): a
// non-empty list replaces the stored list; an empty list sends the clear
// sentinel [], which the server stores as the stringified empty array and
// Read decodes back into an empty list; an absent attribute sends an
// explicit null only when the prior state held a list, clearing residue the
// next Read would otherwise resurrect. An unknown planned value cannot
// reach this attribute; omit the key if one ever does.
func aiTargetHeaders(ctx context.Context, diags *diag.Diagnostics, planned, prior types.List) *client.NullableList[client.TargetHeader] {
	if planned.IsUnknown() {
		return nil
	}
	if planned.IsNull() {
		if prior.IsNull() || prior.IsUnknown() {
			return nil
		}
		return client.NullNullableList[client.TargetHeader]()
	}

	h := make([]targetHCHeader, len(planned.Elements()))
	diags.Append(planned.ElementsAs(ctx, &h, false)...)
	if diags.HasError() {
		return nil
	}

	headers := make([]client.TargetHeader, len(h))
	for i, header := range h {
		headers[i] = client.TargetHeader{
			Name:  header.Name.ValueString(),
			Value: header.Value.ValueString(),
		}
	}
	if len(headers) == 0 {
		return client.ClearNullableList[client.TargetHeader]()
	}
	return client.NewNullableList(headers)
}

func (r *aiProviderTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data aiProviderTargetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	target := aiProviderTargetBody(ctx, &resp.Diagnostics, data)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateAiProviderTarget(ctx, data.ProviderID.ValueInt64(), target)
	if err != nil {
		resp.Diagnostics.AddError("Error creating AI provider target", err.Error())
		return
	}

	data.ID = types.Int64PointerValue(created.ID)
	// internal_port and hc_health are server-assigned and unknown in the
	// plan, so settle them from the create response instead of leaving the
	// unknown values in state.
	data.InternalPort = types.Int32PointerValue(created.InternalPort)
	data.HCHealth = types.StringPointerValue(created.HCHealth)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiProviderTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data aiProviderTargetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	target, err := r.client.GetTarget(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The AI provider target was deleted out-of-band, so drop it from
			// state and let the next plan recreate it.
			ids := map[string]any{
				"target_id":   data.ID.ValueInt64(),
				"provider_id": data.ProviderID.ValueInt64(),
			}
			// Log the removal at warn level so users see why the target
			// vanished. The ids are also interpolated into the message, since
			// some log sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"AI provider target %d of provider %d was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
					data.ProviderID.ValueInt64(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading AI provider target", err.Error())
		return
	}

	data.ID = types.Int64PointerValue(target.ID)
	data.ProviderID = types.Int64PointerValue(target.ProviderID)
	data.SiteID = types.Int64PointerValue(target.SiteID)
	data.IP = types.StringPointerValue(target.IP)
	data.Port = types.Int32PointerValue(target.Port)
	data.Method = types.StringPointerValue(target.Method)
	data.Enabled = types.BoolPointerValue(target.Enabled)
	data.Path = types.StringPointerValue(target.Path)
	data.PathMatchType = types.StringPointerValue(target.PathMatchType)
	data.RewritePath = types.StringPointerValue(target.RewritePath)
	data.RewritePathType = types.StringPointerValue(target.RewritePathType)
	data.Priority = types.Int32PointerValue(target.Priority)
	data.InternalPort = types.Int32PointerValue(target.InternalPort)
	data.HCHealth = types.StringPointerValue(target.HCHealth)

	// The health-check block is only rebuilt from the API when both the
	// hostname and port come back non-null; otherwise the block already in
	// state (typically null) is echoed back.
	if target.HCHostname != nil && target.HCPort != nil {
		healthcheck := targetHealthCheck{
			Enabled:           types.BoolPointerValue(target.HCEnabled),
			Path:              types.StringPointerValue(target.HCPath),
			Scheme:            types.StringPointerValue(target.HCScheme),
			Mode:              types.StringPointerValue(target.HCMode),
			Hostname:          types.StringPointerValue(target.HCHostname),
			Port:              types.Int32PointerValue(target.HCPort),
			Interval:          types.Int32PointerValue(target.HCInterval),
			UnhealthyInterval: types.Int32PointerValue(target.HCUnhealthyInterval),
			Timeout:           types.Int32PointerValue(target.HCTimeout),
			FollowRedirects:   types.BoolPointerValue(target.HCFollowRedirects),
			Method:            types.StringPointerValue(target.HCMethod),
			Status:            types.Int32PointerValue(target.HCStatus),
			TlsServerName:     types.StringPointerValue(target.HCTlsServerName),
		}

		var diags diag.Diagnostics
		if target.HCHeaders != nil {
			hcHeaders := []attr.Value{}

			for _, header := range target.HCHeaders {
				obj, diags := types.ObjectValue(
					map[string]attr.Type{
						"name":  types.StringType,
						"value": types.StringType,
					},
					map[string]attr.Value{
						"name":  types.StringValue(header.Name),
						"value": types.StringValue(header.Value),
					},
				)

				if !diags.HasError() {
					hcHeaders = append(hcHeaders, obj)
				}
				resp.Diagnostics.Append(diags...)
			}

			healthcheck.Headers, diags = types.ListValue(
				basetypes.ObjectType{
					AttrTypes: map[string]attr.Type{
						"name":  types.StringType,
						"value": types.StringType,
					},
				},
				hcHeaders,
			)

			resp.Diagnostics.Append(diags...)
		} else {
			// The API returned no headers: a typed null list matches the
			// schema's element type, unlike the untyped zero value.
			healthcheck.Headers = types.ListNull(
				basetypes.ObjectType{
					AttrTypes: map[string]attr.Type{
						"name":  types.StringType,
						"value": types.StringType,
					},
				},
			)
		}

		data.HealthCheck, diags = types.ObjectValueFrom(ctx, data.HealthCheck.AttributeTypes(ctx), healthcheck)
		resp.Diagnostics.Append(diags...)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiProviderTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state aiProviderTargetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The update route retains every omitted nullable field, so the body is
	// built state-aware: fields the plan removed are sent as explicit nulls
	// and fields the plan retains keep sending their values.
	update := aiProviderTargetUpdateBody(ctx, &resp.Diagnostics, data, state)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateTarget(ctx, state.ID.ValueInt64(), update)
	if err != nil {
		resp.Diagnostics.AddError("Error updating AI provider target", err.Error())
		return
	}

	data.ID = state.ID
	// The server reassigns internalPort on update and refreshes hcHealth, so
	// both computed attributes come from the response rather than the plan,
	// which still carries the pre-update values (or unknown).
	data.InternalPort = types.Int32PointerValue(updated.InternalPort)
	data.HCHealth = types.StringPointerValue(updated.HCHealth)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiProviderTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data aiProviderTargetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteTarget(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The target is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting AI provider target", err.Error())
		return
	}
}

func (r *aiProviderTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected id to be an integer. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
