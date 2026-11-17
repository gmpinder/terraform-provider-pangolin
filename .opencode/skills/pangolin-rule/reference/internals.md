# pangolin_rule resource internals

All citations are workspace-relative `path:line`. Two claims cite pinned reference repos, labelled `terraform-plugin-framework@v1.19.0` and `pangolin@1.26.0`.

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_rule"` at `provider/resource_rule.go:43`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewRuleResource` at `provider/resource_rule.go:24`; markers `var _ resource.Resource = &ruleResource{}` (`:21`) and `var _ resource.ResourceWithImportState = &ruleResource{}` (`:22`); client struct `ruleResource` at `:28-30`.
- Model `ruleResourceModel` at `:32-40`; fields at `:33-39`: `ID`/`ResourceID` (`Int64`), `Action`/`Match`/`Value` (`String`), `Priority` (`Int32`), `Enabled` (`Bool`).
- Registered `NewRuleResource,` in `Resources()` at `provider/provider.go:93` (`Resources()` signature `:86`). `DataSources()` (`provider/provider.go:98`) registers only `NewRoleDataSource,` (`:100`) and `NewSiteDataSource,` (`:101`) — rules have no data source, matching `docs/data-sources/` which contains only `site.md` and `role.md`.
- Schema description "Manages a rule for a resource." at `provider/resource_rule.go:48`; the schema is a flat attribute map — no nested attributes anywhere in the file.

## Attribute schema (`provider/resource_rule.go`)

| tfsdk | Go field | schema entry | req / computed | description | validators / modifiers |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` `:50` | `Computed: true` `:51` | — | `int64planmodifier.UseStateForUnknown()` `:53` |
| `resource_id` | `ResourceID` | Int64 `:56` | `Required: true` `:57` | `:58` "The ID of the resource this target belongs to." | `int64planmodifier.RequiresReplace()` `:60` |
| `action` | `Action` | String `:63` | Required `:64` | `:65` | `stringvalidator.OneOf("ACCEPT", "DROP", "PASS")` `:67` |
| `match` | `Match` | String `:70` | Required `:71` | `:72` | `stringvalidator.OneOf("CIDR", "IP", "PATH", "COUNTRY", "ASN")` `:74` |
| `value` | `Value` | String `:77` | Required `:78` | `:79` | `stringvalidator.LengthAtLeast(1)` `:81` |
| `priority` | `Priority` | Int32 `:84` | Required `:85` | `:86` "The priority to evaluate the rules. Lower number is evaluated first." | `int32validator.AtLeast(0)` `:88` |
| `enabled` | `Enabled` | Bool `:91` | `Optional: true` `:92` + `Computed: true` `:93` | **none** | `Default: booldefault.StaticBool(true)` `:94` |

No `ConflictsWith`, `AlsoRequires`, or `path.Expressions` appears in the file (grep → zero hits): unlike `pangolin_resource` there are no expression groups and no empty-validator traps.

## Operation signatures

Metadata `provider/resource_rule.go:42`, Schema `:46`, Configure `:100`, Create `:114`, Read `:141`, Update `:166`, Delete `:194`, ImportState `:209` (present, backed by the `ResourceWithImportState` marker at `:22`).

## Literal error strings

| site | title | message |
|---|---|---|
| `provider/resource_rule.go:107` | `Unexpected Resource Configure Type` | `Expected *client.Client, got: %T` |
| `:133` | `Failed to create rule` | `err.Error()` |
| `:151` | `Failed to get rule` | `err.Error()` |
| `:186` | `Failed to update rule` | `err.Error()` |
| `:204` | `Error deleting rule` | `err.Error()` — breaks the `Failed to …` pattern of the other three |
| `:212-:215` | `Unexpected Import Identifier` | `Expected id to be an integer. Got: %q` |
| `internal/client/rule.go:65` | — (thrown error) | `failed to get rule %d on resource %d` |
| `internal/client/client.go:65` | — | `API error (%d): %s` for every non-2xx |
| `internal/client/client.go:74` | — | `API failure: %s` for envelope-level failure |

## Create flow (`:114-138`)

- `:123` `rule := &client.Rule{` assigns only `Action`/`Match`/`Value`/`Priority`/`Enabled` (last at `:128` `Enabled: data.Enabled.ValueBool()`); `ID`/`ResourceID` stay nil so their `omitempty` pointers are absent from the body.
- `:131` `createdRule, err := r.client.CreateRule(data.ResourceID.ValueInt64(), rule)`; failure adds `:133` then returns.
- `:137` `data.ID = types.Int64PointerValue(createdRule.ID)`; `:138` `resp.State.Set`.
- Exactly one API call — no second call, no conditional sub-calls, and **no `IsUnknown()` backfill anywhere in the file** (contrast `provider/resource_resource.go:435-:496`).

## Read flow (`:141-163`)

- `:149` `rule, err := r.client.GetRule(data.ResourceID.ValueInt64(), data.ID.ValueInt64())`; failure adds `:151` `Failed to get rule` (state kept).
- `:155-:161` reassign **all seven** model fields from the response, including `data.ID` (`:155`) and `data.ResourceID = types.Int64PointerValue(rule.ResourceID)` (`:160`) — Read overwrites the user-set `resource_id` with whatever the list item carried.
- No conditional sub-fetches (contrast `pangolin_resource` guards at `:618`/`:633`). `:163` `resp.State.Set`.

## Update flow (`:166-191`)

- `:176` request struct (same five fields, `Enabled` at `:181`).
- `:184` `_, err := r.client.UpdateRule(data.ResourceID.ValueInt64(), state.ID.ValueInt64(), rule)` — response discarded with `_`, so post-update values come from the plan, not the API.
- `:186` `Failed to update rule`; `:190` `data.ID = state.ID`; `:191` `resp.State.Set`.
- Note: `id` already carries `UseStateForUnknown()` (`:53`), which makes the manual `:190` redundant-but-harmless.

## Delete flow (`:194-207`)

- `:202` `err := r.client.DeleteRule(data.ResourceID.ValueInt64(), data.ID.ValueInt64())`; `:204` adds `Error deleting rule`.
- `DeleteResponse` in this framework version exposes only `State`/`Identity`/`Private`/`Diagnostics` (`terraform-plugin-framework@v1.19.0` `resource/delete.go:38-59`) — there is no `Delete()` opt-out helper. The framework itself clears state only when the handler added no error: `terraform-plugin-framework@v1.19.0` `internal/fwserver/server_deleteresource.go:127-129` ("No provider defined Delete errors detected, ensuring State and Private are cleared" → `deleteResp.State.RemoveResource(ctx)`).
- Consequence: a 404 on an already-deleted rule is a hard error and Terraform keeps the resource; `internal/client/client.go` has no status special-case at all (grep `404` → zero hits).

## ImportState (`:209-220`)

- `:210` `strconv.ParseInt(req.ID, 10, 64)` — bare integer rule id, no split on `/`.
- `:212-:215` error; `:219` sets **only** `path.Root("id")`.
- `resource_id` is left unset, so the first `Read` at `:149` calls `GetRule(0, id)` and misses at `internal/client/rule.go:65`. The provider never re-derives `resource_id` except by copying the response at `:160`.

## Wire keys and list wrapper (`internal/client/rule.go`)

- `Rule` struct `:9-17` keys: `ruleId` (`ID *int64` `:10`), `resourceId` (`ResourceID *int64` `:11`), `action` (`Action string` `:12`), `match` `:13`, `value` `:14`, `priority` `:15`, `enabled` `:16`.
- Asymmetry: the five non-pointer fields carry **no** `omitempty`, so they always serialize (sending `""`/`0` for unset values); only the two `*int64` pointers are elided when nil.
- `ListRules` decodes an anonymous wrapper at `:47-:49` with `Rules []Rule \`json:"rules"\`` (`:48`), unmarshal `:50`, `return out.Rules, err` `:51`. The API also returns `pagination`; the client drops it, so paging is unsupported.
- `GetRule` (`:54`) emulates a singular GET: `ListRules` at `:55`, compare `if *rule.ID == ruleID` `:61`, return `&rule` `:62`, else `:65` error. `*rule.ID` is dereferenced with no nil check — a list item missing `ruleId` panics the provider.
- No custom `MarshalJSON`/`UnmarshalJSON` here (contrast `internal/client/resource.go:55-87`); `UpdateRule` does decode its response into `out` (`:37`) even though the provider discards it at `:184`.

## Endpoints vs spec

| provider op | client | spec (openapi) |
|---|---|---|
| Create `:131` | `CreateRule` `:19`, `"/resource/%d/rule"` `:20`, PUT `:21` | `:2777-:2778` |
| Read `:149` | `GetRule` `:54` → `ListRules` `:41`, `"/resource/{resourceId}/rules"` `:42`, GET `:43` | `:2985-:2987` |
| Update `:184` | `UpdateRule` `:30`, `"/resource/%d/rule/%d"` `:31`, POST `:32` | path `:2854`, `post:` `:2904` |
| Delete `:202` | `DeleteRule` `:68`, path `:69`, DELETE `:70` | `delete:` `:2855` |

- `/resource/{resourceId}/rule/{ruleId}` defines only `delete` and `post` — no GET, which is why `GetRule` lists-and-scans.
- The list endpoint takes optional `limit` (query param `:3005`, default `'1000'` `:3003`) and `offset` (`:3011`, default `'0'` `:3009`); the client sends neither, so `GetRule` only ever sees the first 1000 rules.
- Grep for `/rule` in the spec yields exactly `:2777`, `:2854`, `:2985` (plus the policy path `:3973`): unlike whitelist/roles/users there are **no** `/add` or `/remove` rule endpoints, so Create/Update always replace whole objects.
- `PUT /resource-policy/{resourcePolicyId}/rules` (`openapi.yaml:3973`) takes a batch `{applyRules: boolean, rules: [...]}` body (`applyRules` `:3994`, `rules` `:3996`, per-item required `action, match, value, priority` `:4031-:4035`, top-level required `applyRules, rules` `:4037-:4039`) with no provider construct implementing it — policy-scoped rules are unreachable from Terraform.

## Body/enum drift (`tests/env/config/openapi.yaml`)

- Create body `:2793-:2826`: `action` enum `ACCEPT/DROP/PASS` `:2802-:2804` (agrees with `:67`); `match` enum `CIDR/IP/PATH/COUNTRY/ASN/REGION` `:2808-:2813`; `value` `minLength: 1` `:2816`; `priority` integer `:2818`; `enabled` boolean `:2820`; required `action, match, value, priority` `:2822-:2825`; `additionalProperties: false` `:2826`.
- Update body `:2926-:2957`: `match` enum `:2941-:2947` adds `COUNTRY_IS_NOT` (`:2945`) and `REGION` (`:2947`); required is **only** `priority` (`:2956`).
- The provider's `OneOf` at `provider/resource_rule.go:74` accepts neither `REGION` nor `COUNTRY_IS_NOT`, so the API's region/negated-country rules cannot be expressed.
- Because bodies forbid extra properties, if `ID`/`ResourceID` were ever set before marshalling they would serialize as `ruleId`/`resourceId` (`internal/client/rule.go:10-:11`) and be rejected; today Create/Update leave both nil.

## Upstream list-response behavior (pinned `pangolin@1.26.0`)

- Per-rule item fields `ruleId, resourceId, action, match, value, priority, enabled` at `server/routers/resource/listResourceRules.ts:35-:41`.
- Policy-scoped items set `resourceId` to null (`:54`), reached when the resource has `resourcePolicyId === null && defaultResourcePolicyId !== null` (`:170-:172`, branch at `:177`, query `:179`).
- Items are returned sorted by ascending `priority` (`:199-:200`); response shape `{rules, pagination}` (`:66-:67`, `:204-:207`).
- Provider consequence: Read copies `resourceId` into `resource_id` (`provider/resource_rule.go:160`), so an inline-policy rule reads back as null and the next Update/Delete address resource 0 (`internal/client/rule.go:31`, `:69`).

## Acceptance tests

- No rule test exists: glob `provider/*rule*` matches only `provider/resource_rule.go`, and `provider/*_test.go` contains `test_utils_test.go`, `resource_site_resource_test.go`, `resource_resource_test.go`, `resource_idp_test.go`, `resource_target_test.go`, `resource_role_test.go`.
- Grep for `rule` (case-insensitive) across `provider/*_test.go` → **zero matches**, so no fixture creates a `pangolin_rule` and no test ever sets the parent's `apply_rules`. Create/Read/Update/Delete/ImportState of rules are entirely unexercised.
- Shared fixtures (`provider/test_utils_test.go:12-:16`): org id `test-tf`, `testEmail` `admin@example.com`, `testPassword` `Passw0rd!`, API base `http://localhost:3003/v1` (comment `// Integration API port and prefix`).

## Docs vs code (`docs/resources/rule.md`)

- Description `:6`/`:11` "Manages a rule for a resource." matches `provider/resource_rule.go:48`.
- Example block `:15-:32` (mirrored from `examples/resources/pangolin_rule/resource.tf:1-:16`): `resource_id = pangolin_resource.example.id` `:17`, **`action = "ALLOW"`** `:18` (`resource.tf:3`) — invalid against `OneOf("ACCEPT", "DROP", "PASS")` `:67` and against the API enum `openapi.yaml:2802-:2804`; `match = "CIDR"` `:19`, `value = "100.0.0.0/24"` `:20`, `priority = 1` `:21`; the parent block sets the deprecated `protocol = "tcp"` `:27` and `http = true` `:28` (`resource.tf:12-:13`).
- Required list `:37` = `action` `:39`, `match` `:40`, `priority` `:41`, `resource_id` `:42` (with the copy/paste "target" text from `:58`), `value` `:43` — agrees with the schema.
- Optional `:45` shows `enabled` bare at `:47` — no text, because the schema block at `:91-:94` has no `MarkdownDescription`; the default `true` (`:94`) is never documented.
- Read-Only `:49` lists only `id` `:51`, although `enabled` is `Computed: true` (`:93`) — it lands in Optional because it has a default.
- Generated docs render no validators, defaults, or plan modifiers: `:67`, `:74`, `:81`, `:88`, `Default` `:94`, `RequiresReplace` `:60`, `UseStateForUnknown` `:53` are all absent from `docs/resources/rule.md`.
