---
name: pangolin-rule
description: Terraform `resource "pangolin_rule"` — `provider/resource_rule.go`, the `action`/`match` enums, per-category `value` shapes (`Invalid region ID provided`), the parent `mode` guard (`Invalid parent resource `mode``; http/ssh/rdp/vnc only, inference parents → `pangolin_resource_policy_rules`), `Error reading rule`, `Expected resource_id to be a non-negative integer`, the `resource_id/rule_id` import dialect, rules past the 1000-rule page.
metadata:
  provider-object: pangolin_rule (resource form)
---

# pangolin_rule resource

Manages a block/allow rule attached to a `pangolin_resource`: take `action` on `value` when the request matches the `match` category, evaluated in `priority` order (lower first) with disabled rules skipped — upstream confirms both (anchors in `reference/internals.md`). Implemented in `provider/resource_rule.go`, registered in `Resources()` at `provider/provider.go:93`. **No rule data source** (`DataSources()` at `provider/provider.go:105` registers role, site, ai-provider only).

## Attributes

- Required: `resource_id` (Int64, `RequiresReplace` `:63`), `action` (`OneOf("ACCEPT","DROP","PASS")` `:70`), `match` (`OneOf` of the eight API categories `CIDR/IP/PATH/COUNTRY/COUNTRY_IS_NOT/ASN/REGION/METHOD` `:77`), `value` (`LengthAtLeast(1)` `:84`), `priority` (Int32, `AtLeast(0)` `:91`).
- Optional+Computed: `enabled` (default `true` `:97`, described at `:98`).
- Computed: `id` (Int64 — wire key `ruleId`, described at `:54`).

## How a rule takes effect

- Scope is the URL, not the body: `resource_id` is a path parameter (`internal/client/rule.go:25`); the JSON body never mentions the resource.
- The parent gates rules entirely: `apply_rules` on `pangolin_resource` (`provider/resource_resource.go:618`) — and it `ConflictsWith` the proxy fields (`:623`), so a proxy-mode resource cannot use rules at all.
- **The parent's `mode` gates the rule**: Create and Update reject parents outside `http`/`ssh`/`rdp`/`vnc` before the API write (`provider/resource_rule.go:127-148`, `:229-249`; helper `ruleParentModeAllowed` `:355-362`; server analogue 400 `Cannot create rule for non-http resource`, `pangolin@1.28.3` `createResourceRule.ts:132-139`) with the title `Invalid parent resource `mode``. Inference parents → `pangolin_resource_policy_rules`; on http/ssh/rdp/vnc parents the two constructs write the SAME rule table and each whole-list write deletes the other's rules — never manage both on one parent.

## Operations and endpoints

- Create: one call, `PUT /resource/{resource_id}/rule` (`internal/client/rule.go:24-:26`); `id` comes back in the response (`provider/resource_rule.go:164`).
- Read: **no singular GET endpoint** — `GetRule` (`:92`) pages `GET /resource/{resource_id}/rules` via `ListRules` (`internal/client/rule.go:53-:90`), scans for the id (compare `:99`); a miss is a `NotFoundError` (`:103`) Read turns into state removal.
- Update: `POST /resource/{resource_id}/{rule_id}` (`:259`), response discarded, `id` re-taken from state (`:265`).
- Delete: `DELETE /resource/{resource_id}/{rule_id}` (`internal/client/rule.go:107-:108`).
- Import identifier: `resource_id/rule_id` — `ImportState` (`:288-:321`) splits on `/`, parses each half through `parseRuleImportPart` (`:301`, `:310`; helper `:327-:348`, ASCII digits only), seeds both roots (`:319`, `:320`).

## Pitfalls

- **Values are validated per category, upstream**: `getResourceRuleValueValidationError` (`pangolin@1.26.0` `server/lib/validators.ts:121-:154`) rejects values the category cannot parse and the provider has no equivalent, so a bad value surfaces as `API error (400)` with the upstream message (observed: `Invalid region ID provided`; the shapes and the failed `REGION` trap are in `reference/internals.md`). Only the missing validator remains open.
- **Import: dialect `resource_id/rule_id`, parent first, digits only**: `ImportState` (`:288-:321`) seeds both roots (`:319`, `:320`); halves parse through `parseRuleImportPart` (`:327`, ASCII digits only — `-5`/`+5`/`1e3` fail with `Expected resource_id to be a non-negative integer. Got: "-5"` `:334`); an unimported `pangolin_resource` leaves `resource_id` unknown so `RequiresReplace()` (`:63`) destroys the just-imported rule — import the parent first (`docs/resources/rule.md:82-:93`). Round-trip tested (`provider/resource_rule_test.go:69-:79`); harness precedence in `reference/internals.md`.
- `enabled` is always serialized: the wire field is a plain `bool` with no `omitempty` (`internal/client/rule.go:17`), so the default `true` ships even if you never set it.
- **Resolved — don't re-report**: `ListRules` paging, 404 tolerance, the `resourceId: null` guard, import tested with the `id` pinned (`provider/resource_rule_test.go:32`), widened `match` enum, normalized `Error … rule` titles, digit-only parsing, `## Import` docs — anchors in `reference/internals.md`.

## References

- `reference/internals.md` — attribute/schema map, endpoint-to-spec comparison, the parent mode guard, literal error strings, import dialect, docs drift, upstream list-response behavior, acceptance-test coverage, and the per-category `value` validators upstream runs; all cited `path:line`.

## See also

- `pangolin-resource` — the parent that carries `apply_rules` and supplies `resource_id`.
- `pangolin-resource-policy-rules` — the sibling for inference parents; the overlap hazard on http/ssh/rdp/vnc parents (same rule table — never manage both on one parent).
- `pangolin-target` — the other object hanging off the same resource.
