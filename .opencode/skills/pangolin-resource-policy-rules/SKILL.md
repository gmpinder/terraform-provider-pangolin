---
name: pangolin-resource-policy-rules
description: Terraform `resource "pangolin_resource_policy_rules"` — `provider/resource_resource_policy_rules.go`, whole-list set semantics on a resource's inline policy (`POST /resource-policy/{id}/rules`), policy-id recycling (`resource_policy_nice_id` is the stable anchor), no `ruleId` echo, `apply_rules` dual ownership, raw-mode (`tcp`/`udp`) parent rejection, `pangolin_rule` overlap.
metadata:
  provider-object: pangolin_resource_policy_rules (resource form)
---

# pangolin_resource_policy_rules resource

Manages the access-rule set of a `pangolin_resource`'s auto-created inline access policy as one list attribute: `rules` plus the policy's `apply_rules` flag, posted whole on every write. Implemented in `provider/resource_resource_policy_rules.go`, registered as `NewResourcePolicyRulesResource` at `provider/provider.go:94`. The instance's `id` IS the parent resource id — that is also the import identifier.

## Attributes

- Required: `resource_id` (Int64, `RequiresReplace` `:68-:74`), `apply_rules` (Bool `:75-:78` — dual ownership, below), `rules` (ListNested `:79-:120`).
- Rule entries: `action` (`OneOf` ACCEPT/DROP/PASS `:84-:90`), `match` (the eight API categories `:91-:97`), `value` (`LengthAtLeast(1)` `:98-:104`), `priority` (Int32, `AtLeast(0)` `:105-:111`), `enabled` (Optional+Computed, default `true` `:112-:117`).
- Computed: `id` (parent resource id), `resource_policy_id` (numeric policy id — **recycles**, not stable), `resource_policy_nice_id` (the stable anchor) `:121-:128`.

## Set semantics

- Every Create/Update posts the WHOLE list in one call to `POST /resource-policy/{policyId}/rules`; the server deletes every existing rule absent from the body and inserts the rest (`pangolin@1.28.3` `server/routers/policy/setResourcePolicyRules.ts:182-259`). An empty list clears the policy's rules.
- Rule ids never enter state: the provider deliberately does not echo `ruleId` (`policyRulesFromModel` `:380-402`). The policy read-back has no ORDER BY (`getResourcePolicy.ts:144-154` — rowid order), so with no echoed ids every row is a fresh insert in body order and Read reproduces the config's list order exactly; echoing ids would interleave old rows — with recycled ids — and risk a perpetual diff on the ordered list.

## Policy resolution and identity

- The inline policy is resolved on every operation: `GET /resource/{id}` → `defaultResourcePolicyId` (`resolveInlinePolicy` `:359-378`; Read `:210-214`).
- The server recycles numeric policy ids after deletion, so `resource_policy_id` is not stable across a parent recreate; `resource_policy_nice_id` is the stable anchor (descriptions `:121-128`).

## apply_rules dual ownership

- The flag has two owners: this resource's `apply_rules` and `pangolin_resource.apply_rules` (`provider/resource_resource.go:648-658`; re-anchored 2026-12-24 — the auth wave shifted the block). `GET /resource/{id}` merges the policy value into the resource row, so pinning different values in both constructs is a perpetual diff — manage it in exactly one place (description `:75-78`).

## Operations and endpoints

- Create: resolve parent → `SetResourcePolicyRules` (`internal/client/resource_policy.go:127-138`) → re-read the policy for `nice_id` (`:167-175`).
- Read: parent → policy → rules; a parent or policy 404 removes state with a `tflog.Warn` (`:189-235`).
- Update: full replace; the computed policy fields carry over from state (`:246-278`).
- Delete: **clears** the rule set — posts `applyRules=false` + empty rules (`:324`, rationale `:280-298`) rather than removing state only; a parent/policy already gone answers 404 and is tolerated (`:307-333`).
- Import: bare parent resource id (`:336-351`; `examples/resources/pangolin_resource_policy_rules/import.sh`).
- Error titles: `Error creating/reading/updating/deleting resource policy rules`.

## Pitfalls

- **Never manage both constructs on one http/ssh/rdp/vnc parent**: `pangolin_rule` and this resource write the SAME rule table, and each whole-list write deletes the rules the other created (description `:59`; the 2026-12-24 rewrite moved the overlap warning out of the `rules` description `:81`). `pangolin_rule` rejects non-http/ssh/rdp/vnc parents; this resource is the only surface for inference parents.
- **Raw-mode parents are rejected client-side**: tcp/udp fail in `resolveInlinePolicy` (`:369-371`) — the server accepts policy rules on raw-mode resources but nothing enforces them for raw traffic.
- The test token needs the `getResourcePolicy`/`setResourcePolicyRules` actions; they are baked into the gold fixture (121 actions) — provision via `make api` + `make test-save-gold` (see `provider-test-env`).

## References

- `reference/internals.md` — attribute/schema map, client methods, server set-endpoint behavior, spec anchors, literal error strings, acceptance tests, examples; all cited `path:line`.

## See also

- `pangolin-resource` — the parent; carries the twin `apply_rules` attribute.
- `pangolin-rule` — the overlapping per-rule construct (same table; never both on one parent; its mode guard is this resource's mirror).
- `provider-test-env` — fixture-key provisioning for the two policy actions.