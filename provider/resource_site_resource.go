package provider

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &siteResourceResource{}
var _ resource.ResourceWithImportState = &siteResourceResource{}
var _ resource.ResourceWithUpgradeState = &siteResourceResource{}
var _ resource.ResourceWithModifyPlan = &siteResourceResource{}
var schemaV0 = schema.Schema{
	MarkdownDescription: "Manages a site resource (Host or CIDR mode).",
	Attributes: map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			Computed:            true,
			MarkdownDescription: "The ID of the site resource.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"nice_id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "The human-readable ID of the site resource.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"org_id": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The ID of the organization.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The name of the site resource.",
		},
		"mode": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The mode of the resource (host or cidr).",
			Validators: []validator.String{
				stringvalidator.OneOf("host", "cidr"),
			},
		},
		"site_id": schema.Int64Attribute{
			Required:            true,
			MarkdownDescription: "The ID of the site.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.RequiresReplace(),
			},
		},
		"destination": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The destination address or CIDR.",
		},
		"enabled": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
			MarkdownDescription: "Whether the resource is enabled.",
		},
		"alias": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "The alias for the resource.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^(?:[a-zA-Z0-9*?](?:[a-zA-Z0-9*?-]{0,61}[a-zA-Z0-9*?])?\.)+[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`),
					"Alias must be a fully qualified domain name with optional wildcards",
				),
			},
		},
		"user_ids": schema.ListAttribute{
			ElementType: types.StringType,
			Optional:    true,
			Computed:    true,

			MarkdownDescription: "The list of user IDs allowed to access this resource.",
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"role_ids": schema.ListAttribute{
			ElementType: types.Int64Type,
			Optional:    true,
			Computed:    true,

			MarkdownDescription: "The list of role IDs allowed to access this resource.",
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"client_ids": schema.ListAttribute{
			ElementType: types.Int64Type,
			Optional:    true,
			Computed:    true,

			MarkdownDescription: "The list of client IDs allowed to access this resource.",
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"tcp_port_range_string": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(""),
			MarkdownDescription: "The TCP port range allowed (e.g., '80,443' or '*'). Defaults to blocking traffic.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^(?:(?:[0-9-]+,?)+|\*)$`),
					"Port range must be like 80,43,8000-8500",
				),
			},
		},
		"udp_port_range_string": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(""),
			MarkdownDescription: "The UDP port range allowed (e.g., '53' or '*'). Defaults to blocking traffic.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^(?:(?:[0-9-]+,?)+|\*)$`),
					"Port range must be like 80,43,8000-8500",
				),
			},
		},
		"disable_icmp": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: "Whether to disable ICMP for this resource.",
		},
	},
}
var schemaV1 = schema.Schema{
	Version:             1,
	MarkdownDescription: "Manages a Pangolin site resource: a host, CIDR, or inference entry point reachable only from inside sites, through the site-connector tunnels. A site resource names a destination behind one or more sites and grants access to users, roles, and clients; inference-mode site resources are the organization public inference endpoints the AI gateway serves.\n\nCreating a site resource registers it with the attached sites, the destination, the access lists, and the port controls. The create call does not carry the enabled flag — the server create endpoint rejects it — so a resource created with `enabled = false` stays enabled on the server until the next apply, when the refresh exposes the default and the in-place update applies it; for inference resources the provider also writes the AI provider attachments through the attachment endpoint, the only write path that honors the per-attachment access mode and enabled flag. The server generates the human-readable nice id.\n\nIn inference mode the server forces the port controls and the ICMP setting and drops the site attachment requirement, because inference traffic arrives through the gateway rather than the site tunnels. Changing the attached sites forces replacement. Updates resend the site attachments on every apply, which is what keeps inference resources unattached on the server, and the AI attachment set is written only when it changes — a failed write leaves state untouched so the next apply reconciles it.\n\nThe access lists and attachments all reference other constructs by id: sites, roles, users, clients, and AI providers in the same organization. Reads scan the organization site-resource list — Pangolin has no single-resource endpoint — plus the access lists and the AI attachments.\n\nDeleting the site resource removes it from the sites.\n\nSee [Understanding Resources](https://docs.pangolin.net/manage/resources/understanding-resources) in the Pangolin documentation.",
	Attributes: map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			Computed:            true,
			MarkdownDescription: "The ID of the site resource.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"nice_id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "The human-readable ID of the site resource.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"org_id": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The ID of the organization.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The name of the site resource.",
		},
		"mode": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The mode of the resource (host, cidr, or inference).",
			Validators: []validator.String{
				stringvalidator.OneOf("host", "cidr", "inference"),
			},
		},
		"site_ids": schema.ListAttribute{
			ElementType:         types.Int64Type,
			Optional:            true,
			MarkdownDescription: "The IDs of the sites the resource attaches to. Required when `mode` is `host` or `cidr`; inference-mode resources carry none.",
			PlanModifiers: []planmodifier.List{
				listplanmodifier.RequiresReplace(),
			},
		},
		"destination": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "The destination address or CIDR. Required when `mode` is `host` or `cidr`; inference-mode resources carry none.",
		},
		"ai_providers": schema.SetNestedAttribute{
			Optional:            true,
			MarkdownDescription: "AI provider attachments for this site resource. Only valid when `mode` is `inference`; the whole set is replaced on every change.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"provider_id": schema.Int64Attribute{
						Required:            true,
						MarkdownDescription: "The ID of the AI provider to attach. Must be a positive integer naming an enabled AI provider in the site resource's organization.",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
						},
					},
					"access_mode": schema.StringAttribute{
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString(resourceAiProviderDefaultAccessMode),
						MarkdownDescription: "How the attachment consumes model lists. `inherit` uses the provider's own allow/block model lists; `select` uses a curated model selection. Defaults to `inherit`.",
						Validators: []validator.String{
							stringvalidator.OneOf("inherit", "select"),
						},
					},
					"enabled": schema.BoolAttribute{
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(resourceAiProviderDefaultEnabled),
						MarkdownDescription: "Whether this attachment is active. Defaults to `true`. This is the attachment's own flag, independent of the AI provider's enabled state.",
					},
				},
			},
		},
		"enabled": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
			MarkdownDescription: "Whether the resource is enabled.",
		},
		"alias": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "The alias for the resource.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^(?:[a-zA-Z0-9*?](?:[a-zA-Z0-9*?-]{0,61}[a-zA-Z0-9*?])?\.)+[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`),
					"Alias must be a fully qualified domain name with optional wildcards",
				),
			},
		},
		"user_ids": schema.ListAttribute{
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "The list of user IDs allowed to access this resource.",
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"role_ids": schema.ListAttribute{
			ElementType:         types.Int64Type,
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "The list of role IDs allowed to access this resource.",
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"client_ids": schema.ListAttribute{
			ElementType:         types.Int64Type,
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "The list of client IDs allowed to access this resource.",
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"tcp_port_range_string": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(""),
			MarkdownDescription: "The TCP port range allowed (e.g., '80,443' or '*'). Defaults to blocking traffic. In `inference` mode the server forces '443,80'.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^(?:(?:[0-9-]+,?)+|\*)$`),
					"Port range must be like 80,43,8000-8500",
				),
			},
		},
		"udp_port_range_string": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(""),
			MarkdownDescription: "The UDP port range allowed (e.g., '53' or '*'). Defaults to blocking traffic.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^(?:(?:[0-9-]+,?)+|\*)$`),
					"Port range must be like 80,43,8000-8500",
				),
			},
		},
		"disable_icmp": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: "Whether to disable ICMP for this resource. In `inference` mode the server forces this to `true`.",
		},
	},
}

func NewSiteResourceResource() resource.Resource {
	return &siteResourceResource{}
}

type siteResourceResource struct {
	client *client.Client
}

type siteResourceResourceModelV0 struct {
	ID                 types.Int64  `tfsdk:"id"`
	NiceID             types.String `tfsdk:"nice_id"`
	OrgID              types.String `tfsdk:"org_id"`
	Name               types.String `tfsdk:"name"`
	Mode               types.String `tfsdk:"mode"`
	SiteID             types.Int64  `tfsdk:"site_id"`
	Destination        types.String `tfsdk:"destination"`
	Enabled            types.Bool   `tfsdk:"enabled"`
	Alias              types.String `tfsdk:"alias"`
	UserIDs            types.List   `tfsdk:"user_ids"`
	RoleIDs            types.List   `tfsdk:"role_ids"`
	ClientIDs          types.List   `tfsdk:"client_ids"`
	TCPPortRangeString types.String `tfsdk:"tcp_port_range_string"`
	UDPPortRangeString types.String `tfsdk:"udp_port_range_string"`
	DisableIcmp        types.Bool   `tfsdk:"disable_icmp"`
}

type siteResourceResourceModelV1 struct {
	ID                 types.Int64  `tfsdk:"id"`
	NiceID             types.String `tfsdk:"nice_id"`
	OrgID              types.String `tfsdk:"org_id"`
	Name               types.String `tfsdk:"name"`
	Mode               types.String `tfsdk:"mode"`
	SiteIDs            types.List   `tfsdk:"site_ids"`
	Destination        types.String `tfsdk:"destination"`
	Enabled            types.Bool   `tfsdk:"enabled"`
	Alias              types.String `tfsdk:"alias"`
	UserIDs            types.List   `tfsdk:"user_ids"`
	RoleIDs            types.List   `tfsdk:"role_ids"`
	ClientIDs          types.List   `tfsdk:"client_ids"`
	TCPPortRangeString types.String `tfsdk:"tcp_port_range_string"`
	UDPPortRangeString types.String `tfsdk:"udp_port_range_string"`
	DisableIcmp        types.Bool   `tfsdk:"disable_icmp"`
	AiProviders        types.Set    `tfsdk:"ai_providers"`
}

func (r *siteResourceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_site_resource"
}

func (r *siteResourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemaV1
}

func (r *siteResourceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *siteResourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data siteResourceResourceModelV1

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res := &client.SiteResource{
		Name:               data.Name.ValueStringPointer(),
		Mode:               data.Mode.ValueStringPointer(),
		SiteIDs:            make([]int64, 0),
		Destination:        data.Destination.ValueStringPointer(),
		Enabled:            data.Enabled.ValueBoolPointer(),
		TCPPortRangeString: data.TCPPortRangeString.ValueStringPointer(),
		UDPPortRangeString: data.UDPPortRangeString.ValueStringPointer(),
		DisableIcmp:        data.DisableIcmp.ValueBoolPointer(),
		Alias:              data.Alias.ValueStringPointer(),
		UserIDs:            make([]string, 0),
		RoleIDs:            make([]int64, 0),
		ClientIDs:          make([]int64, 0),
	}

	if !data.SiteIDs.IsUnknown() && !data.SiteIDs.IsNull() {
		resp.Diagnostics.Append(data.SiteIDs.ElementsAs(ctx, &res.SiteIDs, false)...)
	}

	if !data.UserIDs.IsUnknown() {
		resp.Diagnostics.Append(data.UserIDs.ElementsAs(ctx, &res.UserIDs, false)...)
	}

	if !data.RoleIDs.IsUnknown() {
		resp.Diagnostics.Append(data.RoleIDs.ElementsAs(ctx, &res.RoleIDs, false)...)
	}

	if !data.ClientIDs.IsUnknown() {
		resp.Diagnostics.Append(data.ClientIDs.ElementsAs(ctx, &res.ClientIDs, false)...)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateSiteResource(ctx, data.OrgID.ValueString(), res)
	if err != nil {
		resp.Diagnostics.AddError("Error creating site resource", err.Error())
		return
	}

	data.ID = types.Int64PointerValue(created.ID)
	data.NiceID = types.StringPointerValue(created.NiceID)

	roles, diags := types.ListValueFrom(ctx, types.Int64Type, res.RoleIDs)
	resp.Diagnostics.Append(diags...)
	data.RoleIDs = roles

	users, diags := types.ListValueFrom(ctx, types.StringType, res.UserIDs)
	resp.Diagnostics.Append(diags...)
	data.UserIDs = users

	clients, diags := types.ListValueFrom(ctx, types.Int64Type, res.ClientIDs)
	resp.Diagnostics.Append(diags...)
	data.ClientIDs = clients

	// AI gateway attachments ride the set endpoint exclusively: the create
	// body's aiProviders key is create-only and the update body is a strict
	// object without it, so a single write path keeps create and update
	// convergent. A failure adds a diagnostic but does not abort the create;
	// the resource lands in state and the next apply's refresh and plan
	// reconcile any residue.
	if !data.AiProviders.IsNull() {
		attachments, ad := resourceAiProviderAttachments(ctx, data.AiProviders)
		resp.Diagnostics.Append(ad...)
		if !ad.HasError() {
			if err := r.client.SetSiteResourceAiProviders(ctx, *created.ID, attachments); err != nil {
				resp.Diagnostics.AddError("error setting AI providers", err.Error())
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *siteResourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data siteResourceResourceModelV1

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.GetSiteResource(ctx, data.OrgID.ValueString(), data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The site resource was deleted out-of-band, so drop it from state and
			// let the next plan recreate it.
			ids := map[string]any{
				"site_resource_id": data.ID.ValueInt64(),
				"org_id":           data.OrgID.ValueString(),
			}
			// Log the removal at warn level so users see why the site resource vanished.
			// The ids are also interpolated into the message, since some log
			// sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"Site resource %d for org %s was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
					data.OrgID.ValueString(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading site resource", err.Error())
		return
	}

	data.Name = types.StringPointerValue(res.Name)
	data.Mode = types.StringPointerValue(res.Mode)
	data.Destination = types.StringPointerValue(res.Destination)
	data.Enabled = types.BoolPointerValue(res.Enabled)
	data.Alias = types.StringPointerValue(res.Alias)
	data.TCPPortRangeString = types.StringPointerValue(res.TCPPortRangeString)
	data.UDPPortRangeString = types.StringPointerValue(res.UDPPortRangeString)
	data.DisableIcmp = types.BoolPointerValue(res.DisableIcmp)

	// site_ids is state-aware on the empty side: inference resources come
	// back from the server with an empty siteIds, and a config that omits
	// site_ids converges to null while an explicit `site_ids = []` converges
	// to []. host/cidr resources always carry their sites, so the non-empty
	// branch renders them verbatim.
	if len(res.SiteIDs) == 0 {
		if !data.SiteIDs.IsNull() && !data.SiteIDs.IsUnknown() {
			data.SiteIDs = types.ListValueMust(types.Int64Type, []attr.Value{})
		} else {
			data.SiteIDs = types.ListNull(types.Int64Type)
		}
	} else {
		siteIDs, diags := types.ListValueFrom(ctx, types.Int64Type, res.SiteIDs)
		resp.Diagnostics.Append(diags...)
		data.SiteIDs = siteIDs
	}

	roleIDs, err := r.client.GetSiteResourceRoles(ctx, data.ID.ValueInt64())

	if err != nil {
		resp.Diagnostics.AddError("Failed to get roles for site resource", err.Error())
	} else {
		roles, diags := types.ListValueFrom(ctx, types.Int64Type, roleIDs)
		resp.Diagnostics.Append(diags...)
		data.RoleIDs = roles
	}

	userIDs, err := r.client.GetSiteResourceUsers(ctx, data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Failed to get roles for site resource", err.Error())
	} else {

		users, diags := types.ListValueFrom(ctx, types.StringType, userIDs)
		resp.Diagnostics.Append(diags...)
		data.UserIDs = users
	}

	clientIDs, err := r.client.GetSiteResourceClients(ctx, data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Failed to get roles for site resource", err.Error())
	} else {
		clients, diags := types.ListValueFrom(ctx, types.Int64Type, clientIDs)
		resp.Diagnostics.Append(diags...)
		data.ClientIDs = clients
	}

	// Propagate the API's AI provider attachments into the model. ai_providers
	// is config-only (Optional, not Computed), so the empty-API rendering is
	// state-aware: an explicit `ai_providers = []` stays [] and an omitted or
	// removed config converges to null. The list endpoint has no
	// inference-mode check, so a non-inference site resource lists as empty
	// and, against a null prior state, renders null — no drift.
	aiProviders, err := r.client.ListSiteResourceAiProviders(ctx, data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("error reading AI providers", err.Error())
	} else {
		providersList, diags := resourceAiProvidersList(ctx, aiProviders, data.AiProviders)
		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
		} else {
			data.AiProviders = providersList
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *siteResourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state siteResourceResourceModelV1

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res := &client.SiteResource{
		Name:               data.Name.ValueStringPointer(),
		Mode:               data.Mode.ValueStringPointer(),
		SiteIDs:            make([]int64, 0),
		Destination:        data.Destination.ValueStringPointer(),
		Enabled:            data.Enabled.ValueBoolPointer(),
		TCPPortRangeString: data.TCPPortRangeString.ValueStringPointer(),
		UDPPortRangeString: data.UDPPortRangeString.ValueStringPointer(),
		DisableIcmp:        data.DisableIcmp.ValueBoolPointer(),
	}

	if !data.Alias.IsNull() {
		s := data.Alias.ValueString()
		res.Alias = &s
	}

	if !data.SiteIDs.IsUnknown() && !data.SiteIDs.IsNull() {
		resp.Diagnostics.Append(data.SiteIDs.ElementsAs(ctx, &res.SiteIDs, false)...)
	}
	resp.Diagnostics.Append(data.UserIDs.ElementsAs(ctx, &res.UserIDs, false)...)
	resp.Diagnostics.Append(data.RoleIDs.ElementsAs(ctx, &res.RoleIDs, false)...)
	resp.Diagnostics.Append(data.ClientIDs.ElementsAs(ctx, &res.ClientIDs, false)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.UpdateSiteResource(ctx, state.ID.ValueInt64(), res)
	if err != nil {
		resp.Diagnostics.AddError("Error updating site resource", err.Error())
		return
	}

	// AI gateway attachments are written through the set endpoint exclusively:
	// the update body is a strict object with no aiProviders key
	// (updateSiteResource.ts:45,97). Write only when the planned list differs
	// from the prior state; an emptied or removed attribute still POSTs the
	// empty list so the server clears it. A write failure adds a diagnostic
	// and returns without updating state, so the next refresh reconciles
	// against the server.
	if !data.AiProviders.Equal(state.AiProviders) {
		attachments, ad := resourceAiProviderAttachments(ctx, data.AiProviders)
		resp.Diagnostics.Append(ad...)
		if ad.HasError() {
			return
		}
		if err := r.client.SetSiteResourceAiProviders(ctx, state.ID.ValueInt64(), attachments); err != nil {
			resp.Diagnostics.AddError("error updating AI providers", err.Error())
			return
		}
	}

	data.ID = state.ID
	data.NiceID = state.NiceID
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// ModifyPlan enforces the mode-conditional requirements at plan time, so a
// misconfigured host/cidr resource is rejected fail-fast before any API call:
// a host or cidr site resource must carry site_ids and destination, while an
// inference resource carries neither. Inference mode imposes no requirement on
// either attribute; passing them through is allowed and the server is the
// arbiter. For inference mode it also forces the port controls the server
// overrides anyway, so a config that omits them converges instead of diffing
// forever (see coerceInferencePortControls). Every mode also gets its planned
// ai_providers re-derived from the raw config, working around the framework
// defaults walk mis-addressing set elements (hashicorp/
// terraform-plugin-framework#783; see resourceAiProvidersPlan). Destroy
// planning carries a null planned new state and is skipped.
func (r *siteResourceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var plan siteResourceResourceModelV1
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var config siteResourceResourceModelV1
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The rebuild runs before the mode branches so every mode gets the
	// config's explicit nested values; ai_providers is only meaningful for
	// inference, but a non-inference config carrying one plans it verbatim
	// either way.
	changed := false
	aiProviders, diags := resourceAiProvidersPlan(ctx, config.AiProviders, plan.AiProviders)
	resp.Diagnostics.Append(diags...)
	if !diags.HasError() && !aiProviders.Equal(plan.AiProviders) {
		plan.AiProviders = aiProviders
		changed = true
	}

	mode := plan.Mode.ValueString()
	switch mode {
	case "inference":
		if r.coerceInferencePortControls(&config, &plan) {
			changed = true
		}
	case "host", "cidr":
		if plan.SiteIDs.IsNull() {
			resp.Diagnostics.AddError(
				"Invalid site resource configuration",
				"site_ids is required when mode is \"host\" or \"cidr\". Inference-mode resources carry no site_ids; host and cidr resources must attach to at least one site.",
			)
		}

		if plan.Destination.IsNull() {
			resp.Diagnostics.AddError(
				"Invalid site resource configuration",
				"destination is required when mode is \"host\" or \"cidr\". Inference-mode resources carry no destination; host and cidr resources must name a destination address or CIDR.",
			)
		}
	}

	if changed {
		resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
	}
}

// inferenceTCPPortRangeString and inferenceDisableIcmp are the values the
// Pangolin server forces for inference-mode site resources. It overrides them
// on both the create path (createSiteResource.ts:590-592, :612-623) and the
// update path (updateSiteResource.ts:584-586, :608-616), setting
// tcpPortRangeString to "443,80" and disableIcmp to true regardless of what
// the client sent, so a config cannot express the converged values itself.
const (
	inferenceTCPPortRangeString = "443,80"
	inferenceDisableIcmp        = true
)

// coerceInferencePortControls forces the planned tcp_port_range_string and
// disable_icmp to the values the server mandates for inference-mode site
// resources, but only when the config omits them. Without it an inference
// config that leaves the two fields out can never converge: Read reflects the
// server-forced values ("443,80", true) while a plan left at the schema
// defaults ("", false) diffs against that state on every refresh. Setting the
// planned values to the server-forced ones makes planned == state, so the plan
// comes up empty. The "omitted" signal is the config value's nullness, not the
// planned value's.
// By the time ModifyPlan runs the framework has already applied the schema
// defaults to the plan — TransformDefaults (server_planresourcechange.go
// :155-177) runs before the schema plan modifiers and the resource ModifyPlan
// (:313-372) — so an omitted tcp_port_range_string is already "" and an omitted
// disable_icmp is already false in req.Plan. A plan-side IsNull() check would
// therefore never fire, and ""/false cannot tell "omitted" apart from
// "explicitly set to the default". The config still holds the raw values, where
// an omitted attribute is null, so checking there is robust to however the
// planned side renders (null or "") and it leaves explicitly-set values
// untouched: the server coerces those anyway, so an explicit non-coerced value
// drifts from the forced state, and that drift is the server's arbitration
// rather than a provider bug.
// It reports whether it changed the plan; the caller writes the plan.
func (r *siteResourceResource) coerceInferencePortControls(config, plan *siteResourceResourceModelV1) bool {
	changed := false
	if config.TCPPortRangeString.IsNull() {
		plan.TCPPortRangeString = types.StringValue(inferenceTCPPortRangeString)
		changed = true
	}
	if config.DisableIcmp.IsNull() {
		plan.DisableIcmp = types.BoolValue(inferenceDisableIcmp)
		changed = true
	}
	return changed
}

func (r *siteResourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data siteResourceResourceModelV1

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteSiteResource(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The site resource is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting site resource", err.Error())
		return
	}
}

func (r *siteResourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: org_id/id
	idParts := strings.Split(req.ID, "/")

	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: org_id/id. Got: %q", req.ID),
		)
		return
	}

	resID, err := strconv.ParseInt(idParts[1], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected id to be an integer. Got: %q", idParts[1]),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("org_id"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), resID)...)
}

func (r *siteResourceResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &schemaV0,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var priorStateData siteResourceResourceModelV0

				resp.Diagnostics.Append(req.State.Get(ctx, &priorStateData)...)

				if resp.Diagnostics.HasError() {
					return
				}

				upgradedStateData := siteResourceResourceModelV1{
					SiteIDs: types.ListValueMust(types.Int64Type, []attr.Value{
						priorStateData.SiteID,
					}),
					ID:                 priorStateData.ID,
					NiceID:             priorStateData.NiceID,
					OrgID:              priorStateData.OrgID,
					Name:               priorStateData.Name,
					Mode:               priorStateData.Mode,
					Destination:        priorStateData.Destination,
					Enabled:            priorStateData.Enabled,
					Alias:              priorStateData.Alias,
					UserIDs:            priorStateData.UserIDs,
					RoleIDs:            priorStateData.RoleIDs,
					ClientIDs:          priorStateData.ClientIDs,
					TCPPortRangeString: priorStateData.TCPPortRangeString,
					UDPPortRangeString: priorStateData.UDPPortRangeString,
					DisableIcmp:        priorStateData.DisableIcmp,
					AiProviders:        types.SetNull(resourceAiProviderObjectType),
				}

				resp.Diagnostics.Append(resp.State.Set(ctx, upgradedStateData)...)
			},
		},
	}
}
