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
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &aiModelResource{}
var _ resource.ResourceWithImportState = &aiModelResource{}

func NewAiModelResource() resource.Resource {
	return &aiModelResource{}
}

type aiModelResource struct {
	client *client.Client
}

type aiModelResourceModel struct {
	ID         types.Int64  `tfsdk:"id"`
	ProviderID types.Int64  `tfsdk:"provider_id"`
	ModelKey   types.String `tfsdk:"model_key"`
	Name       types.String `tfsdk:"name"`
	ListType   types.String `tfsdk:"list_type"`
	Enabled    types.Bool   `tfsdk:"enabled"`
	CreatedAt  types.Int64  `tfsdk:"created_at"`
	UpdatedAt  types.Int64  `tfsdk:"updated_at"`
}

func (r *aiModelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_model"
}

func (r *aiModelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin AI model entry: one row of a provider model catalog — a model key the upstream understands, for example an OpenAI model name, a display name, and the list the model sits on, allow or block. The entry carries no credentials: the upstream connection belongs to the provider. The list type decides whether the entry permits or denies the model for the resources that select it.\n\nResource model selections draw from these catalogs: a selection names the catalog entry by id, so the entry must exist before resources can select it, and each selection must match the list type of its catalog entry. Entries are unique per provider and model key; the same key may exist under different providers.\n\nCreating a model registers it under the provider in a single call. The server enforces uniqueness of the provider and model-key pair — a duplicate key on the same provider is rejected — and defaults the list type to allow when unset. Updates change the entry in place, including the model key itself, though a key change re-runs the uniqueness check. Only the provider forces replacement, because models are created under a provider and the platform enforces the pair uniqueness. The enabled flag turns an entry on or off without deleting it.\n\nReads re-fetch the entry and its timestamps, which are epoch milliseconds; reads keep known values against the server row, and a model that disappears out of band leaves state with a warning. Deleting the model removes it from the catalog and immediately drops every selection that referenced it; separately, a resource loses its selections when the owning attachment leaves select mode.\n\nSee [Model Routing](https://docs.pangolin.net/manage/ai/providers/model-routing) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the AI model.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"provider_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The ID of the AI provider this model belongs to. Changing the provider replaces the model.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"model_key": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The model identifier the upstream provider understands, for example `gpt-4o`.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The display name of the model. Must not be empty.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"list_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the model is on the allow list or the block list of its provider. The server defaults it to allow when unset.",
				Validators: []validator.String{
					stringvalidator.OneOf("allow", "block"),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the model entry is enabled. Defaults to true.",
			},
			"created_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Creation time of the AI model, in epoch milliseconds.",
			},
			"updated_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Last update time of the AI model, in epoch milliseconds.",
			},
		},
	}
}

func (r *aiModelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// applyAiModel copies the API row into the model. It only overwrites a field
// when the API actually answers one, so a null config value the server
// resolved keeps the model's current value instead of churning it.
//
// An Optional+Computed attribute with a null config is UNKNOWN in the plan,
// and leaving an unknown value in state fails the apply-consistency check. So
// every attribute the API did not answer is explicitly settled: a known value
// already in the model is kept (overwriting a value the plan committed to with
// null is an inconsistent apply), and a still-unknown value is resolved to
// null, the same value a later Read records for an absent attribute, so
// imported state matches applied state.
func (d *aiModelResourceModel) applyAiModel(model *client.AiModel) {
	d.ID = types.Int64Value(int64(model.ID))
	if model.ProviderID != 0 {
		d.ProviderID = types.Int64Value(int64(model.ProviderID))
	} else if d.ProviderID.IsUnknown() {
		d.ProviderID = types.Int64Null()
	}
	d.ModelKey = types.StringValue(model.ModelKey)
	d.Name = types.StringValue(model.Name)
	if model.ListType != "" {
		d.ListType = types.StringValue(model.ListType)
	} else if d.ListType.IsUnknown() {
		d.ListType = types.StringNull()
	}
	if model.Enabled != nil {
		d.Enabled = types.BoolPointerValue(model.Enabled)
	} else if d.Enabled.IsUnknown() {
		d.Enabled = types.BoolNull()
	}
	d.CreatedAt = types.Int64Value(model.CreatedAt)
	d.UpdatedAt = types.Int64Value(model.UpdatedAt)
}

func (r *aiModelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data aiModelResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := &client.AiModelCreate{
		ModelKey: data.ModelKey.ValueString(),
		Name:     data.Name.ValueString(),
		ListType: data.ListType.ValueString(),
		Enabled:  data.Enabled.ValueBoolPointer(),
	}

	created, err := r.client.CreateAiModel(ctx, int(data.ProviderID.ValueInt64()), body)
	if err != nil {
		resp.Diagnostics.AddError("Error creating AI model", err.Error())
		return
	}

	data.applyAiModel(created)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiModelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data aiModelResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	model, err := r.client.GetAiModel(ctx, int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The AI model was deleted out-of-band, so drop it from state
			// and let the next plan recreate it.
			ids := map[string]any{
				"ai_model_id": data.ID.ValueInt64(),
			}
			// Log the removal at warn level so users see why the AI model
			// vanished. The id is also interpolated into the message, since
			// some log sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"AI model %d was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading AI model", err.Error())
		return
	}

	data.applyAiModel(model)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiModelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state aiModelResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Send only the fields that actually changed; the update body omits nil
	// pointers and empty values, leaving the rest untouched server-side.
	// Optional+Computed attributes are UNKNOWN in the plan when the config
	// leaves them out, so require a known plan value too: an unknown value
	// decodes to the empty string, which would wrongly overwrite the stored
	// listType instead of leaving the server default in place.
	body := &client.AiModelUpdate{}

	if !data.ModelKey.IsUnknown() && !data.ModelKey.Equal(state.ModelKey) && !data.ModelKey.IsNull() {
		body.ModelKey = data.ModelKey.ValueStringPointer()
	}
	if !data.Name.IsUnknown() && !data.Name.Equal(state.Name) {
		body.Name = data.Name.ValueStringPointer()
	}
	if !data.ListType.IsUnknown() && !data.ListType.Equal(state.ListType) && !data.ListType.IsNull() {
		body.ListType = data.ListType.ValueStringPointer()
	}
	if !data.Enabled.IsUnknown() && !data.Enabled.Equal(state.Enabled) {
		body.Enabled = data.Enabled.ValueBoolPointer()
	}

	updated, err := r.client.UpdateAiModel(ctx, int(state.ID.ValueInt64()), body)
	if err != nil {
		resp.Diagnostics.AddError("Error updating AI model", err.Error())
		return
	}

	data.applyAiModel(updated)
	data.ID = state.ID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiModelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data aiModelResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteAiModel(ctx, int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The AI model is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting AI model", err.Error())
		return
	}
}

func (r *aiModelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import identifier is the numeric AI model id; Read fills the
	// remaining attributes from the API. The id attribute is Int64, so the
	// import string is parsed and set as a number rather than passed through.
	aiModelID, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected id to be an integer. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(aiModelID))...)
}
