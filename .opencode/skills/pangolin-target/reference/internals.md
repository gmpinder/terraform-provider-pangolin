# pangolin_target resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- TypeName built at `provider/resource_target.go:75-76`: `resp.TypeName = req.ProviderTypeName + "_target"`; provider TypeName is `pangolin` (`provider/provider.go:33`).
- Factory `NewTargetResource` at `provider/resource_target.go:29`; marker vars `var _ resource.Resource` (`:26`) and `ResourceWithImportState` (`:27`); struct `targetResource` holds `client *client.Client` (`:33`).
- Registered in `Resources()` at `provider/provider.go:90`.
- Model structs: top-level fields `provider/resource_target.go:38-51`; nested health-check fields `:53-68`; header struct `:70-73`.

## Attribute table (schema map, `provider/resource_target.go`)

| tfsdk | Go field | Type | req/computed | constraints | lines |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` (`:83`) | Computed | `UseStateForUnknown` (`:86-88`) | 83-88 |
| `resource_id` | `ResourceID` | Int64 (`:90`) | Required (`:91`) | `RequiresReplace` (`:94`) | 90-95 |
| `site_id` | `SiteID` | Int64 (`:97`) | Required (`:98`) | `RequiresReplace` (`:101`) | 97-102 |
| `ip` | `IP` | String (`:104`) | Required (`:105`) | — | 104-106 |
| `port` | `Port` | `schema.Int32Attribute` (`:108`) | Required (`:109`) | `Between(1, 65535)` (`:112`) | 108-113 |
| `method` | `Method` | String (`:115`) | Optional+Computed | `Default: StaticString("http")` (`:118`); `OneOf(http,https,h2c)` (`:121`) | 115-122 |
| `enabled` | `Enabled` | Bool (`:124`) | Optional+Computed | `Default: StaticBool(true)` (`:127`) | 124-128 |
| `path` | `Path` | String (`:130`) | Optional | `AlsoRequires(path_match_type)` (`:134`) | 130-135 |
| `path_match_type` | `PathMatchType` | String (`:137`) | Optional | `OneOf(prefix,exact,regex)` (`:141`); `AlsoRequires(path)` (`:142`) | 137-143 |
| `rewrite_path` | `RewritePath` | String (`:145`) | Optional | `AlsoRequires(rewrite_path_type)` (`:149`) | 145-150 |
| `rewrite_path_type` | `RewritePathType` | String (`:152`) | Optional | `OneOf(prefix,exact,regex,stripPrefix)` (`:156`); `AlsoRequires(rewrite_path)` (`:157`) | 152-158 |
| `priority` | `Priority` | Int32 (`:160`) | Optional+Computed | `Default: StaticInt(100)` (`:164`); `Between(1,100)` (`:166`) | 160-167 |
| `health_check` | `HealthCheck` | `schema.SingleNestedAttribute` (`:169`) | Optional (`:283`) | — | 169-283 |

### `health_check` children (`provider/resource_target.go`)

| tfsdk | Type | req/computed | constraints | lines |
|---|---|---|---|---|
| `enabled` | Bool (`:171`) | Optional+Computed | `Default: StaticBool(false)` (`:174`) | 171-175 |
| `path` | String (`:177`) | Optional | `LengthAtLeast(1)` (`:180`) | 177-181 |
| `scheme` | String (`:184`) | Optional+Computed | `Default "http"` (`:187`); `OneOf(http,https)` (`:190`) | 184-191 |
| `mode` | String (`:193`) | Optional+Computed | `Default "http"` (`:196`); `OneOf("http")` — single-value set (`:199`) | 193-200 |
| `hostname` | String (`:202`) | **Required** (`:203`) | — | 202-204 |
| `port` | Int32 (`:206`) | **Required** (`:207`) | `Between(1, 65535)` (`:210`) | 206-211 |
| `interval` | Int32 (`:213`) | Optional+Computed | `Default 5` (`:217`); `AtLeast(5)` (`:219`) | 213-220 |
| `unhealthy_interval` | Int32 (`:222`) | Optional+Computed | `Default 5` (`:226`); `AtLeast(5)` (`:228`) | 222-229 |
| `timeout` | Int32 (`:231`) | Optional+Computed | `Default 1` (`:235`); `AtLeast(1)` (`:237`) | 231-238 |
| `follow_redirects` | Bool (`:240`) | Optional+Computed | `Default true` (`:243`) | 240-244 |
| `method` | String (`:246`) | Optional+Computed | `Default "GET"` (`:250`); `OneOf(GET,PUT,POST,HEAD,DELETE)` (`:252`) | 246-253 |
| `status` | Int32 (`:255`) | Optional, **not** Computed | `AtLeast(1)` (`:259`) | 255-260 |
| `tls_server_name` | String (`:262`) | Optional | none | 262-263 |
| `headers` | `ListNestedAttribute` (`:266`) | Optional (`:279`) | children `name` Required (`:270`), `value` Required (`:274`) | 266-282 |

## AlsoRequires pairs

- `path` ↔ `path_match_type`: `provider/resource_target.go:134` and `provider/resource_target.go:142`.
- `rewrite_path` ↔ `rewrite_path_type`: `provider/resource_target.go:149` and `provider/resource_target.go:157`.

## Operations and client endpoints (`internal/client/target.go`)

- Create: `CreateTarget(resID, target)` — `path = fmt.Sprintf("/resource/%d/target", resID)` (`internal/client/target.go:96`), `doRequest("PUT", ...)` (`:98`); called at `provider/resource_target.go:349` with `data.ResourceID.ValueInt64()`.
- Read: `GetTarget` — `path = "/target/%d"` (`internal/client/target.go:108`), GET at `:109`; called at `provider/resource_target.go:368`.
- Update: `UpdateTarget` — `path = "/target/%d"` (`internal/client/target.go:119`), POST at `:120`; called at `provider/resource_target.go:491`, result discarded (`_`).
- Delete: `DeleteTarget` — `path = "/target/%d"` (`internal/client/target.go:130`), DELETE at `:131`; called at `provider/resource_target.go:509`.
- Dead template comment `// Add other optional fields if needed...` at `internal/client/target.go:97`.

## Read behavior details

- health-check rebuild is gated by `if target.HCHostname != nil && target.HCPort != nil {` at `provider/resource_target.go:387-388`; the block body runs `:388-441` and assigns `data.HealthCheck` at `:439-441`. When the guard fails, no rebuild happens and the planned value survives.
- Bug: the rebuild sets `Enabled: types.BoolPointerValue(target.Enabled)` at `provider/resource_target.go:389` — the top-level target enabled flag, not the health-check's own field. The client's wire field for it is `HCEnabled` (`internal/client/target.go:18`). Create (`provider/resource_target.go:333`) and Update (`:475`) correctly write `healthcheck.Enabled` into `HCEnabled`, so the value is lost on the first `Read`.
- The headers sub-block carries an extra guard `if target.HCHeaders != nil` at `provider/resource_target.go:405` with no else branch, so `healthcheck.Headers` stays null when the API omits them.
- 404 path now present: `doRequest` returns `NotFoundError` on HTTP 404 (`internal/client/client.go:89-:91`), and `Read` branches on `client.IsNotFound` (`provider/resource_target.go:371`) — `tflog.Warn` "Target %d of resource %d was deleted out-of-band, removing it from state" (`:381-:389`, message `:384`) then `resp.State.RemoveResource(ctx)` (`:390`); other failures still add `Error reading target` (`:393`).

## ID handling

- Create: `data.ID = types.Int64PointerValue(created.ID)` (`provider/resource_target.go:355`); on the wire `ID` maps to JSON `targetId` (`internal/client/target.go:11`), not `resourceId` (`:13`).
- Read: `data.ID = types.Int64PointerValue(target.ID)` (`provider/resource_target.go:374`).
- Update: `data.ID = state.ID` (`provider/resource_target.go:497`); the `UpdateTarget` response is ignored at `:491`, so every non-`id` attribute comes from the plan rather than the API — asymmetric with `Read`.

## ImportState (`provider/resource_target.go:515-530`)

- Bare integer identifier only; no split on `/`. `strconv.ParseInt(req.ID, 10, 64)` at `:517`.
- AddError `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` at `:519-522`.
- Sets `path.Root("id")` only, at `:526` — required attributes `resource_id`, `site_id`, `ip`, `port` are seeded solely by the follow-up `Read`.

## Literal error strings (AddError titles, `provider/resource_target.go`)

- `:297` `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T`.
- `:351` `Error creating target`. `:370` `Error reading target`. `:493` `Error updating target`. `:511` `Error deleting target`.
- `:519` `Unexpected Import Identifier` (message at `:521`).

## Other behaviors

- `Delete` is idempotent for not-found: `client.IsNotFound(err)` returns quietly (`provider/resource_target.go:534-:536`); other failures add `Error deleting target` (`:538`). `TestAccTarget_Disappears` (`provider/resource_target_test.go:64`) covers destroy via `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_target", testAccCheckTargetGone)` (`:93`).
- Wire quirk: `hcHeaders` may arrive as a stringified JSON array on `PUT`; a custom `UnmarshalJSON` at `internal/client/target.go:50-82` double-decodes when the payload begins with `"` (`:57-69`).

## Acceptance tests (`provider/resource_target_test.go`)

- Two tests: `TestAccTarget_Basic` (`:11`) and `TestAccTarget_Disappears` (`:64`) — the latter deletes out-of-band during Check (`testAccDeleteOutOfBand` call `:81`), expects a non-empty plan, then destroys under `CheckDestroy` (`:93`).
- Step 1 (`:20-27`): creates via `testAccTargetConfig("10.0.0.1", 80)` (`:21`); asserts `ip` (`:23`), `port` (`:24`), and `id` set (`:25`).
- Step 2 (`:28-34`): re-config `"10.0.0.2", 443` (`:29`); asserts only `ip` (`:31`) and `port` (`:32`) — no `id`, no health-check assertion.
- Config helper `testAccTargetConfig` (`:39-88`) declares a sibling `pangolin_resource` (`:46-52`) that now uses `mode = "http"` at `:49` (the old `http`/`protocol` pair is gone), a `pangolin_site` fixture (`:54-57`), the target under test `pangolin_target.test` (`:59-65`), and a second target `test_healthcheck` (`:67-86`) with a full `health_check` block including `headers[{name, value}]` — declared but never asserted.

## Docs vs code (`docs/resources/target.md`)

- Example (`:16-27`) uses `resource_id`, `site_id`, `ip`, `port` plus a `health_check` block of `enabled`, `hostname`, `port`; its `enabled = true` contradicts the schema default `false` (`provider/resource_target.go:174`). The example also embeds a `pangolin_resource` block (`:29-35`) that now uses `mode = "http"` at `:32` (mirrored in `examples/resources/pangolin_target/resource.tf:14-20`, `mode` at `:17`).
- Required lists agree with the schema: top-level `ip`, `port`, `resource_id`, `site_id` (`docs/resources/target.md:47-52`); health-check `hostname`, `port` (`:72-75`); header `name`, `value` (`:95-98`).
- Read-Only list shows only `id` (`docs/resources/target.md:65-67`) even though `method`, `enabled`, `priority`, and the health-check defaults are `Computed: true` in the schema.
- Generated docs drop all validators, plan modifiers, and default values: `Between(1,65535)` (`:112`), `Between(1,100)` (`:166`), `AtLeast(5)` (`:219`, `:228`), `AtLeast(1)` (`:237`, `:259`), `LengthAtLeast(1)` (`:180`), the `OneOf` sets (`:121`, `:141`, `:156`, `:190`, `:199`, `:252`), the `AlsoRequires` pairs (`:134`, `:142`, `:149`, `:157`), `RequiresReplace` (`:94`, `:101`), `UseStateForUnknown` (`:86-88`), and the defaults (`:118`, `:127`, `:164`, `:174`, `:187`, `:196`, `:217`, `:226`, `:235`, `:243`, `:250`). tfplugindocs does not render those fields.
