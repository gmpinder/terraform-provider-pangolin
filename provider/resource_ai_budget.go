package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &aiBudgetResource{}
var _ resource.ResourceWithImportState = &aiBudgetResource{}
var _ resource.ResourceWithValidateConfig = &aiBudgetResource{}

func NewAiBudgetResource() resource.Resource {
	return &aiBudgetResource{}
}

type aiBudgetResource struct {
	client *client.Client
}

// aiBudgetResourceModel is one row of the aiBudgets table. A budget caps
// amount of unit per period, optionally scoped to one target; the scope
// attributes are the six nullable scope columns and are mutually exclusive.
type aiBudgetResourceModel struct {
	ID              types.Int64   `tfsdk:"id"`
	OrgID           types.String  `tfsdk:"org_id"`
	ProviderID      types.Int64   `tfsdk:"provider_id"`
	ModelID         types.Int64   `tfsdk:"model_id"`
	ResourceID      types.Int64   `tfsdk:"resource_id"`
	SiteResourceID  types.Int64   `tfsdk:"site_resource_id"`
	RoleID          types.Int64   `tfsdk:"role_id"`
	VirtualAPIKeyID types.String  `tfsdk:"virtual_api_key_id"`
	Amount          types.Float64 `tfsdk:"amount"`
	Unit            types.String  `tfsdk:"unit"`
	Period          types.String  `tfsdk:"period"`
	Enforcement     types.String  `tfsdk:"enforcement"`
	Enabled         types.Bool    `tfsdk:"enabled"`
	CreatedAt       types.Int64   `tfsdk:"created_at"`
	UpdatedAt       types.Int64   `tfsdk:"updated_at"`
}

// aiBudgetPositiveAmount rejects the amounts the API refuses with a 400: the
// amount of a budget must be strictly greater than zero
// (openapi.yaml:18331-18334, amount is exclusiveMinimum of 0).
type aiBudgetPositiveAmount struct{}

func (v aiBudgetPositiveAmount) Description(_ context.Context) string {
	return "must be greater than zero"
}

func (v aiBudgetPositiveAmount) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v aiBudgetPositiveAmount) ValidateFloat64(_ context.Context, req validator.Float64Request, resp *validator.Float64Response) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueFloat64() <= 0 {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Amount",
			fmt.Sprintf("amount must be greater than zero. Got: %v", req.ConfigValue.ValueFloat64()),
		)
	}
}

// aiBudgetIntPtr renders a scope id attribute as the pointer a create body
// wants, reporting nil for a null or still-unknown value so callers omit the
// key and the budget is left unscoped (or scoped by the other attribute).
func aiBudgetIntPtr(value types.Int64) *int {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	id := int(value.ValueInt64())
	return &id
}

// aiBudgetStringPtr renders a string body field as a pointer, reporting nil for
// a null, unknown, or empty value so callers omit the key: the API rejects an
// empty virtual API key id outright.
func aiBudgetStringPtr(value types.String) *string {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil
	}
	str := value.ValueString()
	return &str
}

// aiBudgetBoolPtr renders a bool body field as a pointer, reporting nil for a
// null or unknown value so the default applies rather than a guess.
// ValueBoolPointer cannot be used here: it answers a pointer to false for an
// unknown value, which would overwrite the default of true. The schema default
// keeps enabled known whenever the config leaves it out, so this guard only
// covers an enabled value that is still an unknown reference to another
// resource.
func aiBudgetBoolPtr(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	enabled := value.ValueBool()
	return &enabled
}

// aiBudgetIntScope diffs one integer scope attribute against the stored row and
// renders the nullable update value: nil omits the key and leaves the column
// alone, an explicit null clears the scope back toward org-wide, and a value
// re-points the budget. A plan value that is still unknown cannot be sent, so
// the column is left unchanged for the next plan to settle.
func aiBudgetIntScope(plan, state types.Int64) *client.Nullable[int] {
	if plan.IsUnknown() || plan.Equal(state) {
		return nil
	}
	if plan.IsNull() {
		return &client.Nullable[int]{Null: true}
	}
	return &client.Nullable[int]{Value: int(plan.ValueInt64())}
}

// aiBudgetStringScope is aiBudgetIntScope for the string scope column.
func aiBudgetStringScope(plan, state types.String) *client.Nullable[string] {
	if plan.IsUnknown() || plan.Equal(state) {
		return nil
	}
	if plan.IsNull() {
		return &client.Nullable[string]{Null: true}
	}
	if plan.ValueString() == "" {
		return nil
	}
	return &client.Nullable[string]{Value: plan.ValueString()}
}

// aiBudgetInt64Value maps one nullable scope column onto its attribute. A null
// column is a null attribute: an unscoped (org-wide) budget answers null for
// all six columns, which is what a config that sets none records.
func aiBudgetInt64Value(column *int) types.Int64 {
	if column == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*column))
}

func (r *aiBudgetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_budget"
}

func (r *aiBudgetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin AI budget: a cap on spend or token usage enforced by the AI gateway, scoped to one target — the whole organization, a single AI provider, model, resource, site resource, role, or virtual API key. A budget caps usage as measured by the gateway: token budgets count model usage, spend budgets count usd. A budget declares the amount, what it counts (usd or tokens), how often the cap resets, and whether hitting the cap blocks requests or only warns. The enforcement mode decides that blocking behavior, and the enabled flag pauses enforcement without deleting the budget. Every scope id references another construct, and the org-wide budget is the zero-scope shape.\n\nCreating a budget sends the cap and at most one scope attribute; the provider rejects multiple scopes at plan time and the server mirrors the rule. The server defaults the reset period to monthly and the enforcement to hard, and it enforces one budget per scope, unit, and period pair — a duplicate is rejected. Leaving every scope attribute out makes the budget org-wide.\n\nUpdates change the budget in place, including the scope: all scope attributes are gated into one update body, so switching a budget from one target to another sends the new scope and clears the old one atomically. Only the organization forces replacement.\n\nReads re-fetch the budget row, and a null scope column renders as a null attribute; a budget that disappears out of band leaves state with a warning. Deleting the budget removes the cap; deleting a budget that is already gone is not an error.\n\nSee [Budgets](https://docs.pangolin.net/manage/ai/budgets) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The ID of the AI budget.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The ID of the organization this AI budget belongs to. The API has no endpoint to move a budget between organizations, so changing it replaces the budget.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"provider_id": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The ID of the AI provider the budget caps. At most one scope attribute may be set. Removing it clears the scope, turning a scoped budget into an org-wide one.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"model_id": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The ID of the AI model the budget caps. At most one scope attribute may be set. Removing it clears the scope, turning a scoped budget into an org-wide one.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"resource_id": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The ID of the resource the budget caps. At most one scope attribute may be set. Removing it clears the scope, turning a scoped budget into an org-wide one.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"site_resource_id": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The ID of the site resource the budget caps. At most one scope attribute may be set. Removing it clears the scope, turning a scoped budget into an org-wide one.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"role_id": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The ID of the role the budget caps. At most one scope attribute may be set. Removing it clears the scope, turning a scoped budget into an org-wide one.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"virtual_api_key_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The ID of the virtual API key the budget caps. At most one scope attribute may be set. Removing it clears the scope, turning a scoped budget into an org-wide one.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"amount": schema.Float64Attribute{
				Required:            true,
				MarkdownDescription: "The cap the budget enforces, in `unit`. Must be greater than zero.",
				Validators: []validator.Float64{
					aiBudgetPositiveAmount{},
				},
			},
			"unit": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "What the amount counts: `usd` for spend, `tokens` for token usage. A scope may hold only one budget per `(unit, period)` pair.",
				Validators: []validator.String{
					stringvalidator.OneOf("usd", "tokens"),
				},
			},
			"period": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "How often the cap resets. The server defaults it to `monthly` when unset. A scope may hold only one budget per `(unit, period)` pair.",
				Validators: []validator.String{
					stringvalidator.OneOf("monthly", "yearly", "lifetime", "daily", "hourly", "weekly"),
				},
			},
			"enforcement": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether hitting the cap blocks requests (`hard`) or only warns (`soft`). The server defaults it to `hard` when unset.",
				Validators: []validator.String{
					stringvalidator.OneOf("hard", "soft"),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the budget is enforced. Defaults to true.",
			},
			"created_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Creation time of the AI budget, in epoch milliseconds.",
			},
			"updated_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Last update time of the AI budget, in epoch milliseconds.",
			},
		},
	}
}

func (r *aiBudgetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// applyAiBudget copies the API row into the model. The API returns the raw
// database row, so amount and the timestamps are always answered and are taken
// as-is, and a null scope column is a null attribute.
//
// An Optional+Computed attribute with a null config is UNKNOWN in the plan, and
// leaving an unknown value in state fails the apply-consistency check. So every
// attribute the API did not answer is explicitly settled: a known value already
// in the model is kept (overwriting a value the plan committed to with null is
// an inconsistent apply), and a still-unknown value is resolved to null, the
// same value a later Read records for an absent attribute, so imported state
// matches applied state.
func (d *aiBudgetResourceModel) applyAiBudget(budget *client.AiBudget) {
	d.ID = types.Int64Value(int64(budget.ID))
	if budget.OrgID != "" {
		d.OrgID = types.StringValue(budget.OrgID)
	} else if d.OrgID.IsUnknown() {
		d.OrgID = types.StringNull()
	}
	d.ProviderID = aiBudgetInt64Value(budget.ProviderID)
	d.ModelID = aiBudgetInt64Value(budget.ModelID)
	d.ResourceID = aiBudgetInt64Value(budget.ResourceID)
	d.SiteResourceID = aiBudgetInt64Value(budget.SiteResourceID)
	d.RoleID = aiBudgetInt64Value(budget.RoleID)
	if budget.VirtualAPIKeyID != nil {
		d.VirtualAPIKeyID = types.StringValue(*budget.VirtualAPIKeyID)
	} else if d.VirtualAPIKeyID.IsUnknown() {
		d.VirtualAPIKeyID = types.StringNull()
	}
	d.Amount = types.Float64Value(budget.Amount)
	if budget.Unit != "" {
		d.Unit = types.StringValue(budget.Unit)
	} else if d.Unit.IsUnknown() {
		d.Unit = types.StringNull()
	}
	if budget.Period != "" {
		d.Period = types.StringValue(budget.Period)
	} else if d.Period.IsUnknown() {
		d.Period = types.StringNull()
	}
	if budget.Enforcement != "" {
		d.Enforcement = types.StringValue(budget.Enforcement)
	} else if d.Enforcement.IsUnknown() {
		d.Enforcement = types.StringNull()
	}
	if budget.Enabled != nil {
		d.Enabled = types.BoolPointerValue(budget.Enabled)
	} else if d.Enabled.IsUnknown() {
		d.Enabled = types.BoolNull()
	}
	d.CreatedAt = types.Int64Value(budget.CreatedAt)
	d.UpdatedAt = types.Int64Value(budget.UpdatedAt)
}

func (r *aiBudgetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data aiBudgetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The create body omits empty strings and nil pointers, so an unset scope,
	// period, or enforcement is left to the server, which defaults period to
	// monthly and enforcement to hard. enabled carries a provider-side default
	// of true, so the plan always answers it and the body states it explicitly.
	body := &client.AiBudgetCreate{
		ProviderID:      aiBudgetIntPtr(data.ProviderID),
		ModelID:         aiBudgetIntPtr(data.ModelID),
		ResourceID:      aiBudgetIntPtr(data.ResourceID),
		SiteResourceID:  aiBudgetIntPtr(data.SiteResourceID),
		RoleID:          aiBudgetIntPtr(data.RoleID),
		VirtualAPIKeyID: aiBudgetStringPtr(data.VirtualAPIKeyID),
		Amount:          data.Amount.ValueFloat64(),
		Unit:            data.Unit.ValueString(),
		Period:          data.Period.ValueString(),
		Enforcement:     data.Enforcement.ValueString(),
		Enabled:         aiBudgetBoolPtr(data.Enabled),
	}

	created, err := r.client.CreateAiBudget(ctx, data.OrgID.ValueString(), body)
	if err != nil {
		resp.Diagnostics.AddError("Error creating AI budget", err.Error())
		return
	}

	data.applyAiBudget(created)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiBudgetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data aiBudgetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	budget, err := r.client.GetAiBudget(ctx, int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The AI budget was deleted out-of-band, so drop it from state
			// and let the next plan recreate it.
			ids := map[string]any{
				"ai_budget_id": data.ID.ValueInt64(),
			}
			// Log the removal at warn level so users see why the AI budget
			// vanished. The id is also interpolated into the message, since
			// some log sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"AI budget %d was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading AI budget", err.Error())
		return
	}

	data.applyAiBudget(budget)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiBudgetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state aiBudgetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Send only the fields that actually changed; the update body omits nil
	// pointers, leaving the rest untouched server-side. Optional+Computed
	// attributes are UNKNOWN in the plan when the config leaves them out, so
	// require a known plan value too: an unknown value decodes to the empty
	// string or to false, which would overwrite the stored value.
	body := &client.AiBudgetUpdate{}

	// The scope columns are nullable on the update body, so a scope switch
	// travels in one request: the new id on its own column plus an explicit
	// null on the column the budget used before. updateAiBudget validates the
	// merged row, which then holds exactly one non-null scope (or none, when
	// the last scope is being cleared), so the "at most one" rule holds.
	if scope := aiBudgetIntScope(data.ProviderID, state.ProviderID); scope != nil {
		body.ProviderID = scope
	}
	if scope := aiBudgetIntScope(data.ModelID, state.ModelID); scope != nil {
		body.ModelID = scope
	}
	if scope := aiBudgetIntScope(data.ResourceID, state.ResourceID); scope != nil {
		body.ResourceID = scope
	}
	if scope := aiBudgetIntScope(data.SiteResourceID, state.SiteResourceID); scope != nil {
		body.SiteResourceID = scope
	}
	if scope := aiBudgetIntScope(data.RoleID, state.RoleID); scope != nil {
		body.RoleID = scope
	}
	if scope := aiBudgetStringScope(data.VirtualAPIKeyID, state.VirtualAPIKeyID); scope != nil {
		body.VirtualAPIKeyID = scope
	}
	if !data.Amount.IsUnknown() && !data.Amount.Equal(state.Amount) {
		body.Amount = data.Amount.ValueFloat64Pointer()
	}
	if !data.Unit.IsUnknown() && !data.Unit.Equal(state.Unit) && !data.Unit.IsNull() {
		body.Unit = data.Unit.ValueStringPointer()
	}
	if !data.Period.IsUnknown() && !data.Period.Equal(state.Period) && !data.Period.IsNull() {
		body.Period = data.Period.ValueStringPointer()
	}
	if !data.Enforcement.IsUnknown() && !data.Enforcement.Equal(state.Enforcement) && !data.Enforcement.IsNull() {
		body.Enforcement = data.Enforcement.ValueStringPointer()
	}
	if !data.Enabled.IsUnknown() && !data.Enabled.Equal(state.Enabled) {
		body.Enabled = aiBudgetBoolPtr(data.Enabled)
	}

	updated, err := r.client.UpdateAiBudget(ctx, int(state.ID.ValueInt64()), body)
	if err != nil {
		resp.Diagnostics.AddError("Error updating AI budget", err.Error())
		return
	}

	data.applyAiBudget(updated)
	data.ID = state.ID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *aiBudgetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data aiBudgetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteAiBudget(ctx, int(data.ID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			// The AI budget is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting AI budget", err.Error())
		return
	}
}

func (r *aiBudgetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import identifier is the numeric AI budget id; Read fills the
	// remaining attributes from the API. The id attribute is Int64, so the
	// import string is parsed and set as a number rather than passed through.
	aiBudgetID, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected id to be an integer. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(aiBudgetID))...)
}

// ValidateConfig rejects more than one scope attribute before any request goes
// out, mirroring the server's own check (refineBudgetScopeFields answers 400,
// "Only one of providerId, modelId, resourceId, siteResourceId, roleId, or
// virtualApiKeyId may be set on a budget"). Setting none is legal and makes an
// org-wide budget.
//
// An attribute whose configured value is still unknown counts as configured:
// the usual config writes `provider_id = pangolin_ai_provider.test.id`, whose
// id resolves only during apply, and two configured scopes can never collapse
// into one.
func (r *aiBudgetResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if req.Config.Raw.IsNull() {
		// The whole config is unknown, for example under an unknown count, so
		// there is nothing to compare yet.
		return
	}

	var data aiBudgetResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scopes := []struct {
		name string
		set  bool
	}{
		{"provider_id", !data.ProviderID.IsNull()},
		{"model_id", !data.ModelID.IsNull()},
		{"resource_id", !data.ResourceID.IsNull()},
		{"site_resource_id", !data.SiteResourceID.IsNull()},
		{"role_id", !data.RoleID.IsNull()},
		{"virtual_api_key_id", !data.VirtualAPIKeyID.IsNull()},
	}

	configured := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		if scope.set {
			configured = append(configured, scope.name)
		}
	}

	if len(configured) > 1 {
		resp.Diagnostics.AddError(
			"Invalid AI Budget Scope",
			fmt.Sprintf(
				"At most one scope attribute may be set on an AI budget, %d were configured: %s. Set one scope, or none of them for an org-wide budget.",
				len(configured),
				strings.Join(configured, ", "),
			),
		)
	}
}
