# pangolin_rule resource internals

All citations are workspace-relative `path:line`. Claims from pinned reference repos are labelled `terraform-plugin-framework@v1.19.0` and `pangolin@1.26.0`.

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_rule"` at `provider/resource_rule.go:44`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewRuleResource` at `provider/resource_rule.go:25`; markers `var _ resource.Resource = &ruleResource{}` (`:22`) and `var _ resource.ResourceWithImportState = &ruleResource{}` (`:23`); client struct `ruleResource` at `:29-31`.
- Model `ruleResourceModel` at `:33-41`; fields at `:34-40`: `ID`/`ResourceID` (`Int64`), `Action`/`Match`/`Value` (`String`), `Priority` (`Int32`), `Enabled` (`Bool`).
- Registered `NewRuleResource,` in `Resources()` at `provider/provider.go:93` (`Resources()` signature `:86`). `DataSources()` (`provider/provider.go:98`) registers only `NewRoleDataSource,` (`:100`) and `NewSiteDataSource,` (`:101`) — rules have no data source, matching `docs/data-sources/` which contains only `site.md` and `role.md`.
- Schema description at `provider/resource_rule.go:49` now states the import dialect: "Manages a rule for a resource. Rules are imported with the identifier `resource_id/rule_id`: the parent `pangolin_resource` id, a slash, then the rule's own id." — it no longer cites a source-tree path (the earlier wording ended "…as shown in `examples/resources/pangolin_rule/import.sh`", a dead reference on the published Registry); it renders verbatim at `docs/resources/rule.md:6` (frontmatter) and `docs/resources/rule.md:11`; the schema is a flat attribute map, no nested attributes anywhere in the file.

## Attribute schema (`provider/resource_rule.go`)

| tfsdk | Go field | schema entry | req / computed | description | validators / modifiers |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` `:51` | `Computed: true` `:52` | `:53` "The rule's identifier assigned by Pangolin. It is unique within its parent resource." | `int64planmodifier.UseStateForUnknown()` `:55` |
| `resource_id` | `ResourceID` | Int64 `:58` | `Required: true` `:59` | `:60` "The ID of the parent `pangolin_resource` this rule belongs to. Changing this value recreates the rule." | `int64planmodifier.RequiresReplace()` `:62` |
| `action` | `Action` | String `:65` | Required `:66` | `:67` "The action to perform on a match. One of `ACCEPT`, `DROP`, or `PASS`." (enumerates, matching `:69`) | `stringvalidator.OneOf("ACCEPT", "DROP", "PASS")` `:69` |
| `match` | `Match` | String `:72` | Required `:73` | `:74` lists all eight categories | `stringvalidator.OneOf("CIDR", "IP", "PATH", "COUNTRY", "COUNTRY_IS_NOT", "ASN", "REGION", "METHOD")` `:76` |
| `value` | `Value` | String `:79` | Required `:80` | `:81` enumerates the per-category shapes (CIDR, IP, URL glob for `PATH`, country code for `COUNTRY`/`COUNTRY_IS_NOT`, United Nations region code for `REGION`, ASN `AS<n>`/`ALL`/`AS0`, HTTP method list for `METHOD`) — matches the upstream switch below, still no validator here | `stringvalidator.LengthAtLeast(1)` `:83` |
| `priority` | `Priority` | Int32 `:86` | Required `:87` | `:88` "The priority to evaluate the rules. Lower number is evaluated first." | `int32validator.AtLeast(0)` `:90` |
| `enabled` | `Enabled` | Bool `:93` | `Optional: true` `:94` + `Computed: true` `:95` | `:97` "Whether the rule is enabled. Defaults to `true`. A disabled rule is stored but not evaluated." | `Default: booldefault.StaticBool(true)` `:96` |

No `ConflictsWith`, `AlsoRequires`, or `path.Expressions` appears in the file (grep → zero hits): unlike `pangolin_resource` there are no expression groups and no empty-validator traps.

## Operation signatures

Metadata `provider/resource_rule.go:43`, Schema `:47`, Configure `:103`, Create `:117`, Read `:144`, Update `:173`, Delete `:201`, ImportState `:216` (present, backed by the `ResourceWithImportState` marker at `:23`).

## Literal error strings

| site | title | message |
|---|---|---|
| `provider/resource_rule.go:108` | `Unexpected Resource Configure Type` | `Expected *client.Client, got: %T` |
| `:136` | `Error creating rule` | `err.Error()` |
| `:154` | `Error reading rule` | `err.Error()` |
| `:193` | `Error updating rule` | `err.Error()` |
| `:211` | `Error deleting rule` | `err.Error()` — titles are now house-consistent (`Error … rule` across all four) |
| `:222-:225` | `Unexpected Import Identifier` | `Expected import identifier with format: resource_id/rule_id. Got: %q` |
| `:231-:234`, `:240-:243` | `Unexpected Import Identifier` | body is `err.Error()` (`:233`, `:242`) from `parseRuleImportPart`: `Expected resource_id to be a non-negative integer. Got: %q` / `Expected rule_id …` (format string at `:256`) |
| `internal/client/rule.go:65` | — (thrown `NotFoundError`) | `failed to get rule %d on resource %d` |
| `internal/client/client.go:89-:91` | — | HTTP 404 → `NotFoundError` (`Error()` renders `API error (404): %s` at `:47-:52`) |
| `internal/client/client.go:93-:95` | — | `API error (%d): %s` for every other non-2xx |
| `internal/client/client.go:102-:104` | — | `API failure: %s` for envelope-level failure |

## Create flow (`:117-:142`)

- `:126` `rule := &client.Rule{` assigns only `Action`/`Match`/`Value`/`Priority`/`Enabled` (last at `:131` `Enabled: data.Enabled.ValueBool()`); `ID`/`ResourceID` stay nil so their `omitempty` pointers are absent from the body.
- `:134` `createdRule, err := r.client.CreateRule(data.ResourceID.ValueInt64(), rule)`; failure adds `:136` then returns.
- `:140` `data.ID = types.Int64PointerValue(createdRule.ID)`; `:141` `resp.State.Set`.
- Exactly one API call — no second call, no conditional sub-calls, and **no `IsUnknown()` backfill anywhere in the file** (contrast `provider/resource_resource.go:435-:496`).

## Read flow (`:145-:194`)

- `:153` `rule, err := r.client.GetRule(data.ResourceID.ValueInt64(), data.ID.ValueInt64())`; a `client.IsNotFound(err)` branch (`:155`) logs `tflog.Warn` "Rule %d of resource %d was deleted out-of-band, removing it from state" (`:165-:173`, message at `:168`, structured ids `rule_id`/`resource_id`) and calls `resp.State.RemoveResource(ctx)` (`:174`); other failures add `:177` `Error reading rule` (state kept).
- `:181-:191` reassign **all seven** model fields from the response, including `data.ID` (`:181`) and `data.ResourceID = types.Int64PointerValue(rule.ResourceID)` (`:189`) — but the assignment is guarded by `if rule.ResourceID != nil` (`:188-:190`), so a list item carrying `resourceId: null` leaves the state value untouched instead of nulling it.
- No conditional sub-fetches (contrast `pangolin_resource` guards at `:618`/`:633`). `:193` `resp.State.Set`.

## Update flow (`:173-:199`)

- `:183` request struct (same five fields, `Enabled` at `:188`).
- `:191` `_, err := r.client.UpdateRule(data.ResourceID.ValueInt64(), state.ID.ValueInt64(), rule)` — response discarded with `_`, so post-update values come from the plan, not the API.
- `:193` `Error updating rule`; `:197` `data.ID = state.ID`; `:198` `resp.State.Set`.
- Note: `id` already carries `UseStateForUnknown()` (`:55`), which makes the manual `:197` redundant-but-harmless.

## Delete flow (`:224-:241`)

- `:232` `err := r.client.DeleteRule(data.ResourceID.ValueInt64(), data.ID.ValueInt64())`; `:238` adds `Error deleting rule`.
- `DeleteResponse` in this framework version exposes only `State`/`Identity`/`Private`/`Diagnostics` (`terraform-plugin-framework@v1.19.0` `resource/delete.go:38-59`) — there is no `Delete()` opt-out helper. The framework itself clears state only when the handler added no error: `terraform-plugin-framework@v1.19.0` `internal/fwserver/server_deleteresource.go:127-129` ("No provider defined Delete errors detected, ensuring State and Private are cleared" → `deleteResp.State.RemoveResource(ctx)`).
- Consequence now exploited: HTTP 404 arrives as `NotFoundError` (`internal/client/client.go:89-:91`), `Delete` branches on `client.IsNotFound` (`:234`) and returns with no diagnostic (`:236`), so the framework clears state; the `GetRule` scan miss (`internal/client/rule.go:65`) shares the same signal.

## ImportState (`:216-:249`)

- `:219` `strings.Split(req.ID, "/")`; guard `:221` requires exactly two non-empty parts; error `:222-:225` title `Unexpected Import Identifier`, body `Expected import identifier with format: resource_id/rule_id. Got: %q` — mirrors role (`provider/resource_role.go:174-:184`).
- Each half goes through `parseRuleImportPart` (`:229` for `resource_id`, `:238` for `rule_id`); the helper (`:251-:270`) scans for ASCII digits only (`:258-:262`) before `strconv.ParseInt` (`:264`), so `-5`, `+5`, `1e3` are rejected at import instead of seeding a negative id that Read would send to `GET /resource/-5/rules` (`internal/client/rule.go:42`). Failure adds `Unexpected Import Identifier` with the helper's message (`:231-:234`, `:240-:243`; format `Expected %s to be a non-negative integer. Got: %q` at `:256`) — it quotes the offending half, matching role (`provider/resource_role.go:184`).
- Seeds **both** roots: `path.Root("resource_id")` (`:247`) and `path.Root("id")` (`:248`), so the first `Read` at `:152` calls `GetRule(resource_id, rule_id)` with real values.
- **Hazard — the parent must be imported too**: an unimported `pangolin_resource` leaves `pangolin_resource.example.id` unknown, so the rule's `resource_id` mismatches state and `RequiresReplace()` (`:62`) destroys the just-imported rule. `examples/resources/pangolin_rule/import-by-string-id.tf:1-:12` imports the parent first (comment `:1-:3`), rendering at `docs/resources/rule.md:79-:109`; `import.sh` runs two commands, parent first (`docs/resources/rule.md:115-:116`).
- **Tested**: `TestAccRule_Basic` step 3 (`provider/resource_rule_test.go:55-:65`) imports `pangolin_rule.test` with `ImportStateIdFunc: testAccRuleImportIdentifier("pangolin_rule.test")` (`:64`) and `ImportStateVerify: true` (`:63`).

## Wire keys and list wrapper (`internal/client/rule.go`)

- `Rule` struct `:9-17` keys: `ruleId` (`ID *int64` `:10`), `resourceId` (`ResourceID *int64` `:11`), `action` (`Action string` `:12`), `match` `:13`, `value` `:14`, `priority` `:15`, `enabled` `:16`.
- Asymmetry: the five non-pointer fields carry **no** `omitempty`, so they always serialize (sending `""`/`0` for unset values); only the two `*int64` pointers are elided when nil.
- `ListRules` decodes an anonymous wrapper at `:47-:49` with `Rules []Rule \`json:"rules"\`` (`:48`), unmarshal `:50`, `return out.Rules, err` `:51`. The API also returns `pagination`; the client drops it, so paging is unsupported.
- `GetRule` (`:54`) emulates a singular GET: `ListRules` at `:55`, compare `if *rule.ID == ruleID` `:61`, return `&rule` `:62`, else `:65` `&NotFoundError{Body: "failed to get rule %d on resource %d"}` — the scan miss shares the transport's not-found signal. `*rule.ID` is dereferenced with no nil check — a list item missing `ruleId` panics the provider.
- No custom `MarshalJSON`/`UnmarshalJSON` here (contrast `internal/client/resource.go:55-87`); `UpdateRule` does decode its response into `out` (`:37`) even though the provider discards it at `:189`.

## Endpoints vs spec

| provider op | client | spec (openapi) |
|---|---|---|
| Create `:134` | `CreateRule` `:19`, `"/resource/%d/rule"` `:20`, PUT `:21` | `:4843-:4844` |
| Read `:152` | `GetRule` `:54` → `ListRules` `:41`, `"/resource/{resourceId}/rules"` `:42`, GET `:43` | `:5262-:5263` |
| Update `:191` | `UpdateRule` `:30`, `"/resource/%d/rule/%d"` `:31`, POST `:32` | path `:5000`, `post:` `:5049` |
| Delete `:209` | `DeleteRule` `:68`, path `:69`, DELETE `:70` | `delete:` `:5001` |

- `/resource/{resourceId}/rule/{ruleId}` defines only `delete` and `post` — no GET, which is why `GetRule` lists-and-scans.
- The list endpoint takes optional `limit` (query param `:5281`, default `'1000'` `:5279`) and `offset` (`:5287`, default `'0'` `:5285`); the client sends neither, so `GetRule` only ever sees the first 1000 rules.
- Grep for `/rule` in the spec yields exactly `:4843`, `:5000`, `:5262` (plus the policy path `:8774`): unlike whitelist/roles/users there are **no** `/add` or `/remove` rule endpoints, so Create/Update always replace whole objects.
- `POST /resource-policy/{resourcePolicyId}/rules` (`openapi.yaml:8774`, `post:` `:8775`) takes a batch `{applyRules: boolean, rules: [...]}` body (`applyRules` `:8795`, `rules` `:8797`, per-item required `action, match, value, priority` `:8833-:8837`, top-level required `applyRules, rules` `:8839-:8841`) with no provider construct implementing it — policy-scoped rules are unreachable from Terraform.

## Body/enum drift (`tests/env/config/openapi.yaml`)

- Create body `:4865-:4893`: `action` enum `ACCEPT/DROP/PASS` `:4867-:4869` (agrees with `:67`); `match` enum `CIDR/IP/PATH/COUNTRY/COUNTRY_IS_NOT/ASN/REGION/METHOD` `:4872-:4880`; `value` `minLength: 1` `:4883`; `priority` integer `:4885`; `enabled` boolean `:4887`; required `action, match, value, priority` `:4888-:4892`; `additionalProperties: false` `:4893`.
- Update body `:5076-:5102`: `action` enum `:5078-:5081`; `match` enum `:5084-:5092` (same eight); `value` `minLength: 1` `:5095`; required is **only** `priority` (`:5101`).
- The provider's `OneOf` at `provider/resource_rule.go:76` now accepts **all eight** categories, matching both bodies — the enum drift is closed.
- Because bodies forbid extra properties, if `ID`/`ResourceID` were ever set before marshalling they would serialize as `ruleId`/`resourceId` (`internal/client/rule.go:10-:11`) and be rejected; today Create/Update leave both nil.

## Upstream list-response behavior (pinned `pangolin@1.26.0`)

- Per-rule item fields `ruleId, resourceId, action, match, value, priority, enabled` at `server/routers/resource/listResourceRules.ts:35-:41`.
- Policy-scoped items set `resourceId` to null (`:54`), reached when the resource has `resourcePolicyId === null && defaultResourcePolicyId !== null` (`:170-:172`, branch at `:177`, query `:179`).
- Items are returned sorted by ascending `priority` (`:199-:200`); response shape `{rules, pagination}` (`:66-:67`, `:204-:207`).
- Provider consequence: Read's guard at `provider/resource_rule.go:165-:167` skips the assignment when `rule.ResourceID` is nil, so the state value survives the round-trip. Without the guard the next plan trips `RequiresReplace()` on `resource_id` and Terraform reports a non-empty refresh plan (`+ resource_id = 22 # forces replacement`). Import is now exercised end to end by `TestAccRule_Basic` step 3 (`provider/resource_rule_test.go:55-:65`).

## Upstream evaluation order (pinned `pangolin@1.26.0`)

- `verifySession.ts` sorts the resource's rules **ascending by `priority`** (`rules.sort((a, b) => a.priority - b.priority)` at `server/routers/badger/verifySession.ts:1644`, comment `:1643`) then walks them, **skipping disabled ones** (`if (!rule.enabled) { continue }` at `:1646-:1649`); the first matching enabled rule returns its `action` (`:1651-:1657`). This is exactly what the schema promises in user prose: `priority` at `provider/resource_rule.go:88` ("Lower number is evaluated first.") and `enabled` at `:97` ("A disabled rule is stored but not evaluated."), rendering at `docs/resources/rule.md:61` and `:67`.

## Upstream value validation (pinned `pangolin@1.26.0`)

- `getResourceRuleValueValidationError` (`server/lib/validators.ts:121-:154`) runs a per-category switch and returns the upstream's message verbatim: `CIDR` → `isValidCIDR` / "Invalid CIDR provided" (`:126-:127`), `IP` → `isValidIP` (`:128-:129`), `PATH` → `isValidUrlGlobPattern` (`:130-:133`), `REGION` → `isValidRegionId` / "Invalid region ID provided" (`:134-:135`), `COUNTRY`/`COUNTRY_IS_NOT` → a code in `COUNTRIES` (`:136-:140`), `METHOD` → `isValidHttpMethodList` (`:141-:144`), `ASN` → `/^AS\d+$/` or `ALL`/`AS0` (`:145-:151`).
- `isValidRegionId` (`server/db/regions.ts:182-:195`) matches UN M49 ids against top-level regions and their `includes`; `021` = `regionNorthernAmerica` (`server/db/regions.ts:60-:62`), whose `countries` list covers `US` — so `value = "US"` with `match = "REGION"` is rejected, while `value = "021"` passes.
- The provider has no equivalent validator: a bad value reaches the API and surfaces as `API error (400)` (`internal/client/client.go:65`) carrying the upstream message (observed envelope: `{"data":null,"success":false,"error":true,"message":"Invalid region ID provided","status":400,"stack":null}`).
- **Re-read this session**: the shapes above are now documented in user-facing prose — `provider/resource_rule.go:81` enumerates them and renders verbatim at `docs/resources/rule.md:63` — but the provider still runs no per-category validator, so the SPEC-DRIFT row in the ledger stays **confirmed** (do not flip it on the docs fix alone).

## Acceptance tests

- `provider/resource_rule_test.go` has **three steps** in `TestAccRule_Basic` (`:12`): create (`:26-:39`) asserts `action`/`match`/`value`/`priority`/`enabled` (`:31-:35`) plus `resource_id`/`id` set (`:36-:37`); update (`:40-:54`) asserts `priority = 0`, `enabled = false`, `action = ACCEPT` (`:45-:47`) and re-checks `match`/`value` (`:51-:52`); import (`:55-:65`) uses `ImportStateVerify: true` (`:63`) and `ImportStateIdFunc: testAccRuleImportIdentifier("pangolin_rule.test")` (`:64`).
- Two custom helpers, the first `TestCheckFunc`/`ImportStateIdFunc` pair in this repo: `testAccRuleIDUnchanged` (`:102`) now takes `(resourceName string, seen *string, recorded *bool)` and uses an explicit `!*recorded` first-observation flag (`:114`) rather than an empty-string sentinel, so a blank recorded id cannot re-arm the pin; call sites pass `&ruleID, &ruleIDRecorded` (`:30`, `:44`) with `var ruleIDRecorded bool` (`:19`) declared beside `var ruleID string` (`:18`). `testAccRuleImportIdentifier` (`:142`) builds `resource_id/rule_id` from state (`:159`), because the ids only exist at runtime.
- Harness shapes (`terraform-plugin-testing@v1.16.0`): `TestCheckFunc` is `func(*terraform.State) error` (`helper/resource/testing.go:296`), `ImportStateIdFunc` is `func(*terraform.State) (string, error)` (`:303`); the identifier precedence is `ImportStateIdFunc` (`helper/resource/testing_new_import_state.go:69`) → `ImportStateId` (`:83`) → `resource.Primary.ID` (`:94`). State traversal is `State.Modules []*ModuleState` (`terraform/state.go:110`) → `ModuleState.Resources map[string]*ResourceState` (`:964`) → `ResourceState.Primary *InstanceState` (`:1328`) with `ID` (`:1450`) and `Attributes map[string]string` (`:1455`) — there is **no** `State.Resources` field.
- `TestAccRule_Region` (`:70`) is create-only: `action = "DROP"` (`:85`), `match = "REGION"` (`:86`), `value = "021"` (`:87`), `priority = 2` (`:88`), `id` set (`:89`).
- Fixtures: parents use `mode = "http"` (`:177`, `:230`) + `apply_rules = true` (`:180`, `:233`) with subdomains `test-rules` (`:178`) and `test-rules-region` (`:231`), both `domain_id = "local"` (`:179`, `:232`), org `test-tf` via `testOrgID`.
- Destroy is now covered: both `TestAccRule_Basic`/`TestAccRule_Region` set `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone)` (`provider/resource_rule_test.go:25`, `:81`), and `TestAccRule_Disappears` (`provider/resource_rule_disappears_test.go:44`) runs create → out-of-band delete during Check (`testAccDeleteOutOfBand` call `:61`) → `ExpectNonEmptyPlan` (`:63`) → recreate, with `CheckDestroy` at `:73`. Shared machinery: `testAccCheckGoneAfterDestroy` (`provider/test_utils_test.go:42`), `testAccDeleteOutOfBand` (`:65`); per-construct helpers `testAccDeleteRuleOutOfBand` (`resource_rule_disappears_test.go:16`), `testAccCheckRuleGone` (`:105`). Still uncovered: `TestAccRule_Region` is single-step and the `RequiresReplace` path (changing `resource_id`) is unexercised.
- Shared fixtures (`provider/test_utils_test.go:12-:16`): org id `test-tf`, `testEmail` `admin@example.com`, `testPassword` `Passw0rd!`, API base `http://localhost:3003/v1` (comment `// Integration API port and prefix`).

## Docs vs code (`docs/resources/rule.md`)

- Description `:6`/`:11` now carries the import dialect ("…Rules are imported with the identifier `resource_id/rule_id`…") from `provider/resource_rule.go:49`.
- Two example blocks now render: `:15-:32` (from `examples/resources/pangolin_rule/resource.tf`) with **`action = "DROP"`** `:18` (`resource.tf:3`), `match = "CIDR"` `:19`, `value = "100.0.0.0/24"` `:20`, `priority = 1` `:21`, and a parent using `mode = "http"` `:27` + `apply_rules = true` `:30`; and `:34-:52` (from `resource_disabled.tf`) with `ACCEPT`/`PATH` `:37`/`:38`, `value = "/health"` `:39`, `enabled = false` `:41`. Both are schema-legal.
- Required list `:57` = `action` `:59` (now enumerates `ACCEPT`/`DROP`/`PASS` from `provider/resource_rule.go:67`), `match` `:60` (description names all eight categories), `priority` `:61`, `resource_id` `:62` (the corrected parent description from `:60`), `value` `:63` (now enumerates the per-category shapes from `:81`) — agrees with the schema.
- Optional `:65` shows `enabled` with its new text at `:67` — the schema block at `:93-:97` now carries a `MarkdownDescription`, so the default `true` (`:96`) is documented in prose.
- Read-Only `:69` lists only `id` `:71` — now with its own description ("The rule's identifier assigned by Pangolin. It is unique within its parent resource." from `provider/resource_rule.go:53`), no longer tfplugindocs boilerplate; `enabled` is `Computed: true` (`:95`) but lands in Optional because it has a default.
- A `## Import` section now renders at `docs/resources/rule.md:73-:117` — the first import docs in this repo — from `examples/resources/pangolin_rule/import-by-string-id.tf` (**two** `import` blocks, parent first: `pangolin_resource.example id = "22"` at `:4-:7`, then `pangolin_rule.example id = "22/1"` at `:9-:12`) and `import.sh` (two commands, parent first: `terraform import pangolin_resource.example 22` then `terraform import pangolin_rule.example "22/1"`, rendering at `docs/resources/rule.md:115-:116`); the parent-first comment renders at `docs/resources/rule.md:79-:81`. tfplugindocs picks these up at `tf-plugin-docs@v0.25.0` `generate.go:868-:869` and renders them via `template.go:359-:369`.
- Generated docs render no validators, defaults, or plan modifiers: `:69`, `:76`, `:83`, `:90`, `Default` `:96`, `RequiresReplace` `:62`, `UseStateForUnknown` `:55` are all absent from `docs/resources/rule.md`.
