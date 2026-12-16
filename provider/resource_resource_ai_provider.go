package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &resourceAiProviderResource{}
var _ resource.ResourceWithImportState = &resourceAiProviderResource{}

func NewResourceAiProviderResource() resource.Resource {
	return &resourceAiProviderResource{}
}

type resourceAiProviderResource struct {
	client *client.Client
}

type resourceAiProviderResourceModel struct {
	ID              types.String `tfsdk:"id"`
	ResourceID      types.Int64  `tfsdk:"resource_id"`
	ProviderID      types.Int64  `tfsdk:"provider_id"`
	AccessMode      types.String `tfsdk:"access_mode"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	ProviderName    types.String `tfsdk:"provider_name"`
	ProviderType    types.String `tfsdk:"provider_type"`
	ProviderNiceID  types.String `tfsdk:"provider_nice_id"`
	ProviderEnabled types.Bool   `tfsdk:"provider_enabled"`
}

func (r *resourceAiProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_ai_provider"
}

func (r *resourceAiProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an AI provider attachment on a `pangolin_resource`. The attachment declares how the resource consumes the attached provider's AI model catalog: `access_mode` selects between the provider's own model lists (`inherit`) and the models chosen on this resource (`select`). The parent resource must use `mode = \"inference\"`; the server answers 400 \"AI providers can only be attached to inference-mode resources\" for any other parent, and rejects attachments to providers outside the resource's organization or that are themselves disabled. Writes go through the set endpoint, which replaces the resource's whole attachment list, so the provider resends every sibling attachment untouched on each create and update. Because concurrent creates of attachments that share a resource race through this whole-list-replace endpoint and the last writer wins (silently dropping one), create attachments that share a resource serially, for example with `depends_on`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The composite identifier of the attachment, formatted as `<resource_id>/<provider_id>`. Attachments have no server-side id; the pair is the identity of the attachment and the import identifier.",
			},
			"resource_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The id of the resource the AI provider is attached to. The resource must use `mode = \"inference\"`; changing the pair replaces the attachment.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"provider_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The id of the AI provider to attach. The provider must exist in the resource's organization and be enabled; changing the pair replaces the attachment.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"access_mode": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("inherit"),
				MarkdownDescription: "How the resource consumes the provider's AI models: `inherit` uses the provider's own allow/block model lists; `select` serves the models chosen on this resource (configured through the resource's AI model API, outside this resource). Defaults to `inherit`.",
				Validators: []validator.String{
					stringvalidator.OneOf("inherit", "select"),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the attachment is enabled. Distinct from the provider's own enabled flag, echoed by `provider_enabled`.",
			},
			"provider_name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The name of the attached AI provider, echoed from the attachment list.",
			},
			"provider_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The type of the attached AI provider (for example `openai` or `anthropic`), echoed from the attachment list.",
			},
			"provider_nice_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The nice_id of the attached AI provider, echoed from the attachment list.",
			},
			"provider_enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the attached AI provider itself is enabled, echoed from the attachment list; distinct from this attachment's own `enabled` flag.",
			},
		},
	}
}

func (r *resourceAiProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// plannedResourceAiProviderAttachment builds this provider's entry of the set
// endpoint body from the plan. Both mutable attributes carry schema defaults,
// so their planned values are always known; a nil pointer would still be
// harmless because the server defaults match the schema defaults.
func plannedResourceAiProviderAttachment(data resourceAiProviderResourceModel) client.ResourceAiProviderAttachment {
	return client.ResourceAiProviderAttachment{
		ProviderID: int(data.ProviderID.ValueInt64()),
		AccessMode: data.AccessMode.ValueStringPointer(),
		Enabled:    data.Enabled.ValueBoolPointer(),
	}
}

// spliceResourceAiProviderAttachment builds the full attachment list for the
// set endpoint from the currently listed attachments: every sibling is
// resent exactly as listed and this provider's entry is replaced (or appended
// when the provider is not yet attached), because the set endpoint replaces
// the resource's whole attachment list. The server's duplicate handling keeps
// the last entry per provider, so dropping the listed entry here is what
// makes the planned entry the winner.
func spliceResourceAiProviderAttachment(items []client.ResourceAiProvider, providerID int64, planned client.ResourceAiProviderAttachment) []client.ResourceAiProviderAttachment {
	attachments := make([]client.ResourceAiProviderAttachment, 0, len(items)+1)
	for _, item := range items {
		if int64(item.ProviderID) == providerID {
			continue
		}
		accessMode := item.AccessMode
		enabled := item.Enabled
		attachments = append(attachments, client.ResourceAiProviderAttachment{
			ProviderID: item.ProviderID,
			AccessMode: &accessMode,
			Enabled:    &enabled,
		})
	}
	attachments = append(attachments, planned)
	return attachments
}

// findResourceAiProvider returns the attachment for providerID from a listed
// attachment list, or nil when the provider is not attached.
func findResourceAiProvider(items []client.ResourceAiProvider, providerID int64) *client.ResourceAiProvider {
	for i := range items {
		if int64(items[i].ProviderID) == providerID {
			return &items[i]
		}
	}
	return nil
}

// settleResourceAiProvider re-lists the parent resource's attachments after a
// write and seeds the model's id, mutable attributes, and the four provider
// echoes from the settled list item. The set endpoint answers with empty
// data, so the list is the only read-back path.
func (r *resourceAiProviderResource) settleResourceAiProvider(ctx context.Context, data *resourceAiProviderResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	items, err := r.client.ListResourceAiProviders(ctx, data.ResourceID.ValueInt64())
	if err != nil {
		diags.AddError("Error settling AI provider attachment", err.Error())
		return diags
	}

	item := findResourceAiProvider(items, data.ProviderID.ValueInt64())
	if item == nil {
		diags.AddError(
			"Error settling AI provider attachment",
			fmt.Sprintf(
				"AI provider attachment %d/%d was written but is missing from the resource's attachment list.",
				data.ResourceID.ValueInt64(),
				data.ProviderID.ValueInt64(),
			),
		)
		return diags
	}

	data.ID = types.StringValue(fmt.Sprintf("%d/%d", data.ResourceID.ValueInt64(), data.ProviderID.ValueInt64()))
	data.AccessMode = types.StringValue(item.AccessMode)
	data.Enabled = types.BoolValue(item.Enabled)
	data.ProviderName = types.StringValue(item.Name)
	data.ProviderType = types.StringValue(item.Type)
	data.ProviderNiceID = types.StringValue(item.NiceID)
	data.ProviderEnabled = types.BoolValue(item.ProviderEnabled)

	return diags
}

func (r *resourceAiProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data resourceAiProviderResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	items, err := r.client.ListResourceAiProviders(ctx, data.ResourceID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error creating AI provider attachment", err.Error())
		return
	}

	err = r.client.SetResourceAiProviders(ctx, data.ResourceID.ValueInt64(),
		spliceResourceAiProviderAttachment(items, data.ProviderID.ValueInt64(), plannedResourceAiProviderAttachment(data)))
	if err != nil {
		resp.Diagnostics.AddError("Error creating AI provider attachment", err.Error())
		return
	}

	resp.Diagnostics.Append(r.settleResourceAiProvider(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourceAiProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data resourceAiProviderResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	items, err := r.client.ListResourceAiProviders(ctx, data.ResourceID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The parent resource is gone, so the attachment went with it.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"AI provider attachment %d/%d was deleted out-of-band, removing it from state",
					data.ResourceID.ValueInt64(),
					data.ProviderID.ValueInt64(),
				),
				map[string]any{
					"resource_id": data.ResourceID.ValueInt64(),
					"provider_id": data.ProviderID.ValueInt64(),
				},
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading AI provider attachment", err.Error())
		return
	}

	item := findResourceAiProvider(items, data.ProviderID.ValueInt64())
	if item == nil {
		// The attachment was detached out-of-band, so drop it from state
		// and let the next plan recreate it.
		tflog.Warn(
			ctx,
			fmt.Sprintf(
				"AI provider attachment %d/%d was detached out-of-band, removing it from state",
				data.ResourceID.ValueInt64(),
				data.ProviderID.ValueInt64(),
			),
			map[string]any{
				"resource_id": data.ResourceID.ValueInt64(),
				"provider_id": data.ProviderID.ValueInt64(),
			},
		)
		resp.State.RemoveResource(ctx)
		return
	}

	// The pair attributes and the composite id are already in state (import
	// seeds the pair; create and update write the pair and id); Read keeps
	// them and seeds everything else from the settled list item.
	data.ID = types.StringValue(fmt.Sprintf("%d/%d", data.ResourceID.ValueInt64(), data.ProviderID.ValueInt64()))
	data.AccessMode = types.StringValue(item.AccessMode)
	data.Enabled = types.BoolValue(item.Enabled)
	data.ProviderName = types.StringValue(item.Name)
	data.ProviderType = types.StringValue(item.Type)
	data.ProviderNiceID = types.StringValue(item.NiceID)
	data.ProviderEnabled = types.BoolValue(item.ProviderEnabled)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourceAiProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resourceAiProviderResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The set endpoint replaces the whole attachment list, so the update is
	// a read-modify-write: resend every sibling attachment exactly as listed
	// and replace this provider's entry with the planned access_mode and
	// enabled values. The pair is RequiresReplace, so the planned pair equals
	// the prior state's and the composite id stays stable.
	items, err := r.client.ListResourceAiProviders(ctx, plan.ResourceID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error updating AI provider attachment", err.Error())
		return
	}

	err = r.client.SetResourceAiProviders(ctx, plan.ResourceID.ValueInt64(),
		spliceResourceAiProviderAttachment(items, plan.ProviderID.ValueInt64(), plannedResourceAiProviderAttachment(plan)))
	if err != nil {
		resp.Diagnostics.AddError("Error updating AI provider attachment", err.Error())
		return
	}

	resp.Diagnostics.Append(r.settleResourceAiProvider(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceAiProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data resourceAiProviderResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.RemoveResourceAiProvider(ctx, data.ResourceID.ValueInt64(), int(data.ProviderID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The attachment is already gone — either detached out-of-band
			// or taken with its parent resource — which is the desired end
			// state. The 404 is ambiguous between the two, so both are
			// tolerated. Removing the last attachment is legal: the remove
			// handler passes requireAtLeastOne: false.
			return
		}
		resp.Diagnostics.AddError("Error deleting AI provider attachment", err.Error())
		return
	}
}

func (r *resourceAiProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: resource_id/provider_id. The attachment has no
	// server-side id, so the pair is the import identifier, matching the
	// composite id attribute and
	// examples/resources/pangolin_resource_ai_provider/import-by-string-id.tf.
	idParts := strings.Split(req.ID, "/")

	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: resource_id/provider_id. Got: %q", req.ID),
		)
		return
	}

	// The digits-only parse follows the rule import precedent
	// (parseRuleImportPart in resource_rule.go), reusing its helper so the
	// user-facing wording and the sanctioned //nolint for it stay in one
	// place.
	resourceID, err := parseRuleImportPart(idParts[0], "resource_id")
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			err.Error(),
		)
		return
	}

	providerID, err := parseRuleImportPart(idParts[1], "provider_id")
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), resourceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("provider_id"), providerID)...)
}
