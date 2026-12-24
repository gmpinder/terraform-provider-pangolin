package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &idpResource{}
var _ resource.ResourceWithImportState = &idpResource{}

func NewIDPResource() resource.Resource {
	return &idpResource{}
}

type idpResource struct {
	client *client.Client
}

type idpResourceModel struct {
	ID                 types.Int64  `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	ClientID           types.String `tfsdk:"client_id"`
	ClientSecret       types.String `tfsdk:"client_secret"`
	AuthURL            types.String `tfsdk:"auth_url"`
	TokenURL           types.String `tfsdk:"token_url"`
	IdentifierPath     types.String `tfsdk:"identifier_path"`
	EmailPath          types.String `tfsdk:"email_path"`
	NamePath           types.String `tfsdk:"name_path"`
	Scopes             types.String `tfsdk:"scopes"`
	AutoProvision      types.Bool   `tfsdk:"auto_provision"`
	DefaultRoleMapping types.String `tfsdk:"default_role_mapping"`
	DefaultOrgMapping  types.String `tfsdk:"default_org_mapping"`
	Variant            types.String `tfsdk:"variant"`
	RedirectUrl        types.String `tfsdk:"redirect_url"`
}

func (r *idpResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_idp"
}

func (r *idpResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin global OIDC identity provider: the login provider the platform authenticates single-sign-on users against. The provider carries the OIDC wiring — client id and secret, authorization and token URLs, the identifier, email, and name paths, the scopes — plus the JMES mappings that turn a user claim into an organization role or organization membership, and the auto-provisioning toggle. The client secret is stored encrypted and returned in plaintext on the wire, so state holds the live plaintext and Sensitive masks display only.\n\nCreating an identity provider is two calls: the OIDC configuration is created first — the create endpoint carries no mapping fields — and the role and organization mappings are applied in a follow-up that can fail without failing the create. The server generates the redirect URL users are sent to and returns it once; it also seeds the two mappings server-side. The redirect URL is never returned by any read, so state keeps the create-time value and an imported provider records it unset.\n\nUpdates send the whole OIDC configuration; omitted email and name paths keep the values stored on the server, and the provider resends the prior values when an attribute is removed so the configuration converges. No attribute forces replacement.\n\nNo other construct stores an IdP id: the API skip-to-IdP links are unreachable from Terraform, and the role mapping names roles by JMES string rather than by role id. Deleting the provider removes it — the delete endpoint is generic and can destroy identity providers this construct cannot manage.\n\nSee [OAuth2/OIDC](https://docs.pangolin.net/manage/identity-providers/openid-connect) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the IdP.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the IdP.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"client_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The client ID.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"client_secret": schema.StringAttribute{
				Required:            true,
				Sensitive:           true,
				MarkdownDescription: "The client secret.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"auth_url": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The authorization URL.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"token_url": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The token URL.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"identifier_path": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The identifier path.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"email_path": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The email path. When omitted, the value stored on the server is kept.",
			},
			"name_path": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The name path. When omitted, the value stored on the server is kept.",
			},
			"scopes": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The scopes.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"auto_provision": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether to auto-provision users.",
			},
			"variant": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("oidc"),
				MarkdownDescription: "The IdP variant (oidc, google, azure).",
				Validators: []validator.String{
					stringvalidator.OneOf("oidc", "google", "azure"),
				},
			},
			"default_role_mapping": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("'Member'"),
				MarkdownDescription: "The default role mapping to map a user to a role. This property uses [JMES](https://jmespath.org/tutorial.html) syntax for mapping.",
			},
			"default_org_mapping": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("'{{orgId}}'"),
				MarkdownDescription: "The default organization mapping to map a user to an organization. This property uses [JMES](https://jmespath.org/tutorial.html) syntax for mapping.",
			},
			"redirect_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The redirect URL for this IDP.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *idpResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *idpResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data idpResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An omitted Optional+Computed attribute plans as unknown, and an unknown
	// string marshals as "" in the body. Settle to null so the keys are
	// omitted; the next Read stores the server's values.
	if data.EmailPath.IsUnknown() {
		data.EmailPath = types.StringNull()
	}
	if data.NamePath.IsUnknown() {
		data.NamePath = types.StringNull()
	}

	idp := &client.IdpPost{
		Idp: client.Idp{
			Name:          data.Name.ValueStringPointer(),
			AutoProvision: data.AutoProvision.ValueBoolPointer(),
		},
		IdpOidcConfig: client.IdpOidcConfig{
			ClientID:       data.ClientID.ValueStringPointer(),
			ClientSecret:   data.ClientSecret.ValueStringPointer(),
			AuthURL:        data.AuthURL.ValueStringPointer(),
			TokenURL:       data.TokenURL.ValueStringPointer(),
			IdentifierPath: data.IdentifierPath.ValueStringPointer(),
			EmailPath:      data.EmailPath.ValueStringPointer(),
			NamePath:       data.NamePath.ValueStringPointer(),
			Scopes:         data.Scopes.ValueStringPointer(),
			Variant:        data.Variant.ValueStringPointer(),
		},
	}

	created, err := r.client.CreateIdP(ctx, idp)
	if err != nil {
		resp.Diagnostics.AddError("Error creating IdP", err.Error())
		return
	}

	data.ID = types.Int64PointerValue(created.ID)
	data.RedirectUrl = types.StringPointerValue(created.RedirectUrl)

	idp = &client.IdpPost{
		Idp: client.Idp{
			DefaultRoleMapping: data.DefaultRoleMapping.ValueStringPointer(),
			DefaultOrgMapping:  data.DefaultOrgMapping.ValueStringPointer(),
		},
	}

	_, err = r.client.UpdateIdP(ctx, *created.ID, idp)

	if err != nil {
		resp.Diagnostics.AddError("Error updating Idp", err.Error())
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *idpResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data idpResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idp, err := r.client.GetIdP(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The IdP was deleted out-of-band, so drop it from state and let
			// the next plan recreate it.
			ids := map[string]any{
				"idp_id": data.ID.ValueInt64(),
			}
			// Log the removal at warn level so users see why the IdP vanished.
			// The id is also interpolated into the message, since some log
			// sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"IdP %d was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading IdP", err.Error())
		return
	}

	// Guard the nullable sub-objects before dereferencing them. A row whose
	// idpOidcConfig is null is not an OIDC identity provider — the only kind
	// this resource manages — so fail with a clear diagnostic rather than
	// panicking or keeping silently stale OIDC values in state. The idp key
	// is required by the spec, but the client models it as a pointer too, so
	// a nil there means a malformed response and gets the same treatment.
	if idp.Idp == nil {
		resp.Diagnostics.AddError(
			"Error reading IdP",
			fmt.Sprintf(
				"IdP %d: the API response is missing the required \"idp\" object",
				data.ID.ValueInt64(),
			),
		)
		return
	}
	if idp.IdpOidcConfig == nil {
		resp.Diagnostics.AddError(
			"Error reading IdP",
			fmt.Sprintf(
				"IdP %d has a null \"idpOidcConfig\" in the API response, so it is not an OIDC identity provider, "+
					"which is the only kind this resource manages. This usually means the resource was imported "+
					"against a non-OIDC IdP, which this resource cannot manage; to stop managing it, remove it "+
					"from state with `terraform state rm <address>`.",
				data.ID.ValueInt64(),
			),
		)
		return
	}

	data.ID = types.Int64PointerValue(idp.Idp.ID)
	data.Name = types.StringPointerValue(idp.Idp.Name)
	data.ClientID = types.StringPointerValue(idp.IdpOidcConfig.ClientID)
	data.ClientSecret = types.StringPointerValue(idp.IdpOidcConfig.ClientSecret)
	data.AuthURL = types.StringPointerValue(idp.IdpOidcConfig.AuthURL)
	data.TokenURL = types.StringPointerValue(idp.IdpOidcConfig.TokenURL)
	data.IdentifierPath = types.StringPointerValue(idp.IdpOidcConfig.IdentifierPath)
	data.EmailPath = types.StringPointerValue(idp.IdpOidcConfig.EmailPath)
	data.NamePath = types.StringPointerValue(idp.IdpOidcConfig.NamePath)
	data.Scopes = types.StringPointerValue(idp.IdpOidcConfig.Scopes)
	data.AutoProvision = types.BoolPointerValue(idp.Idp.AutoProvision)
	data.Variant = types.StringPointerValue(idp.IdpOidcConfig.Variant)
	data.DefaultOrgMapping = types.StringPointerValue(idp.Idp.DefaultOrgMapping)
	data.DefaultRoleMapping = types.StringPointerValue(idp.Idp.DefaultRoleMapping)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *idpResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state idpResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Settle unknown Optional+Computed path attributes from the prior state,
	// which is known: an omitted attribute then resends what the server
	// already holds instead of the "" an unknown value would marshal as.
	if data.EmailPath.IsUnknown() {
		data.EmailPath = state.EmailPath
	}
	if data.NamePath.IsUnknown() {
		data.NamePath = state.NamePath
	}

	idp := &client.IdpPost{
		Idp: client.Idp{
			Name:               data.Name.ValueStringPointer(),
			AutoProvision:      data.AutoProvision.ValueBoolPointer(),
			DefaultRoleMapping: data.DefaultRoleMapping.ValueStringPointer(),
			DefaultOrgMapping:  data.DefaultOrgMapping.ValueStringPointer(),
		},
		IdpOidcConfig: client.IdpOidcConfig{
			ClientID:       data.ClientID.ValueStringPointer(),
			ClientSecret:   data.ClientSecret.ValueStringPointer(),
			AuthURL:        data.AuthURL.ValueStringPointer(),
			TokenURL:       data.TokenURL.ValueStringPointer(),
			IdentifierPath: data.IdentifierPath.ValueStringPointer(),
			EmailPath:      data.EmailPath.ValueStringPointer(),
			NamePath:       data.NamePath.ValueStringPointer(),
			Scopes:         data.Scopes.ValueStringPointer(),
			Variant:        data.Variant.ValueStringPointer(),
		},
	}

	_, err := r.client.UpdateIdP(ctx, state.ID.ValueInt64(), idp)
	if err != nil {
		resp.Diagnostics.AddError("Error updating IdP", err.Error())
		return
	}

	data.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *idpResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data idpResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteOIDCIdP(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The IdP is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting IdP", err.Error())
		return
	}
}

func (r *idpResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid IdP ID",
			fmt.Sprintf("Error parsing IDP ID: %s", err),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
