---
name: pangolin-rule
description: Terraform `resource "pangolin_rule"` — `provider/resource_rule.go`, the `action`/`match` enums, per-category `value` shapes (`Invalid region ID provided`), `Error reading rule`, `Expected resource_id to be a non-negative integer`, the `resource_id/rule_id` import dialect, rules past the 1000-rule page.
metadata:
  provider-object: pangolin_rule (resource form)
---

# pangolin_rule resource

Manages a block/allow rule attached to a `pangolin_resource`: take `action` on `value` when the request matches the `match` category, evaluated in `priority` order (lower first) with disabled rules skipped — upstream confirms both (citation in `reference/internals.md`). Implemented in `provider/resource_rule.go`, registered in `Resources()` at `provider/provider.go:93`. There is **no rule data source** — `DataSources()` (`provider/provider.go:98`) registers only role and site.

## Attributes

- Required: `resource_id` (Int64, `RequiresReplace` `:63`), `action` (`OneOf("ACCEPT","DROP","PASS")` `:70`), `match` (`OneOf` of the eight API categories `CIDR/IP/PATH/COUNTRY/COUNTRY_IS_NOT/ASN/REGION/METHOD` `:77`), `value` (`LengthAtLeast(1)` `:84`), `priority` (Int32, `AtLeast(0)` `:91`).
- Optional+Computed: `enabled` (default `true` `:97`, described at `:98`).
- Computed: `id` (Int64 — wire key `ruleId`, described at `:54`).

## How a rule takes effect

- Scope is the URL, not the body: `resource_id` is a path parameter (`internal/client/rule.go:24`); the JSON body never mentions the resource.
- The parent gates rules entirely: `apply_rules` on `pangolin_resource` (`provider/resource_resource.go:295`) — and it `ConflictsWith` the proxy fields (`:300`), so a proxy-mode resource cannot use rules at all.

## Operations and endpoints

- Create: one call, `PUT /resource/{resource_id}/rule` (`internal/client/rule.go:23-:25`); `id` comes back in the response (`:141`).
- Read: **there is no singular GET endpoint**. `GetRule` (`:91`) pages `GET /resource/{resource_id}/rules` via `ListRules` (`internal/client/rule.go:52-:89`) and scans the full list for the id (compare `:98`); a miss is now a `NotFoundError` (`:102`) that Read turns into state removal.
- Update: `POST /resource/{resource_id}/{rule_id}` (`:214`), response discarded, `id` re-taken from state (`:220`).
- Delete: `DELETE /resource/{resource_id}/{rule_id}` (`internal/client/rule.go:106-:107`).
- Import identifier: `resource_id/rule_id` — `ImportState` (`:243-:276`) splits on `/`, parses each half through `parseRuleImportPart` (`:256`, `:265`; helper at `:278-:297`, ASCII digits only), seeds `resource_id` (`:274`) and `id` (`:275`).

## Pitfalls

- **Values are validated per category, upstream**: `getResourceRuleValueValidationError` (`pangolin@1.26.0` `server/lib/validators.ts:121-:154`) rejects values the category cannot parse, and the provider has no equivalent, so a bad value surfaces as `API error (400)` with the upstream message (observed: `Invalid region ID provided`) — the trap that made a `REGION` fixture with `value = "US"` fail. The shapes are now documented in user prose (`docs/resources/rule.md:63`, from `provider/resource_rule.go:82`), so only the missing validator remains open — details in `reference/internals.md`.
- **Import: dialect `resource_id/rule_id`, parent first, digits only**: `ImportState` (`:243-:276`) splits on `/` and seeds both roots (`:274`, `:275`); halves parse through `parseRuleImportPart` (`:278`, ASCII digits only — `-5`/`+5`/`1e3` fail with `Expected resource_id to be a non-negative integer. Got: "-5"` `:284`); an unimported `pangolin_resource` leaves `resource_id` unknown so `RequiresReplace()` (`:63`) destroys the just-imported rule — `docs/resources/rule.md:82-:93` imports the parent first. `TestAccRule_Basic` step 3 (`provider/resource_rule_test.go:56-:66`) covers the round-trip; harness precedence and helpers in `reference/internals.md`.
- `enabled` is always serialized: the wire field is a plain `bool` with no `omitempty` (`internal/client/rule.go:16`), so the default `true` ships even if you never set it.
- **Resolved — don't re-report**: `ListRules` paging (`internal/client/rule.go:52-:89` loops `?limit=&offset=` pages at the exported `RULE_PAGE_SIZE` 100 (`:21`), offset advancing by items returned (`:85`), terminating **only on an empty page** (`:77-:79`) with a duplicate-page guard (`:64-:69`) per `openapi.yaml:5279-:5288` limit/offset params — rules past the default first page no longer scan-miss into `NotFoundError` `:102`); 404 tolerance (Read warns via `tflog.Warn` and removes state `provider/resource_rule.go:155-:174`, Delete quiet `:234`); `resourceId: null` guard (`:188-:190`); import tested with `id` pinned (`testAccRuleIDUnchanged` `provider/resource_rule_test.go:104`); published examples (incl. `resource_disabled.tf`), widened `match` enum, all attribute descriptions, normalized `Error … rule` titles (`:137`, `:177`, `:216`, `:238`), `## Import` docs section (`docs/resources/rule.md:75-:119`), dialect in the resource description (`:50`), digit-only parsing, test helpers — details in `reference/internals.md`.

## References

- `reference/internals.md` — attribute/schema map, endpoint-to-spec comparison, literal error strings, import dialect, docs drift, upstream list-response behavior, acceptance-test coverage, and the per-category `value` validators upstream runs; all cited `path:line`.

## See also

- `pangolin-resource` — the parent that carries `apply_rules` and supplies `resource_id`.
- `pangolin-target` — the other object hanging off the same resource.
