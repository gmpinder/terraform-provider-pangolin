# pangolin_site_resource resource internals

All citations are workspace-relative `path:line`. Re-anchored 2026-12-16 after the AI-gateway/inference wave (working tree at write time): the file grew from ~600 to 834 lines — `ResourceWithModifyPlan` marker added (`provider/resource_site_resource.go:31`), `mode` widened to `OneOf("host","cidr","inference")` (`:189`), `site_ids`/`destination` flipped Required→Optional (`:194`, `:201`), the `ai_providers` set added (`:204-233`), inference coercion prose added to `tcp_port_range_string`/`disable_icmp` (`:281`, `:305`), `ModifyPlan` + `coerceInferencePortControls` added (`:650-750`), the AI set read/write branches added to Create/Read/Update (`:447-455`, `:551-567`, `:621-631`), and the `UpgradeState` gained the `AiProviders` `SetNull` (`:827`). Every citation below was re-verified anchor-by-anchor against the working tree; `internal/client/site_resource.go` did not move (its anchors are re-verified too — the old reference's `:101` scan-miss citation was off by one, the `NotFoundError` is at `:102`). New client file `internal/client/site_resource_ai_provider.go` (untracked at write time). Prior pass: the V0→V1 `site_id`→`site_ids` migration re-anchor.

## Registration and TypeName

- TypeName built at `provider/resource_site_resource.go:355-357`: `resp.TypeName = req.ProviderTypeName + "_site_resource"`; provider TypeName is `pangolin` (`provider/provider.go:33`).
- Factory `NewSiteResourceResource` at `provider/resource_site_resource.go:310-312`; struct `siteResourceResource` holds `client *client.Client` (`:314-316`); registered in `Resources()` at `provider/provider.go:89`.
- Template scaffolding residue: `var _ resource.Resource/ResourceWithImportState/ResourceWithUpgradeState/ResourceWithModifyPlan = &siteResourceResource{}` at `provider/resource_site_resource.go:28-31` — redundant with the provider registration, still legal.
- `Configure` casts `req.ProviderData` to `*client.Client`; mismatch yields `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` (`provider/resource_site_resource.go:370`).

## Schema versioning

- `var schemaV0` spans `provider/resource_site_resource.go:32-155` (no `Version:` key → implicit version 0) — UNTOUCHED by the wave: still `OneOf("host","cidr")` (`:64`), `site_id` Required (`:67-73`), `destination` Required (`:74-77`). The V0 shape is legacy-upgrade history only.
- `var schemaV1` spans `:156-308`; `Version: 1` at `:157`; attribute map `:159-307`.
- `Schema()` serves `resp.Schema = schemaV1` (`:359-361`).
- `schemaV0` is referenced exactly once: `PriorSchema: &schemaV0` at `:799`.
- Model structs: V0 model `siteResourceResourceModelV0` (`:318-334`, `SiteID types.Int64 tfsdk:"site_id"` at `:324`); current model `siteResourceResourceModelV1` (`:336-353`, `SiteIDs` `:342`, `AiProviders types.Set tfsdk:"ai_providers"` `:352`).

## Attribute table (schemaV1, map `provider/resource_site_resource.go:159-307`)

| tfsdk | Go field | Type | req/computed | constraints | lines |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` (`:160`) | Computed | `UseStateForUnknown` (`:164`) | 160-166 |
| `nice_id` | `NiceID` | String (`:167`) | Computed | `UseStateForUnknown` (`:171`) | 167-173 |
| `org_id` | `OrgID` | String (`:174`) | Required | `RequiresReplace` (`:178`) | 174-180 |
| `name` | `Name` | String (`:181`) | Required | — | 181-184 |
| `mode` | `Mode` | String (`:185`) | Required | `OneOf("host","cidr","inference")` (`:189`) | 185-191 |
| `site_ids` | `SiteIDs` | `ListAttribute` of `Int64Type` (`:193`) | **Optional** (`:194`) | `listplanmodifier.RequiresReplace` (`:197`); description: required when host/cidr, inference carries none (`:195`) | 192-199 |
| `destination` | `Destination` | String (`:200`) | **Optional** (`:201`) | description: required when host/cidr, inference carries none (`:202`) | 200-203 |
| `ai_providers` | `AiProviders` | `SetNestedAttribute` (`:204`) | Optional | children: `provider_id` `:209` Required `:210` with `AtLeast(1)` `:213`; `access_mode` `:216` Optional+Computed `:217-218` with `Default: stringdefault.StaticString(resourceAiProviderDefaultAccessMode)` `:219` and `OneOf("inherit","select")` `:222`; `enabled` `:225` Optional+Computed `:226-227` with `Default: booldefault.StaticBool(resourceAiProviderDefaultEnabled)` `:228` | 204-233 |
| `enabled` | `Enabled` | Bool (`:234`) | Optional+Computed | `Default: StaticBool(true)` (`:237`) | 234-239 |
| `alias` | `Alias` | String (`:240`) | Optional | `RegexMatches` FQDN-wildcard (`:244-247`) | 240-249 |
| `user_ids` | `UserIDs` | `ListAttribute` of String (`:251`) | Optional+Computed | `UseStateForUnknown` (`:256`) | 250-258 |
| `role_ids` | `RoleIDs` | `ListAttribute` of Int64 (`:260`) | Optional+Computed | `UseStateForUnknown` (`:265`) | 259-267 |
| `client_ids` | `ClientIDs` | `ListAttribute` of Int64 (`:269`) | Optional+Computed | `UseStateForUnknown` (`:274`) | 268-276 |
| `tcp_port_range_string` | `TCPPortRangeString` | String (`:277`) | Optional+Computed | `Default: ""` (`:280`); inference coercion description (`:281`); regex `^(?:(?:[0-9-]+,?)+\|\*)$` (`:284`) | 277-288 |
| `udp_port_range_string` | `UDPPortRangeString` | String (`:289`) | Optional+Computed | `Default: ""` (`:292`); same regex (`:296`) | 289-300 |
| `disable_icmp` | `DisableIcmp` | Bool (`:301`) | Optional+Computed | `Default: StaticBool(false)` (`:304`); inference coercion description (`:305`) | 301-306 |

No `Between`, `LengthBetween`, or `AlsoRequires` validators exist in this file. The `ai_providers` default constants are shared with `pangolin_resource` (`provider/resource_resource.go:103-106`); the element object type `resourceAiProviderObjectType` (`provider/resource_resource.go:1061-1067`) is shared too. Top-level description text is at the `schemaV1` header (`:158`); the access lists are flat (`internal/client/site_resource.go:10-26` has no ingress/egress structs).

## V0 vs V1 difference

Only the site reference changed between the versions; every other attribute appears in both, same order:

- V0: `"site_id"` `Int64Attribute`, Required, `int64planmodifier.RequiresReplace` — `provider/resource_site_resource.go:67-73`.
- V1: `"site_ids"` `ListAttribute` of `Int64Type`, Optional (was Required at the V1 introduction), `listplanmodifier.RequiresReplace` — `:192-199`.
- V0 `user_ids` element type is String (`:95`), matching V1 (`:251`) — unchanged across versions.
- The wave's changes (mode enum, Optional site reference, `ai_providers`) landed in V1 ONLY — schemaV0 is frozen upgrade history; state migrates forward through `UpgradeState`, never backward.

## UpgradeState / priorSchema

- `UpgradeState` at `provider/resource_site_resource.go:796-834`; map key `0:` at `:798` → `PriorSchema: &schemaV0` at `:799`. No `OldSchema`-style helpers; no other version keys.
- The upgrader reads `siteResourceResourceModelV0` (`:801-807`) and rebuilds V1 with `SiteIDs = types.ListValueMust(Int64Type, []attr.Value{priorStateData.SiteID})` at `:810-812`; all other fields copied verbatim (`:813-826`); `AiProviders: types.SetNull(resourceAiProviderObjectType)` at `:827` — pre-wave state has no AI config, and null (not empty) is the convergent form for an omitted attribute; result set at `:830`.

## ModifyPlan — inference mode and the AI set (`provider/resource_site_resource.go:650-704`)

`ModifyPlan` (comment `:638-649`) does three things, in order; destroy planning carries a null planned new state and is skipped (`:651-653`):

1. **AI set reconstruction, every mode** (`:667-677`): `resourceAiProvidersPlan(ctx, config.AiProviders, plan.AiProviders)` — the shared plan rebuild from `provider/resource_resource.go:1212-1264` that works around the framework set-defaults bug (hashicorp/terraform-plugin-framework#783/#867/#1036). The full bug chain is documented once, in the `pangolin-resource` skill: `reference/internals.md` §Framework set-defaults bug (and `provider/resource_resource.go:760-769`, `:1197-1211`). The rebuild runs BEFORE the mode branches so every mode gets the config's explicit nested values; a non-inference config carrying `ai_providers` plans it verbatim either way — the server rejects it at apply (§AI provider attribute).
2. **Inference port-control coercion** (`:681-684`): `coerceInferencePortControls(&config, &plan)` (§below).
3. **Host/cidr mode-conditional diagnostics** (`:685-698`): `plan.SiteIDs.IsNull()` adds `Invalid site resource configuration` / `site_ids is required when mode is "host" or "cidr". Inference-mode resources carry no site_ids; host and cidr resources must attach to at least one site.` (`:687-690`); `plan.Destination.IsNull()` adds `Invalid site resource configuration` / `destination is required when mode is "host" or "cidr". Inference-mode resources carry no destination; host and cidr resources must name a destination address or CIDR.` (`:694-697`). The plan is rewritten only when something changed (`:701-703`).

Inference mode imposes NO requirement on either attribute; passing `site_ids`/`destination` through is allowed and the server is the arbiter (comment `:641-643`). Server-side, inference is exempt from both requirements at create: the destination refine skips inference (pangolin@1.28.3 `server/routers/siteResource/createSiteResource.ts:177-196`, the skip at `:182`) and the siteIds refine skips it (`:200-213`, skip at `:202-204`); the network row insert is skipped for inference (`:571`) and `requiresExitNodeConnection` is set to `mode === "inference"` (`:645`).

### coerceInferencePortControls (`:739-750`, constants `:712-715`, comment `:717-738`)

The Pangolin server FORCES `tcpPortRangeString` to `"443,80"` and `disableIcmp` to `true` for inference-mode site resources on BOTH paths: create (`createSiteResource.ts:590-592`, `:612-623`) and update (`updateSiteResource.ts:584-586`, `:608-618`), regardless of what the client sent — so a config cannot express the converged values itself. Without coercion an inference config that omits the two fields can never converge: Read reflects the server-forced values (`"443,80"`, `true`) while a plan left at the schema defaults (`""`, `false`) diffs against that state on every refresh.

The coercion forces the planned values ONLY when the CONFIG value is null (`:741-748`, keyed on `config.TCPPortRangeString.IsNull()` / `config.DisableIcmp.IsNull()`). The omitted signal is the config value's nullness, NOT the planned value's: by the time ModifyPlan runs the framework has already applied the schema defaults to the plan — `TransformDefaults` (terraform core `server_planresourcechange.go:155-177`) runs before the schema plan modifiers and the resource `ModifyPlan` (`:313-372`) — so an omitted `tcp_port_range_string` is already `""` and an omitted `disable_icmp` is already `false` in `req.Plan`; a plan-side `IsNull()` check would never fire, and `""`/`false` cannot tell "omitted" apart from "explicitly set to the default" (comment `:726-737`). Explicitly-set non-coerced values pass through untouched: the server coerces those anyway, so an explicit non-coerced value drifts from the forced state, and that drift is the server's arbitration, not a provider bug. The attribute descriptions (`:281`, `:305`, rendered at `docs/resources/site_resource.md:76`, `:80`) carry the forced-value facts; the 2026-12-24 description rewrite shortened them, and the drift rationale now lives in this reference and the coercion comment (`:726-737`).

`udp_port_range_string` needs NO coercion: the server forces `""` for inference (`createSiteResource.ts:601-610`, `updateSiteResource.ts:597-606` — update only when `mode` is explicitly in the body) and `""` IS the schema default (`:292`), so the omitted case already converges.

## Operations and client endpoints (`internal/client/site_resource.go`)

- Create: `CreateSiteResource` → `PUT /org/%s/site-resource` (`internal/client/site_resource.go:50`, path `:68`, method `:69`), called at `provider/resource_site_resource.go:420`. It projects the `SiteResource` argument onto a flat `SiteResourceCreate` (`:35-47`, comment `:28-34`, built at `:55-67`) that omits `enabled` and `siteResourceId`; the provider sets `Enabled` on the full struct at `provider/resource_site_resource.go:390`, but the projection drops it before the wire. The projection has NO `aiProviders` field — the create-body key was dropped in review (strict-object hazard: `SiteResource` doubles as the update body, whose schema is a strict object without `aiProviders`, `updateSiteResource.ts:45`, `.strict()` at `:97`; an `aiProviders` key on the shared struct would 400 every update).
- Read: `GetSiteResource` has no endpoint of its own — it calls `ListSiteResources` → `GET /org/%s/site-resources` (`:78-80`) and scans the result for a match at `:97-101`; called from the resource at `provider/resource_site_resource.go:468`.
- Roles: `GetSiteResourceRoles` → `GET /site-resource/%d/roles` (`:122-123`), called at `provider/resource_site_resource.go:522`. Deduped via a `seen` map (`:137-143`); returns Go `int` (`:122`).
- Users: `GetSiteResourceUsers` → `GET /site-resource/%d/users` (`:147-148`), called at `:532`; no dedup; returns `[]string` of `userId`.
- Clients: `GetSiteResourceClients` → `GET /site-resource/%d/clients` (`:168-169`), called at `:542`; no dedup.
- Update: `UpdateSiteResource` → `POST /site-resource/%d` (`:105-107`), called at `provider/resource_site_resource.go:608`.
- Delete: `DeleteSiteResource` → `DELETE /site-resource/%d` (`:116-118`), called at `:760`.

### AI provider client (`internal/client/site_resource_ai_provider.go`)

- `ListSiteResourceAiProviders` (`:21`) → `GET /site-resource/%d/ai-providers`; the response item shape is IDENTICAL to the public resource list (seven required fields; the lib query selects the same columns, pangolin@1.28.3 `server/lib/aiInferenceResource.ts:357-374`), so `client.ResourceAiProvider` is reused, not duplicated. A missing site resource yields `NotFoundError` "Site resource not found" (different string from the public list's "Resource not found"; `listSiteResourceAiProviders.ts:67-71`). No inference-mode check on the route: a non-inference site resource lists as empty.
- `SetSiteResourceAiProviders` (`:78`) → `POST /site-resource/%d/ai-providers` (whole-list replace; empty clears — `setSiteResourceAiProviders.ts:104-113` passes `requireAtLeastOne: false`). Body schema shared with the public set (`aiInferenceResource.ts:24-28`), so `client.ResourceAiProviderAttachment` is shared. Server validations: mode gate 400 "AI providers can only be attached to inference-mode resources" (`setSiteResourceAiProviders.ts:89-102`), org/enabled 400s via `resolveProviderAttachments` (`aiInferenceResource.ts:137-148`), duplicates last-wins (`aiInferenceResource.ts:80-100`). The site add/remove endpoints (`openapi.yaml:27998`, `:28055`) are deliberately NOT wrapped — whole-list reasoning, same as the public pair (comment `:58-61`).
- Replacing the attachments prunes the site resource's model rows down to its remaining select-mode providers (`setSiteResourceAiProviders` → `pruneSiteResourceModelsToSelectProviders`, `aiInferenceResource.ts:220-224`, `:272-312`); leaving inference mode clears the AI config entirely (`updateSiteResource.ts:654-660` → `clearSiteResourceAiConfig`, `aiInferenceResource.ts:326-336`).

## Read behavior details

- Miss from the list-scan is `&NotFoundError{Body: "failed to find site resource %d for org %s"}` at `internal/client/site_resource.go:102`; Read's `client.IsNotFound` branch (`provider/resource_site_resource.go:470`) warns "Site resource %d for org %s was deleted out-of-band, removing it from state" (`:480-488`) and removes state (`:489`); other failures add `Error reading site resource` (`:492`).
- `site_ids` is state-aware on the empty side (comment `:505-509`): inference resources come back with an empty `siteIds`; an empty API list renders a typed empty list when prior state held a non-null list (`:510-512`) and a typed null when prior state was null/unknown (`:513-515`), so an explicit `site_ids = []` converges ([] <-> []) and an omitted config converges null <-> null — the `headers` precedent. Host/cidr resources always carry their sites and render verbatim (`:516-519`).
- Sub-fetch errors are added without `return` and rely on else-branches: roles at `:525`, users at `:534`, clients at `:544` — all three titled `Failed to get roles for site resource` (copy-paste). State is still set at `:569` alongside the diagnostics.
- AI providers (comment `:551-556`): `:557` `ListSiteResourceAiProviders(ctx, data.ID.ValueInt64())`, error `error reading AI providers` `:559`, rendered through the shared `resourceAiProvidersList` (`provider/resource_resource.go:1128-1144` — state-aware empty rendering, server order, no inference-mode check needed), assign `:565`. An API failure leaves the attribute untouched.

## ID handling

- Create: `data.ID = types.Int64PointerValue(created.ID)` (`provider/resource_site_resource.go:426`); `data.NiceID` from `created.NiceID` at `:427`. API JSON keys on the client wire struct: `siteResourceId` (`internal/client/site_resource.go:11`), `niceId` (`:12`).
- Read: ID is not re-set from the response; the state ID drives the lookup at `provider/resource_site_resource.go:468`.
- Update: preserved via `data.ID = state.ID` (`:633`) and `data.NiceID = state.NiceID` (`:634`); the `UpdateSiteResource` response is discarded (`:608`).

## ImportState (`provider/resource_site_resource.go:771-794`)

- Split on `"/"` at `:773`; guard `len(idParts) != 2 || idParts[0] == "" || idParts[1] == ""` at `:775`.
- AddError `Unexpected Import Identifier` / `Expected import identifier with format: org_id/id. Got: %q` at `:776-779`.
- `strconv.ParseInt(idParts[1], 10, 64)` at `:783`; AddError `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` at `:785-788`.
- Sets `path.Root("org_id")` at `:792` and `path.Root("id")` at `:793`.

## Literal error strings (AddError titles)

- `provider/resource_site_resource.go:370` `Unexpected Resource Configure Type`.
- `:422` `Error creating site resource`. `:492` `Error reading site resource`.
- `:525`, `:534`, `:544` all `Failed to get roles for site resource` (roles / users / clients — copy-paste, ledger MISLABEL row open).
- `:452` `error setting AI providers` (create), `:628` `error updating AI providers` (update), `:559` `error reading AI providers` (Read) — lowercase `error …` titles, house style.
- `:610` `Error updating site resource`. `:766` `Error deleting site resource`.
- `:777` and `:786` `Unexpected Import Identifier` (messages at `:778`, `:787`).
- Plan-time (ModifyPlan): `Invalid site resource configuration` at `:688`, `:695` (messages quoted in §ModifyPlan).

## Other behaviors

- `Update` re-sends `res.SiteIDs` — initialized to an empty slice at `provider/resource_site_resource.go:584` and filled from the plan only when known and non-null (`:597-599`). `site_ids` is `RequiresReplace` (`:197`), so a CHANGE replaces; but the resend is now load-bearing for inference: the body's `siteIds` key has no `omitempty` (`internal/client/site_resource.go:16`), inference configs send `siteIds: []`, and that is server-safe — the update refine passes for inference (`updateSiteResource.ts:199-216`, skip at `:201-203`; both-undefined also passes, `:205-207`) and the handler forces `updatedSiteIds = []` for inference, deleting any legacy site-network rows (`:664-676`). For host/cidr the resend carries the unchanged planned list (a change would have replaced).
- Create initializes `SiteIDs: make([]int64, 0)` (`:388`) and fills from the plan under the same known/non-null guard (`:400-402`) — inference sends `siteIds: []`, which the create schema accepts (the refine skip, `createSiteResource.ts:202-204`).
- `GetSiteResourceRoles` / `GetSiteResourceClients` return Go `int`, not `int64` (`internal/client/site_resource.go:122`, `:168`), while the schema declares `Int64Type` elements.
- 404 tolerance: `doRequest` returns `NotFoundError` on HTTP 404 (`internal/client/client.go:204-206`), and `Delete` returns quietly on `client.IsNotFound` (`provider/resource_site_resource.go:762-765`); other failures add `Error deleting site resource` (`:766`).

## AI provider attribute (`ai_providers`)

The site-resource twin of `pangolin_resource`'s `ai_providers` (schema `:204-233`; the full set-semantics contract — order-insensitivity, server list order, last-wins dedupe, removal-clears, the framework set-defaults bug and its load-bearing `ModifyPlan` reconstruction — is documented once in the `pangolin-resource` skill, `reference/internals.md` §AI gateway attributes and §Framework set-defaults bug; not duplicated here). Site-specific facts:

- **Set endpoint is the only write path honoring `access_mode`/`enabled`.** The create body (`PUT /org/{orgId}/site-resource`) DOES accept an `aiProviders` array (`openapi.yaml:22416`, `:22785` — the two body variants; description `:22437-22441`), but the server coerces every entry to `accessMode "inherit"`/`enabled true` — "A new site resource has no model selections yet, so providers always start in inherit mode; select can be enabled afterwards" (`createSiteResource.ts:334-352`, coercion at `:340-344`) — and a non-inference body carrying entries 400s (`:353-359`). The update body is a strict object with no `aiProviders` key (`updateSiteResource.ts:45`, `:97`). So Create and Update both write through `SetSiteResourceAiProviders` exclusively: create writes when the planned set is non-null (`provider/resource_site_resource.go:447-455`, comment `:441-446` — a failure adds a diagnostic but does not abort), update writes only when the planned set differs from prior state (`:621-631`, comment `:614-620` — an emptied or removed attribute still POSTs the empty list; a write failure returns WITHOUT updating state, `:624-630`). The client's create-body projection deliberately carries no `aiProviders` field (§Operations — strict-object hazard).
- **Read** reflects the server list through the shared state-aware renderer (§Read behavior details); out-of-band detaches surface as ordinary drift (pinned by `TestAccSiteResource_InferenceAiProviders`).
- **No `ai_models` twin exists**: the site-resource model-selection endpoints (`GET/POST /site-resource/{siteResourceId}/ai-models` + `/add` + `/remove`, `openapi.yaml:27549`, `:27704`, `:27768` — Integration API routes gated by the same `listResourceAiModels`/`setResourceAiModels` actions, pangolin@1.28.3 `server/routers/integration.ts:278-296`, `:350-381`) have no client method and no TF surface; public resources got `ai_models`, the site-resource attribute is future work (ledger §AI gateway attributes FEATURE GAP row).
- **Drift cleanup**: flipping a site resource out of inference clears its AI config server-side (`updateSiteResource.ts:654-660`); replacing attachments prunes model rows to the remaining select-mode providers (§AI provider client).

## Acceptance tests (`provider/resource_site_resource_test.go`)

Four `TestAccSiteResource_*` functions, all gated on `TF_ACC`, fixtures randomized via `testRandToken()`:

- `TestAccSiteResource_Basic` `:20-63`: step 1 creates from `testAccSiteResourceConfig` (`:65-102`, host mode, `site_ids` `:79`, second untested instance `test_1` `:93-100`) and pins `name`/`mode`/`destination`/`alias`/`id` (`:46-50`) plus the site's allocated `address` (`:45`); step 2 re-configs to `cidr`/`10.0.0.0/24` and pins the update (`:56-58`).
- `TestAccSiteResource_Disappears` `:130-169`: out-of-band delete via `testAccDeleteOutOfBandStateCheck` + `testAccDeleteSiteResourceOutOfBand` (`:106-113`, call `:155`) → `ExpectNonEmptyPlan` (`:157`) → recreate; `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site_resource", testAccCheckSiteResourceGone)` (`:167`; callback `:203-217`). Shared checks `testAccSiteResourceDisappearsChecks` `:118-126`.
- `TestAccSiteResource_Inference` `:228-278` (comment `:219-227`): step 1 creates from `testAccSiteResourceConfigInference` (`:415-428` — the example's shape, `disable_icmp`/`tcp_port_range_string` deliberately omitted) and pins the COERCED values Read reflects: `disable_icmp` `true` (`:258`), `tcp_port_range_string` `"443,80"` (`:259`), plus `name`/`mode`/`id`/`nice_id` (`:256-257`, `:260-261`). Steps 2-3 are the plan-time validation `ExpectError` pins: host-mode with a destination but no `site_ids` → `site_ids is required` (`:267-268`, builder `testAccSiteResourceConfigHostMissingSiteIDs` `:432-446`); host-mode with a real site but no destination → `destination is required` (`:273-274`, builder `testAccSiteResourceConfigHostMissingDestination` `:451-470`). Each host fixture stays valid apart from the one missing attribute, so the step fails on exactly one violation (comment `:225-227`).
- `TestAccSiteResource_InferenceAiProviders` `:288-372` (comment `:280-287`): pins the `ai_providers` contract on the site side — the example's single inherit entry converges via `testAccCheckAiProvidersSet` (the shared membership check from `provider/resource_ai_attributes_test.go:406-497`; `singleEntry` checks `:301-310`), an added entry updates IN PLACE (`plancheck.ExpectResourceAction(..., ResourceActionUpdate)` `:338-342`, `twoEntries` `:311-317`), an out-of-band detach via `SetSiteResourceAiProviders` shows up in the refresh (`testAccAIOutOfBandStateCheck` + `testAccDetachSiteResourceAiProviderOutOfBand` `:379-407`, call `:353-355`, `ExpectNonEmptyPlan` `:357`), and recovery restores both entries in place (`:359-369`). The signed-off example pins inherit entries only; select and disabled site attachments are deliberately not asserted (comment `:284-286`). Builders `testAccSiteResourceConfigInferenceAiProviders` `:474-511`, `...Updated` `:515-555` (both provider fixtures declared from the start; only the first attached in step 1).
- No Import or UpgradeState acceptance coverage (the V0→V1 path and the `AiProviders` `SetNull` `:827` ship untested); the coercion's explicit-non-coerced drift case (server arbitration) is documented in this reference and the coercion comment but untested.

## Docs vs code (`docs/resources/site_resource.md`)

- Regenerated 2026-12-16: the host example stays at `:15-30` (`site_ids = [pangolin_site.example.id]` at `:18`); the new inference example block (from `examples/resources/pangolin_site_resource/resource_inference.tf`) renders at `:32-59` — the comment carries the create-body coercion note (`:38-40`).
- Schema section: `mode` description `(host, cidr, or inference)` at `:66`; `ai_providers` `:72` (the 2026-12-24 rewrite shortened it to the inference gate + whole-set replacement — the full contract lives in the `pangolin-resource` reference); `destination` `:75` and `site_ids` `:79` carry the "Required when host/cidr" prose; `disable_icmp` `:76` and `tcp_port_range_string` `:80` carry the server-coercion facts (the drift prose was shortened out 2026-12-24 — rationale in §AI provider attribute); nested `ai_providers` schema at `:89-90`.
- Generated docs drop every validator, default, and plan modifier (same tfplugindocs limitation as elsewhere in this provider) — the coercion and mode-conditional requirements live in prose and `ModifyPlan`, never in the rendered schema.

## API drift (`tests/env/config/openapi.yaml`, regenerated on bring-up — line numbers shift, grep fresh before acting)

- Create `PUT /org/{orgId}/site-resource` (path `:22294`): the body admits no top-level `enabled` and is strict (`additionalProperties: false`, first variant `:22448`; required `name`/`mode`/`userIds`/`roleIds`/`clientIds` `:22442-22447`), so sending `enabled` yields `API error (400): ... Unrecognized key: "enabled"`. The client's `SiteResourceCreate` projection (`internal/client/site_resource.go:35-47`) avoids it. `aiProviders` is create-only and coerced (§AI provider attribute).
- Update `POST /site-resource/{siteResourceId}` (path `:23032`) DOES accept `enabled` (pangolin@1.28.3 `updateSiteResource.ts:67`), so the create-blind asymmetry is create-only; the update body is a strict object with no `aiProviders` key (`updateSiteResource.ts:45`, `:97`).
- Site-resource model-selection endpoints: `/site-resource/{siteResourceId}/ai-models` `:27549` (GET + POST), `/ai-models/add` `:27704`, `/ai-models/remove` `:27768` — no client method, no TF surface (ledger FEATURE GAP row). AI-provider endpoints: `/ai-providers` `:27824` (GET + POST; the set body spec at `:27923-27997` per the client comment), `/ai-providers/add` `:27998`, `/ai-providers/remove` `:28055` — the provider uses only the list+set pair.
- The set-endpoint descriptions claim "Effective allow model keys must be unique across attached providers" (`setResourceAiProviders.ts:34`, `setSiteResourceAiProviders.ts:34`; create-body twins `createResource.ts:121`, `createSiteResource.ts:101` → spec `:22437-22441`) but no handler or `resolveProviderAttachments` enforces key uniqueness at write time — runtime routing property only (ledger §AI gateway attributes SPEC-DRIFT row).