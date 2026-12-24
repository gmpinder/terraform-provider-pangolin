# pangolin_ai_provider_target resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.28.3`. Re-anchored 2026-12-16 against the current worktree.

## Registration and TypeName

- TypeName built at `provider/resource_ai_provider_target.go:56-58`: `resp.TypeName = req.ProviderTypeName + "_ai_provider_target"`; provider TypeName is `pangolin` (`provider/provider.go:33`).
- Factory `NewAiProviderTargetResource` at `provider/resource_ai_provider_target.go:30-32`; marker vars `var _ resource.Resource` (`:27`) and `ResourceWithImportState` (`:28`).
- Registered in `Resources()` at `provider/provider.go:99` (re-anchored 2026-12-17).
- Model `aiProviderTargetResourceModel` at `provider/resource_ai_provider_target.go:38-54` — no top-level `mode` field: the mode is not modeled.

## Attribute table (schema map, `provider/resource_ai_provider_target.go:60-277`)

`lines` spans each attribute from its declaration line to its own closing brace.

| tfsdk | Go field | Type | req/computed | constraints | lines |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` (`:64`) | Computed | `UseStateForUnknown` (`:67-69`) | 64-70 |
| `provider_id` | `ProviderID` | Int64 (`:71`) | Required (`:72`) | `RequiresReplace` (`:74-76`); description names the type-`custom` + target-routing requirement (`:73`; the 2026-12-24 rewrite moved the 400 `Only custom AI providers support targets` out of the prose — it lives in §Provider prerequisites) | 71-77 |
| `site_id` | `SiteID` | Int64 (`:78`) | Required (`:79`) | `RequiresReplace` (`:81-83`); site must belong to the provider's org (`:80`) | 78-84 |
| `ip` | `IP` | String (`:85`) | Required (`:86`) | — | 85-88 |
| `port` | `Port` | Int32 (`:89`) | Required (`:90`) | `Between(1, 65535)` (`:92-94`) | 89-95 |
| `method` | `Method` | String (`:96`) | Optional+Computed | `Default: StaticString("https")` (`:99`); `OneOf(http, https)` (`:102`) — no `h2c`, unlike `pangolin_target` (`provider/resource_target.go:122`) | 96-104 |
| `enabled` | `Enabled` | Bool (`:105`) | Optional+Computed | `Default: StaticBool(true)` (`:108`) | 105-110 |
| `path` | `Path` | String (`:111`) | Optional | `AlsoRequires(path_match_type)` (`:115`) | 111-117 |
| `path_match_type` | `PathMatchType` | String (`:118`) | Optional | `OneOf(prefix, exact, regex)` (`:122`); `AlsoRequires(path)` (`:123`) | 118-125 |
| `rewrite_path` | `RewritePath` | String (`:126`) | Optional | `AlsoRequires(rewrite_path_type)` (`:130`) | 126-132 |
| `rewrite_path_type` | `RewritePathType` | String (`:133`) | Optional | `OneOf(prefix, exact, regex, stripPrefix)` (`:137`); `AlsoRequires(rewrite_path)` (`:138`) | 133-140 |
| `priority` | `Priority` | Int32 (`:141`) | Optional+Computed | `Default: StaticInt32(100)` (`:145`); `Between(1, 1000)` (`:147`) — wider than `pangolin_target`'s `Between(1, 100)` (`provider/resource_target.go:167`) | 141-149 |
| `internal_port` | `InternalPort` | Int32 (`:150`) | Computed (`:151`) | server-allocated at create, reassigned on update; null for local sites (`:152`) | 150-153 |
| `hc_health` | `HCHealth` | String (`:154`) | Computed (`:155`) | domain `healthy`/`unhealthy`/`unknown` (`:156`) | 154-157 |
| `health_check` | `HealthCheck` | `schema.SingleNestedAttribute` (`:158`) | Optional (`:272`) | — | 158-274 |

### `health_check` children (`provider/resource_ai_provider_target.go`)

Same shape as `pangolin_target`'s block (that skill's reference carries its table): `enabled` Optional+Computed default `false` (`:160-165`), `path` Optional `LengthAtLeast(1)` (`:166-172`), `scheme` Optional+Computed default `http`, `OneOf(http, https)` (`:173-181`), `mode` Optional+Computed default `http`, single-valued `OneOf("http")` (`:182-190`), `hostname` **Required** (`:191-194`), `port` **Required** `Between(1, 65535)` (`:195-201`), `interval`/`unhealthy_interval` Optional+Computed default 5 `AtLeast(5)` (`:202-219`), `timeout` Optional+Computed default 1 `AtLeast(1)` (`:220-228`), `follow_redirects` Optional+Computed default `true` (`:229-234`), `method` Optional+Computed default `GET`, `OneOf(GET, PUT, POST, HEAD, DELETE)` (`:235-243`), `status` Optional **not** Computed `AtLeast(1)` (`:244-250`), `tls_server_name` Optional (`:251-254`), `headers` ListNested `{name, value}` both Required, Optional (`:255-270`).

## Provider prerequisites (server-side, `pangolin@1.28.3` `server/routers/target/createTarget.ts`)

- The provider must exist: else 404 `AI provider with ID <id> not found` (`:212-219`).
- The provider must use `routingMode "target"`: else 400 `AI provider must use target routing mode` (`:221-228`, message `:225`).
- The provider must be type `custom`: else 400 `Only custom AI providers support targets` (`:230-237`, message `:234`).
- The site must belong to the provider's organization: else 400 `Site must belong to the AI provider organization` (`:288-297`, message `:293`).
- Target-routed providers carry no `upstream_url`: the server nulls it whenever the routing mode is `target` (`server/routers/aiProvider/updateAiProvider.ts:207-208`).
- `hcEnabled` true requires a non-blank `hcHostname` (`createTarget.ts:99-112`; the update-side merged-row check is `updateTarget.ts:279-294`).
- Priority ceiling 1-1000 on both routes (`createTarget.ts:97`, `updateTarget.ts:75`).

## Create body vs update body

### Create — `aiProviderTargetBody` (`provider/resource_ai_provider_target.go:300-350`)

- Builds a `client.Target` (create-body shape, `internal/client/target.go:30-69`; the body schema is `additionalProperties: false`, so only body-schema fields may be set — struct comment `:14-18`, builder comment `:293-299`). Response-only fields (ProviderID, InternalPort, AuthToken, HCHealth, …) stay off the body.
- The whole `health_check` block is submitted whenever it is configured (`:332-347`); `hcHeaders` is built only when the list is non-null (`:305-317`).
- Known gap: create-time `health_check.headers = []` cannot be expressed. `Target.HCHeaders` carries `json:"hcHeaders,omitempty"` (`internal/client/target.go:56`) and `omitempty` drops the empty slice, so the key never reaches the server; the server stores NULL (`createTarget.ts:424-426` — the absent key is falsy; the insert writes `hcHeaders` at `:447`). Read then emits a typed null (`provider/resource_ai_provider_target.go:673-684`) and the config's `[]` diffs against it until the first update, where `aiTargetHeaders` sends the `ClearNullableList` sentinel (`:534-536`) and the stored stringified `[]` round-trips back into an empty list (`updateTarget.ts:334-337` stores `JSON.stringify`). Self-heals; recorded in the ledger so nobody re-fixes it twice.

### Update — `aiProviderTargetUpdateBody` (`provider/resource_ai_provider_target.go:365-449`)

The server's POST /target/{targetId} route RETAINS every omitted nullable field (Drizzle `.set()` skips keys the parsed body does not carry — `pangolin@1.28.3` `server/routers/target/updateTarget.ts:308-332`, `:361-384`), with two exceptions: `hcEnabled` is coerced with `|| false` (`updateTarget.ts:365`) and `hcHeaders` is written NULL when the key is absent (`updateTarget.ts:334-337`, `:374`). The provider therefore resends the full body with state-aware explicit nulls (comment `:352-364`):

| wire field | rule |
|---|---|
| `siteId`, `ip` | always sent (required by the update schema, `updateTarget.ts:37-38`) |
| `method` | sent when the planned value is known (the schema default makes it always known); a null or unknown value omits the key — the server rejects a null or non-http/https method for provider targets with 400 `AI provider target method must be http or https` (`updateTarget.ts:191-205`) |
| `path`, `path_match_type`, `rewrite_path`, `rewrite_path_type` | `aiTargetNullableString` (`:460-471`): set planned → value; plan-null + prior-non-null → explicit JSON null; plan-null + prior-null/unknown → omit. A null `pathMatchType` forces the server to null the rewrite pair too (`updateTarget.ts:296`, `:324-329`), so the four fields are cleared independently (comment `:381-383`) |
| the 12 hc nullables | same three-state discipline per field: `aiTargetNullableString`/`aiTargetNullableInt32`/`aiTargetNullableBool` (`:474-499`) |
| `hcEnabled` | plain `*bool` — its null form could only coerce to false, and the column is NOT NULL (comment `internal/client/target.go:141-144`) |
| `hcHeaders` | `aiTargetHeaders` (`:510-538`): non-empty list → `NewNullableList`; empty list → `ClearNullableList` (sends `[]`, stored stringified, round-trips as an empty list); absent attribute → explicit null only when the prior held a list |
| whole `health_check` removed from config | prior held a block → `hcEnabled=false` plus explicit nulls for all 12 hc nullables plus `NullNullableList` headers (`:413-429`); prior also lacked the block → omit every hc key (`:404-412`) |

The three-state helpers are `client.Nullable[T]` / `client.NullableList[T]` (`internal/client/client.go:126-173`; `NewNullableList` `:160`, `ClearNullableList` `:165`, `NullNullableList` `:171`). `TargetUpdate` documents the per-field server treatment (`internal/client/target.go:127-177`, struct `:178-206`).

`pangolin_target` was migrated to the same `TargetUpdate` body behavior-preservingly only — its `targetUpdateNullable` never sends an explicit null (`provider/resource_target.go:598-607`), so the hc-residue defect stays there (ledger §Target).

## Operations and client endpoints

- Create: `CreateAiProviderTarget` — `internal/client/ai_provider_target.go:62-71`, `PUT /ai-provider/%d/target` (`:63-64`); called at `provider/resource_ai_provider_target.go:553`. The response is the merged target + health-check row: `ID` is the new targetId, `ProviderID` echoes, `ResourceID` is null (comment `:37-40`).
- Read: `GetTarget` — `internal/client/target.go:220-229`, `GET /target/%d`; called at `provider/resource_ai_provider_target.go:577`.
- Update: `UpdateTarget` — `internal/client/target.go:238-247`, `POST /target/%d`, response decoded; called at `provider/resource_ai_provider_target.go:710`. The response's `InternalPort`/`HCHealth` replace the plan's stale values (`:717-721`).
- Delete: `DeleteTarget` — `internal/client/target.go:249-253`, `DELETE /target/%d`; called at `provider/resource_ai_provider_target.go:734`.
- List (unwired): `ListAiProviderTargets` — `internal/client/ai_provider_target.go:82-94`, `GET /ai-provider/%d/targets` with the shared `TargetListOptions` limit/offset query (`:17-35`), one page of the provider's targets; `Pagination.Total` counts every provider target (`listTargets.ts:234-241` per the comment `:73-81`); action gating `listTargets` (`server/routers/integration.ts:1765-1770`). No caller — ledger §AI provider target.
- The generic `/target/{targetId}` routes accept provider-owned targets: `verifyApiKeyTargetAccess` gates GET/POST/DELETE (`server/routers/integration.ts:783-805`).

## Read behavior details

- 404 path: `client.IsNotFound` branch (`provider/resource_ai_provider_target.go:579`) — `tflog.Warn` "AI provider target %d of provider %d was deleted out-of-band, removing it from state" (`:589-597`) then `resp.State.RemoveResource` (`:598`); other failures add `Error reading AI provider target` (`:601`).
- Computed settlement: create sets `ID`/`InternalPort`/`HCHealth` from the response (`:559-564`); Read re-reads all of them (`:605-618`).
- Health-check rebuild gated on `if target.HCHostname != nil && target.HCPort != nil` (`:623`); otherwise the block already in state is echoed back (comment `:620-622`). Headers: non-nil wire list → `ListValue` over the `name`/`value` object type (`:641-672`); nil → typed `ListNull` (`:673-684`), mirroring `pangolin_target`.
- `hc_health` value domain: the server seeds "unhealthy" when the health check is enabled at create and "unknown" otherwise, and health probes may later move it to "healthy" (test comment `provider/resource_ai_provider_target_test.go:20-24`).

## ID handling and ImportState

- Create: `data.ID = types.Int64PointerValue(created.ID)` (`provider/resource_ai_provider_target.go:559`); the wire `ID` maps to JSON `targetId` (`internal/client/target.go:31`).
- Read: `data.ID = types.Int64PointerValue(target.ID)` (`:605`). Update: `data.ID = state.ID` (`:716`).
- ImportState (`:745-756`): bare integer identifier, `strconv.ParseInt` (`:746`); format error `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` (`:748-752`); seeds `path.Root("id")` only (`:755`) — the follow-up Read seeds `provider_id` and `site_id` from the target's own row, which `ImportStateVerify` then checks (test `:52-61`).

## Literal error strings (`provider/resource_ai_provider_target.go`)

- `Error creating AI provider target` (`:555`); `Error reading AI provider target` (`:601`); `Error updating AI provider target` (`:712`); `Error deleting AI provider target` (`:740`); `Unexpected Import Identifier` (`:749`).

## Acceptance tests (`provider/resource_ai_provider_target_test.go`)

Six groups:

- `TestAccAiProviderTarget_Basic` (`:32`) — the minimal signed-off example (`examples/resources/pangolin_ai_provider_target/resource.tf`): defaults land (`method` https `:78`, `enabled` true `:79`, `priority` 100 `:81`), unset optionals null (`:89-93`), computed attributes present (`:83`, `:86-87`); the import step pins the bare-integer identifier with `ImportStateVerify` (`:52-61`).
- `TestAccAiProviderTarget_Full` (`:103`) — `examples/resources/pangolin_ai_provider_target/resource_full.tf`: full option surface incl. priority 200 above the plain-target ceiling (`:179`) and a health check with headers (`:183-192`); then flips every mutable attribute in place (update action pinned `:134-141`) and finally proves the `site_id` replacement rule (replace action pinned `:148-154`). The `targetID` CompareValue (`:115`) pins the id across steps so a silent destroy+recreate cannot pass.
- `TestAccAiProviderTarget_OptionalRemoval` (`:271`) — the removal-semantics pin; each step pairs state checks with `PostApplyPostRefresh` empty-plan checks. Removes one hc field (`:297-313`), the whole block (`:314-331`), the path pair (`:332-348` — all four land null because a null pathMatchType forces the server to null the rewrite pair), and re-adds the block with `headers = []` (`:349-366` — `ListSizeExact(0)` rejects both a null and a populated list, `:432-434`).
- `TestAccAiProviderTarget_Multiple` (`:623`) — `examples/resources/pangolin_ai_provider_target/resource_multiple.tf`: two targets on one provider; the differing ids prove the server does not upsert (`ValuesDiffer` `:656`).
- `TestAccAiProviderTarget_Disappears` (`:666`) — out-of-band delete via the target's own id (`:717-724`) → Read removes state (non-empty plan `:688`) → recreate; destroy tolerates the DELETE answering 404 afterwards.
- `TestAccAiProviderTarget_ValidationExpectError` (`:749`) — plan-time `AlsoRequires` rejection (`:771-776`, message regexp `:760`) and the server routing-mode 400 for a url-routed provider (`:777-782`, regexp `:763`).
- All cases: `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider_target", testAccCheckAiProviderTargetGone)` (`:46` etc.; the gone-check `:729-743`), randomized fixture identities via `testRandToken()`, fixtures inside the `test-tf` org.

## Examples

- `examples/resources/pangolin_ai_provider_target/resource.tf` — minimal: custom provider in target routing mode, no `upstream_url` (comment `:1-4` records the server clearing it).
- `examples/resources/pangolin_ai_provider_target/resource_full.tf` — method, both pairs, priority 200, health check with headers (comment `:1-3` records the http/https-only method and the https default).
- `examples/resources/pangolin_ai_provider_target/resource_multiple.tf` — two targets on one provider, priority-differentiated (comment `:1-2` records the no-upsert behavior).