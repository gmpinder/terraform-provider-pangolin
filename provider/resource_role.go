package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &roleResource{}
var _ resource.ResourceWithImportState = &roleResource{}

func NewRoleResource() resource.Resource {
	return &roleResource{}
}

type roleResource struct {
	client *client.Client
}

type roleResourceModel struct {
	ID          types.Int64  `tfsdk:"id"`
	OrgID       types.String `tfsdk:"org_id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

func (r *roleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func (r *roleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin organization role: an access group the platform identity checks name against when it decides who may reach a resource. A user reaching a resource holds one of the roles listed on it: roles are the access unit the platform evaluates against a session. A role belongs to one organization; its id grants access only to resources in that organization. Roles grant access to resources and site resources, budgets can be scoped to a role, and the organization admin role (id 1) is attached to every resource automatically — it must never be listed on one, which the provider enforces at plan time. Role ids are integers assigned by the server and unique within the organization.\n\nCreating a role registers it in the organization with a name and description; the server assigns the role id. Updates change the name and description in place, and the update body carries only those two fields; the organization forces replacement because Pangolin has no endpoint to move a role between organizations.\n\nReads re-fetch the role name and description; the id never changes after create, and a role that disappears out of band leaves state with a warning.\n\nDeleting a role is more than a removal: Pangolin reassigns the members of the deleted role to a replacement role, and the provider resolves one per organization — preferring the Member role, then Guest, then the lowest role that is neither Owner nor Admin — and fails loudly when no candidate exists rather than deleting without a reassignment plan. The reassignment happens as part of the delete, so no member is orphaned.\n\nSee [Users and Roles](https://docs.pangolin.net/manage/access-control/create-user) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the role.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The ID of the organization this role belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the role.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The description of the role.",
			},
		},
	}
}

func (r *roleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *roleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data roleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	role := &client.Role{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
	}

	created, err := r.client.CreateRole(ctx, data.OrgID.ValueString(), role)
	if err != nil {
		resp.Diagnostics.AddError("Error creating role", err.Error())
		return
	}

	data.ID = types.Int64Value(int64(created.ID))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *roleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data roleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	role, err := r.client.GetRole(ctx, data.OrgID.ValueString(), int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The role was deleted out-of-band, so drop it from state and let
			// the next plan recreate it.
			ids := map[string]any{
				"role_id": data.ID.ValueInt64(),
				"org_id":  data.OrgID.ValueString(),
			}
			// Log the removal at warn level so users see why the role vanished.
			// The ids are also interpolated into the message, since some log
			// sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"Role %d of org %s was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
					data.OrgID.ValueString(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading role", err.Error())
		return
	}

	data.Name = types.StringValue(role.Name)
	data.Description = types.StringValue(role.Description)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *roleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state roleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	role := &client.Role{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
	}

	_, err := r.client.UpdateRole(ctx, data.OrgID.ValueString(), int(state.ID.ValueInt64()), role)
	if err != nil {
		resp.Diagnostics.AddError("Error updating role", err.Error())
		return
	}

	data.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *roleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data roleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteRole(ctx, data.OrgID.ValueString(), int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The role is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting role", err.Error())
		return
	}
}

func (r *roleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: org_id/role_id
	idParts := strings.Split(req.ID, "/")

	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: org_id/role_id. Got: %q", req.ID),
		)
		return
	}

	roleID, err := strconv.ParseInt(idParts[1], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected role_id to be an integer. Got: %q", idParts[1]),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("org_id"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), roleID)...)
}
