package provider

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &resourceResource{}
var _ resource.ResourceWithImportState = &resourceResource{}
var _ resource.ResourceWithUpgradeState = &resourceResource{}

func NewResourceResource() resource.Resource {
	return &resourceResource{}
}

type resourceResource struct {
	client *client.Client
}

type resourceResourceModel struct {
	ID                    types.Int64  `tfsdk:"id"`
	OrgID                 types.String `tfsdk:"org_id"`
	Name                  types.String `tfsdk:"name"`
	Mode                  types.String `tfsdk:"mode"`
	Subdomain             types.String `tfsdk:"subdomain"`
	DomainID              types.String `tfsdk:"domain_id"`
	EmailWhitelistEnabled types.Bool   `tfsdk:"email_whitelist_enabled"`
	ApplyRules            types.Bool   `tfsdk:"apply_rules"`
	NiceId                types.String `tfsdk:"nice_id"`
	Ssl                   types.Bool   `tfsdk:"ssl"`
	BlockAccess           types.Bool   `tfsdk:"block_access"`
	Sso                   types.Bool   `tfsdk:"sso"`
	ProxyPort             types.Int32  `tfsdk:"proxy_port"`
	Enabled               types.Bool   `tfsdk:"enabled"`
	StickySession         types.Bool   `tfsdk:"sticky_session"`
	TlsServerName         types.String `tfsdk:"tls_server_name"`
	SetHostHeader         types.String `tfsdk:"host_header"`
	Headers               types.List   `tfsdk:"headers"`
	ProxyProtocol         types.Bool   `tfsdk:"proxy_protocol"`
	ProxyProtocolVersion  types.Int32  `tfsdk:"proxy_protocol_version"`
	PostAuthPath          types.String `tfsdk:"post_auth_path"`
	EmailWhiteList        types.List   `tfsdk:"email_whitelist"`
	Roles                 types.List   `tfsdk:"roles"`
	Users                 types.List   `tfsdk:"users"`
}

type resourceHeader struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

var proxyExpressions = path.Expressions{
	path.MatchRoot("proxy_port"),
	path.MatchRoot("proxy_protocol"),
	path.MatchRoot("proxy_protocol_version"),
}
var httpExpressions = path.Expressions{
	path.MatchRoot("domain_id"),
	path.MatchRoot("subdomain"),
	path.MatchRoot("sticky_session"),
	path.MatchRoot("post_auth_path"),
	path.MatchRoot("sso"),
	path.MatchRoot("tls_server_name"),
	path.MatchRoot("headers"),
	path.MatchRoot("host_header"),
	path.MatchRoot("email_whitelist_enabled"),
	path.MatchRoot("block_access"),
	path.MatchRoot("email_whitelist"),
	path.MatchRoot("users"),
	path.MatchRoot("roles"),
}

func (r *resourceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource"
}

var resourceSchemaV0 = schema.Schema{
	Version:             0,
	MarkdownDescription: "Manages an app-style resource (HTTP/TCP/UDP).",
	Attributes: map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			Computed:            true,
			MarkdownDescription: "The ID of the resource.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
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
			MarkdownDescription: "The name of the resource.",
			Validators: []validator.String{
				stringvalidator.LengthBetween(1, 255),
			},
		},
		"nice_id": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "The unique, human-readable ID of the resource.",
			Validators: []validator.String{
				stringvalidator.LengthBetween(1, 255),
				stringvalidator.RegexMatches(
					regexp.MustCompile("^[a-zA-Z0-9-]+$"),
					"String must consist of lower and uppercase letters, numbers, and the '-' character.",
				),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"protocol": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The protocol of the resource (tcp or udp).",
			Validators: []validator.String{
				stringvalidator.OneOf("tcp", "udp"),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"enabled": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
			MarkdownDescription: "Enable the resource.",
		},
		"http": schema.BoolAttribute{
			Required:            true,
			MarkdownDescription: "Whether the resource is an HTTP resource.",
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.RequiresReplace(),
			},
		},
		"subdomain": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "The subdomain for the resource. Requires `http` to be true.",
			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^([a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?\.)*[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?$`),
					"Must be a valid subdomain",
				),
				stringvalidator.ConflictsWith(proxyExpressions...),
			},
		},
		"domain_id": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "The ID of the domain. Requires `http` to be true.",
			Validators: []validator.String{
				stringvalidator.ConflictsWith(proxyExpressions...),
			},
		},
		"sticky_session": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Whether or not to enable sticky sessions. Requires `http` to be true.",
			Validators: []validator.Bool{
				boolvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"post_auth_path": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "The HTTP path of the resource to shared. Requires `http` to be true.",
			Validators: []validator.String{
				stringvalidator.ConflictsWith(proxyExpressions...),
			},
		},
		"ssl": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Enable SSL for the resource.",
			Validators: []validator.Bool{
				boolvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"block_access": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Block access to the resource.",
			Validators: []validator.Bool{
				boolvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"sso": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Allow Pangolin SSO auth.",
			Validators: []validator.Bool{
				boolvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"tls_server_name": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "The hostname expected by the SSL endpoint",
			Validators: []validator.String{
				stringvalidator.AlsoRequires(path.Expressions{
					path.MatchRoot("ssl"),
				}...),
				stringvalidator.ConflictsWith(proxyExpressions...),
			},
		},
		"host_header": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Set a custom host header to set for requests.",
			Validators: []validator.String{
				stringvalidator.ConflictsWith(proxyExpressions...),
			},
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
			Validators: []validator.List{
				listvalidator.ConflictsWith(proxyExpressions...),
			},
		},
		"email_whitelist_enabled": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Allow whitelisting access based on email address. Requires SMTP to be setup.",
			Validators: []validator.Bool{
				boolvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"email_whitelist": schema.ListAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "The list of email addresses to add to the whitelist.",
			Default:             listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
			ElementType:         types.StringType,
			Validators: []validator.List{
				listvalidator.AlsoRequires(path.MatchRoot("email_whitelist_enabled")),
				listvalidator.UniqueValues(),
				listvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"apply_rules": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Apply block list rules.",
			Validators: []validator.Bool{
				boolvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"users": schema.ListAttribute{
			Optional:            true,
			Computed:            true,
			ElementType:         types.StringType,
			Default:             listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
			MarkdownDescription: "A list of user IDs to give access to the resource.",
			Validators: []validator.List{
				listvalidator.AlsoRequires(path.MatchRoot("sso")),
				listvalidator.UniqueValues(),
				listvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"roles": schema.ListAttribute{
			Optional:            true,
			Computed:            true,
			ElementType:         types.Int64Type,
			Default:             listdefault.StaticValue(types.ListValueMust(types.Int64Type, []attr.Value{})),
			MarkdownDescription: "A list of role IDs to give access to the resource.",
			Validators: []validator.List{
				listvalidator.AlsoRequires(path.MatchRoot("sso")),
				listvalidator.UniqueValues(),
				listvalidator.ConflictsWith(proxyExpressions...),
			},
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"proxy_port": schema.Int32Attribute{
			Optional:            true,
			MarkdownDescription: "The port to proxy if `http` is false",
			Validators: []validator.Int32{
				int32validator.Between(1, 65535),
				int32validator.ConflictsWith(httpExpressions...),
			},
		},
		"proxy_protocol": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Enable the proxy protocol.",
			Validators: []validator.Bool{
				boolvalidator.ConflictsWith(httpExpressions...),
			},
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"proxy_protocol_version": schema.Int32Attribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Version 1 is text-based and widely supported. Version 2 is binary and more efficient but less compatible. Make sure servers transport is added to dynamic config.",
			Validators: []validator.Int32{
				int32validator.OneOf(1, 2),
				int32validator.ConflictsWith(httpExpressions...),
			},
			PlanModifiers: []planmodifier.Int32{
				int32planmodifier.UseNonNullStateForUnknown(),
			},
		},
	},
}

type resourceResourceModelV0 struct {
	ID                    types.Int64  `tfsdk:"id"`
	OrgID                 types.String `tfsdk:"org_id"`
	Name                  types.String `tfsdk:"name"`
	Protocol              types.String `tfsdk:"protocol"`
	Http                  types.Bool   `tfsdk:"http"`
	Subdomain             types.String `tfsdk:"subdomain"`
	DomainID              types.String `tfsdk:"domain_id"`
	EmailWhitelistEnabled types.Bool   `tfsdk:"email_whitelist_enabled"`
	ApplyRules            types.Bool   `tfsdk:"apply_rules"`
	NiceId                types.String `tfsdk:"nice_id"`
	Ssl                   types.Bool   `tfsdk:"ssl"`
	BlockAccess           types.Bool   `tfsdk:"block_access"`
	Sso                   types.Bool   `tfsdk:"sso"`
	ProxyPort             types.Int32  `tfsdk:"proxy_port"`
	Enabled               types.Bool   `tfsdk:"enabled"`
	StickySession         types.Bool   `tfsdk:"sticky_session"`
	TlsServerName         types.String `tfsdk:"tls_server_name"`
	SetHostHeader         types.String `tfsdk:"host_header"`
	Headers               types.List   `tfsdk:"headers"`
	ProxyProtocol         types.Bool   `tfsdk:"proxy_protocol"`
	ProxyProtocolVersion  types.Int32  `tfsdk:"proxy_protocol_version"`
	PostAuthPath          types.String `tfsdk:"post_auth_path"`
	EmailWhiteList        types.List   `tfsdk:"email_whitelist"`
	Roles                 types.List   `tfsdk:"roles"`
	Users                 types.List   `tfsdk:"users"`
}

func (r *resourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:             1,
		MarkdownDescription: "Manages an app-style resource (HTTP/TCP/UDP).",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the resource.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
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
				MarkdownDescription: "The name of the resource.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
				},
			},
			"nice_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The unique, human-readable ID of the resource.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
					stringvalidator.RegexMatches(
						regexp.MustCompile("^[a-zA-Z0-9-]+$"),
						"String must consist of lower and uppercase letters, numbers, and the '-' character.",
					),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The mode of the resource. One of `http`, `ssh`, `rdp`, `vnc`, `tcp`, `udp`, or `inference`. Changing the mode recreates the resource.",
				Validators: []validator.String{
					stringvalidator.OneOf("http", "ssh", "rdp", "vnc", "tcp", "udp", "inference"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Enable the resource.",
			},
			"subdomain": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The subdomain for the resource. Requires `mode` to be an HTTP mode. Removing this attribute re-addresses the resource to the domain's base address; the update fails if that address is reserved (for example, the dashboard) or already used by another resource.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^([a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?\.)*[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?$`),
						"Must be a valid subdomain",
					),
					stringvalidator.ConflictsWith(proxyExpressions...),
				},
			},
			"domain_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The ID of the domain. Requires `mode` to be an HTTP mode.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(proxyExpressions...),
				},
			},
			"sticky_session": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether or not to enable sticky sessions. Requires `mode` to be an HTTP mode.",
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"post_auth_path": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The HTTP path of the resource to shared. Requires `mode` to be an HTTP mode.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(proxyExpressions...),
				},
			},
			"ssl": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Enable SSL for the resource.",
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"block_access": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Block access to the resource.",
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"sso": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Allow Pangolin SSO auth.",
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"tls_server_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The hostname expected by the SSL endpoint",
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.Expressions{
						path.MatchRoot("ssl"),
					}...),
					stringvalidator.ConflictsWith(proxyExpressions...),
				},
			},
			"host_header": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Set a custom host header to set for requests.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(proxyExpressions...),
				},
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
				Validators: []validator.List{
					listvalidator.ConflictsWith(proxyExpressions...),
				},
			},
			"email_whitelist_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Allow whitelisting access based on email address. Requires SMTP to be setup.",
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"email_whitelist": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The list of email addresses to add to the whitelist.",
				Default:             listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
				ElementType:         types.StringType,
				Validators: []validator.List{
					listvalidator.AlsoRequires(path.MatchRoot("email_whitelist_enabled")),
					listvalidator.UniqueValues(),
					listvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"apply_rules": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Apply block list rules.",
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"users": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})),
				MarkdownDescription: "A list of user IDs to give access to the resource.",
				Validators: []validator.List{
					listvalidator.AlsoRequires(path.MatchRoot("sso")),
					listvalidator.UniqueValues(),
					listvalidator.ConflictsWith(proxyExpressions...),
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"roles": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.Int64Type,
				Default:             listdefault.StaticValue(types.ListValueMust(types.Int64Type, []attr.Value{})),
				MarkdownDescription: "A list of role IDs to give access to the resource. Pangolin attaches the organization's admin role to every resource automatically, so do not list it: the plan-time validator rejects the admin role id.",
				Validators: []validator.List{
					listvalidator.AlsoRequires(path.MatchRoot("sso")),
					listvalidator.UniqueValues(),
					listvalidator.ConflictsWith(proxyExpressions...),
					resourceNoAdminRoleValidator{},
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"proxy_port": schema.Int32Attribute{
				Optional:            true,
				MarkdownDescription: "The port to proxy if `mode` is `tcp` or `udp`",
				Validators: []validator.Int32{
					int32validator.Between(1, 65535),
					int32validator.ConflictsWith(httpExpressions...),
				},
			},
			"proxy_protocol": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Enable the proxy protocol.",
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(httpExpressions...),
				},
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"proxy_protocol_version": schema.Int32Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Version 1 is text-based and widely supported. Version 2 is binary and more efficient but less compatible. Make sure servers transport is added to dynamic config.",
				Validators: []validator.Int32{
					int32validator.OneOf(1, 2),
					int32validator.ConflictsWith(httpExpressions...),
				},
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseNonNullStateForUnknown(),
				},
			},
		},
	}
}

func (r *resourceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *resourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data resourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	checkConflicts(data, &resp.Diagnostics)

	headers, diags := resourceHeaders(ctx, data.Headers)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createResource := &client.Resource{
		Name: data.Name.ValueStringPointer(),
		Mode: data.Mode.ValueStringPointer(),
	}

	if !rawMode(data.Mode.ValueString()) {
		createResource.DomainID = data.DomainID.ValueStringPointer()
		createResource.Subdomain = data.Subdomain.ValueStringPointer()
		createResource.StickySession = data.StickySession.ValueBoolPointer()
		createResource.PostAuthPath = data.PostAuthPath.ValueStringPointer()
	} else {
		createResource.ProxyPort = data.ProxyPort.ValueInt32Pointer()
	}

	created, err := r.client.CreateResource(ctx, data.OrgID.ValueString(), createResource)
	if err != nil {
		resp.Diagnostics.AddError("Error creating resource", err.Error())
		return
	}

	resourceSettleCreated(&data, created)

	updateResource := resourcePostCreateUpdate(data, headers)

	updated, err := r.client.UpdateResource(ctx, *created.ID, updateResource)

	if err != nil {
		resp.Diagnostics.AddError("Error adding extra properties to resource during creation", err.Error())
	} else {
		resourceApplyPostCreateUpdate(&data, updated)
	}

	r.createEmailWhitelist(ctx, data, *created.ID, &resp.Diagnostics)

	r.createSSOAccess(ctx, data, *created.ID, &resp.Diagnostics)

	data.ID = types.Int64PointerValue(created.ID)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// resourceHeaders marshals the plan's headers list into client structs,
// reporting a nil slice for a null list so the request body omits the key.
func resourceHeaders(ctx context.Context, list types.List) ([]client.ResourceHeader, diag.Diagnostics) {
	if list.IsNull() {
		return nil, nil
	}
	h := make([]resourceHeader, len(list.Elements()))
	diags := list.ElementsAs(ctx, &h, false)
	if diags.HasError() {
		return nil, diags
	}
	headers := make([]client.ResourceHeader, len(h))
	for i, header := range h {
		headers[i] = client.ResourceHeader{
			Name:  header.Name.ValueString(),
			Value: header.Value.ValueString(),
		}
	}
	return headers, diags
}

// resourceSettleCreated settles the Optional+Computed attributes the plan
// left unknown from the create response, so the apply-consistency check sees
// known values.
func resourceSettleCreated(data *resourceResourceModel, created *client.Resource) {
	if data.NiceId.IsUnknown() {
		data.NiceId = types.StringPointerValue(created.NiceID)
	}

	if data.StickySession.IsUnknown() {
		data.StickySession = types.BoolPointerValue(created.StickySession)
	}

	if data.Ssl.IsUnknown() {
		data.Ssl = types.BoolPointerValue(created.Ssl)
	}

	if data.BlockAccess.IsUnknown() {
		data.BlockAccess = types.BoolPointerValue(created.BlockAccess)
	}

	if data.Sso.IsUnknown() {
		data.Sso = types.BoolPointerValue(created.Sso)
	}

	if data.EmailWhitelistEnabled.IsUnknown() {
		data.EmailWhitelistEnabled = types.BoolPointerValue(created.EmailWhitelistEnabled)
	}

	if data.ApplyRules.IsUnknown() {
		data.ApplyRules = types.BoolPointerValue(created.ApplyRules)
	}

	if data.ProxyProtocol.IsUnknown() {
		data.ProxyProtocol = types.BoolPointerValue(created.ProxyProtocol)
	}

	if data.ProxyProtocolVersion.IsUnknown() {
		data.ProxyProtocolVersion = types.Int32PointerValue(created.ProxyProtocolVersion)
	}
}

// resourcePostCreateUpdate builds the body of the follow-up call that adds
// the attributes the create call does not carry, branching on the planned
// mode the same way the create body does.
func resourcePostCreateUpdate(data resourceResourceModel, headers []client.ResourceHeader) *client.ResourceUpdate {
	updateResource := &client.ResourceUpdate{
		Enabled: data.Enabled.ValueBoolPointer(),
		NiceID:  data.NiceId.ValueStringPointer(),
	}
	if !rawMode(data.Mode.ValueString()) {
		updateResource.EmailWhitelistEnabled = data.EmailWhitelistEnabled.ValueBoolPointer()
		updateResource.ApplyRules = data.ApplyRules.ValueBoolPointer()
		updateResource.Ssl = data.Ssl.ValueBoolPointer()
		updateResource.BlockAccess = data.BlockAccess.ValueBoolPointer()
		updateResource.Sso = data.Sso.ValueBoolPointer()
		updateResource.TlsServerName = resourceNullableString(data.TlsServerName.ValueStringPointer())
		updateResource.SetHostHeader = resourceNullableString(data.SetHostHeader.ValueStringPointer())
		updateResource.Headers = resourceNullableHeaders(headers)
	} else {
		updateResource.ProxyProtocol = data.ProxyProtocol.ValueBoolPointer()
		updateResource.ProxyProtocolVersion = data.ProxyProtocolVersion.ValueInt32Pointer()
	}
	return updateResource
}

// resourceNullableString wraps a plan value pointer for the three-state
// update body: a nil pointer leaves the key out (unchanged server-side),
// a set pointer sends the string. This keeps the pre-ResourceUpdate
// omitempty behavior; it never sends an explicit null.
func resourceNullableString(s *string) *client.Nullable[string] {
	if s == nil {
		return nil
	}
	return &client.Nullable[string]{Value: *s}
}

// resourceClearableString maps a planned Optional-only, user-removable string
// plus its prior state value into the three-state update body. A set planned
// value sends the string. A null planned value sends an explicit JSON null so
// the server clears the field instead of keeping a stale value the next Read
// would resurrect — but only when the prior state held a non-null value.
// Null-acceptance at the compatibility floor is verified, not assumed: the
// v1.27.0 tag source (server/routers/resource/updateResource.ts) has
// updateHttpResourceBodySchema marking tlsServerName, setHostHeader, and
// postAuthPath (and subdomain) as z.string().nullable().optional(), and the
// parsed nulls flow through Drizzle's .set() to NULL the column. The
// both-null omission is retained as wire discipline rather than a
// null-acceptance hedge: an explicit null on an already-null field is
// behaviorally identical to omitting the key, and omission keeps the payload
// minimal. An unknown value cannot reach an Optional-only attribute; omit
// the key if one ever does.
func resourceClearableString(planned, prior types.String) *client.Nullable[string] {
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

// resourceNullableHeaders wraps a planned headers list for the update body.
// A nil or empty list leaves the key out, matching the old omitempty
// behavior on the shared Resource body; a non-empty list is sent as an
// array. It never sends an explicit null. Only the post-create body uses
// this shape: the create path legitimately omits empty headers, while the
// in-place Update path must clear residue and uses resourceUpdateHeaders.
func resourceNullableHeaders(h []client.ResourceHeader) *client.NullableList[client.ResourceHeader] {
	if len(h) == 0 {
		return nil
	}
	return client.NewNullableList(h)
}

// resourceUpdateHeaders maps a planned headers list plus the prior state
// headers list into the three-state update body, following the
// resourceClearableString discipline. A non-empty planned list is sent as
// an array. A planned empty list sends the clear form ([]) only when the
// prior state held a non-empty list: an omitted key retains the server's
// requestHeaders, while the server merges the headers and requestHeaders
// body keys and NULLs an empty result, so [] clears the residue (the null
// form would clear equally and is schema-legal at the v1.27.0 floor too —
// the schema declares these keys as nullable arrays and the merge-and-NULL
// logic is unchanged through 1.28.3 — but [] is kept, needing no
// null-acceptance assumption). Planned empty + prior empty omits the key.
// An unknown planned value cannot reach an Optional-only attribute; omit
// the key if one ever does.
func resourceUpdateHeaders(planned []client.ResourceHeader, prior types.List) *client.NullableList[client.ResourceHeader] {
	if len(planned) > 0 {
		return client.NewNullableList(planned)
	}
	if prior.IsNull() || prior.IsUnknown() || len(prior.Elements()) == 0 {
		return nil
	}
	return client.ClearNullableList[client.ResourceHeader]()
}

// resourceHeaderObjectType is the element object type of the headers list
// schema (name/value strings), used for the typed null/empty forms below.
var resourceHeaderObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"name":  types.StringType,
		"value": types.StringType,
	},
}

// resourceHeadersList renders the API's header list into state. headers is
// config-only (Optional, not Computed, no Default and no plan modifiers),
// so the planned value is the config value verbatim and [] and null are
// distinct config values. The empty-API rendering is therefore
// state-aware, following the prior state's headers nullness: a non-empty
// API list is rendered element by element; an empty API list becomes a
// typed empty (non-null) list when the prior state held a non-null list,
// so an explicit `headers = []` converges ([] <-> []) instead of flipping
// to null and diffing forever; it becomes a typed null list when the prior
// state was null (or unknown, defensively), so an omitted or removed
// config converges null <-> null.
func resourceHeadersList(ctx context.Context, headers []client.ResourceHeader, prior types.List) (types.List, diag.Diagnostics) {
	if len(headers) == 0 {
		if !prior.IsNull() && !prior.IsUnknown() {
			return types.ListValueMust(resourceHeaderObjectType, []attr.Value{}), nil
		}
		return types.ListNull(resourceHeaderObjectType), nil
	}
	elems := make([]resourceHeader, 0, len(headers))
	for _, h := range headers {
		elems = append(elems, resourceHeader{
			Name:  types.StringValue(h.Name),
			Value: types.StringValue(h.Value),
		})
	}
	return types.ListValueFrom(ctx, resourceHeaderObjectType, elems)
}

// resourceApplyPostCreateUpdate copies the follow-up call's response into
// the model, once it succeeds.
func resourceApplyPostCreateUpdate(data *resourceResourceModel, updated *client.Resource) {
	data.NiceId = types.StringPointerValue(updated.NiceID)
	data.EmailWhitelistEnabled = types.BoolPointerValue(updated.EmailWhitelistEnabled)
	data.ApplyRules = types.BoolPointerValue(updated.ApplyRules)
	data.StickySession = types.BoolPointerValue(updated.StickySession)
	data.Ssl = types.BoolPointerValue(updated.Ssl)
	data.BlockAccess = types.BoolPointerValue(updated.BlockAccess)
	data.Sso = types.BoolPointerValue(updated.Sso)
	data.ProxyProtocol = types.BoolPointerValue(updated.ProxyProtocol)
}

// createEmailWhitelist pushes the planned email whitelist after a successful
// create. A conversion failure or an API error adds a diagnostic but never
// aborts the create; the resource lands in state either way.
func (r *resourceResource) createEmailWhitelist(ctx context.Context, data resourceResourceModel, resourceID int64, diags *diag.Diagnostics) {
	if !data.EmailWhitelistEnabled.ValueBool() {
		return
	}
	var emails []string
	listDiags := data.EmailWhiteList.ElementsAs(ctx, &emails, false)
	if listDiags.HasError() {
		diags.Append(listDiags...)
		return
	}
	err := r.client.UpdateEmailWhitelist(ctx, resourceID, emails)
	if err != nil {
		diags.AddError("error updating email whitelist", err.Error())
	}
}

// createSSOAccess pushes the planned roles and users after a successful
// create. Both sub-calls run even when a list conversion failed, and
// failures add diagnostics without aborting the create.
func (r *resourceResource) createSSOAccess(ctx context.Context, data resourceResourceModel, resourceID int64, diags *diag.Diagnostics) {
	if !data.Sso.ValueBool() {
		return
	}
	var roles []int64
	rolesDiags := data.Roles.ElementsAs(ctx, &roles, false)
	if rolesDiags.HasError() {
		diags.Append(rolesDiags...)
	}
	err := r.client.UpdateResourceRoles(ctx, resourceID, roles)
	if err != nil {
		diags.AddError("error updating roles", err.Error())
	}

	var users []string
	usersDiags := data.Users.ElementsAs(ctx, &users, false)
	if usersDiags.HasError() {
		diags.Append(usersDiags...)
	}
	err = r.client.UpdateResourceUsers(ctx, resourceID, users)
	if err != nil {
		diags.AddError("error updating users", err.Error())
	}
}

// rawMode reports whether mode is one of the raw proxy modes (tcp or udp),
// which use proxy_port instead of the HTTP-side attributes.
func rawMode(mode string) bool {
	return mode == "tcp" || mode == "udp"
}

// resourceNoAdminRoleValidator rejects the admin role id in a roles list at
// plan time. The check targets client.ADMIN_ID = 1, the id treated as the
// org's admin role by Pangolin convention: the same id GetResourceRoles
// filters out of reads and the API refuses to assign ("Admin role cannot be
// assigned to resources"), so a config naming it can never converge.
type resourceNoAdminRoleValidator struct{}

var _ validator.List = resourceNoAdminRoleValidator{}

func (v resourceNoAdminRoleValidator) Description(_ context.Context) string {
	return "list of role IDs must not include the admin role"
}

func (v resourceNoAdminRoleValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v resourceNoAdminRoleValidator) ValidateList(_ context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	for _, elem := range req.ConfigValue.Elements() {
		id, ok := elem.(types.Int64)
		if !ok || id.IsNull() || id.IsUnknown() {
			continue
		}
		if id.ValueInt64() == client.ADMIN_ID {
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid roles",
				fmt.Sprintf(
					"roles must not include the admin role (id %d): the admin role is attached to every resource automatically",
					client.ADMIN_ID,
				),
			)
			return
		}
	}
}

func checkConflicts(data resourceResourceModel, diags *diag.Diagnostics) {
	if !rawMode(data.Mode.ValueString()) && data.DomainID.IsNull() {
		diags.AddError("`domain_id` is null", "`domain_id` must not be null if `mode` is not `tcp` or `udp`.")
	}

	if rawMode(data.Mode.ValueString()) && data.ProxyPort.IsNull() {
		diags.AddError("`proxy_port` is null", "`proxy_port` must not be null if `mode` is `tcp` or `udp`.")
	}

	if rawMode(data.Mode.ValueString()) && data.EmailWhitelistEnabled.ValueBool() {
		diags.AddError("`mode` is a raw proxy mode", "`mode` must not be `tcp` or `udp` if `email_whitelist_enabled` is `true`")
	}

	if !data.EmailWhitelistEnabled.ValueBool() && len(data.EmailWhiteList.Elements()) > 0 {
		diags.AddError("`email_whitelist_enabled` is `false`", "`email_whitelist_enabled` must be `true` to set `email_whitelist`")
	}

	if !data.Sso.ValueBool() && len(data.Roles.Elements()) > 0 {
		diags.AddError("`sso` is `false`", "`sso` must be `true` to set `roles`")
	}

	if !data.Sso.ValueBool() && len(data.Users.Elements()) > 0 {
		diags.AddError("`sso` is `false`", "`sso` must be `true` to set `users`")
	}

	if rawMode(data.Mode.ValueString()) && len(data.Roles.Elements()) > 0 {
		diags.AddError("`mode` is a raw proxy mode", "`mode` must not be `tcp` or `udp` to set `roles`")
	}

	if rawMode(data.Mode.ValueString()) && len(data.Users.Elements()) > 0 {
		diags.AddError("`mode` is a raw proxy mode", "`mode` must not be `tcp` or `udp` to set `users`")
	}
}

func (r *resourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data resourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.GetResource(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The resource was deleted out-of-band, so drop it from state and
			// let the next plan recreate it.
			ids := map[string]any{
				"resource_id": data.ID.ValueInt64(),
			}
			// Log the removal at warn level so users see why the resource vanished.
			// The id is also interpolated into the message, since some log
			// sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"Resource %d was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading resource", err.Error())
		return
	}

	data.ApplyRules = types.BoolPointerValue(res.ApplyRules)
	data.BlockAccess = types.BoolPointerValue(res.BlockAccess)
	data.DomainID = types.StringPointerValue(res.DomainID)
	data.EmailWhitelistEnabled = types.BoolPointerValue(res.EmailWhitelistEnabled)
	data.Enabled = types.BoolPointerValue(res.Enabled)
	data.Name = types.StringPointerValue(res.Name)
	data.NiceId = types.StringPointerValue(res.NiceID)
	data.PostAuthPath = types.StringPointerValue(res.PostAuthPath)
	data.Mode = types.StringPointerValue(res.Mode)
	data.ID = types.Int64PointerValue(res.ID)
	data.OrgID = types.StringPointerValue(res.OrgID)
	data.ProxyPort = types.Int32PointerValue(res.ProxyPort)
	data.ProxyProtocol = types.BoolPointerValue(res.ProxyProtocol)
	data.ProxyProtocolVersion = types.Int32PointerValue(res.ProxyProtocolVersion)
	data.SetHostHeader = types.StringPointerValue(res.SetHostHeader)
	data.Ssl = types.BoolPointerValue(res.Ssl)
	data.Sso = types.BoolPointerValue(res.Sso)
	data.StickySession = types.BoolPointerValue(res.StickySession)
	data.Subdomain = types.StringPointerValue(res.Subdomain)
	data.TlsServerName = types.StringPointerValue(res.TlsServerName)

	if data.EmailWhitelistEnabled.ValueBool() {
		emails, err := r.client.GetEmailWhiteList(ctx, *res.ID)
		if err != nil {
			resp.Diagnostics.AddError("error reading email whitelist", err.Error())
		} else {
			list, diags := types.ListValueFrom(ctx, types.StringType, emails)

			if diags.HasError() {
				resp.Diagnostics.Append(diags...)
			} else {
				data.EmailWhiteList = list
			}
		}
	} else {
		// The server refuses every whitelist write while the gate is off
		// (even an empty list), so a residue set while the gate was on is
		// unmanageable and a fetch would put it into state. The signed-off
		// semantics are that the whitelist does not exist while the gate is
		// off: clear the attribute instead of fetching. The gate-on update
		// POSTs the planned list, which cleans the stale server value.
		data.EmailWhiteList = types.ListValueMust(types.StringType, []attr.Value{})
	}

	// The users and roles fetches are ungated: the list endpoints return
	// values regardless of sso, and the roles list always contains the
	// auto-attached admin role, which GetResourceRoles filters out (state
	// must never contain it). Fetching unconditionally keeps state mirroring
	// the server instead of stranding a stale list when sso flips off.
	// The raw-mode (tcp/udp) traffic is deliberate: checkConflicts
	// guarantees empty users/roles lists there, the endpoints accept the
	// calls (suite-verified by the TCP/UDP tests), and uniform code was
	// chosen over a mode branch.
	users, err := r.client.GetResourceUsers(ctx, *res.ID)
	if err != nil {
		resp.Diagnostics.AddError("error getting user list", err.Error())
	} else {
		list, diags := types.ListValueFrom(ctx, types.StringType, users)

		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
		} else {
			data.Users = list
		}
	}

	roles, err := r.client.GetResourceRoles(ctx, *res.ID)
	if err != nil {
		resp.Diagnostics.AddError("error getting role list", err.Error())
	} else {
		list, diags := types.ListValueFrom(ctx, types.Int64Type, roles)

		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
		} else {
			data.Roles = list
		}
	}

	// Propagate the API's headers into the model so the state write below
	// carries them: headers is config-only, so the empty-API rendering is
	// state-aware — an explicit `headers = []` stays [] and an omitted or
	// removed config converges to null instead of being resurrected by the
	// next refresh or diffing forever.
	headersList, diags := resourceHeadersList(ctx, res.Headers, data.Headers)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
	} else {
		data.Headers = headersList
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state resourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	checkConflicts(data, &resp.Diagnostics)

	var headers []client.ResourceHeader

	if !data.Headers.IsNull() {
		h := make([]resourceHeader, len(data.Headers.Elements()))
		resp.Diagnostics.Append(data.Headers.ElementsAs(ctx, &h, false)...)

		headers = make([]client.ResourceHeader, len(h))

		for i, header := range h {
			headers[i] = client.ResourceHeader{
				Name:  header.Name.ValueString(),
				Value: header.Value.ValueString(),
			}
		}
	}

	if resp.Diagnostics.HasError() {
		return
	}

	res := &client.ResourceUpdate{
		Name:    data.Name.ValueStringPointer(),
		NiceID:  data.NiceId.ValueStringPointer(),
		Enabled: data.Enabled.ValueBoolPointer(),
	}

	if !rawMode(data.Mode.ValueString()) {
		// The server recomputes the resource address whenever domainId is in
		// the body, and it treats an omitted subdomain and an explicit null
		// subdomain identically: both resolve to the domain's base address
		// (verified against the live test stack, 2026-12-13). So the omit
		// path here has the same server-side effect as clearing to null,
		// without relying on the request schema accepting null (see
		// resourceClearableString). Removing subdomain from config therefore
		// re-addresses the resource to the base address, which fails with 409
		// when that address is reserved (dashboard on every build; login page
		// only on cloud/enterprise builds) or already taken by another
		// resource. Do not fold subdomain into resourceClearableString: an
		// explicit null changes nothing server-side.
		res.Subdomain = resourceNullableString(data.Subdomain.ValueStringPointer())
		res.DomainID = data.DomainID.ValueStringPointer()
		res.EmailWhitelistEnabled = data.EmailWhitelistEnabled.ValueBoolPointer()
		res.ApplyRules = data.ApplyRules.ValueBoolPointer()
		res.Ssl = data.Ssl.ValueBoolPointer()
		res.BlockAccess = data.BlockAccess.ValueBoolPointer()
		res.Sso = data.Sso.ValueBoolPointer()
		res.StickySession = data.StickySession.ValueBoolPointer()
		res.TlsServerName = resourceClearableString(data.TlsServerName, state.TlsServerName)
		res.SetHostHeader = resourceClearableString(data.SetHostHeader, state.SetHostHeader)
		res.PostAuthPath = resourceClearableString(data.PostAuthPath, state.PostAuthPath)
		res.Headers = resourceUpdateHeaders(headers, state.Headers)
	} else {
		res.ProxyPort = data.ProxyPort.ValueInt32Pointer()
		res.ProxyProtocol = data.ProxyProtocol.ValueBoolPointer()
		res.ProxyProtocolVersion = data.ProxyProtocolVersion.ValueInt32Pointer()
	}

	_, err := r.client.UpdateResource(ctx, state.ID.ValueInt64(), res)
	if err != nil {
		resp.Diagnostics.AddError("Error updating resource", err.Error())
		return
	}

	if data.EmailWhitelistEnabled.ValueBool() {
		var emails []string
		diags := data.EmailWhiteList.ElementsAs(ctx, &emails, false)

		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
		} else {
			err = r.client.UpdateEmailWhitelist(ctx, state.ID.ValueInt64(), emails)

			if err != nil {
				resp.Diagnostics.AddError("error updating email whitelist", err.Error())
			}
		}
	}

	// The roles and users POSTs are ungated: the setters accept writes even
	// when sso is false, and checkConflicts guarantees sso=false implies
	// empty planned lists, so the always-POST of the planned list clears
	// server-side residue when sso flips off. The main UpdateResource above
	// already ran, so a gate flip lands before these writes.
	var roles []int64
	diags := data.Roles.ElementsAs(ctx, &roles, false)

	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
	} else {
		err = r.client.UpdateResourceRoles(ctx, state.ID.ValueInt64(), roles)

		if err != nil {
			resp.Diagnostics.AddError("error updating roles", err.Error())
		}
	}

	var users []string
	diags = data.Users.ElementsAs(ctx, &users, false)

	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
	} else {
		err = r.client.UpdateResourceUsers(ctx, state.ID.ValueInt64(), users)

		if err != nil {
			resp.Diagnostics.AddError("error updating users", err.Error())
		}
	}

	data.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data resourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteResource(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The resource is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting resource", err.Error())
		return
	}
}

func (r *resourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resID, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected id to be an integer. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), resID)...)
}

func (r *resourceResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &resourceSchemaV0,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var priorStateData resourceResourceModelV0

				resp.Diagnostics.Append(req.State.Get(ctx, &priorStateData)...)

				if resp.Diagnostics.HasError() {
					return
				}

				var mode string
				if priorStateData.Http.ValueBool() {
					mode = "http"
				} else if priorStateData.Protocol.ValueString() == "tcp" {
					mode = "tcp"
				} else if priorStateData.Protocol.ValueString() == "udp" {
					mode = "udp"
				} else {
					resp.Diagnostics.AddError(
						"Unable to upgrade resource state",
						"Legacy `http`/`protocol` state does not map to a `mode` (expected `http` true, or `http` false with `protocol` tcp or udp).",
					)
					return
				}

				upgradedStateData := resourceResourceModel{
					ID:                    priorStateData.ID,
					OrgID:                 priorStateData.OrgID,
					Name:                  priorStateData.Name,
					Mode:                  types.StringValue(mode),
					Subdomain:             priorStateData.Subdomain,
					DomainID:              priorStateData.DomainID,
					EmailWhitelistEnabled: priorStateData.EmailWhitelistEnabled,
					ApplyRules:            priorStateData.ApplyRules,
					NiceId:                priorStateData.NiceId,
					Ssl:                   priorStateData.Ssl,
					BlockAccess:           priorStateData.BlockAccess,
					Sso:                   priorStateData.Sso,
					ProxyPort:             priorStateData.ProxyPort,
					Enabled:               priorStateData.Enabled,
					StickySession:         priorStateData.StickySession,
					TlsServerName:         priorStateData.TlsServerName,
					SetHostHeader:         priorStateData.SetHostHeader,
					Headers:               priorStateData.Headers,
					ProxyProtocol:         priorStateData.ProxyProtocol,
					ProxyProtocolVersion:  priorStateData.ProxyProtocolVersion,
					PostAuthPath:          priorStateData.PostAuthPath,
					EmailWhiteList:        priorStateData.EmailWhiteList,
					Roles:                 priorStateData.Roles,
					Users:                 priorStateData.Users,
				}

				resp.Diagnostics.Append(resp.State.Set(ctx, upgradedStateData)...)
			},
		},
	}
}
