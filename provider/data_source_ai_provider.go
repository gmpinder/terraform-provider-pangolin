package provider

import (
	"context"
	"fmt"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &aiProviderDataSource{}

func NewAiProviderDataSource() datasource.DataSource {
	return &aiProviderDataSource{}
}

type aiProviderDataSource struct {
	client *client.Client
}

type aiProviderDataSourceModel struct {
	ID                   types.Int64  `tfsdk:"id"`
	OrgID                types.String `tfsdk:"org_id"`
	Name                 types.String `tfsdk:"name"`
	NiceID               types.String `tfsdk:"nice_id"`
	Type                 types.String `tfsdk:"type"`
	UpstreamURL          types.String `tfsdk:"upstream_url"`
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

func (d *aiProviderDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_provider"
}

func (d *aiProviderDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetches an organization AI provider by its organization-scoped human-readable ID.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the AI provider.",
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The ID of the organization.",
			},
			"nice_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The human-readable ID of the AI provider, unique within the organization.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The name of the AI provider.",
			},
			"type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The type of the AI provider.",
			},
			"upstream_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The upstream URL of the AI provider.",
			},
			"auth_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "How the relay authenticates to the upstream provider.",
			},
			"routing_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "How requests are routed (url or target).",
			},
			"capabilities": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "The API capabilities the provider exposes.",
			},
			"headers": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Extra HTTP headers the relay forwards to the upstream provider. Values are returned in plaintext on read, so they are marked sensitive.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The header name.",
						},
						"value": schema.StringAttribute{
							Computed:            true,
							Sensitive:           true,
							MarkdownDescription: "The header value.",
						},
					},
				},
			},
			"skip_tls_verification": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the relay skips TLS verification of the upstream provider.",
			},
			"enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the AI provider is enabled.",
			},
			"api_key_last_chars": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The last characters of the stored API key, for display. The key itself is deliberately not exposed: the lookup echoes the plaintext upstream key, which must not land in state.",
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

func (d *aiProviderDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *aiProviderDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data aiProviderDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A singular data source must fail loudly on a miss, so both shapes of
	// "no such provider" report the same diagnostic: the 404 the endpoint can
	// answer, and the successful envelope whose provider object is empty for a
	// nice_id the organization does not own (providerId is the API's own key,
	// so 0 means the reply carried no provider at all).
	notFound := func() {
		resp.Diagnostics.AddError(
			"AI provider not found",
			fmt.Sprintf("Could not find AI provider with nice_id %q in organization %q", data.NiceID.ValueString(), data.OrgID.ValueString()),
		)
	}

	provider, err := d.client.GetAiProviderByNiceID(ctx, data.OrgID.ValueString(), data.NiceID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			notFound()
			return
		}
		resp.Diagnostics.AddError("Error reading AI provider", err.Error())
		return
	}
	if provider.ID == 0 {
		notFound()
		return
	}

	data.ID = types.Int64Value(int64(provider.ID))
	data.Name = types.StringValue(provider.Name)
	data.NiceID = types.StringValue(provider.NiceID)
	data.Type = types.StringValue(provider.Type)
	data.UpstreamURL = types.StringPointerValue(provider.UpstreamURL)
	data.AuthType = types.StringValue(provider.AuthType)
	data.RoutingMode = types.StringValue(provider.RoutingMode)

	capabilities, diags := aiProviderCapabilitiesList(ctx, provider.Capabilities)
	resp.Diagnostics.Append(diags...)
	data.Capabilities = capabilities

	headers, diags := aiProviderHeadersList(ctx, provider.Headers)
	resp.Diagnostics.Append(diags...)
	data.Headers = headers

	data.SkipTlsVerification = types.BoolPointerValue(provider.SkipTlsVerification)
	data.Enabled = types.BoolPointerValue(provider.Enabled)
	data.ApiKeyLastChars = types.StringValue(provider.ApiKeyLastChars)
	data.EffectiveUpstreamURL = types.StringPointerValue(provider.EffectiveUpstreamUrl)
	data.CreatedAt = types.Int64Value(provider.CreatedAt)
	data.UpdatedAt = types.Int64Value(provider.UpdatedAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
