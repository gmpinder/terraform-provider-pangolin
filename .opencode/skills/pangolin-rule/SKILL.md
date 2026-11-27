---
name: pangolin-rule
description: Terraform `resource "pangolin_rule"` — `provider/resource_rule.go`, the `action`/`match` enums, per-category `value` shapes (`Invalid region ID provided`), `Error reading rule`, `Expected resource_id to be a non-negative integer`, the `resource_id/rule_id` import dialect, rules past the 1000-rule page.
metadata:
  provider-object: pangolin_rule (resource form)
---

# pangolin_rule resource

Manages a block/allow rule attached to a `pangolin_resource`: take `action` on `value` when the request matches the `match` category, evaluated in `priority` order (lower first) with disabled rules skipped — upstream confirms both (citation in `reference/internals.md`). Implemented in `provider/resource_rule.go`, registered in `Resources()` at `provider/provider.go:93`. There is **no rule data source** — `DataSources()` (`provider/provider.go:98`) registers only role and site.

## Attributes

- Required: `resource_id` (Int64, `RequiresReplace` `:62`), `action` (`OneOf("ACCEPT","DROP","PASS")` `:69`), `match` (`OneOf` of the eight API categories `CIDR/IP/PATH/COUNTRY/COUNTRY_IS_NOT/ASN/REGION/METHOD` `:76`), `value` (`LengthAtLeast(1)` `:83`), `priority` (Int32, `AtLeast(0)` `:90`).
- Optional+Computed: `enabled` (default `true` `:96`, described at `:97`).
- Computed: `id` (Int64 — wire key `ruleId`, described at `:53`).

## How a rule takes effect

- Scope is the URL, not the body: `resource_id` is a path parameter (`internal/client/rule.go:20`); the JSON body never mentions the resource.
- The parent gates rules entirely: `apply_rules` on `pangolin_resource` (`provider/resource_resource.go:295`) — and it `ConflictsWith` the proxy fields (`:300`), so a proxy-mode resource cannot use rules at all.

## Operations and endpoints

- Create: one call, `PUT /resource/{resource_id}/rule` (`internal/client/rule.go:19-21`); `id` comes back in the response (`:140`).
- Read: **there is no singular GET endpoint**. `GetRule` lists `GET /resource/{resource_id}/rules` and scans for the id (`internal/client/rule.go:55`, `:61`); a miss is now a `NotFoundError` (`internal/client/rule.go:65`) that Read turns into state removal.
- Update: `POST /resource/{resource_id}/{rule_id}` (`:191`), response discarded, `id` re-taken from state (`:197`).
- Delete: `DELETE /resource/{resource_id}/{rule_id}` (`internal/client/rule.go:69-70`).
- Import identifier: `resource_id/rule_id` — `ImportState` (`:216-:249`) splits on `/`, parses each half through `parseRuleImportPart` (`:229`, `:238`; helper at `:255-:270`, ASCII digits only), seeds `resource_id` (`:247`) and `id` (`:248`).

## Pitfalls

- **Values are validated per category, upstream**: `getResourceRuleValueValidationError` (`pangolin@1.26.0` `server/lib/validators.ts:121-:154`) rejects values the category cannot parse, and the provider has no equivalent, so a bad value surfaces as `API error (400)` with the upstream message (observed: `Invalid region ID provided`) — the trap that made a `REGION` fixture with `value = "US"` fail. The shapes are now documented in user prose (`docs/resources/rule.md:63`, from `provider/resource_rule.go:81`), so only the missing validator remains open — details in `reference/internals.md`.
- **Import is fixed AND tested**: `ImportState` (`:216-:249`) splits `resource_id/rule_id` and seeds both roots (`:247`, `:248`); `TestAccRule_Basic` step 3 (`provider/resource_rule_test.go:55-:65`) imports it via `ImportStateIdFunc: testAccRuleImportIdentifier(...)` (`:64`) — the ids only exist at runtime, so the func wins over `ImportStateId` and the harness default `Primary.ID` (precedence in `reference/internals.md`). `testAccRuleIDUnchanged` (`:102`) pins the id across steps, so a silent destroy+recreate now fails.
- **Import needs the parent too**: an unimported `pangolin_resource` leaves `pangolin_resource.example.id` unknown, so the rule's `resource_id` mismatches state and `RequiresReplace()` (`:62`) destroys the just-imported rule. `docs/resources/rule.md:79-:109` imports the parent first (comment `:81`); `import.sh` runs two commands, parent first (`:115-:116`).
- **Import rejects non-digit ids**: `parseRuleImportPart` (`:255`) accepts only ASCII digits, so `-5`, `+5`, `1e3` fail with `Expected resource_id to be a non-negative integer. Got: "-5"` (`:256`) instead of seeding a negative id that Read would send to `GET /resource/-5/rules` (`internal/client/rule.go:42`); the message quotes the offending half, matching `provider/resource_role.go:184`.
- **Rules past 1000 now read as gone**: `ListRules` sends no `limit`/`offset` (`internal/client/rule.go:43`) and the API defaults `limit` to `'1000'` (`openapi.yaml:5279`), so a rule outside the first page hits the scan-miss `NotFoundError` (`internal/client/rule.go:65`) — Read removes state, warns, and the next plan recreates the rule (duplicate churn, not a hard failure).
- **Policy-inherited rules report `resourceId: null`**: upstream hardcodes it (`listResourceRules.ts:54`), but Read now guards the assignment (`:165-:167`) so the state value survives; without the guard the next plan trips `RequiresReplace()` on `resource_id` (`+ resource_id = 22 # forces replacement`). Residual: none — import is exercised by `TestAccRule_Basic` step 3.
- **404 tolerance now present**: Read removes state and logs `tflog.Warn` ("Rule %d of resource %d was deleted out-of-band, removing it from state" with structured ids, `provider/resource_rule.go:155-:174`); Delete returns quietly on not-found (`:234`). Both not-found channels — HTTP 404 via `internal/client/client.go` `NotFoundError`/`IsNotFound`, and the `GetRule` scan miss (`internal/client/rule.go:65`) — share the one `NotFoundError` signal.
- `enabled` is always serialized: the wire field is a plain `bool` with no `omitempty` (`internal/client/rule.go:16`), so the default `true` ships even if you never set it.
- **Already handled — don't re-report**: published examples (incl. `resource_disabled.tf`), widened `match` enum, `resource_id`/`enabled`/`id`/`action`/`value` descriptions (the last two now enumerate their values and per-category shapes), normalized `Error … rule` titles (`:136`, `:154`, `:193`, `:211`), the `## Import` docs section (`docs/resources/rule.md:73-:117`, parent-first), the dialect stated in the resource description (`:49`, rendering at `docs/resources/rule.md:11`), digit-only import parsing, and the import/id-pinning test helpers (`provider/resource_rule_test.go:102`, `:142`); details in `reference/internals.md`.

## References

- `reference/internals.md` — attribute/schema map, endpoint-to-spec comparison, literal error strings, import dialect, docs drift, upstream list-response behavior, acceptance-test coverage, and the per-category `value` validators upstream runs; all cited `path:line`.

## See also

- `pangolin-resource` — the parent that carries `apply_rules` and supplies `resource_id`.
- `pangolin-target` — the other object hanging off the same resource.
