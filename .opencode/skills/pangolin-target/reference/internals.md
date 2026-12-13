# pangolin_target resource internals

All citations are workspace-relative `path:line`. Re-anchored 2026-12-13 after `66cc65d` (Read keeps `health_check.enabled`, typed-null headers) and its test follow-up.

## Registration and TypeName

- TypeName built at `provider/resource_target.go:76-78`: `resp.TypeName = req.ProviderTypeName + "_target"`; provider TypeName is `pangolin` (`provider/provider.go:33`).
- Factory `NewTargetResource` at `provider/resource_target.go:30`; marker vars `var _ resource.Resource` (`:27`) and `ResourceWithImportState` (`:28`); struct `targetResource` holds `client *client.Client` (`:34-36`).
- Registered in `Resources()` at `provider/provider.go:90`.
- Model structs: top-level fields `provider/resource_target.go:38-52`; nested health-check fields `:54-69`; header struct `:71-74`.

## Attribute table (schema map, `provider/resource_target.go`)

`lines` spans each attribute from its declaration line to its own closing brace.

| tfsdk | Go field | Type | req/computed | constraints | lines |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` (`:84`) | Computed | `UseStateForUnknown` (`:87-89`) | 84-90 |
| `resource_id` | `ResourceID` | Int64 (`:91`) | Required (`:92`) | `RequiresReplace` (`:95`) | 91-97 |
| `site_id` | `SiteID` | Int64 (`:98`) | Required (`:99`) | `RequiresReplace` (`:102`) | 98-104 |
| `ip` | `IP` | String (`:105`) | Required (`:106`) | — | 105-108 |
| `port` | `Port` | `schema.Int32Attribute` (`:109`) | Required (`:110`) | `Between(1, 65535)` (`:113`) | 109-115 |
| `method` | `Method` | String (`:116`) | Optional+Computed | `Default: StaticString("http")` (`:119`); `OneOf(http,https,h2c)` (`:122`) | 116-124 |
| `enabled` | `Enabled` | Bool (`:125`) | Optional+Computed | `Default: StaticBool(true)` (`:128`) | 125-130 |
| `path` | `Path` | String (`:131`) | Optional | `AlsoRequires(path_match_type)` (`:135`) | 131-137 |
| `path_match_type` | `PathMatchType` | String (`:138`) | Optional | `OneOf(prefix,exact,regex)` (`:142`); `AlsoRequires(path)` (`:143`) | 138-145 |
| `rewrite_path` | `RewritePath` | String (`:146`) | Optional | `AlsoRequires(rewrite_path_type)` (`:150`) | 146-152 |
| `rewrite_path_type` | `RewritePathType` | String (`:153`) | Optional | `OneOf(prefix,exact,regex,stripPrefix)` (`:157`); `AlsoRequires(rewrite_path)` (`:158`) | 153-160 |
| `priority` | `Priority` | Int32 (`:161`) | Optional+Computed | `Default: StaticInt(100)` (`:165`); `Between(1,100)` (`:167`) | 161-169 |
| `health_check` | `HealthCheck` | `schema.SingleNestedAttribute` (`:170`) | Optional (`:284`) | — | 170-286 |

### `health_check` children (`provider/resource_target.go`)

| tfsdk | Type | req/computed | constraints | lines |
|---|---|---|---|---|
| `enabled` | Bool (`:172`) | Optional+Computed | `Default: StaticBool(false)` (`:175`) | 172-177 |
| `path` | String (`:178`) | Optional | `LengthAtLeast(1)` (`:181`) | 178-184 |
| `scheme` | String (`:185`) | Optional+Computed | `Default "http"` (`:188`); `OneOf(http,https)` (`:191`) | 185-193 |
| `mode` | String (`:194`) | Optional+Computed | `Default "http"` (`:197`); `OneOf("http")` — single-value set (`:200`) | 194-202 |
| `hostname` | String (`:203`) | **Required** (`:204`) | — | 203-206 |
| `port` | Int32 (`:207`) | **Required** (`:208`) | `Between(1, 65535)` (`:211`) | 207-213 |
| `interval` | Int32 (`:214`) | Optional+Computed | `Default 5` (`:218`); `AtLeast(5)` (`:220`) | 214-222 |
| `unhealthy_interval` | Int32 (`:223`) | Optional+Computed | `Default 5` (`:227`); `AtLeast(5)` (`:229`) | 223-231 |
| `timeout` | Int32 (`:232`) | Optional+Computed | `Default 1` (`:236`); `AtLeast(1)` (`:238`) | 232-240 |
| `follow_redirects` | Bool (`:241`) | Optional+Computed | `Default true` (`:244`) | 241-246 |
| `method` | String (`:247`) | Optional+Computed | `Default "GET"` (`:251`); `OneOf(GET,PUT,POST,HEAD,DELETE)` (`:253`) | 247-255 |
| `status` | Int32 (`:256`) | Optional, **not** Computed | `AtLeast(1)` (`:260`) | 256-262 |
| `tls_server_name` | String (`:263`) | Optional | none | 263-266 |
| `headers` | `ListNestedAttribute` (`:267`) | Optional (`:280`) | children `name` Required (`:271`), `value` Required (`:275`) | 267-282 |

## AlsoRequires pairs

- `path` ↔ `path_match_type`: `provider/resource_target.go:135` and `provider/resource_target.go:143`.
- `rewrite_path` ↔ `rewrite_path_type`: `provider/resource_target.go:150` and `provider/resource_target.go:158`.

## Operations and client endpoints (`internal/client/target.go`)

- Create: `CreateTarget(resID, target)` — `path = fmt.Sprintf("/resource/%d/target", resID)` (`internal/client/target.go:97`), `doRequest("PUT", ...)` (`:99`); called at `provider/resource_target.go:350` with `data.ResourceID.ValueInt64()`.
- Read: `GetTarget` — `path = "/target/%d"` (`internal/client/target.go:109`), GET at `:110`; called at `provider/resource_target.go:369`.
- Update: `UpdateTarget` — `path = "/target/%d"` (`internal/client/target.go:120`), POST at `:121`; called at `provider/resource_target.go:525`, result discarded (`_`).
- Delete: `DeleteTarget` — `path = "/target/%d"` (`internal/client/target.go:131`), DELETE at `:132`; called at `provider/resource_target.go:543`.
- Dead template comment `// Add other optional fields if needed...` at `internal/client/target.go:98`.

## Read behavior details

- health-check rebuild is gated by `if target.HCHostname != nil && target.HCPort != nil {` at `provider/resource_target.go:410`; the block body runs `:411-475` and assigns `data.HealthCheck` at `:473-474`. When the guard fails, no rebuild happens and the planned value survives (there is still no clearing branch).
- FIXED (`66cc65d`): the rebuild sets `Enabled: types.BoolPointerValue(target.HCEnabled)` at `provider/resource_target.go:412` — the health-check's own wire field (`internal/client/target.go:19`), not the top-level target `Enabled` flag (`:398`). Create (`provider/resource_target.go:334`) and Update (`:509`) write `healthcheck.Enabled` into `HCEnabled`, so the value now survives the first `Read` instead of flipping to the top-level flag.
- The headers sub-block guards `if target.HCHeaders != nil` at `provider/resource_target.go:428`; the else branch (`:460-471`, added by `66cc65d`) emits `types.ListNull` over the schema's `name`/`value` object type, so a health check without headers lands in state as `health_check.headers = null` — a typed null that survives the `DynamicPseudoType` conversion at `:473`, unlike the old untyped zero value.
- 404 path present: `doRequest` returns `NotFoundError` on HTTP 404 (`internal/client/client.go:204-206`), and `Read` branches on `client.IsNotFound` (`provider/resource_target.go:371`) — `tflog.Warn` "Target %d of resource %d was deleted out-of-band, removing it from state" (`:381-:389`, message `:384`) then `resp.State.RemoveResource(ctx)` (`:390`); other failures still add `Error reading target` (`:393`).

## ID handling

- Create: `data.ID = types.Int64PointerValue(created.ID)` (`provider/resource_target.go:356`); on the wire `ID` maps to JSON `targetId` (`internal/client/target.go:12`), not `resourceId` (`:14`).
- Read: `data.ID = types.Int64PointerValue(target.ID)` (`provider/resource_target.go:397`).
- Update: `data.ID = state.ID` (`provider/resource_target.go:531`); the `UpdateTarget` response is ignored at `:525`, so every non-`id` attribute comes from the plan rather than the API — asymmetric with `Read`.

## ImportState (`provider/resource_target.go:554-565`)

- Bare integer identifier only; no split on `/`. `strconv.ParseInt(req.ID, 10, 64)` at `:555`.
- AddError `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` at `:557-560`.
- Sets `path.Root("id")` only, at `:564` — required attributes `resource_id`, `site_id`, `ip`, `port` are seeded solely by the follow-up `Read`.

## Literal error strings (AddError titles, `provider/resource_target.go`)

- `:298` `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T`.
- `:352` `Error creating target`. `:393` `Error reading target`. `:527` `Error updating target`. `:549` `Error deleting target`.
- `:558` `Unexpected Import Identifier` (message at `:559`).

## Other behaviors

- `Delete` is idempotent for not-found: `client.IsNotFound(err)` returns quietly (`provider/resource_target.go:545-:548`); other failures add `Error deleting target` (`:549`). `TestAccTarget_Disappears` (`provider/resource_target_test.go:76`) covers destroy via `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_target", testAccCheckTargetGone)` (`:108`).
- Wire quirk: `hcHeaders` may arrive as a stringified JSON array on `PUT`; a custom `UnmarshalJSON` at `internal/client/target.go:51-83` double-decodes when the payload begins with `"` (`:58-70`, `readToTargetHeaders` call `:65`).

## Acceptance tests (`provider/resource_target_test.go`)

- Three tests: `TestAccTarget_Basic` (`:17`), `TestAccTarget_Disappears` (`:76`), and `TestAccTarget_HealthCheckEnabledSurvivesRefresh` (`:221`, comment `:211-220`, added by `66cc65d`).
- `TestAccTarget_Basic` step 1 (`:30-40`): creates via `testAccTargetConfig("10.0.0.1", 80, rName)` (`:31`); asserts the site's server-allocated `address` NotNull (`:35`), `ip` (`:36`), `port` (`:37`), and `id` set (`:38`). Step 2 (`:41-47`): re-config `"10.0.0.2", 443` (`:42`); asserts only `ip` (`:44`) and `port` (`:45`) — no `id`, no health-check assertion. No `CheckDestroy`.
- `TestAccTarget_Disappears`: out-of-band delete appended to the step's state checks (`testAccDeleteOutOfBandStateCheck` call `:96`), `ExpectNonEmptyPlan` (`:98`), recreate step (`:100-104`), then `CheckDestroy` (`:108`). Helpers `testAccDeleteTargetOutOfBand` (`:54`) and `testAccCheckTargetGone` (`:144`).
- `TestAccTarget_HealthCheckEnabledSurvivesRefresh`: single step; the fixture sets the two flags to opposite values — top-level `enabled = true` (`:285`), `health_check.enabled = false` (`:288`) — and the checks pin `ip`/`port`/`id` (`:237-239`), top-level `enabled` true (`:241`), `health_check.enabled` false (`:245`), and `health_check.headers` `knownvalue.Null()` (`:250`, comment `:246-249`: the fixture configures no headers, and a DynamicPseudoType value breaks conversion). Config helper `testAccTargetConfigHealthCheckEnabledMismatch` (`:260-294`); `CheckDestroy` (`:256`).
- Config helper `testAccTargetConfig` (`:160-209`) declares a sibling `pangolin_resource` (`:167-173`) that uses `mode = "http"` at `:170` (the old `http`/`protocol` pair is gone), a `pangolin_site` fixture (`:175-178`), the target under test `pangolin_target.test` (`:180-186`), and a second target `test_healthcheck` (`:188-207`) with a full `health_check` block incl. `headers[{name, value}]` (`:195-205`) — declared but never asserted.

## Docs vs code (`docs/resources/target.md`)

- Example (`:16-27`) uses `resource_id`, `site_id`, `ip`, `port` plus a `health_check` block of `enabled`, `hostname`, `port`; its `enabled = true` (`:23`) contradicts the schema default `false` (`provider/resource_target.go:175`). The example also embeds a `pangolin_resource` block (`:29-35`) that uses `mode = "http"` at `:32` (mirrored in `examples/resources/pangolin_target/resource.tf:14-20`, `mode` at `:17`).
- Required lists agree with the schema: top-level `ip`, `port`, `resource_id`, `site_id` (`docs/resources/target.md:48-51`); health-check `hostname`, `port` (`:73-74`); header `name`, `value` (`:96-97`).
- Read-Only list shows only `id` (`docs/resources/target.md:66`) even though `method`, `enabled`, `priority`, and the health-check defaults are `Computed: true` in the schema.
- Generated docs drop all validators, plan modifiers, and default values: `Between(1,65535)` (`:113`), `Between(1,100)` (`:167`), `AtLeast(5)` (`:220`, `:229`), `AtLeast(1)` (`:238`, `:260`), `LengthAtLeast(1)` (`:181`), the `OneOf` sets (`:122`, `:142`, `:157`, `:191`, `:200`, `:253`), the `AlsoRequires` pairs (`:135`, `:143`, `:150`, `:158`), `RequiresReplace` (`:95`, `:102`), `UseStateForUnknown` (`:87-89`), and the defaults (`:119`, `:128`, `:165`, `:175`, `:188`, `:197`, `:218`, `:227`, `:236`, `:244`, `:251`). tfplugindocs does not render those fields.
