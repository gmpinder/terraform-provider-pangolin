package provider

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &resourceResource{}
var _ resource.ResourceWithImportState = &resourceResource{}
var _ resource.ResourceWithUpgradeState = &resourceResource{}
var _ resource.ResourceWithModifyPlan = &resourceResource{}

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
	AiProviders           types.Set    `tfsdk:"ai_providers"`
	AiModels              types.Set    `tfsdk:"ai_models"`
	PinCodeWo             types.String `tfsdk:"pin_code_wo"`
	PinCodeWoVersion      types.Int64  `tfsdk:"pin_code_wo_version"`
	PasscodeWo            types.String `tfsdk:"passcode_wo"`
	PasscodeWoVersion     types.Int64  `tfsdk:"passcode_wo_version"`
	BasicAuthWo           types.Object `tfsdk:"basic_auth_wo"`
	BasicAuthWoVersion    types.Int64  `tfsdk:"basic_auth_wo_version"`
}

type resourceHeader struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// resourceAiProvider is one ai_providers element: the config-only shape of an
// AI provider attachment on an inference resource. The provider's
// response-only echoes (niceId, name, type, providerEnabled) are deliberately
// absent — the attribute carries exactly these three fields, and the element
// shape is asserted exact by the acceptance tests.
type resourceAiProvider struct {
	ProviderID types.Int64  `tfsdk:"provider_id"`
	AccessMode types.String `tfsdk:"access_mode"`
	Enabled    types.Bool   `tfsdk:"enabled"`
}

// resourceAiModel is one ai_models element: the config-only shape of an AI
// model selection on an inference resource.
type resourceAiModel struct {
	ModelID  types.Int64  `tfsdk:"model_id"`
	ListType types.String `tfsdk:"list_type"`
}

// resourceBasicAuth is the config-only shape of the basic_auth_wo
// write-only attribute: one basic header-authentication credential. Every
// child is write-only, as the framework requires of a write-only nested
// attribute. user and password are Required because a credential without
// either is meaningless; extended_compatibility is Optional, and a null flag
// resolves to true at write time (resourceBasicAuthExtended) because a null
// extendedCompatibility takes the server's removal path.
type resourceBasicAuth struct {
	User                  types.String `tfsdk:"user"`
	Password              types.String `tfsdk:"password"`
	ExtendedCompatibility types.Bool   `tfsdk:"extended_compatibility"`
}

// resourceBasicAuthObjectType is the object type of the basic_auth_wo schema,
// used for the typed null the V0→V1 state upgrader seeds.
var resourceBasicAuthObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"user":                   types.StringType,
		"password":               types.StringType,
		"extended_compatibility": types.BoolType,
	},
}

// The schema defaults for the ai_providers element's optional nested fields.
// resourceAiProvidersPlan applies these same values where the raw config is
// null, and both the schema and the plan rebuild reference the constants so
// the two cannot drift apart.
const (
	resourceAiProviderDefaultAccessMode = "inherit"
	resourceAiProviderDefaultEnabled    = true
)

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
			"ai_providers": schema.SetNestedAttribute{
				Optional:            true,
				MarkdownDescription: "AI provider attachments for this resource. Only valid when `mode` is `inference`; the server rejects attachments on any other mode with \"AI providers can only be attached to inference-mode resources\". This is a set: entry order in config carries no meaning, and the server's list endpoints return attachments in no particular order, so state may hold the entries in any order that reflects the server rather than the config order. Each entry attaches one AI provider, and the whole set is replaced on every change with a single set call, so entries need no `depends_on` between them. Entries must carry unique `provider_id` values: the server dedupes duplicates last-wins (the last entry for an id wins), so duplicates are not a valid state. Removing the attribute from config clears every attachment. A listed provider must exist in the resource's organization and be enabled, else the server answers \"One or more AI providers were not found in this organization\" or \"AI provider with ID %d is disabled\". Omitted `access_mode` and `enabled` land in state as the server-normalized defaults `inherit` and `true`.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"provider_id": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "The ID of the AI provider to attach. Must be a positive integer naming an AI provider in the resource's organization; the provider must itself be enabled, else the server answers \"One or more AI providers were not found in this organization\" or \"AI provider with ID %d is disabled\".",
							Validators: []validator.Int64{
								int64validator.AtLeast(1),
							},
						},
						"access_mode": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Default:             stringdefault.StaticString(resourceAiProviderDefaultAccessMode),
							MarkdownDescription: "How the attachment consumes model lists. `inherit` uses the provider's own allow/block model lists; `select` uses the models chosen on this resource through `ai_models`, and managing model lists requires at least one `select`-mode attachment. Defaults to `inherit`.",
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
			"ai_models": schema.SetNestedAttribute{
				Optional:            true,
				MarkdownDescription: "AI model selections for this resource. Only valid when `mode` is `inference` and at least one `ai_providers` entry uses `access_mode = \"select\"`; the server rejects model lists otherwise with \"AI model lists are only supported on inference-mode resources\" or \"Set at least one attached AI provider to select mode before managing model lists\", and it enforces that select-mode requirement even for an empty list. This is a set: entry order in config carries no meaning, and the server's list endpoints return selections in no particular order, so state may hold the entries in any order that reflects the server rather than the config order. The whole set is replaced on every change with a single set call. Entries must carry unique `model_id` values: the server dedupes duplicates last-wins (the last entry for an id wins), so duplicates are not a valid state. Removing the attribute from config clears every selection. Each `list_type` is pinned by the model's provider-catalog entry: a mismatch is rejected with \"Model %d must use listType ... to match the provider catalog entry\".",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"model_id": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "The ID of the AI model to select. Must be a positive integer naming a catalog model on a `select`-mode AI provider attached to this resource.",
							Validators: []validator.Int64{
								int64validator.AtLeast(1),
							},
						},
						"list_type": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Which of the owning provider's model lists the selection applies to: `allow` or `block`. Must match the model's provider-catalog entry, else the server answers \"Model %d must use listType ... to match the provider catalog entry\".",
							Validators: []validator.String{
								stringvalidator.OneOf("allow", "block"),
							},
						},
					},
				},
			},
			"pin_code_wo": schema.StringAttribute{
				Optional:            true,
				WriteOnly:           true,
				MarkdownDescription: "Write-only six-digit PIN code required to access the resource. The API never returns the value, so it is never stored in state or plan (Terraform/OpenTofu 1.11+ write-only attribute); only `pin_code_wo_version` lands in state. The provider applies the code on create, and re-applies it on update only when `pin_code_wo_version` differs from the state's: edit the code and bump the version to change it, or remove the attribute and bump the version to clear it. Every re-apply is a server-side delete and re-insert.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^\d{6}$`),
						"Must be exactly six digits.",
					),
				},
			},
			"pin_code_wo_version": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The version of `pin_code_wo`, the update trigger for the write-only PIN code: write-only values are nulled in the plan and state, so editing `pin_code_wo` alone produces an empty plan. Bump this integer to re-apply the code, or remove `pin_code_wo` and bump this to clear it. Changing the version without changing the code re-applies the same code (the server mints a new attachment either way).",
			},
			"passcode_wo": schema.StringAttribute{
				Optional:            true,
				WriteOnly:           true,
				MarkdownDescription: "Write-only passcode (4-100 characters) required to access the resource. The API never returns the value, so it is never stored in state or plan (Terraform/OpenTofu 1.11+ write-only attribute); only `passcode_wo_version` lands in state. The provider applies the passcode on create, and re-applies it on update only when `passcode_wo_version` differs from the state's: edit the passcode and bump the version to change it, or remove the attribute and bump the version to clear it. Every re-apply is a server-side delete and re-insert.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(4, 100),
				},
			},
			"passcode_wo_version": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The version of `passcode_wo`, the update trigger for the write-only passcode: write-only values are nulled in the plan and state, so editing `passcode_wo` alone produces an empty plan. Bump this integer to re-apply the passcode, or remove `passcode_wo` and bump this to clear it. Changing the version without changing the passcode re-applies the same passcode (the server mints a new attachment either way).",
			},
			"basic_auth_wo": schema.SingleNestedAttribute{
				Optional:            true,
				WriteOnly:           true,
				MarkdownDescription: "Write-only basic header-authentication credential for the resource. The API never returns the values, so they are never stored in state or plan (Terraform/OpenTofu 1.11+ write-only attribute); only `basic_auth_wo_version` lands in state, and every child of this attribute is write-only. The provider applies the credential on create, and re-applies it on update only when `basic_auth_wo_version` differs from the state's: edit the credential and bump the version to change it, or remove the attribute and bump the version to clear it. Every re-apply is a server-side delete and re-insert. `extended_compatibility` forces an authentication challenge when no credentials are presented and defaults to `true` when omitted.",
				Attributes: map[string]schema.Attribute{
					"user": schema.StringAttribute{
						Required:            true,
						WriteOnly:           true,
						MarkdownDescription: "The basic auth username (4-100 characters).",
						Validators: []validator.String{
							stringvalidator.LengthBetween(4, 100),
						},
					},
					"password": schema.StringAttribute{
						Required:            true,
						WriteOnly:           true,
						MarkdownDescription: "The basic auth password (4-100 characters).",
						Validators: []validator.String{
							stringvalidator.LengthBetween(4, 100),
						},
					},
					"extended_compatibility": schema.BoolAttribute{
						Optional:            true,
						WriteOnly:           true,
						MarkdownDescription: "Whether the resource forces an authentication challenge (401) when no credentials are presented. Omitted values resolve to `true`, which the provider supplies to match the Pangolin UI default: the server has no default for this flag (all three header-auth keys are required, and a null extendedCompatibility takes the removal path), so the provider never sends a null.",
					},
				},
			},
			"basic_auth_wo_version": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The version of `basic_auth_wo`, the update trigger for the write-only credential: write-only values are nulled in the plan and state, so editing `basic_auth_wo` alone produces an empty plan. Bump this integer to re-apply the credential, or remove `basic_auth_wo` and bump this to clear it. Changing the version without changing the credential re-applies the same values (the server mints a new attachment either way).",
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

// ModifyPlan re-derives the planned AI gateway sets from the raw config to
// work around the framework defaults walk mis-addressing set elements
// (hashicorp/terraform-plugin-framework#783): see resourceAiProvidersPlan for
// the mechanism. ModifyPlan runs after the walk and after the schema plan
// modifiers (server_planresourcechange.go :313-372), and req.Config is still
// the raw config, so the rebuild restores the config's explicit nested values
// and applies the schema defaults only where the config is null. Destroy
// planning carries a null planned new state and is skipped; the rebuild is a
// no-op when either set is null or unknown, and the plan is only rewritten
// when an element actually changed.
func (r *resourceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var plan, config resourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	changed := false

	aiProviders, diags := resourceAiProvidersPlan(ctx, config.AiProviders, plan.AiProviders)
	resp.Diagnostics.Append(diags...)
	if !diags.HasError() && !aiProviders.Equal(plan.AiProviders) {
		plan.AiProviders = aiProviders
		changed = true
	}

	aiModels, diags := resourceAiModelsPlan(ctx, config.AiModels, plan.AiModels)
	resp.Diagnostics.Append(diags...)
	if !diags.HasError() && !aiModels.Equal(plan.AiModels) {
		plan.AiModels = aiModels
		changed = true
	}

	if changed {
		resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
	}
}

func (r *resourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data resourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The framework nullifies write-only attribute values in the plan, so
	// Create reads the configured authentication values from the raw config,
	// which still carries them; the companion *_wo_version attributes are
	// regular attributes and ride along in the plan like any other.
	var config resourceResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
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

	r.createAiGateway(ctx, data, *created.ID, &resp.Diagnostics)

	r.createAuthMethods(ctx, config, *created.ID, &resp.Diagnostics)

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

// resourceAiProviderObjectType is the element object type of the ai_providers
// set schema, used for the typed null and empty forms in the renderer below.
var resourceAiProviderObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"provider_id": types.Int64Type,
		"access_mode": types.StringType,
		"enabled":     types.BoolType,
	},
}

// resourceAiModelObjectType is the element object type of the ai_models set
// schema, used for the typed null and empty forms in the renderer below.
var resourceAiModelObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"model_id":  types.Int64Type,
		"list_type": types.StringType,
	},
}

// resourceAiProviderAttachments marshals a planned ai_providers set into the
// set endpoint's body entries. A null set yields a nil slice so the caller
// skips the write; a non-null set — including an explicit empty one — yields
// the entries, an empty set marshalling to an empty slice so the set endpoint
// clears the server's attachments. Set membership is order-independent, so the
// body entries are emitted in the set's iteration order and the server's
// whole-list replace makes that order immaterial. accessMode and enabled ride
// as pointers: a known plan value is sent explicitly so select and disabled
// entries survive the server's defaults, while a null or unknown value is
// omitted to let the server default apply.
func resourceAiProviderAttachments(ctx context.Context, set types.Set) ([]client.ResourceAiProviderAttachment, diag.Diagnostics) {
	if set.IsNull() {
		return nil, nil
	}
	elems := make([]resourceAiProvider, len(set.Elements()))
	diags := set.ElementsAs(ctx, &elems, false)
	if diags.HasError() {
		return nil, diags
	}
	attachments := make([]client.ResourceAiProviderAttachment, len(elems))
	for i, e := range elems {
		attachment := client.ResourceAiProviderAttachment{
			ProviderID: int(e.ProviderID.ValueInt64()),
		}
		if !e.AccessMode.IsNull() && !e.AccessMode.IsUnknown() {
			mode := e.AccessMode.ValueString()
			attachment.AccessMode = &mode
		}
		if !e.Enabled.IsNull() && !e.Enabled.IsUnknown() {
			enabled := e.Enabled.ValueBool()
			attachment.Enabled = &enabled
		}
		attachments[i] = attachment
	}
	return attachments, diags
}

// resourceAiProvidersList renders the API's attachment list into state as a
// set, following the headers state-aware empty discipline: a non-empty API
// list is rendered element by element; the server's list endpoint has no
// ORDER BY, so the entries land in whatever order the server returns them and
// state reflects that server order rather than the config order (set
// membership is what converges, not position). An empty API list becomes a
// typed empty (non-null) set when the prior state held a non-null set, so an
// explicit `ai_providers = []` converges ([] <-> []) instead of flipping to
// null and diffing forever, and a typed null set when the prior state was
// null (or unknown, defensively), so an omitted or removed config converges
// null <-> null. Out-of-band detaches and the server's select-mode pruning
// surface as an emptied set — ordinary drift the refresh reflects, not an
// error.
func resourceAiProvidersList(ctx context.Context, providers []client.ResourceAiProvider, prior types.Set) (types.Set, diag.Diagnostics) {
	if len(providers) == 0 {
		if !prior.IsNull() && !prior.IsUnknown() {
			return types.SetValueMust(resourceAiProviderObjectType, []attr.Value{}), nil
		}
		return types.SetNull(resourceAiProviderObjectType), nil
	}
	elems := make([]resourceAiProvider, 0, len(providers))
	for _, p := range providers {
		elems = append(elems, resourceAiProvider{
			ProviderID: types.Int64Value(int64(p.ProviderID)),
			AccessMode: types.StringValue(p.AccessMode),
			Enabled:    types.BoolValue(p.Enabled),
		})
	}
	return types.SetValueFrom(ctx, resourceAiProviderObjectType, elems)
}

// resourceAiModelEntries marshals a planned ai_models set into the set
// endpoint's body entries. A null set yields a nil slice so the caller skips
// the write; a non-null set — including an explicit empty one — yields the
// entries, an empty set marshalling to an empty slice so the set endpoint
// clears the server's selections. Set membership is order-independent, so the
// body entries are emitted in the set's iteration order and the server's
// whole-list replace makes that order immaterial. Both keys are required per
// entry with no server-side defaults, so they are sent verbatim.
func resourceAiModelEntries(ctx context.Context, set types.Set) ([]client.ResourceAiModelEntry, diag.Diagnostics) {
	if set.IsNull() {
		return nil, nil
	}
	elems := make([]resourceAiModel, len(set.Elements()))
	diags := set.ElementsAs(ctx, &elems, false)
	if diags.HasError() {
		return nil, diags
	}
	entries := make([]client.ResourceAiModelEntry, len(elems))
	for i, e := range elems {
		entries[i] = client.ResourceAiModelEntry{
			ModelID:  int(e.ModelID.ValueInt64()),
			ListType: e.ListType.ValueString(),
		}
	}
	return entries, diags
}

// resourceAiModelsList renders the API's model selection into state as a set,
// following the same state-aware empty discipline as resourceAiProvidersList:
// the server's list endpoint has no ORDER BY, so state holds the entries in
// whatever order the server returns them, not the config order (set membership
// is what converges). The server prunes a resource's model rows when its
// attachments lose select mode, so an emptied selection is ordinary drift the
// refresh reflects rather than an error.
func resourceAiModelsList(ctx context.Context, models []client.ResourceAiModel, prior types.Set) (types.Set, diag.Diagnostics) {
	if len(models) == 0 {
		if !prior.IsNull() && !prior.IsUnknown() {
			return types.SetValueMust(resourceAiModelObjectType, []attr.Value{}), nil
		}
		return types.SetNull(resourceAiModelObjectType), nil
	}
	elems := make([]resourceAiModel, 0, len(models))
	for _, m := range models {
		elems = append(elems, resourceAiModel{
			ModelID:  types.Int64Value(int64(m.ModelID)),
			ListType: types.StringValue(m.ListType),
		})
	}
	return types.SetValueFrom(ctx, resourceAiModelObjectType, elems)
}

// resourceAiProvidersPlan re-derives the planned ai_providers set from the
// raw config set, matching elements by provider_id, to work around the
// framework defaults walk mis-addressing set elements (hashicorp/
// terraform-plugin-framework#783). Set element identity is the element's own
// value, and Terraform core's proposed new state copies the correlated
// prior-state element's values into the config-null Optional+Computed nested
// fields, so the planned element's identity carries values the config
// element omits. The defaults walk then keys its deep-equal config lookup on
// that identity, misses every config element, and re-applies the schema
// defaults over explicit config values. Rebuilding from req.Config — which
// ModifyPlan still sees raw — restores the config's explicit values and
// applies the schema defaults (resourceAiProviderDefaultAccessMode,
// resourceAiProviderDefaultEnabled) only where the config is null. Elements
// whose provider_id is null or unknown on either side cannot be matched and
// are left untouched; a null or unknown set on either side is returned as-is.
func resourceAiProvidersPlan(ctx context.Context, config, plan types.Set) (types.Set, diag.Diagnostics) {
	if config.IsNull() || config.IsUnknown() || plan.IsNull() || plan.IsUnknown() {
		return plan, nil
	}

	configElems := make([]resourceAiProvider, 0, len(config.Elements()))
	if diags := config.ElementsAs(ctx, &configElems, false); diags.HasError() {
		return plan, diags
	}

	byID := make(map[int64]resourceAiProvider, len(configElems))
	for _, e := range configElems {
		if e.ProviderID.IsNull() || e.ProviderID.IsUnknown() {
			continue
		}
		id := e.ProviderID.ValueInt64()
		if _, exists := byID[id]; !exists {
			byID[id] = e
		}
	}

	planElems := make([]resourceAiProvider, 0, len(plan.Elements()))
	if diags := plan.ElementsAs(ctx, &planElems, false); diags.HasError() {
		return plan, diags
	}

	for i, e := range planElems {
		if e.ProviderID.IsNull() || e.ProviderID.IsUnknown() {
			continue
		}
		cfg, ok := byID[e.ProviderID.ValueInt64()]
		if !ok {
			continue
		}
		if cfg.AccessMode.IsNull() {
			e.AccessMode = types.StringValue(resourceAiProviderDefaultAccessMode)
		} else if !cfg.AccessMode.IsUnknown() {
			e.AccessMode = cfg.AccessMode
		}
		if cfg.Enabled.IsNull() {
			e.Enabled = types.BoolValue(resourceAiProviderDefaultEnabled)
		} else if !cfg.Enabled.IsUnknown() {
			e.Enabled = cfg.Enabled
		}
		planElems[i] = e
	}

	rebuilt, diags := types.SetValueFrom(ctx, resourceAiProviderObjectType, planElems)
	if diags.HasError() {
		return plan, diags
	}
	return rebuilt, nil
}

// resourceAiModelsPlan re-derives the planned ai_models set from the raw
// config set, matching elements by model_id. Both fields are Required with no
// schema defaults, so the framework defaults walk cannot corrupt this set the
// way it corrupts ai_providers; the rebuild is the uniform guard applied to
// every AI set at plan time: it copies the config's known values into the
// plan, and leaves elements whose model_id is null or unknown, or whose
// config list_type is null or unknown, untouched. A null or unknown set on
// either side is returned as-is.
func resourceAiModelsPlan(ctx context.Context, config, plan types.Set) (types.Set, diag.Diagnostics) {
	if config.IsNull() || config.IsUnknown() || plan.IsNull() || plan.IsUnknown() {
		return plan, nil
	}

	configElems := make([]resourceAiModel, 0, len(config.Elements()))
	if diags := config.ElementsAs(ctx, &configElems, false); diags.HasError() {
		return plan, diags
	}

	byID := make(map[int64]resourceAiModel, len(configElems))
	for _, e := range configElems {
		if e.ModelID.IsNull() || e.ModelID.IsUnknown() {
			continue
		}
		id := e.ModelID.ValueInt64()
		if _, exists := byID[id]; !exists {
			byID[id] = e
		}
	}

	planElems := make([]resourceAiModel, 0, len(plan.Elements()))
	if diags := plan.ElementsAs(ctx, &planElems, false); diags.HasError() {
		return plan, diags
	}

	for i, e := range planElems {
		if e.ModelID.IsNull() || e.ModelID.IsUnknown() {
			continue
		}
		cfg, ok := byID[e.ModelID.ValueInt64()]
		if !ok {
			continue
		}
		if !cfg.ListType.IsNull() && !cfg.ListType.IsUnknown() {
			e.ListType = cfg.ListType
		}
		planElems[i] = e
	}

	rebuilt, diags := types.SetValueFrom(ctx, resourceAiModelObjectType, planElems)
	if diags.HasError() {
		return plan, diags
	}
	return rebuilt, nil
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

// createAiGateway pushes the planned AI gateway attributes after a successful
// create: the attachment list first, then the model selection. The order is
// load-bearing because the model set endpoint enforces select-mode eligibility
// (even for an empty list), so the attachments must already be in place when
// the models are written — a single apply lands the whole chain with no
// depends_on between the two attributes. A conversion failure or an API error
// adds a diagnostic but never aborts the create; the resource lands in state
// either way, and the next apply's refresh and plan reconcile any residue.
func (r *resourceResource) createAiGateway(ctx context.Context, data resourceResourceModel, resourceID int64, diags *diag.Diagnostics) {
	if !data.AiProviders.IsNull() {
		attachments, ad := resourceAiProviderAttachments(ctx, data.AiProviders)
		diags.Append(ad...)
		if !ad.HasError() {
			if err := r.client.SetResourceAiProviders(ctx, resourceID, attachments); err != nil {
				diags.AddError("error setting AI providers", err.Error())
			}
		}
	}
	if !data.AiModels.IsNull() {
		entries, md := resourceAiModelEntries(ctx, data.AiModels)
		diags.Append(md...)
		if !md.HasError() {
			if err := r.client.SetResourceAiModels(ctx, resourceID, entries); err != nil {
				diags.AddError("error setting AI models", err.Error())
			}
		}
	}
}

// readAiGateway refreshes the AI gateway attributes into the model from the
// API. ai_providers and ai_models are config-only (Optional, not Computed),
// so the empty-API rendering is state-aware like headers: an explicit
// `ai_providers = []` stays [] and an omitted or removed config converges to
// null. The list endpoints have no inference-mode check, so a non-inference
// resource lists as empty and, against a null prior state, renders null — no
// drift. The server prunes model rows when a resource's attachments lose
// select mode, so an emptied selection is ordinary drift the refresh reflects
// rather than an error. An API or conversion failure adds a diagnostic but
// leaves the attribute untouched.
func (r *resourceResource) readAiGateway(ctx context.Context, data *resourceResourceModel, resourceID int64, diags *diag.Diagnostics) {
	aiProviders, err := r.client.ListResourceAiProviders(ctx, resourceID)
	if err != nil {
		diags.AddError("error reading AI providers", err.Error())
	} else {
		providersList, listDiags := resourceAiProvidersList(ctx, aiProviders, data.AiProviders)
		if listDiags.HasError() {
			diags.Append(listDiags...)
		} else {
			data.AiProviders = providersList
		}
	}

	aiModels, err := r.client.ListResourceAiModels(ctx, resourceID)
	if err != nil {
		diags.AddError("error reading AI models", err.Error())
	} else {
		modelsList, listDiags := resourceAiModelsList(ctx, aiModels, data.AiModels)
		if listDiags.HasError() {
			diags.Append(listDiags...)
		} else {
			data.AiModels = modelsList
		}
	}
}

// updateAiGateway writes the AI gateway attributes whose planned value
// differs from the prior state, attachments before models: the model set
// endpoint enforces select-mode eligibility (even for an empty list), so
// when both attributes change the attachment write must land first. An
// emptied or removed attribute still POSTs the set endpoint's empty list so
// the server clears it. It reports whether the caller may continue: a
// conversion failure or a write failure has already added a diagnostic, and
// the caller must return without updating state so the next refresh and plan
// reconcile against the server.
func (r *resourceResource) updateAiGateway(ctx context.Context, data, state resourceResourceModel, resourceID int64, diags *diag.Diagnostics) bool {
	if !data.AiProviders.Equal(state.AiProviders) {
		attachments, ad := resourceAiProviderAttachments(ctx, data.AiProviders)
		diags.Append(ad...)
		if ad.HasError() {
			return false
		}
		if err := r.client.SetResourceAiProviders(ctx, resourceID, attachments); err != nil {
			diags.AddError("error updating AI providers", err.Error())
			return false
		}
	}

	if !data.AiModels.Equal(state.AiModels) {
		entries, md := resourceAiModelEntries(ctx, data.AiModels)
		diags.Append(md...)
		if md.HasError() {
			return false
		}
		if err := r.client.SetResourceAiModels(ctx, resourceID, entries); err != nil {
			diags.AddError("error updating AI models", err.Error())
			return false
		}
	}

	return true
}

// createAuthMethods POSTs every configured write-only authentication method
// after a successful create: the PIN code, the passcode, and the basic
// header-auth credential. Methods absent from config are skipped, and the
// values come from the raw config, because the framework nullifies write-only
// values in the plan. A failed sub-call adds a diagnostic but never aborts
// the create — failing the create would orphan the server-side resource, and
// the Create state must match the plan anyway — so a Create failure consumes
// the version bump and the diagnostic is the only recovery signal; each one
// carries the bump-and-re-apply instruction. Unknown values are never applied
// silently either: this path warns and skips, and the warning carries the same
// recovery instruction. Update failures behave differently: updateAuthMethods
// leaves state untouched, so its bumps survive and the next plan re-applies.
func (r *resourceResource) createAuthMethods(ctx context.Context, config resourceResourceModel, resourceID int64, diags *diag.Diagnostics) {
	if !config.PinCodeWo.IsNull() && !config.PinCodeWo.IsUnknown() {
		pincode := config.PinCodeWo.ValueString()
		if err := r.client.SetResourcePincode(ctx, resourceID, &pincode); err != nil {
			diags.AddError(
				"error setting pin code",
				fmt.Sprintf(
					"%s. The resource was created, but the pin code was not set; bump `pin_code_wo_version` and re-apply to retry.",
					err.Error(),
				),
			)
		}
	} else if config.PinCodeWo.IsUnknown() {
		diags.AddWarning(
			"Unknown pin code value",
			"The configured `pin_code_wo` value is unknown at apply time, so the PIN code was not set; bump `pin_code_wo_version` and re-apply once the value is known.",
		)
	}

	if !config.PasscodeWo.IsNull() && !config.PasscodeWo.IsUnknown() {
		passcode := config.PasscodeWo.ValueString()
		if err := r.client.SetResourcePassword(ctx, resourceID, &passcode); err != nil {
			diags.AddError(
				"error setting passcode",
				fmt.Sprintf(
					"%s. The resource was created, but the passcode was not set; bump `passcode_wo_version` and re-apply to retry.",
					err.Error(),
				),
			)
		}
	} else if config.PasscodeWo.IsUnknown() {
		diags.AddWarning(
			"Unknown passcode value",
			"The configured `passcode_wo` value is unknown at apply time, so the passcode was not set; bump `passcode_wo_version` and re-apply once the value is known.",
		)
	}

	if config.BasicAuthWo.IsUnknown() {
		diags.AddWarning(
			"Unknown basic auth value",
			"The configured `basic_auth_wo` value is unknown at apply time, so the basic auth credential was not set; bump `basic_auth_wo_version` and re-apply once the value is known.",
		)
	} else if !config.BasicAuthWo.IsNull() {
		var basicAuth resourceBasicAuth
		asDiags := config.BasicAuthWo.As(ctx, &basicAuth, basetypes.ObjectAsOptions{})
		diags.Append(asDiags...)
		if !asDiags.HasError() {
			extended, extendedKnown := resourceBasicAuthExtended(basicAuth.ExtendedCompatibility)
			if basicAuth.User.IsUnknown() || basicAuth.Password.IsUnknown() {
				diags.AddWarning(
					"Unknown basic auth credential value",
					"The configured `basic_auth_wo.user` or `basic_auth_wo.password` value is unknown at apply time, so the basic auth credential was not set; bump `basic_auth_wo_version` and re-apply once the value is known.",
				)
			} else if !extendedKnown {
				diags.AddWarning(
					"Unknown extended_compatibility value",
					"The configured `basic_auth_wo.extended_compatibility` value is unknown at apply time, so the basic auth credential was not set; bump `basic_auth_wo_version` and re-apply once the value is known.",
				)
			} else {
				user := basicAuth.User.ValueString()
				password := basicAuth.Password.ValueString()
				if err := r.client.SetResourceHeaderAuth(ctx, resourceID, &user, &password, &extended); err != nil {
					diags.AddError(
						"error setting basic auth",
						fmt.Sprintf(
							"%s. The resource was created, but the basic auth credential was not set; bump `basic_auth_wo_version` and re-apply to retry.",
							err.Error(),
						),
					)
				}
			}
		}
	}
}

// updateAuthMethods re-applies the write-only authentication methods whose
// companion *_wo_version attribute differs from the prior state: the
// write-only values are nulled in the plan and state by the framework, so the
// version ints are the only update signal. A changed version hands the method
// to its per-method updater, which re-POSTs the configured value from the raw
// config, or the clear form (nil pointers) when the write-only value is
// absent from config; an unchanged version is a documented no-op. Each
// updater reports whether the caller may continue: a failed sub-call or an
// unknown value has already added a diagnostic, and the caller must return
// without updating state so the version bump is not consumed and the next
// plan re-applies the method — unlike the Create path, failures here never
// consume the bump.
func (r *resourceResource) updateAuthMethods(ctx context.Context, config, data, state resourceResourceModel, resourceID int64, diags *diag.Diagnostics) bool {
	if !data.PinCodeWoVersion.Equal(state.PinCodeWoVersion) {
		if !r.updatePinCode(ctx, config.PinCodeWo, resourceID, diags) {
			return false
		}
	}

	if !data.PasscodeWoVersion.Equal(state.PasscodeWoVersion) {
		if !r.updatePasscode(ctx, config.PasscodeWo, resourceID, diags) {
			return false
		}
	}

	if !data.BasicAuthWoVersion.Equal(state.BasicAuthWoVersion) {
		if !r.updateBasicAuth(ctx, config.BasicAuthWo, resourceID, diags) {
			return false
		}
	}

	return true
}

// updatePinCode re-POSTs the configured pin code for a version bump: an
// unknown value adds an error and stops with the bump unconsumed, a null
// value posts the clear form (nil — the endpoint's removal path), and a known
// value posts the code. A POST failure adds an error and stops. The returned
// bool tells the caller whether it may continue writing state.
func (r *resourceResource) updatePinCode(ctx context.Context, value types.String, resourceID int64, diags *diag.Diagnostics) bool {
	if value.IsUnknown() {
		diags.AddError(
			"Unknown pin code value",
			"The configured `pin_code_wo` value is unknown at apply time, so the PIN code was not re-applied; state is left untouched so the `pin_code_wo_version` bump survives and the next apply re-applies the method.",
		)
		return false
	}
	// A null value maps to nil, the endpoint's clear form; the unknown
	// case was rejected above.
	pincode := value.ValueStringPointer()
	if err := r.client.SetResourcePincode(ctx, resourceID, pincode); err != nil {
		diags.AddError("error updating pin code", err.Error())
		return false
	}
	return true
}

// updatePasscode re-POSTs the configured passcode for a version bump, with
// the same unknown/null/known and failure semantics as updatePinCode.
func (r *resourceResource) updatePasscode(ctx context.Context, value types.String, resourceID int64, diags *diag.Diagnostics) bool {
	if value.IsUnknown() {
		diags.AddError(
			"Unknown passcode value",
			"The configured `passcode_wo` value is unknown at apply time, so the passcode was not re-applied; state is left untouched so the `passcode_wo_version` bump survives and the next apply re-applies the method.",
		)
		return false
	}
	passcode := value.ValueStringPointer()
	if err := r.client.SetResourcePassword(ctx, resourceID, passcode); err != nil {
		diags.AddError("error updating passcode", err.Error())
		return false
	}
	return true
}

// updateBasicAuth re-POSTs the configured basic header-auth credential for a
// version bump: an unknown block adds an error and stops with the bump
// unconsumed, a null block posts the clear form (nil pointers for all three
// keys), and a known block posts the user, password, and the
// extended_compatibility flag resolved by resourceBasicAuthExtended. An
// unknown child or flag, a failed conversion, or a failed POST each stop the
// update without consuming the bump. The returned bool tells the caller
// whether it may continue writing state.
func (r *resourceResource) updateBasicAuth(ctx context.Context, block types.Object, resourceID int64, diags *diag.Diagnostics) bool {
	if block.IsUnknown() {
		diags.AddError(
			"Unknown basic auth value",
			"The configured `basic_auth_wo` value is unknown at apply time, so the credential was not re-applied; state is left untouched so the `basic_auth_wo_version` bump survives and the next apply re-applies the method.",
		)
		return false
	}
	if block.IsNull() {
		// The block left the config: POST the clear form — nil pointers
		// for all three keys — so the server removes the credential.
		if err := r.client.SetResourceHeaderAuth(ctx, resourceID, nil, nil, nil); err != nil {
			diags.AddError("error updating basic auth", err.Error())
			return false
		}
		return true
	}

	var basicAuth resourceBasicAuth
	asDiags := block.As(ctx, &basicAuth, basetypes.ObjectAsOptions{})
	diags.Append(asDiags...)
	if asDiags.HasError() {
		return false
	}
	if basicAuth.User.IsUnknown() || basicAuth.Password.IsUnknown() {
		diags.AddError(
			"Unknown basic auth credential value",
			"The configured `basic_auth_wo.user` or `basic_auth_wo.password` value is unknown at apply time, so the credential was not re-applied; state is left untouched so the `basic_auth_wo_version` bump survives and the next apply re-applies the method.",
		)
		return false
	}
	extended, extendedKnown := resourceBasicAuthExtended(basicAuth.ExtendedCompatibility)
	if !extendedKnown {
		diags.AddError(
			"Unknown extended_compatibility value",
			"The configured `basic_auth_wo.extended_compatibility` value is unknown at apply time, so the credential was not re-applied; state is left untouched so the `basic_auth_wo_version` bump survives and the next apply re-applies the method.",
		)
		return false
	}
	user := basicAuth.User.ValueString()
	password := basicAuth.Password.ValueString()
	if err := r.client.SetResourceHeaderAuth(ctx, resourceID, &user, &password, &extended); err != nil {
		diags.AddError("error updating basic auth", err.Error())
		return false
	}
	return true
}

// resourceBasicAuthExtended resolves the basic_auth_wo extended_compatibility
// flag into the boolean the client sends: a null flag resolves to true, which
// the provider supplies to match the Pangolin UI default — the server has no
// default for the flag (all three header-auth keys are required and a null
// flag takes the removal path), so the set path never sends a null. The
// second result is false for an unknown flag: a security-relevant flag is
// never stored as a guessed value, and callers treat it like every other
// unknown (Create: warn and skip; Update: error and stop without consuming
// the bump).
func resourceBasicAuthExtended(flag types.Bool) (bool, bool) {
	if flag.IsNull() {
		return true, true
	}
	if flag.IsUnknown() {
		return false, false
	}
	return flag.ValueBool(), true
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

	r.readAiGateway(ctx, &data, *res.ID, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state resourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	// The framework nullifies write-only attribute values in the plan and
	// state, so Update reads the configured authentication values from the
	// raw config; the companion *_wo_version attributes are regular state
	// values and are the update triggers, compared against the prior state
	// in updateAuthMethods. The guard is immediate because updateAuthMethods
	// falls back to destructive clear forms on a null value: a half-decoded
	// config must never reach them.
	var config resourceResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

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

	// AI gateway attribute writes run through updateAiGateway, which returns
	// false after adding a diagnostic on a conversion or write failure; the
	// early return leaves state untouched so the next refresh and plan
	// reconcile against the server.
	if !r.updateAiGateway(ctx, data, state, state.ID.ValueInt64(), &resp.Diagnostics) {
		return
	}

	// Write-only authentication writes run through updateAuthMethods, which
	// returns false after adding a diagnostic on a failed sub-call or an
	// unknown value; the early return leaves state untouched so the version
	// bump is not consumed and the next plan re-applies the method.
	if !r.updateAuthMethods(ctx, config, data, state, state.ID.ValueInt64(), &resp.Diagnostics) {
		return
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
					AiProviders:           types.SetNull(resourceAiProviderObjectType),
					AiModels:              types.SetNull(resourceAiModelObjectType),
					PinCodeWo:             types.StringNull(),
					PinCodeWoVersion:      types.Int64Null(),
					PasscodeWo:            types.StringNull(),
					PasscodeWoVersion:     types.Int64Null(),
					BasicAuthWo:           types.ObjectNull(resourceBasicAuthObjectType.AttributeTypes()),
					BasicAuthWoVersion:    types.Int64Null(),
				}

				resp.Diagnostics.Append(resp.State.Set(ctx, upgradedStateData)...)
			},
		},
	}
}
