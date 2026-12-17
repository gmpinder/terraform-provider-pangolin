package provider

import (
	"context"
	"fmt"
	"strconv"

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

var (
	_ resource.Resource                = &resourcePolicyRulesResource{}
	_ resource.ResourceWithConfigure   = &resourcePolicyRulesResource{}
	_ resource.ResourceWithImportState = &resourcePolicyRulesResource{}
)

func NewResourcePolicyRulesResource() resource.Resource {
	return &resourcePolicyRulesResource{}
}

type resourcePolicyRulesResource struct {
	client *client.Client
}

type resourcePolicyRulesModel struct {
	ID                   types.Int64                    `tfsdk:"id"`
	ResourceID           types.Int64                    `tfsdk:"resource_id"`
	ApplyRules           types.Bool                     `tfsdk:"apply_rules"`
	Rules                []resourcePolicyRulesRuleModel `tfsdk:"rules"`
	ResourcePolicyID     types.Int64                    `tfsdk:"resource_policy_id"`
	ResourcePolicyNiceID types.String                   `tfsdk:"resource_policy_nice_id"`
}

type resourcePolicyRulesRuleModel struct {
	Action   types.String `tfsdk:"action"`
	Match    types.String `tfsdk:"match"`
	Value    types.String `tfsdk:"value"`
	Priority types.Int32  `tfsdk:"priority"`
	Enabled  types.Bool   `tfsdk:"enabled"`
}

func (r *resourcePolicyRulesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_policy_rules"
}

func (r *resourcePolicyRulesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the access rule set of a `pangolin_resource`'s inline access policy as one list attribute. Every write replaces the whole rule set: `rules` is posted to the policy's set-rules endpoint in a single call, and the server deletes any existing rule absent from the body and inserts the rest. When the parent's `mode` is `http`, `ssh`, `rdp`, or `vnc`, this resource and `pangolin_rule` manage the same server-side rule set: the set-rules endpoint deletes every existing rule absent from its body, including rules created by `pangolin_rule`, so a parent must not be managed with both constructs — each write removes the other's rules. Inference parents are immune: `pangolin_rule` rejects them. The instance's `id` is the parent resource id and the import identifier. The parent's `mode` must not be `tcp` or `udp`: Pangolin accepts policy rules on raw-mode resources but nothing enforces them for raw traffic, so this resource rejects raw-mode parents before any API write.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The parent `pangolin_resource` id. It is also the import identifier: `terraform import pangolin_resource_policy_rules.example <parent-resource-id>`.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"resource_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The ID of the parent `pangolin_resource` whose inline access policy carries the rules. Changing this value recreates the rule set. The parent must not use a raw proxy mode (`tcp` or `udp`): policy rules are not enforced for raw-mode traffic.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"apply_rules": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether the policy evaluates its rule set. This writes the inline policy's `applyRules` flag — the same field `pangolin_resource.apply_rules` reflects: the resource GET merges the policy value into the resource row, so a `pangolin_resource` that leaves `apply_rules` unset keeps seeing this value. The flag has two owners — this `apply_rules` and `pangolin_resource.apply_rules` — so manage it in exactly one place: pinning different values in both produces a perpetual diff. Deleting this resource resets the flag to `false` together with the rule set.",
			},
			"rules": schema.ListNestedAttribute{
				Required:            true,
				MarkdownDescription: "The rule set, evaluated in ascending `priority` order; the first match decides. Every apply replaces the whole set — the list is posted in one call and the server deletes any existing rule absent from the body, so an empty list clears the policy's rules. On `http`, `ssh`, `rdp`, or `vnc` parents the deleted rules include those created by `pangolin_rule`, so a parent must not be managed with both constructs. Rule ids are server-internal and ephemeral and never enter state.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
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
							MarkdownDescription: "The value to match, in the format required by `match`: a CIDR for `CIDR`, an IP for `IP`, a URL glob pattern for `PATH`, a country code for `COUNTRY` or `COUNTRY_IS_NOT`, a United Nations region code for `REGION`, an ASN (`AS<n>`, `ALL`, or `AS0`) for `ASN`, or an HTTP method list for `METHOD`.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"priority": schema.Int32Attribute{
							Required:            true,
							MarkdownDescription: "The priority to evaluate the rules. Lower number is evaluated first. Must be at least `0`.",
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
				},
			},
			"resource_policy_id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The numeric id of the parent's inline access policy, resolved from the parent on every read. The server recycles policy ids after deletion, so this value is not stable across a parent recreate; `resource_policy_nice_id` is the stable anchor.",
			},
			"resource_policy_nice_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique nice id of the parent's inline access policy.",
			},
		},
	}
}

func (r *resourcePolicyRulesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *resourcePolicyRulesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data resourcePolicyRulesModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parent, policyID, err := r.resolveInlinePolicy(ctx, data.ResourceID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error creating resource policy rules", err.Error())
		return
	}

	err = r.client.SetResourcePolicyRules(ctx, policyID, data.ApplyRules.ValueBool(), policyRulesFromModel(data.Rules))
	if err != nil {
		resp.Diagnostics.AddError("Error creating resource policy rules", err.Error())
		return
	}

	policy, err := r.client.GetResourcePolicy(ctx, policyID)
	if err != nil {
		resp.Diagnostics.AddError("Error creating resource policy rules", err.Error())
		return
	}

	data.ID = types.Int64PointerValue(parent.ID)
	data.ResourcePolicyID = types.Int64Value(policyID)
	data.ResourcePolicyNiceID = types.StringPointerValue(policy.NiceID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourcePolicyRulesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data resourcePolicyRulesModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The instance's id is the parent resource id, so the parent lookup keys
	// on id — after import the stub state carries nothing else.
	parent, err := r.client.GetResource(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The parent was deleted out-of-band, which took its inline
			// policy with it, so drop the instance from state and let the
			// next plan recreate it.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"Resource %d was deleted out-of-band, removing its policy rules from state",
					data.ID.ValueInt64(),
				),
				map[string]any{"resource_id": data.ID.ValueInt64()},
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading resource policy rules", err.Error())
		return
	}

	if parent.DefaultResourcePolicyID == nil {
		resp.Diagnostics.AddError("Error reading resource policy rules", fmt.Sprintf("resource %d has no inline access policy", data.ID.ValueInt64()))
		return
	}
	policyID := *parent.DefaultResourcePolicyID

	policy, err := r.client.GetResourcePolicy(ctx, policyID)
	if err != nil {
		if client.IsNotFound(err) {
			// The inline policy is gone while its parent still answers: the
			// rule set no longer exists, so drop the instance from state.
			tflog.Warn(
				ctx,
				fmt.Sprintf(
					"Resource policy %d of resource %d was deleted out-of-band, removing its rules from state",
					policyID,
					data.ID.ValueInt64(),
				),
				map[string]any{"resource_id": data.ID.ValueInt64()},
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading resource policy rules", err.Error())
		return
	}

	data.ResourceID = types.Int64PointerValue(parent.ID)
	data.ResourcePolicyID = types.Int64Value(policyID)
	data.ResourcePolicyNiceID = types.StringPointerValue(policy.NiceID)
	data.ApplyRules = types.BoolPointerValue(policy.ApplyRules)
	data.Rules = policyRulesFromAPI(policy.Rules)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourcePolicyRulesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state resourcePolicyRulesModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The guard is symmetric with Create even though a parent mode change is
	// a replacement on pangolin_resource (mode is RequiresReplace), so an
	// Update can never observe a mode flip through configuration alone.
	_, policyID, err := r.resolveInlinePolicy(ctx, data.ResourceID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error updating resource policy rules", err.Error())
		return
	}

	// Update is a full replace (set semantics): the planned list is posted
	// whole and the server deletes any rule absent from the body. The
	// computed policy fields carry over from state — the inline policy is
	// stable while the parent is, and Read recomputes them on every read.
	err = r.client.SetResourcePolicyRules(ctx, policyID, data.ApplyRules.ValueBool(), policyRulesFromModel(data.Rules))
	if err != nil {
		resp.Diagnostics.AddError("Error updating resource policy rules", err.Error())
		return
	}

	data.ID = state.ID
	data.ResourcePolicyID = state.ResourcePolicyID
	data.ResourcePolicyNiceID = state.ResourcePolicyNiceID
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete clears the rule set instead of removing state only. The server has
// no delete for a policy's rules — the set endpoint replaces them — and the
// inline policy itself dies with the parent resource, so destroying this
// resource must never touch the parent. Two candidates were weighed:
//
//   - State-only removal leaves the rules enforced on the server after
//     Terraform forgets them: a config leak for a resource whose entire
//     purpose is to manage that set.
//   - Posting applyRules=false with an empty rules list restores the fresh
//     inline policy's baseline (the DB defaults: applyRules false, no rule
//     rows) and mirrors this repo's set-semantics precedent — removal clears
//     the server, the way the headers and ai_providers/ai_models attributes
//     clear with an empty-set POST.
//
// The clear write touches the shared applyRules flag that pangolin_resource
// also models; that attribute is Optional+Computed and GET /resource/{id}
// merges the policy value into the resource row, so the write produces no
// diff on the parent. A parent (or policy) already gone answers 404, which
// is the desired end state and is tolerated.
func (r *resourcePolicyRulesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data resourcePolicyRulesModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parent, err := r.client.GetResource(ctx, data.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			// The parent is already gone, so its inline policy and rules are
			// gone with it — the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting resource policy rules", err.Error())
		return
	}

	if parent.DefaultResourcePolicyID == nil {
		// An anomalous parent without an inline policy has no rule set to
		// clear; removing the instance from state is the end state.
		return
	}

	err = r.client.SetResourcePolicyRules(ctx, *parent.DefaultResourcePolicyID, false, []client.ResourcePolicyRule{})
	if err != nil {
		if client.IsNotFound(err) {
			// The policy vanished between the two calls; the rule set is
			// gone, which is the desired end state.
			return
		}
		resp.Diagnostics.AddError("Error deleting resource policy rules", err.Error())
		return
	}
}

func (r *resourcePolicyRulesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import key is the parent resource's id, which is exactly the
	// instance's id attribute: a bare integer, matching
	// examples/resources/pangolin_resource_policy_rules/import.sh. The
	// follow-up Read seeds every other attribute from the live policy.
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected id to be an integer. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

// resolveInlinePolicy fetches the parent resource and returns its inline
// policy id. The fetch is what the raw-mode guard needs anyway: the server
// accepts policy rules on tcp/udp parents but nothing enforces them for raw
// traffic, so a raw-mode parent is rejected here, before any rule write.
// Every resource carries an auto-created inline policy, so a missing policy
// id is treated as an anomaly rather than a not-found.
func (r *resourcePolicyRulesResource) resolveInlinePolicy(ctx context.Context, resourceID int64) (*client.Resource, int64, error) {
	parent, err := r.client.GetResource(ctx, resourceID)
	if err != nil {
		return nil, 0, err
	}

	mode := ""
	if parent.Mode != nil {
		mode = *parent.Mode
	}
	if rawMode(mode) {
		return nil, 0, fmt.Errorf("the parent resource's `mode` must not be `tcp` or `udp`; `pangolin_resource_policy_rules` is not enforced for raw-mode traffic; got `%s`", mode)
	}

	if parent.DefaultResourcePolicyID == nil {
		return nil, 0, fmt.Errorf("resource %d has no inline access policy", resourceID)
	}

	return parent, *parent.DefaultResourcePolicyID, nil
}

// policyRulesFromModel converts the planned rule entries into the
// set-endpoint payload. RuleID is deliberately left nil on every entry: the
// endpoint deletes rules whose ruleId is absent from the body and mints new
// ids, so echoing the GET-decoded ids would need an extra GetResourcePolicy
// per write and would keep old rows — with their lower, possibly recycled
// ids — interleaved with fresh inserts. The policy read-back has no ORDER BY
// and follows rowid order, so with no echoed ids every row is a fresh insert
// in body order and Read reproduces this list's order exactly; echoing ids
// would risk a read-back order that differs from the config's list order and
// a perpetual diff on the ordered rules attribute.
func policyRulesFromModel(rules []resourcePolicyRulesRuleModel) []client.ResourcePolicyRule {
	out := make([]client.ResourcePolicyRule, 0, len(rules))
	for _, rule := range rules {
		out = append(out, client.ResourcePolicyRule{
			Enabled:  rule.Enabled.ValueBoolPointer(),
			Priority: rule.Priority.ValueInt32(),
			Action:   rule.Action.ValueString(),
			Match:    rule.Match.ValueString(),
			Value:    rule.Value.ValueString(),
		})
	}
	return out
}

// policyRulesFromAPI maps the policy's server rules back into state, in the
// order the server returned them. RuleID is ephemeral and never stored: the
// set endpoint mints fresh ids on every write, so persisting it would drive
// diffs no config can satisfy. A nil Enabled (the GET response always
// carries it, but the struct is shared with the request direction) reads as
// the DB default, true.
func policyRulesFromAPI(rules []client.ResourcePolicyRule) []resourcePolicyRulesRuleModel {
	out := make([]resourcePolicyRulesRuleModel, 0, len(rules))
	for _, rule := range rules {
		enabled := true
		if rule.Enabled != nil {
			enabled = *rule.Enabled
		}
		out = append(out, resourcePolicyRulesRuleModel{
			Action:   types.StringValue(rule.Action),
			Match:    types.StringValue(rule.Match),
			Value:    types.StringValue(rule.Value),
			Priority: types.Int32Value(rule.Priority),
			Enabled:  types.BoolValue(enabled),
		})
	}
	return out
}
