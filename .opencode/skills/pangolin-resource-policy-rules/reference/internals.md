# pangolin_resource_policy_rules resource internals

All citations are workspace-relative `path:line`. Claims from pinned reference repos are labelled `pangolin@1.28.3`. The construct landed 2026-12-17; every anchor below was read against the current worktree that day, then re-verified 2026-12-24 after the provider-wide description pass (line-count-neutral; the schema descriptions were rewritten in place) and the auth wave's `rawMode` shift.

## Registration and TypeName

- TypeName `resp.TypeName = req.ProviderTypeName + "_resource_policy_rules"` at `provider/resource_resource_policy_rules.go:54`.
- Factory `NewResourcePolicyRulesResource` `:28-:30`; markers `resource.Resource`, `resource.ResourceWithConfigure`, `resource.ResourceWithImportState` `:22-:26`; struct `resourcePolicyRulesResource` `:32-:34`.
- Registered in `Resources()` at `provider/provider.go:94` (right after `NewRuleResource,` `:93`). No data source — `DataSources()` (`provider/provider.go:105-:111`) registers role, site, and ai-provider only.

## Attribute schema (`provider/resource_resource_policy_rules.go`)

Schema `:57-:131`. The top-level `MarkdownDescription` `:59` (long-form, rewritten 2026-12-24; format: `provider-schema-descriptions` skill) carries: whole-list set semantics with absent-rule deletion and fresh-id minting (rule ids never enter state; read-back order follows configuration order), the `pangolin_rule` overlap warning, auth-method survival across rule-set writes, the raw-mode parent rejection, policy-id recycling, the delete-baseline reset, the `apply_rules` dual ownership, and the missing-parent/policy state removal.

| tfsdk | kind | constraints / modifiers | lines |
|---|---|---|---|
| `id` | Computed Int64 | `UseStateForUnknown()` `:64-:66`; description `:63` — the parent id IS the import key | 61-67 |
| `resource_id` | Required Int64 | `RequiresReplace()` `:71-:73`; description `:70` (raw-mode note) | 68-74 |
| `apply_rules` | Required Bool | description `:77` — dual ownership; the delete-resets-the-flag fact lives in the top-level description `:59` | 75-78 |
| `rules` | Required ListNested | description `:81` — ascending-priority evaluation, whole-set replace, empty list clears; the rule-ids-never-enter-state fact lives in the top-level description `:59` | 79-120 |
| nested `action` | Required String | `stringvalidator.OneOf("ACCEPT", "DROP", "PASS")` `:87-:89` | 84-90 |
| nested `match` | Required String | `OneOf` of the eight categories `:94-:96` | 91-97 |
| nested `value` | Required String | `LengthAtLeast(1)` `:101-:103` | 98-104 |
| nested `priority` | Required Int32 | `int32validator.AtLeast(0)` `:108-:110` | 105-111 |
| nested `enabled` | Optional+Computed Bool | `Default: booldefault.StaticBool(true)` `:115` | 112-117 |
| `resource_policy_id` | Computed Int64 | description `:123` — the recycling warning | 121-124 |
| `resource_policy_nice_id` | Computed String | description `:127` — the stable anchor | 125-128 |

Model `resourcePolicyRulesModel` `:36-:43`; rule-entry model `resourcePolicyRulesRuleModel` `:45-:51`.

## Operations

- Configure `:133-:145` (`Unexpected Resource Configure Type` `:140`).
- Create `:147-:177`: `resolveInlinePolicy` `:155` → `SetResourcePolicyRules` `:161` → `GetResourcePolicy` `:167` (for the `nice_id`) → state write `:173-:176`. Failure title `Error creating resource policy rules` `:157`, `:163`, `:169`.
- Read `:179-:244`: `GetResource` keyed on `data.ID` `:189` (comment `:187-:188` — the id is the parent id, and after import the stub state carries nothing else); parent 404 warns "Resource %d was deleted out-of-band, removing its policy rules from state" `:195-:203` and removes state; a nil `DefaultResourcePolicyID` errors "resource %d has no inline access policy" `:210-:213`; `GetResourcePolicy` `:216`, policy 404 warns "Resource policy %d of resource %d was deleted out-of-band, removing its rules from state" `:221-:229` and removes state; reassignments `:237-:241` (`ApplyRules` from the policy `:240`, `Rules` via `policyRulesFromAPI` `:241`); `State.Set` `:243`.
- Update `:246-:278`: guard comment `:255-:257` (symmetric with Create — a parent mode change is a replacement on `pangolin_resource`, so an Update can never observe a mode flip through configuration alone); `resolveInlinePolicy` `:258`; the full-replace POST `:268` (comment `:264-:267` — the computed policy fields carry over from state because the inline policy is stable while the parent is, and Read recomputes them on every read); state `:274-:277`. Title `Error updating resource policy rules` `:260`, `:270`.
- Delete `:299-:334`: rationale comment `:280-:298` — state-only removal would leave the rules enforced on the server after Terraform forgets them, while the clear write restores the fresh inline policy's baseline (DB defaults: `applyRules` false, no rule rows) and mirrors this repo's set-semantics precedent (the headers and `ai_providers`/`ai_models` attributes clear with an empty-set POST); a parent 404 is the desired end state `:307-:313`; a policy-less parent returns `:318-:322`; the clear write posts `applyRules=false` + `[]client.ResourcePolicyRule{}` `:324`; a policy 404 between the two calls is tolerated `:325-:333`. Title `Error deleting resource policy rules` `:314`, `:331`.
- ImportState `:336-:351`: bare integer parse `:341` (comment `:337-:340` — the key is the parent resource's id, exactly the instance's id attribute, matching `examples/resources/pangolin_resource_policy_rules/import.sh`); error `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` `:343-:347`; seeds `path.Root("id")` `:350`; the follow-up Read seeds every other attribute from the live policy.

## Guards and helpers

- `resolveInlinePolicy` — doc comment `:353-:358`, function `:359-:378`: `GetResource` `:360`; raw-mode rejection `:365-:371` via `rawMode` (`provider/resource_resource.go:1823`; re-anchored 2026-12-24 — the auth wave moved it from `:1485`) — message `:370` "the parent resource's `mode` must not be `tcp` or `udp`; `pangolin_resource_policy_rules` is not enforced for raw-mode traffic; got `%s`"; a missing policy id is treated as an anomaly, not a not-found (`:373-:375`), because every resource carries an auto-created inline policy.
- `policyRulesFromModel` `:390-:402` (rationale comment `:380-:389`): `RuleID` is deliberately left nil on every entry — the endpoint deletes rules whose ruleId is absent from the body and mints new ids, so echoing the GET-decoded ids would need an extra `GetResourcePolicy` per write and would keep old rows — with their lower, possibly recycled ids — interleaved with fresh inserts; the policy read-back has no ORDER BY and follows rowid order, so with no echoed ids every row is a fresh insert in body order and Read reproduces the config's list order exactly, while echoed ids risk a read-back order that differs from config order and a perpetual diff on the ordered rules attribute.
- `policyRulesFromAPI` `:410-:426` (doc `:404-:409`): maps the policy's server rules back into state in the order returned; `RuleID` is ephemeral and never stored; a nil `Enabled` reads as the DB default, `true` `:413-:416`.

## Client methods (`internal/client/resource_policy.go`)

- `ResourcePolicy` `:18-:34` — the detail block of `GET /resource-policy/{resourcePolicyId}` (spec `openapi.yaml:12771-:12996`; the handler selects exactly these keys from the policy row left-joined against its attachments, `pangolin@1.28.3` `server/routers/policy/getResourcePolicy.ts:60-:163`, typed by `ResourcePolicyDetailSchema` `types.ts:167-:257` per the client doc `:9-:17`). Every key is required; `Roles`/`Users`/`EmailWhitelist`/`Rules` are always present, empty arrays included. `ResourcePolicyHeaderAuth.ExtendedCompability` `:41-:44` — the wire key is the server's own spelling of the DB column `extendedCompatibility` (`getResourcePolicy.ts:72-:76`), not a typo.
- `ResourcePolicyRule` `:70-:85` — serves both directions: decoded from the response where all six keys are required (`openapi.yaml:12921-:12966`), encoded into the request body where `ruleId`/`enabled` are optional (`:16988-:17029`) — hence the pointers with `omitempty`. The action/match enums live at `:12937-:12955`; the whitelist-email wire key `emailWhiteList` at `:12904-:12920`.
- `GetResourcePolicy` `:87-:100` — `GET /resource-policy/%d` `:92`; a missing policy yields a `NotFoundError` on 404 "Resource policy not found" (`pangolin@1.28.3` `getResourcePolicy.ts:228-:232` — the 404 line re-verified 2026-12-17).
- `SetResourcePolicyRules` `:102-:138` — `POST /resource-policy/%d/rules` `:131`; the body is a strict `{applyRules, rules}` `:132-:135`; a nil rules slice normalizes to `[]` `:128-:130` because the body schema requires an array. The doc comment `:102-:126` carries the server behavior (transaction verified directly 2026-12-17 at `setResourcePolicyRules.ts:164-259`): one transaction updates `applyRules` `:183-:186`, deletes every existing rule whose ruleId is absent from the body — a body carrying no ruleId at all deletes ALL rules first `:208-:217` — updates the ruleId-carrying entries, and inserts the rest `:219-:259`; an empty rules list therefore clears all rules while `applyRules` still lands. Per the client doc: strict object admitting only the two keys plus the six per-rule keys (`setResourcePolicyRules.ts:20-43`; `additionalProperties: false` at `openapi.yaml:17024-:17033`); per-rule value validation against the match type answers 400 (`:170-:180`, e.g. "Invalid region ID provided" — the same upstream validator `pangolin_rule` documents); a missing policy answers 404 `:164-:168`; an omitted `enabled` inserts a new rule with the DB default `true` (sqlite `schema.ts:1600`) and leaves an updated rule's stored value untouched, since drizzle skips undefined keys in `.set()` (`:224-:243`); the PUT variant is deprecated (`openapi.yaml:17060-:17064`) so only POST is wrapped; the response data is empty — re-read the settled state with `GetResourcePolicy`.

## Endpoints vs spec

| provider op | client | spec (openapi) |
|---|---|---|
| policy read | `GetResourcePolicy` `:91-:100`, GET `:93` | path `:12771`, response `:12771-:12996` |
| rule-set write | `SetResourcePolicyRules` `:127-:138`, POST `:136` | path `:16965`, `post:` `:16966`, body `applyRules` `:16986` + `rules` `:16988`, per-item required `action, match, value, priority` `:17024-:17028`, top-level required `applyRules, rules` `:17030-:17032`, `additionalProperties: false` `:17024-:17033`, deprecated `put:` twin `:17060-:17064` |

- The Integration API routes are action-gated: `getResourcePolicy` on the policy GETs, `setResourcePolicyRules` on the rules POSTs (`pangolin@1.28.3` `server/routers/integration.ts:679-:686`, `:1059-:1074`, `:1095`) — the fixture key carries both actions in gold.
- The policy read-back has no ORDER BY: the rules query is a plain select with a where clause (`getResourcePolicy.ts:144-:154`, re-verified 2026-12-17), i.e. rowid order — the contract the provider's no-echo discipline relies on.
- Spec line anchors were verified against the current `tests/env/config/openapi.yaml` on 2026-12-17; the container regenerates and renumbers the spec on every bring-up, so grep fresh before acting.

## Literal error strings (`provider/resource_resource_policy_rules.go`)

- `Unexpected Resource Configure Type` `:140`.
- `Error creating resource policy rules` `:157`, `:163`, `:169`.
- `Error reading resource policy rules` `:206`, `:211` ("resource %d has no inline access policy"), `:233`.
- `Error updating resource policy rules` `:260`, `:270`.
- `Error deleting resource policy rules` `:314`, `:331`.
- `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` `:343-:347`.
- Raw-mode rejection `:370`: "the parent resource's `mode` must not be `tcp` or `udp`; `pangolin_resource_policy_rules` is not enforced for raw-mode traffic; got `%s`".
- `tflog.Warn` out-of-band removals: `:195-:203` (parent), `:221-:229` (policy).

## Acceptance tests (`provider/resource_resource_policy_rules_test.go`)

- `TestAccResourcePolicyRules_Basic` `:33` — an inference parent carrying one DROP/COUNTRY rule (builder `:369`, `mode = "inference"` `:379`); the create step `:47-:75` pins `apply_rules` true `:53`, `ListSizeExact(1)` `:54`, order-independent `listContains` membership `:58-:64` (comment `:55-:57`: the set endpoint treats the list as a set and the server's rule ids never reach state), and `id`/`resource_id`/policy fields NotNull `:67-:73` — the policy id is presence-only because the server recycles policy ids `:69-:71`; the import step `:76-:88` uses `ImportStateVerify: true` `:86` and the id-keyed `ImportStateIdFunc` `:87` (helper `:341`, returns `Primary.ID` `:353`; comment `:76-:83` — the numeric policy id is recomputed per read but the same live policy backs both reads, so `ImportStateVerify` holds).
- `TestAccResourcePolicyRules_RuleSetUpdate` `:93` — the ordered three-rule set (builders `:400`, `:444`): ACCEPT CIDR p1, DROP COUNTRY CN p2, disabled PASS PATH p3; the update step `:144-:181` proves the whole-list replace — priority change, enabled flip, one entry removed, one added, `apply_rules` toggled to false; `ListSizeExact(3)` plus the three memberships prove the replaced set because a surviving entry would make the size 4 (comment `:149-:152`).
- `testAccResourcePolicyRulesChecks` `:191` — shared checks; the numeric policy id is pinned by presence only because "the recreate below lands on a fresh inline policy whose rowid the server may have recycled" (comment `:186-:190`).
- `TestAccResourcePolicyRules_Disappears` `:213` — the out-of-band delete actor is the shared parent-delete helper: the instance's id attribute is exactly the parent resource id, and deleting the parent takes the inline policy with it, so both resources' next Read answers 404 and the final plan is non-empty (comment `:227-:233`, `testAccDeleteOutOfBandStateCheck` call `:237`, `ExpectNonEmptyPlan` `:239`); the recreate step `:241-:248` re-pins with the recycled-id comment `:242-:245`; `CheckDestroy` `:252`.
- `TestAccResourcePolicyRules_ModeGuard` `:270` — a tcp-mode parent (proxy_port, no domain; builder `:522`) carrying a rule set must fail `ExpectError` with `(?i)mode.{0,200}(tcp|udp|raw)` `:279`; the server ACCEPTS the write on a tcp parent, so a missing guard makes the step apply cleanly and fail the ExpectError match instead of hiding behind an API error (comment `:256-:269`).
- `TestAccResourcePolicyRules_ValidationExpectError` `:304` — plan-time validator pins mirroring `pangolin_rule`: `priority = -1` (regexp `:313`, step `:324-:326`, builder `:556`) and `action = "BLOCK"` (regexp `:314`, step `:328-:332`, builder `:590`) must be rejected before any API call.
- Destroy check: `testAccCheckResourcePolicyRulesGone` `:365-:367` delegates to the shared `testAccCheckResourceGone` (`provider/resource_resource_test.go:581`) — the inline policy is deleted together with its parent, so the parent's absence proves the rule set gone.
- All fixtures randomize the parent identity via `testRandToken()`; parents use subdomains `test-policy-rules-*` under `domain_id = "local"`, org `test-tf` via `testOrgID`.

## Examples and docs

- `examples/resources/pangolin_resource_policy_rules/`: `resource.tf` (an inference parent + one DROP/COUNTRY rule; the comment `:1-:7` notes that `pangolin_rule` is rejected on inference resources while policy rules work for http/ssh/rdp/vnc and inference, and that the whole list is written in one set-endpoint call), `resource_rule_set.tf` (the ordered three-rule fixture source), `resource_import.tf`, and `import.sh` (`terraform import pangolin_resource_policy_rules.ai_gateway 22`).
- Generated docs: `docs/resources/resource_policy_rules.md` via `make docs` (tracked since the construct landed; re-rendered 2026-12-24 by the provider-wide description pass).
- Fixture-key actions `getResourcePolicy`/`setResourcePolicyRules` are baked into `tests/fixtures/db.sqlite.gold` (the key now carries 121 actions); the operational provisioning path (`make api` + `make test-save-gold`, actions POST replaces the whole grant) lives in `provider-test-env`.