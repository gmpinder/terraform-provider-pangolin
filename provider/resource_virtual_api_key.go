package provider

import (
	"context"
	"fmt"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &virtualApiKeyResource{}
var _ resource.ResourceWithImportState = &virtualApiKeyResource{}
var _ resource.ResourceWithValidateConfig = &virtualApiKeyResource{}

func NewVirtualApiKeyResource() resource.Resource {
	return &virtualApiKeyResource{}
}

type virtualApiKeyResource struct {
	client *client.Client
}

// virtualApiKeyResourceModel is one manual virtual API key. ValidForSeconds,
// SendEmail and SendToAttributedUser are request-only: the key object the API
// reads back carries none of them, so they round-trip through state untouched.
// ValidForSeconds in particular survives because the API reports the resolved
// expiry as the computed ExpiresAt instead.
type virtualApiKeyResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	OrgID                types.String `tfsdk:"org_id"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	UserID               types.String `tfsdk:"user_id"`
	AllResources         types.Bool   `tfsdk:"all_resources"`
	ResourceIDs          types.List   `tfsdk:"resource_ids"`
	ValidForSeconds      types.Int64  `tfsdk:"valid_for_seconds"`
	SendEmail            types.Bool   `tfsdk:"send_email"`
	SendToAttributedUser types.Bool   `tfsdk:"send_to_attributed_user"`
	Emails               types.List   `tfsdk:"emails"`
	Secret               types.String `tfsdk:"secret"`
	ExpiresAt            types.Int64  `tfsdk:"expires_at"`
	CreatedAt            types.Int64  `tfsdk:"created_at"`
}

// virtualApiKeyIntPtr renders an optional integer body field as the pointer a
// create body wants, reporting nil for a null or still-unknown value so the
// key is omitted and the server default applies. ValueInt64Pointer cannot be
// used here: it answers a pointer for values that must stay absent.
func virtualApiKeyIntPtr(value types.Int64) *int {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	id := int(value.ValueInt64())
	return &id
}

// virtualApiKeyBoolPtr renders a bool body field as a pointer, reporting nil
// for a null or unknown value so the server default applies. ValueBoolPointer
// cannot be used here: it answers a pointer to false for an unknown value,
// which would overwrite the server default.
func virtualApiKeyBoolPtr(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	flag := value.ValueBool()
	return &flag
}

// virtualApiKeyNullableString diffs a nullable string attribute against the
// stored row and renders the update value: nil omits the key and leaves the
// column alone, an explicit null clears it, and a value replaces it. A plan
// value that is still unknown cannot be sent, so the column is left unchanged
// for the next plan to settle.
func virtualApiKeyNullableString(plan, state types.String) *client.Nullable[string] {
	if plan.IsUnknown() || plan.Equal(state) {
		return nil
	}
	if plan.IsNull() {
		return &client.Nullable[string]{Null: true}
	}
	return &client.Nullable[string]{Value: plan.ValueString()}
}

// virtualApiKeyNullableInt is virtualApiKeyNullableString for the expiry
// column: removing valid_for_seconds from the config sends null and clears the
// expiry, turning the key back into a never-expires one.
func virtualApiKeyNullableInt(plan, state types.Int64) *client.Nullable[int] {
	if plan.IsUnknown() || plan.Equal(state) {
		return nil
	}
	if plan.IsNull() {
		return &client.Nullable[int]{Null: true}
	}
	return &client.Nullable[int]{Value: int(plan.ValueInt64())}
}

// virtualApiKeyIntList extracts a terraform list of ints into a Go slice,
// reporting nil for a null or unknown list so callers can omit the field.
func virtualApiKeyIntList(ctx context.Context, list types.List) ([]int, diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	elems := make([]int, 0, len(list.Elements()))
	diags := list.ElementsAs(ctx, &elems, false)
	return elems, diags
}

// virtualApiKeyStringList extracts a terraform list of strings into a Go
// slice, reporting nil for a null or unknown list so callers can omit the
// field.
func virtualApiKeyStringList(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	elems := make([]string, 0, len(list.Elements()))
	diags := list.ElementsAs(ctx, &elems, false)
	return elems, diags
}

func (r *virtualApiKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virtual_api_key"
}

func (r *virtualApiKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin virtual API key: a scoped bearer key that lets external consumers call the organization public inference resources through the AI gateway without a root credential. A key is scoped either org-wide or to a list of public inference resources, optionally attributed to a user, optionally expired, and optionally emailed to its recipients.\n\nCreating a key sends the scope, lifetime, and delivery settings; the server assigns the string id, generates the plaintext secret, and returns it at create and on single reads only — update and list responses omit it, so the stored value is kept across updates. The lifetime is optional: a key without it never expires, and removing it later clears the expiry. Email delivery is one-shot: the addresses are recipients for that request, not stored state, and the server never returns them.\n\nThe two scope shapes are mutually exclusive: while all_resources is true the server ignores and clears any resource list, and a manual key left without a usable scope is rejected. Updates change the key in place; only the organization forces replacement, because Pangolin has no endpoint to move a key between organizations.\n\nReads refill the secret from single reads and keep the recorded scope known against empty answers, with one exception: an org-wide key settles a non-empty recorded list to empty, so a scope emptied out of band is invisible until the configuration changes. Import passes the string id through unchanged, and the key keeps its scope across imports.\n\nDeleting the key revokes it. The scoped resource ids must name inference-mode resources in the same organization.\n\nSee [Virtual API Keys](https://docs.pangolin.net/manage/ai/virtual-api-keys) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The ID of the virtual API key, assigned by the server.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The ID of the organization this virtual API key belongs to. There is no endpoint to move a key between organizations, so changing it replaces the key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the virtual API key. Must not be empty.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The description of the virtual API key. Removing it clears the stored description.",
			},
			"user_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The ID of the user the key is attributed to. Removing it clears the attribution.",
			},
			"all_resources": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the key may be used against every resource in the organization. Defaults to false when unset.",
			},
			"resource_ids": schema.ListAttribute{
				ElementType:         types.Int64Type,
				Optional:            true,
				MarkdownDescription: "The IDs of the resources the key is scoped to. Mutually exclusive with `all_resources`; a manual key must keep a usable scope, so clearing both in one apply is rejected.",
			},
			"valid_for_seconds": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Lifetime of the key in seconds from creation. Omitting it creates a key that never expires; removing it clears the expiry. Must be greater than zero.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"send_email": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Asks the server to email the secret to `emails`. The server defaults it to false when unset, which sends no mail.",
			},
			"send_to_attributed_user": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Asks the server to email the secret to the attributed user. The server defaults it to false when unset, which sends no mail.",
			},
			"emails": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "The addresses the secret is emailed to when `send_email` is set. Accepts at most 20 addresses; the server never returns them, so they are not stored state.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(20),
				},
			},
			"secret": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "The plaintext secret of the virtual API key, handed out at create and by reads. Update responses omit it, so the value in state is kept across updates.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"expires_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Expiry time of the virtual API key, in epoch milliseconds. Null when the key never expires.",
			},
			"created_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Creation time of the virtual API key, in epoch milliseconds.",
			},
		},
	}
}

func (r *virtualApiKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// applyVirtualApiKey copies the API key object into the model. The secret is
// present only when the API answered one (create and single GET include it,
// update omits it), so a known value already in the model is kept and only a
// still-unknown one resolves to null, the same value a later Read records for
// an absent attribute.
//
// An Optional+Computed attribute with a null config is UNKNOWN in the plan,
// and leaving an unknown value in state fails the apply-consistency check, so
// every attribute the API did not answer is explicitly settled the same way.
// valid_for_seconds, send_email and send_to_attributed_user are request-only
// and are deliberately left at their current values. The empty assignments
// array an unscoped key answers gets the strict form of the rule: a known
// resource_ids, empty or null, is never churned, so a scope cleared by config
// stays cleared across refreshes.
func (d *virtualApiKeyResourceModel) applyVirtualApiKey(ctx context.Context, key *client.VirtualApiKey, diags *diag.Diagnostics) {
	if key.ID != "" {
		d.ID = types.StringValue(key.ID)
	} else if d.ID.IsUnknown() {
		d.ID = types.StringNull()
	}
	if key.OrgID != "" {
		d.OrgID = types.StringValue(key.OrgID)
	} else if d.OrgID.IsUnknown() {
		d.OrgID = types.StringNull()
	}
	d.Name = types.StringValue(key.Name)
	d.Description = types.StringPointerValue(key.Description)
	d.UserID = types.StringPointerValue(key.UserID)
	d.AllResources = types.BoolValue(key.AllResources)
	// The API answers the empty assignments array for an unscoped key. A value
	// the model already holds is kept: resource_ids is Optional and NOT
	// computed, so the empty list a config asks for must keep its emptiness
	// through a Read, or the next plan flips that [] against the null the
	// refresh recorded and never settles. Only a still-unknown value resolves,
	// to null, the value a config that leaves the attribute out plans.
	// The one known value that is never kept is a NON-EMPTY list on a key the
	// response reports as all-scope: while allResources is on the server
	// ignores the bindings (updateVirtualApiKey.ts:135-137), so such a list
	// claims scope the key does not have and is settled to the empty
	// assignments the response actually carries instead. An all-scope key whose
	// model holds a null or empty list keeps it: those claim no bindings, and
	// the documented scope-drop flow configures all_resources = true together
	// with resource_ids = [], whose planned empty list must survive verbatim.
	if len(key.ResourceIDs) > 0 {
		resourceIDs, ds := types.ListValueFrom(ctx, types.Int64Type, key.ResourceIDs)
		diags.Append(ds...)
		d.ResourceIDs = resourceIDs
	} else if key.AllResources && !d.ResourceIDs.IsUnknown() && !d.ResourceIDs.IsNull() && len(d.ResourceIDs.Elements()) > 0 {
		emptyResourceIDs, ds := types.ListValueFrom(ctx, types.Int64Type, []int{})
		diags.Append(ds...)
		d.ResourceIDs = emptyResourceIDs
	} else if d.ResourceIDs.IsUnknown() {
		d.ResourceIDs = types.ListNull(types.Int64Type)
	}
	if key.Secret != "" {
		d.Secret = types.StringValue(key.Secret)
	} else if d.Secret.IsUnknown() {
		d.Secret = types.StringNull()
	}
	d.ExpiresAt = types.Int64PointerValue(key.ExpiresAt)
	d.CreatedAt = types.Int64Value(key.CreatedAt)
}

func (r *virtualApiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data virtualApiKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceIDs, diags := virtualApiKeyIntList(ctx, data.ResourceIDs)
	resp.Diagnostics.Append(diags...)
	emails, diags := virtualApiKeyStringList(ctx, data.Emails)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The create body omits nil pointers and empty slices, so an unset
	// description, attribution, scope, or expiry is left to the server,
	// which defaults allResources to false and emails to [].
	body := &client.VirtualApiKeyCreate{
		Name:                 data.Name.ValueString(),
		Description:          data.Description.ValueStringPointer(),
		UserID:               data.UserID.ValueStringPointer(),
		AllResources:         virtualApiKeyBoolPtr(data.AllResources),
		ResourceIDs:          resourceIDs,
		ValidForSeconds:      virtualApiKeyIntPtr(data.ValidForSeconds),
		SendEmail:            virtualApiKeyBoolPtr(data.SendEmail),
		SendToAttributedUser: virtualApiKeyBoolPtr(data.SendToAttributedUser),
		Emails:               emails,
	}

	created, err := r.client.CreateVirtualApiKey(ctx, data.OrgID.ValueString(), body)
	if err != nil {
		resp.Diagnostics.AddError("Error creating virtual API key", err.Error())
		return
	}

	// The create response carries the plaintext secret, the only place it is
	// ever handed out, and the mapper records it.
	data.applyVirtualApiKey(ctx, created, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *virtualApiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data virtualApiKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key, err := r.client.GetVirtualApiKey(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			// The virtual API key was deleted out-of-band, so drop it from
			// state and let the next plan recreate it.
			ids := map[string]any{
				"virtual_api_key_id": data.ID.ValueString(),
			}
			// Log the removal at warn level so users see why the virtual API
			// key vanished. The id is also interpolated into the message,
			// since some log sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"Virtual API key %s was deleted out-of-band, removing it from state",
					data.ID.ValueString(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading virtual API key", err.Error())
		return
	}

	// The single GET includes the decrypted secret, so a plain Read refills
	// it and import recovers every attribute except the secret the create
	// response handed out.
	data.applyVirtualApiKey(ctx, key, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *virtualApiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state virtualApiKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Backstop for the one edge ValidateConfig cannot see: all_resources
	// omitted from the config but known true in the plan, because
	// Optional+Computed carries the prior state value forward. A config
	// setting a non-empty resource_ids then passes validation, yet the server
	// still ignores the bindings while all-scope is on
	// (updateVirtualApiKey.ts:135-137) and forces them to [], which the mapper
	// settle branch would have to rewrite away from the planned non-empty
	// list, surfacing only as an opaque "Provider produced inconsistent result
	// after apply". Say what actually conflicts before sending anything.
	if !data.AllResources.IsUnknown() && data.AllResources.ValueBool() &&
		!data.ResourceIDs.IsUnknown() && !data.ResourceIDs.IsNull() && len(data.ResourceIDs.Elements()) > 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("resource_ids"),
			"Invalid Virtual API Key Scope",
			"all_resources = true and a non-empty resource_ids are mutually exclusive: the stored key is all-scope, so the server ignores the listed bindings and would force them back to empty. Set all_resources = false, or drop resource_ids (or set it empty) in the same config, and apply again.",
		)
		return
	}

	// Send only the fields that actually changed; the update body omits nil
	// pointers, leaving the rest untouched server-side. Optional+Computed
	// attributes are UNKNOWN in the plan when the config leaves them out, so
	// require a known plan value too: an unknown value decodes to false,
	// which would overwrite the stored value.
	body := &client.VirtualApiKeyUpdate{}

	if !data.Name.IsUnknown() && !data.Name.Equal(state.Name) {
		body.Name = data.Name.ValueStringPointer()
	}
	// description, userId and validForSeconds are nullable on the update
	// body, so removing one from the config sends an explicit null that
	// clears the column instead of silently keeping the old value.
	body.Description = virtualApiKeyNullableString(data.Description, state.Description)
	body.UserID = virtualApiKeyNullableString(data.UserID, state.UserID)
	body.ValidForSeconds = virtualApiKeyNullableInt(data.ValidForSeconds, state.ValidForSeconds)
	if !data.AllResources.IsUnknown() && !data.AllResources.Equal(state.AllResources) {
		body.AllResources = virtualApiKeyBoolPtr(data.AllResources)
	}
	// resourceIds is a list on the update body: a nil pointer omits the key and
	// leaves the assignments alone, NewNullableList replaces them, and
	// ClearNullableList sends [] so the server empties them
	// (updateVirtualApiKey.ts:135-140 branches on `body.resourceIds !==
	// undefined`), which a plain []int with omitempty cannot express. The list
	// is not nullable there, so a config that drops the attribute sends [] too
	// rather than the null the API rejects. The live server accepts the emptied
	// scope only while the same request turns allResources on, since a manual
	// key may not be left with no scope (400 "Select at least one public
	// inference resource, or enable all public inference resources"), and both
	// fields are gated independently into one body so a single apply can carry
	// the pair.
	if !data.ResourceIDs.IsUnknown() && !data.ResourceIDs.Equal(state.ResourceIDs) {
		if data.ResourceIDs.IsNull() || len(data.ResourceIDs.Elements()) == 0 {
			body.ResourceIDs = client.ClearNullableList[int]()
		} else {
			resourceIDs, diags := virtualApiKeyIntList(ctx, data.ResourceIDs)
			resp.Diagnostics.Append(diags...)
			if !resp.Diagnostics.HasError() {
				body.ResourceIDs = client.NewNullableList(resourceIDs)
			}
		}
	}
	// emails are recipients for the optional outbound mail, not stored state
	// (updateVirtualApiKey.ts:157-162): the update mails whatever it is given
	// and clearing or removing the list server-side is a no-op. So only a
	// known, non-null replacement is sent, and the stored mail list is never
	// "cleared" by this provider.
	if !data.Emails.IsUnknown() && !data.Emails.IsNull() && !data.Emails.Equal(state.Emails) {
		emails, diags := virtualApiKeyStringList(ctx, data.Emails)
		resp.Diagnostics.Append(diags...)
		if !resp.Diagnostics.HasError() {
			body.Emails = client.NewNullableList(emails)
		}
	}
	if !data.SendEmail.IsUnknown() && !data.SendEmail.Equal(state.SendEmail) {
		body.SendEmail = virtualApiKeyBoolPtr(data.SendEmail)
	}
	if !data.SendToAttributedUser.IsUnknown() && !data.SendToAttributedUser.Equal(state.SendToAttributedUser) {
		body.SendToAttributedUser = virtualApiKeyBoolPtr(data.SendToAttributedUser)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateVirtualApiKey(ctx, state.ID.ValueString(), body)
	if err != nil {
		resp.Diagnostics.AddError("Error updating virtual API key", err.Error())
		return
	}

	// The update response omits the secret. The UseStateForUnknown plan
	// modifier already carried the stored secret into the plan, and the
	// mapper only overwrites a secret the API actually answered, so the
	// secret survives the update untouched. A scope this update emptied comes
	// back as the empty assignments array, which the mapper settles to
	// whatever the plan held, so the planned empty list or null survives
	// verbatim; see applyVirtualApiKey.
	data.applyVirtualApiKey(ctx, updated, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	data.ID = state.ID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *virtualApiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data virtualApiKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteVirtualApiKey(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			// The virtual API key is already gone, which is the desired end
			// state of the hard delete.
			return
		}
		resp.Diagnostics.AddError("Error deleting virtual API key", err.Error())
		return
	}
}

func (r *virtualApiKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import identifier is the key's own string id, so the import string
	// passes straight into the String id attribute; Read fills the rest from
	// the single GET.
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ValidateConfig rejects the conflicting scope pair before any request goes
// out: all_resources = true together with a configured, non-empty
// resource_ids. While all-scope is on the server ignores the bindings
// outright (updateVirtualApiKey.ts:135-137 never touches the assignments), so
// the listed ids would be recorded in state yet enforce nothing, and the next
// read drifts the key back to the empty assignments the server keeps. The two
// scopes are mutually exclusive: a scoped key leaves all_resources off (or
// null), and an all-scope key keeps resource_ids unset or empty. The empty
// list is deliberately legal next to all_resources = true: emptying
// resource_ids while turning all-scope on in the same apply is the only way to
// drop a scope (see the attribute descriptions).
//
// A resource_ids whose list itself is still unknown (bound to an expression
// that resolves only during apply) cannot be measured for emptiness, so it is
// left alone; a known list with unknown elements, such as
// [pangolin_resource.test.id], still counts, which is exactly the shape this
// check exists to catch. An all_resources that is null or unknown is not a
// known-true scope either, so it passes too.
func (r *virtualApiKeyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if req.Config.Raw.IsNull() {
		// The whole config is unknown, for example under an unknown count, so
		// there is nothing to compare yet.
		return
	}

	var data virtualApiKeyResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.AllResources.IsNull() || data.AllResources.IsUnknown() || !data.AllResources.ValueBool() {
		return
	}
	if data.ResourceIDs.IsNull() || data.ResourceIDs.IsUnknown() || len(data.ResourceIDs.Elements()) == 0 {
		return
	}

	resp.Diagnostics.AddAttributeError(
		path.Root("resource_ids"),
		"Invalid Virtual API Key Scope",
		"all_resources = true and a non-empty resource_ids are mutually exclusive: while all-scope is enabled the server ignores the listed bindings, so the key would carry ids in state that enforce nothing. Keep the resource_ids and turn all_resources off, or set an empty (or unset) resource_ids alongside all_resources.",
	)
}
