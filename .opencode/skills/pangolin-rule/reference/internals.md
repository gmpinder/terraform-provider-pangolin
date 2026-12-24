# pangolin_rule resource internals

All citations are workspace-relative `path:line`. Claims from pinned reference repos are labelled `terraform-plugin-framework@v1.19.0`, `pangolin@1.26.0`, and `pangolin@1.28.3` (the mode-guard and set-endpoint claims added 2026-12-17 are 1.28.3).

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_rule"` at `provider/resource_rule.go:45`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewRuleResource` at `provider/resource_rule.go:26`; markers `var _ resource.Resource = &ruleResource{}` (`:23`) and `var _ resource.ResourceWithImportState = &ruleResource{}` (`:24`); client struct `ruleResource` at `:30-32`.
- Model `ruleResourceModel` at `:34-42`; fields at `:35-41`: `ID`/`ResourceID` (`Int64`), `Action`/`Match`/`Value` (`String`), `Priority` (`Int32`), `Enabled` (`Bool`).
- Registered `NewRuleResource,` in `Resources()` at `provider/provider.go:93` (`Resources()` signature `:86`; the sibling `NewResourcePolicyRulesResource,` sits right after it at `:94`). `DataSources()` (`provider/provider.go:105`, re-anchored 2026-12-17) registers `NewRoleDataSource,` (`:107`), `NewSiteDataSource,` (`:108`), and `NewAiProviderDataSource,` (`:109`) — rules have no data source, matching `docs/data-sources/` which contains `site.md`, `role.md`, and `ai_provider.md`.
- Schema description at `provider/resource_rule.go:50` — the long-form intro ("Manages a Pangolin rule: a single block-list entry ...", rewritten 2026-12-24; format: `provider-schema-descriptions` skill). It covers the parent-first import requirement but no longer spells the `resource_id/rule_id` identifier form (the 2026-12-17 wording did; before that it cited a source-tree path, a dead reference on the published Registry) — the dialect lives in the `## Import` section (`docs/resources/rule.md:75-:119`) and the ImportState error message (`:294-:297`). It renders verbatim at `docs/resources/rule.md:6` (frontmatter) and `docs/resources/rule.md:11`; the schema is a flat attribute map, no nested attributes anywhere in the file.

## Attribute schema (`provider/resource_rule.go`)

| tfsdk | Go field | schema entry | req / computed | description | validators / modifiers |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` `:52` | `Computed: true` `:53` | `:54` "The rule's identifier assigned by Pangolin. It is unique within its parent resource." | `int64planmodifier.UseStateForUnknown()` `:56` |
| `resource_id` | `ResourceID` | Int64 `:59` | `Required: true` `:60` | `:61` "The ID of the parent `pangolin_resource`. Changing this value recreates the rule. The parent's `mode` must be `http`, `ssh`, `rdp`, or `vnc`; for `inference` parents, use `pangolin_resource_policy_rules`." (mode-guard text added 2026-12-17; reworded 2026-12-24) | `int64planmodifier.RequiresReplace()` `:63` |
| `action` | `Action` | String `:66` | Required `:67` | `:68` "The action to perform on a match. One of `ACCEPT`, `DROP`, or `PASS`." (enumerates, matching `:70`) | `stringvalidator.OneOf("ACCEPT", "DROP", "PASS")` `:70` |
| `match` | `Match` | String `:73` | Required `:74` | `:75` lists all eight categories | `stringvalidator.OneOf("CIDR", "IP", "PATH", "COUNTRY", "COUNTRY_IS_NOT", "ASN", "REGION", "METHOD")` `:77` |
| `value` | `Value` | String `:80` | Required `:81` | `:82` enumerates the per-category shapes (CIDR, IP, URL glob for `PATH`, country code for `COUNTRY`/`COUNTRY_IS_NOT`, United Nations region code for `REGION`, ASN `AS<n>`/`ALL`/`AS0`, HTTP method list for `METHOD`) — matches the upstream switch below, still no validator here | `stringvalidator.LengthAtLeast(1)` `:84` |
| `priority` | `Priority` | Int32 `:87` | Required `:88` | `:89` "The priority to evaluate the rules. Lower number is evaluated first." | `int32validator.AtLeast(0)` `:91` |
| `enabled` | `Enabled` | Bool `:94` | `Optional: true` `:95` + `Computed: true` `:96` | `:98` "Whether the rule is enabled. Defaults to `true`. A disabled rule is stored but not evaluated." | `Default: booldefault.StaticBool(true)` `:97` |

No `ConflictsWith`, `AlsoRequires`, or `path.Expressions` appears in the file (grep → zero hits): unlike `pangolin_resource` there are no expression groups and no empty-validator traps.

## Operation signatures

Metadata `provider/resource_rule.go:45`, Schema `:48`, Configure `:104`, Create `:118`, Read `:168`, Update `:219`, Delete `:269`, ImportState `:288` (present, backed by the `ResourceWithImportState` marker at `:24`). Re-anchored 2026-12-17: the parent mode guard (+23 lines inside Create, +22 inside Update) shifted every citation below old `:127`.

## Parent mode guard (added 2026-12-17)

- Create guard: comment `:127-:131`, parent fetch `GetResource` `:132` (failure → `Error creating rule` `:134`), mode extraction `:138-:141`, rejection `:142-:148` — title `Invalid parent resource `mode`` `:144`, message "the parent resource's `mode` must be one of `http`, `ssh`, `rdp`, or `vnc` to manage `pangolin_rule`; got `%s`" `:145`.
- Update guard: symmetric, `:229-:249` (comment `:229-:232`, fetch `:233`, rejection `:243-:249`); unreachable through configuration (parent `mode` is `RequiresReplace` on `pangolin_resource`) but guards a parent whose mode drifted out-of-band.
- Helper: `ruleParentModeAllowed` `:350-:362` — the switch `:356-:361` allows exactly `http`/`ssh`/`rdp`/`vnc`.
- Server analogue: `pangolin@1.28.3` `server/routers/resource/createResourceRule.ts:132-139` — `if (!["http", "ssh", "rdp", "vnc"].includes(resource.mode))` answers 400 `Cannot create rule for non-http resource`; the provider turns that into a named diagnostic BEFORE the write reaches the API.
- User prose: the `resource_id` description `:61` carries the constraint (renders at `docs/resources/rule.md:64`); inference parents are pointed at `pangolin_resource_policy_rules`.
- Overlap hazard: on http/ssh/rdp/vnc parents `pangolin_rule` and `pangolin_resource_policy_rules` write the SAME rule table, and the set endpoint deletes every rule absent from its body (`pangolin@1.28.3` `server/routers/policy/setResourcePolicyRules.ts:192-217`) — each construct's whole-list write removes the other's rules; never manage both on one parent.
- Tested: `TestAccRule_ModeGuard` (`provider/resource_rule_test.go:131-:156`) — an inference parent (builder `:270`, `mode = "inference"` `:280`) must fail `ExpectError` with the regexp `(?i)mode.{0,200}(http|ssh|rdp|vnc)` `:140`, which the server's mode-less 400 never matches, so a missing guard fails on the mismatch instead of hiding behind the API error (comment `:115-:130`).

## Literal error strings

| site | title | message |
|---|---|---|
| `provider/resource_rule.go:111` | `Unexpected Resource Configure Type` | `Expected *client.Client, got: %T` |
| `:144`, `:245` | `Invalid parent resource `mode`` | "the parent resource's `mode` must be one of `http`, `ssh`, `rdp`, or `vnc` to manage `pangolin_rule`; got `%s`" (`:145`, `:246`) — mode guard, added 2026-12-17 |
| `:160` | `Error creating rule` | `err.Error()` |
| `:200` | `Error reading rule` | `err.Error()` |
| `:261` | `Error updating rule` | `err.Error()` |
| `:283` | `Error deleting rule` | `err.Error()` — titles are now house-consistent (`Error … rule` across all four) |
| `:294-:297` | `Unexpected Import Identifier` | `Expected import identifier with format: resource_id/rule_id. Got: %q` |
| `:303-:306`, `:312-:315` | `Unexpected Import Identifier` | body is `err.Error()` (`:305`, `:314`) from `parseRuleImportPart`: `Expected resource_id to be a non-negative integer. Got: %q` / `Expected rule_id …` (format string at `:334`, carrying a sanctioned `//nolint:staticcheck` `:328-:333`) |
| `internal/client/rule.go:103` | — (thrown `NotFoundError`) | `failed to get rule %d on resource %d` |
| `internal/client/client.go:204-:206` | — | HTTP 404 → `NotFoundError` (`Error()` renders `API error (404): %s` at `:50-:55`) |
| `internal/client/client.go:208-:210` | — | `API error (%d): %s` for every other non-2xx |
| `internal/client/client.go:217-:219` | — | `API failure: %s` for envelope-level failure |

## Create flow (`:118-:166`)

- The mode guard precedes the write (`:127-:148`, see §Parent mode guard).
- `:150` `rule := &client.Rule{` assigns only `Action`/`Match`/`Value`/`Priority`/`Enabled` (last at `:155` `Enabled: data.Enabled.ValueBool()`); `ID`/`ResourceID` stay nil so their `omitempty` pointers are absent from the body.
- `:158` `createdRule, err := r.client.CreateRule(data.ResourceID.ValueInt64(), rule)`; failure adds `:160` then returns.
- `:164` `data.ID = types.Int64PointerValue(createdRule.ID)`; `:165` `resp.State.Set`.
- Exactly one rule WRITE per create — no second write, no conditional sub-calls, and **no `IsUnknown()` backfill anywhere in the file** (contrast `provider/resource_resource.go:755-:791`, `resourceSettleCreated`); the mode guard's `GetResource` `:132` is a read.

## Read flow (`:168-:217`)

- `:176` `rule, err := r.client.GetRule(data.ResourceID.ValueInt64(), data.ID.ValueInt64())`; a `client.IsNotFound(err)` branch (`:178`) builds the structured id map (`:181-:184`), logs `tflog.Warn` "Rule %d of resource %d was deleted out-of-band, removing it from state" (`:188-:196`, message at `:191`, structured ids `rule_id`/`resource_id`) and calls `resp.State.RemoveResource(ctx)` (`:197`); other failures add `:200` `Error reading rule` (state kept).
- `:204-:214` reassign **all seven** model fields from the response, including `data.ID` (`:204`) and `data.ResourceID = types.Int64PointerValue(rule.ResourceID)` (`:212`) — but the assignment is guarded by `if rule.ResourceID != nil` (`:211-:213`, comment `:209-:210`), so a list item carrying `resourceId: null` leaves the state value untouched instead of nulling it.
- No conditional sub-fetches (contrast `pangolin_resource` guards at `:971`/`:986`). `:216` `resp.State.Set`.

## Update flow (`:219-:267`)

- The mode guard precedes the write (`:229-:249`, see §Parent mode guard).
- `:251` request struct (same five fields, `Enabled` at `:256`).
- `:259` `_, err := r.client.UpdateRule(data.ResourceID.ValueInt64(), state.ID.ValueInt64(), rule)` — response discarded with `_`, so post-update values come from the plan, not the API.
- `:261` `Error updating rule`; `:265` `data.ID = state.ID`; `:266` `resp.State.Set`.
- Note: `id` already carries `UseStateForUnknown()` (`:56`), which makes the manual `:265` redundant-but-harmless.

## Delete flow (`:269-:286`)

- `:277` `err := r.client.DeleteRule(data.ResourceID.ValueInt64(), data.ID.ValueInt64())`; `:283` adds `Error deleting rule`.
- `DeleteResponse` in this framework version exposes only `State`/`Identity`/`Private`/`Diagnostics` (`terraform-plugin-framework@v1.19.0` `resource/delete.go:38-59`) — there is no `Delete()` opt-out helper. The framework itself clears state only when the handler added no error: `terraform-plugin-framework@v1.19.0` `internal/fwserver/server_deleteresource.go:127-129` ("No provider defined Delete errors detected, ensuring State and Private are cleared" → `deleteResp.State.RemoveResource(ctx)`).
- Consequence now exploited: HTTP 404 arrives as `NotFoundError` (`internal/client/client.go:204-:206`), `Delete` branches on `client.IsNotFound` (`:279`) and returns with no diagnostic (`:281`), so the framework clears state; the `GetRule` scan miss (`internal/client/rule.go:103`) shares the same signal.

## ImportState (`:288-:321`)

- `:291` `strings.Split(req.ID, "/")`; guard `:293` requires exactly two non-empty parts; error `:294-:297` title `Unexpected Import Identifier`, body `Expected import identifier with format: resource_id/rule_id. Got: %q` — mirrors role (`provider/resource_role.go:195-:218`).
- Each half goes through `parseRuleImportPart` (`:301` for `resource_id`, `:310` for `rule_id`); the helper (`:327-:348`) scans for ASCII digits only (`:336-:340`) before `strconv.ParseInt` (`:342`), so `-5`, `+5`, `1e3` are rejected at import instead of seeding a negative id that Read would send to `GET /resource/-5/rules` (`internal/client/rule.go:54`). Failure adds `Unexpected Import Identifier` with the helper's message (`:303-:306`, `:312-:315`; format `Expected %s to be a non-negative integer. Got: %q` at `:334`) — it quotes the offending half, matching role (`provider/resource_role.go:211`).
- Seeds **both** roots: `path.Root("resource_id")` (`:319`) and `path.Root("id")` (`:320`), so the first `Read` at `:176` calls `GetRule(resource_id, rule_id)` with real values.
- **Hazard — the parent must be imported too**: an unimported `pangolin_resource` leaves `pangolin_resource.example.id` unknown, so the rule's `resource_id` mismatches state and `RequiresReplace()` (`:63`) destroys the just-imported rule. `examples/resources/pangolin_rule/import-by-string-id.tf:1-:12` imports the parent first (comment `:1-:3`), rendering at `docs/resources/rule.md:81-:111` (re-anchored 2026-12-24 — the earlier `:79-:111` cite included the template's v1.5.0 sentence); `import.sh` runs two commands, parent first (`docs/resources/rule.md:116-:118`).
- **Tested**: `TestAccRule_Basic` step 3 (`provider/resource_rule_test.go:69-:79`) imports `pangolin_rule.test` with `ImportStateIdFunc: testAccRuleImportIdentifier("pangolin_rule.test")` (`:78`) and `ImportStateVerify: true` (`:77`).

## Wire keys and list wrapper (`internal/client/rule.go`)

- `Rule` struct `:10-18` keys: `ruleId` (`ID *int64` `:11`), `resourceId` (`ResourceID *int64` `:12`), `action` (`Action string` `:13`), `match` `:14`, `value` `:15`, `priority` `:16`, `enabled` `:17`.
- Asymmetry: the five non-pointer fields carry **no** `omitempty`, so they always serialize (sending `""`/`0` for unset values); only the two `*int64` pointers are elided when nil.
- `ListRules` (`:53-:90`) pages explicitly: exported `const RULE_PAGE_SIZE = 100` at package scope (`:22`, so test packages can mirror it without drift), query `?limit=%d&offset=%d` (`:60`), GET `:61`, advancing the offset by the items actually returned (`seen += len(page.Rules)` `:86`) until a page comes back empty (`:78-:80`) — termination is **empty-page-only**, the short-page break is gone so a server-side clamp of `limit` below the requested page size cannot truncate; a duplicate-page guard (`:68-:70`) fails with `rules endpoint ignored the offset param` if a version ignores `offset`; it decodes an anonymous wrapper at `:71-:73` with `Rules []Rule \`json:"rules"\`` (`:72`), unmarshal `:74`, `return rules, nil` `:89`. The API's `pagination` object is still dropped but paging is explicit.
- `GetRule` (`:92`) emulates a singular GET: `ListRules` at `:93`, compare `if rule.ID != nil && *rule.ID == ruleID` `:99`, return `&rule` `:100`, else `:103` `&NotFoundError{Body: "failed to get rule %d on resource %d"}` — the scan miss shares the transport's not-found signal, and the nil guard means a list item omitting `ruleId` falls through to that miss instead of panicking.
- No custom `MarshalJSON`/`UnmarshalJSON` here (contrast `internal/client/resource.go:56-88`); `UpdateRule` does decode its response into `out` (`:42`) even though the provider discards it at `:214`.

## Endpoints vs spec

| provider op | client | spec (openapi) |
|---|---|---|
| Create `:158` | `CreateRule` `:24`, `"/resource/%d/rule"` `:25`, PUT `:26` | `:10656-:10657` |
| Read `:176` | `GetRule` `:92` → `ListRules` `:53`, `"/resource/{resourceId}/rules"` `:54`, GET `:61` | `:11417-:11418` |
| Update `:259` | `UpdateRule` `:35`, `"/resource/%d/rule/%d"` `:36`, POST `:37` | path `:10987`, `post:` `:11033` |
| Delete `:277` | `DeleteRule` `:106`, path `:107`, DELETE `:108` | `delete:` `:10988` |

- `/resource/{resourceId}/rule/{ruleId}` defines only `delete` and `post` — no GET, which is why `GetRule` lists-and-scans.
- The list endpoint takes optional `limit` (query param `:11436`, default `'1000'` `:11434`) and `offset` (`:11442`, default `'0'` `:11440`); `ListRules` sends both on every page (`internal/client/rule.go:60`, `RULE_PAGE_SIZE` 100 `:22`), advances the offset by the items returned, and stops only on an empty page, so `GetRule` sees every rule of the resource, not just the first 1000.
- Grep for `/rule` in the spec yields exactly `:10656`, `:10987`, `:11417` (plus the policy path `:16965`): unlike whitelist/roles/users there are **no** `/add` or `/remove` rule endpoints, so Create/Update always replace whole objects.
- `POST /resource-policy/{resourcePolicyId}/rules` (`openapi.yaml:16965`, `post:` `:16966`) takes a batch `{applyRules: boolean, rules: [...]}` body (`applyRules` `:16986`, `rules` `:16988`, per-item required `action, match, value, priority` `:17024-:17028`, top-level required `applyRules, rules` `:17030-:17032`) with a deprecated `put:` twin at `:17060-:17064`. As of 2026-12-17 it IS implemented — by `pangolin_resource_policy_rules` (`internal/client/resource_policy.go:127-138`, `provider/resource_resource_policy_rules.go`), not by this object; the ledger rows live in `provider-defects` §Resource policy rules. `pangolin_rule` keeps its per-rule endpoints.

## Body/enum drift (`tests/env/config/openapi.yaml`)

- Create body `:10675-:10706`: `action` enum `ACCEPT/DROP/PASS` `:10679-:10682` (agrees with `:67`); `match` enum `CIDR/IP/PATH/COUNTRY/COUNTRY_IS_NOT/ASN/REGION/METHOD` `:10685-:10693`; `value` `minLength: 1` `:10696`; `priority` integer `:10697-:10698`; `enabled` boolean `:10699-:10700`; required `action, match, value, priority` `:10701-:10705`; `additionalProperties: false` `:10706`.
- Update body `:11057-:11086`: `action` enum `:11062-:11065`; `match` enum `:11068-:11076` (same eight); `value` `minLength: 1` `:11079`; required is **only** `priority` (`:11084-:11085`).
- The provider's `OneOf` at `provider/resource_rule.go:77` accepts **all eight** categories, matching both bodies — the enum drift is closed.
- Because bodies forbid extra properties, if `ID`/`ResourceID` were ever set before marshalling they would serialize as `ruleId`/`resourceId` (`internal/client/rule.go:11-:12`) and be rejected; today Create/Update leave both nil.

## Upstream list-response behavior (pinned `pangolin@1.26.0`)

- Per-rule item fields `ruleId, resourceId, action, match, value, priority, enabled` at `server/routers/resource/listResourceRules.ts:35-:41`.
- Policy-scoped items set `resourceId` to null (`:54`), reached when the resource has `resourcePolicyId === null && defaultResourcePolicyId !== null` (`:170-:172`, branch at `:177`, query `:179`).
- Items are returned sorted by ascending `priority` (`:199-:200`); response shape `{rules, pagination}` (`:66-:67`, `:204-:207`).
- Provider consequence: Read's guard at `provider/resource_rule.go:211-:213` skips the assignment when `rule.ResourceID` is nil, so the state value survives the round-trip. Without the guard the next plan trips `RequiresReplace()` on `resource_id` and Terraform reports a non-empty refresh plan (`+ resource_id = 22 # forces replacement`). Import is exercised end to end by `TestAccRule_Basic` step 3 (`provider/resource_rule_test.go:69-:79`).

## Upstream evaluation order (pinned `pangolin@1.26.0`)

- `verifySession.ts` sorts the resource's rules **ascending by `priority`** (`rules.sort((a, b) => a.priority - b.priority)` at `server/routers/badger/verifySession.ts:1644`, comment `:1643`) then walks them, **skipping disabled ones** (`if (!rule.enabled) { continue }` at `:1646-:1649`); the first matching enabled rule returns its `action` (`:1651-:1657`). This is exactly what the schema promises in user prose: `priority` at `provider/resource_rule.go:89` ("Lower number is evaluated first.") and `enabled` at `:98` ("A disabled rule is stored but not evaluated."), rendering at `docs/resources/rule.md:63` and `:69` (re-anchored 2026-12-24).

## Upstream value validation (pinned `pangolin@1.26.0`)

- `getResourceRuleValueValidationError` (`server/lib/validators.ts:121-:154`) runs a per-category switch and returns the upstream's message verbatim: `CIDR` → `isValidCIDR` / "Invalid CIDR provided" (`:126-:127`), `IP` → `isValidIP` (`:128-:129`), `PATH` → `isValidUrlGlobPattern` (`:130-:133`), `REGION` → `isValidRegionId` / "Invalid region ID provided" (`:134-:135`), `COUNTRY`/`COUNTRY_IS_NOT` → a code in `COUNTRIES` (`:136-:140`), `METHOD` → `isValidHttpMethodList` (`:141-:144`), `ASN` → `/^AS\d+$/` or `ALL`/`AS0` (`:145-:151`).
- `isValidRegionId` (`server/db/regions.ts:182-:195`) matches UN M49 ids against top-level regions and their `includes`; `021` = `regionNorthernAmerica` (`server/db/regions.ts:60-:62`), whose `countries` list covers `US` — so `value = "US"` with `match = "REGION"` is rejected, while `value = "021"` passes.
- The provider has no equivalent validator: a bad value reaches the API and surfaces as `API error (400)` (`internal/client/client.go:209`) carrying the upstream message (observed envelope: `{"data":null,"success":false,"error":true,"message":"Invalid region ID provided","status":400,"stack":null}`).
- **Re-read this session**: the shapes above are now documented in user-facing prose — `provider/resource_rule.go:82` enumerates them and renders verbatim at `docs/resources/rule.md:65` (re-anchored 2026-12-17) — but the provider still runs no per-category validator, so the SPEC-DRIFT row in the ledger stays **confirmed** (do not flip it on the docs fix alone).

## Acceptance tests

- `provider/resource_rule_test.go` has **three steps** in `TestAccRule_Basic` (`:17`, re-anchored 2026-12-17): create (`:40-:53`) asserts `action`/`match`/`value`/`priority`/`enabled` (`:45-:49`) plus `resource_id`/`id` set (`:50-:51`); update (`:54-:68`) asserts `priority = 0`, `enabled = false`, `action = ACCEPT` (`:59-:61`) and re-checks `match`/`value` (`:65-:66`); import (`:69-:79`) uses `ImportStateVerify: true` (`:77`) and `ImportStateIdFunc: testAccRuleImportIdentifier("pangolin_rule.test")` (`:78`).
- The create-time `id` pin is now `ruleID := statecheck.CompareValue(compare.ValuesSame())` (`:32`), added as a state check in both the create and the update step (`:44`, `:58`) — the old `testAccRuleIDUnchanged` helper is gone, and the pin is now a first-class `StateCheck` rather than a `TestCheckFunc` pair. `testAccRuleImportIdentifier` (`:163`) builds `resource_id/rule_id` from state (`:180`), because the ids only exist at runtime.
- Harness shapes (`terraform-plugin-testing@v1.16.0`): `TestCheckFunc` is `func(*terraform.State) error` (`helper/resource/testing.go:296`), `ImportStateIdFunc` is `func(*terraform.State) (string, error)` (`:303`); the identifier precedence is `ImportStateIdFunc` (`helper/resource/testing_new_import_state.go:69`) → `ImportStateId` (`:83`) → `resource.Primary.ID` (`:94`). State traversal is `State.Modules []*ModuleState` (`terraform/state.go:110`) → `ModuleState.Resources map[string]*ResourceState` (`:964`) → `ResourceState.Primary *InstanceState` (`:1328`) with `ID` (`:1450`) and `Attributes map[string]string` (`:1455`) — there is **no** `State.Resources` field.
- `TestAccRule_Region` (`:84`) is create-only: `action = "DROP"` (`:104`), `match = "REGION"` (`:105`), `value = "021"` (`:106`), `priority = 2` (`:107`), `id` set (`:108`).
- `TestAccRule_ModeGuard` (`:131`, added 2026-12-17) pins the parent mode guard — anchors in §Parent mode guard above.
- Fixtures: builders `testAccRuleConfigBasic` (`:188`), `testAccRuleConfigUpdated` (`:214`), `testAccRuleConfigRegion` (`:241`) randomize the parent identity via `testRandToken()`; parents use `mode = "http"` (`:198`, `:224`, `:251`) + `apply_rules = true` (`:201`, `:227`, `:254`) with subdomains `test-rules-%s` (`:199`, `:225`) and `test-rules-region-%s` (`:252`), all `domain_id = "local"` (`:200`, `:226`, `:253`), org `test-tf` via `testOrgID`. `testAccRuleConfigInferenceParent` (`:270`) is the mode-guard fixture: `mode = "inference"` (`:280`), no `apply_rules`.
- Destroy is covered: both `TestAccRule_Basic`/`TestAccRule_Region` set `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone)` (`provider/resource_rule_test.go:38`, `:98`), and `TestAccRule_Disappears` (`provider/resource_rule_disappears_test.go:49`) runs create → out-of-band delete during the state checks (`testAccDeleteOutOfBandStateCheck` call `:69`) → `ExpectNonEmptyPlan` (`:71`) → recreate, with `CheckDestroy` at `:81`. Shared machinery: `testAccCheckGoneAfterDestroy` (`provider/test_utils_test.go:61`), `testAccDeleteOutOfBandStateCheck` (`:167`); per-construct helpers `testAccDeleteRuleOutOfBand` (`resource_rule_disappears_test.go:20`, ctx-taking `issueDelete` shape), `testAccCheckRuleGone` (`:113`, calls `GetRule(context.Background(), …)` `:125`). Still uncovered: `TestAccRule_Region` is single-step and the `RequiresReplace` path (changing `resource_id`) is unexercised.
- Shared fixtures (`provider/test_utils_test.go:22-:28`): org id `test-tf` (`testOrgID` `:23`), `testToken` (`:24`), `testEmail` `admin@example.com` (`:25`), `testPassword` `Passw0rd!` (`:26`), API base `http://localhost:3003/v1` (`testURL` `:27`, comment `// Integration API port and prefix`); per-test fixture tokens via `testRandToken()` (`:52`).

## Docs vs code (`docs/resources/rule.md`)

- Description `:6`/`:11` carries the long-form intro from `provider/resource_rule.go:50` (rewritten 2026-12-24): what a rule is, the priority evaluation, the parent mode guard, the parent-first import requirement, and the `pangolin_rule`/`pangolin_resource_policy_rules` overlap warning. The `resource_id/rule_id` identifier form is documented in the `## Import` section, not the description.
- Two example blocks now render: `:15-:32` (from `examples/resources/pangolin_rule/resource.tf`) with **`action = "DROP"`** `:19` (`resource.tf:3`), `match = "CIDR"` `:20`, `value = "100.0.0.0/24"` `:21`, `priority = 1` `:22`, and a parent using `mode = "http"` `:28` + `apply_rules = true` `:31`; and `:35-:53` (from `resource_disabled.tf`) with `ACCEPT`/`PATH` `:39`/`:40`, `value = "/health"` `:41`, `enabled = false` `:43`. Both are schema-legal.
- Required list under `## Schema` `:57` = `action` `:61` (now enumerates `ACCEPT`/`DROP`/`PASS` from `provider/resource_rule.go:68`), `match` `:62` (description names all eight categories), `priority` `:63`, `resource_id` `:64` (the parent description from `:61` — since 2026-12-17 it also carries the mode guard: http/ssh/rdp/vnc only, inference parents pointed at `pangolin_resource_policy_rules`), `value` `:65` (now enumerates the per-category shapes from `:82`) — agrees with the schema.
- Optional `:67` shows `enabled` with its new text at `:69` — the schema block at `:94-:98` now carries a `MarkdownDescription`, so the default `true` (`:97`) is documented in prose.
- Read-Only `:71` lists only `id` `:73` — now with its own description ("The rule's identifier assigned by Pangolin. It is unique within its parent resource." from `provider/resource_rule.go:54`), no longer tfplugindocs boilerplate; `enabled` is `Computed: true` (`:96`) but lands in Optional because it has a default.
- A `## Import` section now renders at `docs/resources/rule.md:75-:119` — the first import docs in this repo — from `examples/resources/pangolin_rule/import-by-string-id.tf` (**two** `import` blocks, parent first: `pangolin_resource.example id = "22"` at `:4-:7`, then `pangolin_rule.example id = "22/1"` at `:9-:12`) and `import.sh` (two commands, parent first: `terraform import pangolin_resource.example 22` then `terraform import pangolin_rule.example "22/1"`, rendering at `docs/resources/rule.md:117-:118`); the parent-first comment renders at `docs/resources/rule.md:82-:84`. tfplugindocs picks these up at `tf-plugin-docs@v0.25.0` `generate.go:868-:869` and renders them via `template.go:359-:369`.
- Generated docs render no validators, defaults, or plan modifiers: `:70`, `:77`, `:84`, `:91`, `Default` `:97`, `RequiresReplace` `:63`, `UseStateForUnknown` `:56` are all absent from `docs/resources/rule.md`.
