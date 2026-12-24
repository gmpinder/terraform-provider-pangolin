package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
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

var _ resource.Resource = &ruleResource{}
var _ resource.ResourceWithImportState = &ruleResource{}

func NewRuleResource() resource.Resource {
	return &ruleResource{}
}

type ruleResource struct {
	client *client.Client
}

type ruleResourceModel struct {
	ID         types.Int64  `tfsdk:"id"`
	ResourceID types.Int64  `tfsdk:"resource_id"`
	Action     types.String `tfsdk:"action"`
	Match      types.String `tfsdk:"match"`
	Value      types.String `tfsdk:"value"`
	Priority   types.Int32  `tfsdk:"priority"`
	Enabled    types.Bool   `tfsdk:"enabled"`
}

func (r *ruleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rule"
}

func (r *ruleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Pangolin rule: a single block-list entry on a resource that the platform evaluates against every request before it is allowed through. A rule matches requests by origin — CIDR, IP, path, country, ASN, region, or HTTP method — and accepts, drops, or passes the match at a priority; rules evaluate in ascending priority order and the first match decides, with disabled rules skipped. The value format is dictated by the match category, and the server rejects a mismatch.\n\nCreating a rule checks the parent first: rules exist only for http, ssh, rdp, and vnc resources, and the provider rejects inference parents before any write, pointing them at pangolin_resource_policy_rules instead; raw tcp and udp parents are rejected too. The rule is then created under the resource in a single call, and the server validates the match value against the chosen category.\n\nUpdates change the rule in place; the parent resource forces replacement. Pangolin has no single-rule read endpoint, so reads page the parent rule list and scan for the rule. Import takes the parent resource id and the rule id, so the parent must exist first, and a rule that disappears out of band leaves state with a warning.\n\nDeleting the rule removes it from the resource; deleting a rule that is already gone is not an error. Rules are only evaluated while the resource applies its rule set, and a resource must never be managed with both pangolin_rule and pangolin_resource_policy_rules: each construct writes the same rule set whole, so one erases the rules of the other.\n\nSee [Rules](https://docs.pangolin.net/manage/access-control/rules) in the Pangolin documentation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The rule's identifier assigned by Pangolin. It is unique within its parent resource.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"resource_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The ID of the parent `pangolin_resource`. Changing this value recreates the rule. The parent's `mode` must be `http`, `ssh`, `rdp`, or `vnc`; for `inference` parents, use `pangolin_resource_policy_rules`.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The action to perform on a match. One of `ACCEPT`, `DROP`, or `PASS`.",
				Validators: []validator.String{
					stringvalidator.OneOf("ACCEPT", "DROP", "PASS"),
				},
			},
			"match": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The category to match on. One of `CIDR`, `IP`, `PATH`, `COUNTRY`, `COUNTRY_IS_NOT`, `ASN`, `REGION`, or `METHOD`.",
				Validators: []validator.String{
					stringvalidator.OneOf("CIDR", "IP", "PATH", "COUNTRY", "COUNTRY_IS_NOT", "ASN", "REGION", "METHOD"),
				},
			},
			"value": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The value to match, in the format required by `match`: a CIDR for `CIDR`, an IP for `IP`, a URL glob for `PATH`, a country code for `COUNTRY` or `COUNTRY_IS_NOT`, a UN region code for `REGION`, an ASN (`AS<n>`, `ALL`, or `AS0`) for `ASN`, or an HTTP method list for `METHOD`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"priority": schema.Int32Attribute{
				Required:            true,
				MarkdownDescription: "The priority to evaluate the rules. Lower number is evaluated first.",
				Validators: []validator.Int32{
					int32validator.AtLeast(0),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the rule is enabled. Defaults to `true`. A disabled rule is stored but not evaluated.",
			},
		},
	}
}

func (r *ruleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ruleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ruleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Mode guard: the server answers 400 "Cannot create rule for non-http
	// resource" for parents outside the rule-evaluated modes, so resolve the
	// parent and reject the mode here, before the rule write reaches the API.
	// The diagnostic mirrors the checkConflicts style in
	// provider/resource_resource.go.
	parent, err := r.client.GetResource(ctx, data.ResourceID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error creating rule", err.Error())
		return
	}

	mode := ""
	if parent.Mode != nil {
		mode = *parent.Mode
	}
	if !ruleParentModeAllowed(mode) {
		resp.Diagnostics.AddError(
			"Invalid parent resource `mode`",
			fmt.Sprintf("the parent resource's `mode` must be one of `http`, `ssh`, `rdp`, or `vnc` to manage `pangolin_rule`; got `%s`", mode),
		)
		return
	}

	rule := &client.Rule{
		Action:   data.Action.ValueString(),
		Match:    data.Match.ValueString(),
		Value:    data.Value.ValueString(),
		Priority: data.Priority.ValueInt32(),
		Enabled:  data.Enabled.ValueBool(),
	}

	createdRule, err := r.client.CreateRule(ctx, data.ResourceID.ValueInt64(), rule)
	if err != nil {
		resp.Diagnostics.AddError("Error creating rule", err.Error())
		return
	}

	data.ID = types.Int64PointerValue(createdRule.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ruleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ruleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.client.GetRule(ctx, data.ResourceID.ValueInt64(), data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The rule was deleted out-of-band, so drop it from state and let
			// the next plan recreate it.
			ids := map[string]any{
				"rule_id":     data.ID.ValueInt64(),
				"resource_id": data.ResourceID.ValueInt64(),
			}
			// Log the removal at warn level so users see why the rule vanished.
			// The ids are also interpolated into the message, since some log
			// sinks only surface the message text.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"Rule %d of resource %d was deleted out-of-band, removing it from state",
					data.ID.ValueInt64(),
					data.ResourceID.ValueInt64(),
				),
				ids,
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading rule", err.Error())
		return
	}

	data.ID = types.Int64PointerValue(rule.ID)
	data.Action = types.StringValue(rule.Action)
	data.Enabled = types.BoolValue(rule.Enabled)
	data.Match = types.StringValue(rule.Match)
	data.Priority = types.Int32Value(rule.Priority)
	// Rules inherited from a resource's default policy report a null resourceId
	// upstream, so leave the state value untouched to survive the round-trip.
	if rule.ResourceID != nil {
		data.ResourceID = types.Int64PointerValue(rule.ResourceID)
	}
	data.Value = types.StringValue(rule.Value)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ruleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ruleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Mode guard, symmetric with Create. A parent mode change is a
	// replacement on pangolin_resource (mode is RequiresReplace), so the
	// guard is unreachable via mode change through configuration; it still
	// guards against a parent whose mode drifted out-of-band.
	parent, err := r.client.GetResource(ctx, data.ResourceID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error updating rule", err.Error())
		return
	}

	mode := ""
	if parent.Mode != nil {
		mode = *parent.Mode
	}
	if !ruleParentModeAllowed(mode) {
		resp.Diagnostics.AddError(
			"Invalid parent resource `mode`",
			fmt.Sprintf("the parent resource's `mode` must be one of `http`, `ssh`, `rdp`, or `vnc` to manage `pangolin_rule`; got `%s`", mode),
		)
		return
	}

	rule := &client.Rule{
		Action:   data.Action.ValueString(),
		Match:    data.Match.ValueString(),
		Value:    data.Value.ValueString(),
		Priority: data.Priority.ValueInt32(),
		Enabled:  data.Enabled.ValueBool(),
	}

	_, err = r.client.UpdateRule(ctx, data.ResourceID.ValueInt64(), state.ID.ValueInt64(), rule)
	if err != nil {
		resp.Diagnostics.AddError("Error updating rule", err.Error())
		return
	}

	data.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ruleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ruleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteRule(ctx, data.ResourceID.ValueInt64(), data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The rule is already gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting rule", err.Error())
		return
	}
}

func (r *ruleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: resource_id/rule_id. A rule is addressed by its parent
	// resource id and its own rule id, matching examples/resources/pangolin_rule/import.sh.
	idParts := strings.Split(req.ID, "/")

	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: resource_id/rule_id. Got: %q", req.ID),
		)
		return
	}

	resourceID, err := parseRuleImportPart(idParts[0], "resource_id")
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			err.Error(),
		)
		return
	}

	ruleID, err := parseRuleImportPart(idParts[1], "rule_id")
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), resourceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), ruleID)...)
}

// parseRuleImportPart converts one half of a resource_id/rule_id import
// identifier. It accepts only a run of ASCII digits, so a signed or
// exponent-looking half ("-5", "+5", "1e3") is rejected at import time
// instead of seeding a negative id that Read would send to the API.
func parseRuleImportPart(part string, label string) (int64, error) {
	// The message text is user-visible: it surfaces through the "Unexpected
	// Import Identifier" diagnostics in ImportState and is quoted verbatim in
	// the pangolin-rule and provider-defects skill references, so the
	// capitalized, punctuated wording stays exactly as written even though
	// staticcheck prefers lowercase, unpunctuated error strings.
	//nolint:staticcheck // ST1005: the wording is user-visible and load-bearing
	invalid := fmt.Errorf("Expected %s to be a non-negative integer. Got: %q", label, part)

	for _, char := range part {
		if char < '0' || char > '9' {
			return 0, invalid
		}
	}

	parsed, err := strconv.ParseInt(part, 10, 64)
	if err != nil {
		return 0, invalid
	}

	return parsed, nil
}

// ruleParentModeAllowed reports whether mode is one of the resource modes
// Pangolin evaluates block/allow rules for. The server refuses rule writes
// for every other mode ("Cannot create rule for non-http resource"), and the
// guard in Create/Update turns that into a provider diagnostic naming the
// constraint before the write reaches the API.
func ruleParentModeAllowed(mode string) bool {
	switch mode {
	case "http", "ssh", "rdp", "vnc":
		return true
	default:
		return false
	}
}
