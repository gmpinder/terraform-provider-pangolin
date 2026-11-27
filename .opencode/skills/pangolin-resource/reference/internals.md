# pangolin_resource resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_resource"` at `provider/resource_resource.go:97`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewResourceResource` at `provider/resource_resource.go:35`; markers `var _ resource.Resource` / `ResourceWithImportState` / `ResourceWithUpgradeState` at `:31-33`; struct `:39-41` holds `client *client.Client`.
- Model `resourceResourceModel` fields `provider/resource_resource.go:43-68` (has `Mode` `:47`, no `Http`/`Protocol`); nested header model struct `:70-73`.
- Registered `NewResourceResource,` in `Resources()` at `provider/provider.go:92` (`Resources()` spans `:88-94`).
- Schema description: "Manages an app-style resource (HTTP/TCP/UDP)." at `provider/resource_resource.go:102` (V0) and `:400` (V1).
- Framework dependency: terraform-plugin-framework v1.19.0, `go.mod:8`.

## Attribute table (V1 schema, `provider/resource_resource.go`, Schema at `:397`)

Attribute blocks run from one declaration line to the next; all constraints below are inside that range.

| tfsdk | declared | req | Computed | constraints / modifiers |
|---|---|---|---|---|
| `id` (Int64) | 402 | — | `:403` | `UseStateForUnknown` `:406` |
| `org_id` | 409 | `:410` | — | `RequiresReplace` `:413` |
| `name` | 416 | `:417` | — | `LengthBetween(1, 255)` `:420` |
| `nice_id` | 423 | — | `:425` | `LengthBetween(1, 255)` `:428`, regex `^[a-zA-Z0-9-]+$` `:429-432`, `UseStateForUnknown` `:435` |
| `mode` | 438 | `:439` | — | `OneOf("http","ssh","rdp","vnc","tcp","udp","inference")` `:442`, `RequiresReplace` `:445` |
| `enabled` | 448 | — | `:450` | `booldefault.StaticBool(true)` `:451` |
| `subdomain` | 454 | — | — | hostname regex `:458-460`; `ConflictsWith(proxyExpressions...)` `:462` |
| `domain_id` | 465 | — | — | `ConflictsWith(proxyExpressions...)` `:469` |
| `sticky_session` | 472 | — | `:474` | `UseStateForUnknown` `:480`; conflicts `:477` |
| `post_auth_path` | 483 | — | — | conflicts `:487` |
| `ssl` | 490 | — | `:492` | `UseStateForUnknown` `:498`; conflicts `:495` |
| `block_access` | 501 | — | `:503` | `UseStateForUnknown` `:509`; conflicts `:506` |
| `sso` | 512 | — | `:514` | `UseStateForUnknown` `:520`; conflicts `:517` |
| `tls_server_name` | 523 | — | — | `AlsoRequires` `:527-529` (`path.MatchRoot("ssl")` `:528`); conflicts `:530` |
| `host_header` | 533 | — | — | conflicts `:537` |
| `headers` | 540 | — | — | children: `name` `:543` Required `:544`, `value` `:547` Required `:548`; conflicts `:556` |
| `email_whitelist_enabled` | 559 | — | `:561` | `UseStateForUnknown` `:567`; conflicts `:564` |
| `email_whitelist` | 570 | — | `:572` | `ElementType: types.StringType` `:575`, default `[]` `:574`, `UniqueValues()` `:578`, `AlsoRequires(email_whitelist_enabled)` `:577`; conflicts `:579`, `UseStateForUnknown` `:582` |
| `apply_rules` | 585 | — | `:587` | conflicts `:590`, `UseStateForUnknown` `:593` |
| `users` | 596 | — | `:598` | `ElementType: types.StringType` `:599`, default `[]` `:600`, `UniqueValues()` `:604`, `AlsoRequires(sso)` `:603`; conflicts `:605`, `UseStateForUnknown` `:608` |
| `roles` | 611 | — | `:613` | `ElementType: types.Int64Type` `:614`, default `[]` `:615`, `UniqueValues()` `:619`, `AlsoRequires(sso)` `:618`; conflicts `:620`, `UseStateForUnknown` `:623` |
| `proxy_port` | 626 | — | — | `Between(1, 65535)` `:630`; `ConflictsWith(httpExpressions...)` `:631` |
| `proxy_protocol` | 634 | — | `:636` | `ConflictsWith(httpExpressions...)` `:639`, `UseStateForUnknown` `:642` |
| `proxy_protocol_version` | 645 | — | `:647` | `OneOf(1, 2)` `:650`, `ConflictsWith(httpExpressions...)` `:651`, `UseNonNullStateForUnknown()` `:654` |

## Expression groups and ConflictsWith (`provider/resource_resource.go`)

- `proxyExpressions` built at `:75`, members at `:76-78`: `proxy_port`, `proxy_protocol`, `proxy_protocol_version`.
- `httpExpressions` built at `:80`, 13 members at `:81-93`: `domain_id`, `subdomain`, `sticky_session`, `post_auth_path`, `sso`, `tls_server_name`, `headers`, `host_header`, `email_whitelist_enabled`, `block_access`, `email_whitelist`, `users`, `roles`.
- `ConflictsWith(proxyExpressions...)` on http fields: `:462` `:469` `:477` `:487` `:495` `:506` `:517` `:530` `:537` `:556` `:564` `:579` `:590` `:605` `:620`.
- `ConflictsWith(httpExpressions...)` on proxy fields: `:631` (`proxy_port`), `:639` (`proxy_protocol`), `:651` (`proxy_protocol_version`).
- FIXED: `subdomain` now carries `ConflictsWith(proxyExpressions...)` at `:462` and `proxy_port` carries `ConflictsWith(httpExpressions...)` at `:631` — the old empty calls are gone. (The V0 schema `:100-367` mirrors the same real args at `:171`/`:340`.)
- Because `ssl` (`:495`) and `apply_rules` (`:590`) conflict only with the `proxyExpressions` trio, and `proxy_protocol`/`proxy_protocol_version` conflict only with the 13 `httpExpressions` members, `ssl = true` alongside `proxy_protocol = true` is schema-legal; `ssl = true` alongside `proxy_port` is not.

## AlsoRequires (one-directional)

- `email_whitelist` → `email_whitelist_enabled`: `provider/resource_resource.go:577`.
- `users` → `sso`: `provider/resource_resource.go:603`; `roles` → `sso`: `provider/resource_resource.go:618`.
- `tls_server_name` → `ssl`: expression at `provider/resource_resource.go:527-529`.

## checkConflicts (`provider/resource_resource.go:550`)

Conditions and matching `AddError` title/message pairs (title, message in literal backticks); `rawMode()` (`:840-842`) is true for `tcp`/`udp`:

- `:845` `!rawMode(data.Mode.ValueString()) && data.DomainID.IsNull()` → `:846` "`domain_id` is null" / "`domain_id` must not be null if `mode` is not `tcp` or `udp`."
- `:849` `rawMode(...) && data.ProxyPort.IsNull()` → `:850` "`proxy_port` is null" / "`proxy_port` must not be null if `mode` is `tcp` or `udp`."
- `:853` `rawMode(...) && data.EmailWhitelistEnabled.ValueBool()` → `:854` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` if `email_whitelist_enabled` is `true`"
- `:857` `!data.EmailWhitelistEnabled.ValueBool() && len(data.EmailWhiteList.Elements()) > 0` → `:858` "`email_whitelist_enabled` is `false`" / "`email_whitelist_enabled` must be `true` to set `email_whitelist`"
- `:861` `!data.Sso.ValueBool() && len(data.Roles.Elements()) > 0` → `:862` "`sso` is `false`" / "`sso` must be `true` to set `roles`"
- `:865` `!data.Sso.ValueBool() && len(data.Users.Elements()) > 0` → `:866` "`sso` is `false`" / "`sso` must be `true` to set `users`"
- `:869` `rawMode(...) && len(data.Roles.Elements()) > 0` → `:870` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` to set `roles`"
- `:873` `rawMode(...) && len(data.Users.Elements()) > 0` → `:874` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` to set `users`"

Called from Create at `provider/resource_resource.go:681` and Update at `:975`.

## Operation signatures

Metadata `provider/resource_resource.go:96`, Schema `:397`, Configure `:661`, Create `:674`, `checkConflicts` `:844`, Read `:878`, Update `:970`, Delete `:1075`, ImportState `:1089`, UpgradeState `:1102`. Configure errors `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` at `:668`.

## Client endpoints (`internal/client/resource.go`)

| function | sig | path (`fmt.Sprintf`) | verb |
|---|---|---|---|
| `CreateResource(orgID, *Resource)` | `:124` | `"/org/%s/resource"` `:125` | `PUT` `:126` |
| `GetResource(resID)` | `:135` | `"/resource/%d"` `:136` | `GET` `:137` |
| `UpdateResource(resID, *Resource)` | `:146` | `"/resource/%d"` `:147` | `POST` `:148` |
| `UpdateResourceUsers(resID, users)` | `:155` | `"/resource/%d/users"` `:156` | `POST` `:160` |
| `UpdateResourceRoles(resID, roles)` | `:167` | `"/resource/%d/roles"` `:168` | `POST` `:172` |
| `GetResourceUsers(resID)` | `:179` | `"/resource/%d/users"` `:180` | `GET` `:181` |
| `GetResourceRoles(resID)` | `:203` | `"/resource/%d/roles"` `:204` | `GET` `:205` |
| `DeleteResource(resID)` | `:228` | `"/resource/%d"` `:229` | `DELETE` `:230` |
| `GetEmailWhiteList(resdID)` (param typo) | `:234` | `"/resource/%d/whitelist"` with `resdID` `:235` | `GET` `:236` |
| `UpdateEmailWhitelist(resID, emailAddresses)` | `:261` | `"/resource/%d/whitelist"` `:262` | `POST` `:267` |

The transport now special-cases 404: `doRequest` (`internal/client/client.go:60`, `body any`) returns `&NotFoundError{Status, Body}` on HTTP 404 (`internal/client/client.go:89-:91`), `API error (%d): %s` for other non-2xx (`:93-:95`), and `API failure: %s` for envelope-level failure (`:102-:104`); `NotFoundError` (`:39-:45`) and `IsNotFound` (`:55-:58`) let callers branch on "not found" instead of matching text. Bearer auth set at `internal/client/client.go:75`; envelope struct `apiResponse` `:29-:33` with keys `data` `:30`, `success` `:31`, `error` `:32`, `message` `:33`.

## Wire keys (`internal/client/resource.go`)

`*Resource` fields carry `json:` annotations at `:10-31` (all `*pointer` + `omitempty`): `name`, `emailWhitelistEnabled`, `subdomain`, `applyRules`, `domainId` (`DomainID`), `resourceId` (`ID`), `orgId`, `niceId`, `ssl`, `blockAccess`, `sso`, `proxyPort`, `enabled`, `stickySession`, `tlsServerName`, `setHostHeader` (Go field `SetHostHeader`, a String), `headers` (`Headers`, a `ResourceHeaders`), `proxyProtocol`, `proxyProtocolVersion`, `postAuthPath`, `mode` (`Mode` `:30`), `requestHeaders` (`RequestHeaders`, a `ResourceHeaders` `:31`). There is **no** `http` or `protocol` key any more.

- `ResourceHeader` name/value at `:34-37`; list type `ResourceHeaders` `:39`.
- `ResourceUsers.userIds` `:42`, `ResourceRoles.roleIds` `:46`.
- `const ADMIN_ID int64 = 1` at `:49`, filtered out of `GetResourceRoles` results at `:221`.
- Response decode wrappers: `userId`/`users` at `:187-189`, `roleId`/`roles` at `:210-212`, `email`/`whitelist` at `:241`/`:244`; whitelist request wrapper `emails` at `:263`.
- Custom `UnmarshalJSON` for `ResourceHeaders` at `:55-87`: explanatory comment `:51-54`, `null` payload handled `:56-58`, `switch input[0]` `:61-62`; `case '"'` double-decodes a stringified JSON array via `readToResourceHeaders` at `:69`; `case '['` parses directly at `:76`; fallthrough error `unable to read into ResourceHeader: %b` at `:86`; helper `readToResourceHeaders` at `:89`.
- `decodeResource` at `:108-120` (comment `:100-107`): unmarshals the row, then mirrors `requestHeaders` into `Headers` only when `Headers` is empty and `RequestHeaders` is not (`:115-117`). `responseHeaders` is **not** modeled — no `ResponseHeaders` field exists (see ledger).

## Create flow (`provider/resource_resource.go:385-548`)

- `:681` `checkConflicts`. `createResource` gets `Mode: data.Mode.ValueStringPointer()` at `:705` (plus `Name`); `:708` branch on `!rawMode(data.Mode.ValueString())` adds `DomainID`/`Subdomain`/`StickySession`/`PostAuthPath` (`:709-712`); else-branch `:714` sets `ProxyPort`.
- `:717` `r.client.CreateResource(data.OrgID.ValueString(), createResource)`; hard-stop error at `:719` `Error creating resource`.
- `IsUnknown()` backfills from the create response: `NiceId` `:724`, `StickySession` `:728`, `Ssl` `:732`, `BlockAccess` `:736`, `Sso` `:740`, `EmailWhitelistEnabled` `:744`, `ApplyRules` `:748`, `ProxyProtocol` `:752`, `ProxyProtocolVersion` `:756`.
- Second call: `updateResource` built at `:759-775` — `Enabled` `:760`, `NiceID` `:761`; `if !rawMode(data.Mode.ValueString())` at `:763` adds `EmailWhitelistEnabled`/`ApplyRules`/`Ssl`/`BlockAccess`/`Sso`/`TlsServerName`/`SetHostHeader`/`Headers` (`:764-771`), else `ProxyProtocol`/`ProxyProtocolVersion` (`:773-774`); `:777` `r.client.UpdateResource(*created.ID, updateResource)`; failure adds `Error adding extra properties to resource during creation` at `:780` with no `return`; the else-branch `:782-789` backfills `NiceId`/`EmailWhitelistEnabled`/`ApplyRules`/`StickySession`/`Ssl`/`BlockAccess`/`Sso`/`ProxyProtocol` from `updated`.
- Whitelist: guard `if data.EmailWhitelistEnabled.ValueBool()` at `:792`, conversion diags, `:799` `UpdateEmailWhitelist(*created.ID, emails)`, error `error updating email whitelist` at `:802` (no `return`).
- Roles/users share guard `if data.Sso.ValueBool()` at `:807`: role conversion diags `:809-812` (fall through), `:814` `UpdateResourceRoles`, error `error updating roles` `:817`; user conversion diags `:821-824`, `:826` `UpdateResourceUsers`, error `error updating users` `:829`.

## Read flow (`provider/resource_resource.go:584-674`)

- `:886` `GetResource(data.ID.ValueInt64())`; a `client.IsNotFound` branch (`:888`) warns "Resource %d was deleted out-of-band, removing it from state" (`:897-:904`) and removes state (`:905`); other failures add `Error reading resource` at `:908`.
- 20 model assignments from the response at `:891-910` — now includes `data.Mode = ...res.Mode` at `:899`; still never `Headers`, `EmailWhiteList`, `Roles`, or `Users`.
- `:912` `if data.EmailWhitelistEnabled.ValueBool()`: fetch + `error reading email whitelist` at `:915`, `types.ListValueFrom(ctx, types.StringType, emails)` at `:917`, assign `data.EmailWhiteList` at `:922`.
- `:927` `if data.Sso.ValueBool()` wraps both list fetches: users `:928` `GetResourceUsers(*res.ID)`, error `error getting user list` `:930`, list build `:932`, assign `:937`; roles `:941` `GetResourceRoles(*res.ID)`, error also titled `error getting user list` at `:943` (copy-paste label), `ListValueFrom(..., types.Int64Type, roles)` `:945`, assign `:950`.
- Headers rebuild at `:955-965`, gated on a non-empty response `Headers` (which `decodeResource` may have mirrored from `requestHeaders`) — when the API returns none, the planned `headers` stay.

## Update flow (`provider/resource_resource.go:676-779`)

- `:975` `checkConflicts`. `res` from plan: `Name` `:998`, `NiceID` `:999`, `Enabled` `:1000`; `if !rawMode(data.Mode.ValueString())` at `:1003` sets http-side fields `:1004-1015` (incl. `Sso` `:1010`, `StickySession` `:1011`); else branch sets `ProxyPort`/`ProxyProtocol`/`ProxyProtocolVersion` at `:1017-1019`. Everything else stays a nil pointer and is dropped by `omitempty` on the wire.
- `:1022` `_, err := r.client.UpdateResource(state.ID.ValueInt64(), res)` — response discarded; error `Error updating resource` `:1024`.
- Whitelist guard `:1028`, call `:1035`, error `:1038`; roles guard `:1043`, call `:1050`, error `error updating roles` `:1053`; users call `:1063`, error `error updating users` `:1066`.

## Delete and ImportState

- Delete: `:1103` `DeleteResource(data.ID.ValueInt64())`; a `client.IsNotFound` branch returns quietly (`:1105-:1107`); other failures add `Error deleting resource` at `:1109`.
- ImportState at `:1089`: `strconv.ParseInt(req.ID, 10, 64)` on a bare integer at `:1090`; on failure `AddError(` at `:1092` with title `Unexpected Import Identifier` and message `Expected id to be an integer. Got: %q`; sets only `path.Root("id")` at `:1099` — no GET, no other attribute seeded.

## UpgradeState (`provider/resource_resource.go:1102-1161`)

- Map key `0:` at `:1104` → `PriorSchema: &resourceSchemaV0` at `:1105`. `resourceSchemaV0` (`Version: 0`, `:100-367`) carries the legacy `protocol` (`:140-149`, `OneOf("tcp","udp")`) and `http` (`:156-162`) pair; `resourceResourceModelV0` struct at `:369-395` (`Protocol` `:373`, `Http` `:374`).
- The upgrader reads `resourceResourceModelV0` (`:1107`) and maps the pair to `mode`: `if priorStateData.Http.ValueBool()` at `:1116` → `mode = "http"`; else `protocol == "tcp"` `:1118` → `tcp`; `protocol == "udp"` `:1120` → `udp`; else AddError `Unable to upgrade resource state` / `Legacy \`http\`/\`protocol\` state does not map to a \`mode\`…` at `:1123-:1126` with `return`.
- Builds `upgradedStateData` (`resourceResourceModel`) at `:1130-1155` with `Mode: types.StringValue(mode)` at `:1134`; all other fields copied verbatim; result set at `:1157`.

## Acceptance tests (`provider/resource_resource_test.go`)

Ten `TestAccResource_*` functions, all gated on `TF_ACC`. Every fixture now sets `mode` (no `http`/`protocol`):
- `TestAccResource_BasicHTTP` `:11` (guard `:12-14`): asserts `name`/`mode http`/`subdomain test-http`/`domain_id local`/`id` set/`nice_id` set/`enabled true` at `:24-30`; update step asserts `name` updated `:37`, `ssl true` `:38`, `sticky_session true` `:39`, `block_access false` `:40`, `sso false` `:41`.
- `TestAccResource_TCPNonHTTP` `:48` (guard `:49-51`): asserts `name` `:61`, `mode tcp` `:62`, `proxy_port 8080` `:63`, `proxy_protocol false` `:64`, `enabled true` `:65`; updated asserts `proxy_port 9090` `:72`, `proxy_protocol true` `:73`, `proxy_protocol_version 2` `:74`.
- `TestAccResource_UDPNonHTTP` `:81` (guard `:82-84`): asserts `name` `:94`, `mode udp` `:95`, `proxy_port 8081` `:96`, `proxy_protocol false` `:97`, `enabled true` `:98`; updated asserts `mode udp` `:105`, `proxy_port 9091` `:106`.
- `TestAccResource_WithEmailWhitelist` `:113` (guard `:114-116`): asserts `email_whitelist_enabled true` `:126`, `email_whitelist.# 2` `:127`, set elems `test@example.com`/`admin@example.com` `:128-129`; updated asserts `email_whitelist.# 1` `:136` with elem `admin@example.com` `:137`.
- `TestAccResource_WithRoles` `:144` (guard `:145-147`): asserts `sso true` `:157`, `name` `:158`, `roles.# 1` `:159`; updated asserts `sso true` `:166`, `name` `:167`, `roles.# 0` `:168`.
- `TestAccResource_WithHeaders` `:175` (guard `:176-178`): asserts `headers.# 2` `:188` via `TestCheckTypeSetElemNestedAttrs` on `headers.*` `:189` — **create-only** (single step).
- `TestAccResource_SSH` `:199` (guard `:200-202`): asserts `mode ssh` `:213` plus `domain_id local`/`subdomain test-ssh`/`id`/`nice_id`/`enabled` `:212-218` — **create-only**.
- `TestAccResource_RDP` `:225` (guard `:226-228`): asserts `mode rdp` `:239` — **create-only**.
- `TestAccResource_VNC` `:251` (guard `:252-254`): asserts `mode vnc` `:265` — **create-only**.
- `TestAccResource_Inference` `:277` (guard `:278-280`): asserts `mode inference` `:291` — **create-only**.
- Config builders: `Basic` `:303`, `Updated` `:320`, `TCPNonHTTP(port)` `:342`, `TCPNonHTTPUpdated(port)` `:359`, `UDPNonHTTP(port)` `:378`, `UDPNonHTTPUpdated(port)` `:395`, `WithEmailWhitelist` `:412`, `...Updated` `:432`, `WithHeaders` `:452`, `WithRoles` `:481`, `...Updated` `:507`, `SSH` `:526`, `RDP` `:544`, `VNC` `:562`, `Inference` `:580`; the roles builder declares a sibling `pangolin_role` with `org_id` at `:489`.
- No fixture sets `users`; no test covers `ImportState` or the `UpgradeState` V0→V1 path; `Delete` is now covered by `TestAccResource_Disappears` (`provider/resource_resource_test.go:289`) with `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone)` (`:318`); the four new-mode tests (SSH/RDP/VNC/Inference) and `WithHeaders` are create-only, so the `RequiresReplace` path and a Read round-trip for those modes are uncovered.
- Fixtures (`provider/test_utils_test.go`): `testOrgID = "test-tf"` `:12`, `testEmail = "admin@example.com"` `:14`, `testPassword = "Passw0rd!"` `:15`, `testURL = "http://localhost:3003/v1"` `:16` (comment `// Integration API port and prefix`); factories map `:20`; `testAccPreCheck` `:25` pings `client.NewClient(testURL, testToken)` `:27` via `ListSites(testOrgID)` `:28`.

## Docs vs code (`docs/resources/resource.md`)

- The example is regenerated to `mode`: seven example blocks (`:16-23` http, `:26-33` inference, `:36-44` tcp, `:47-54` rdp, `:57-64` ssh, `:67-73` udp, `:76-83` vnc), each setting `mode` (e.g. `mode = "http"` at `:19`). `examples/resources/pangolin_resource/resource.tf` uses `mode = "http"` at `:4`.
- Required list `:90-92` matches the schema's three Required attrs (`mode`, `name`, `org_id`); nested `headers` Required `name`/`value` `:126-:127` matches `provider/resource_resource.go:544`/`:548`.
- Read-Only list shows only `id` at `:119`, though 13 schema attrs are `Computed: true` (`:450`, `:474`, `:492`, `:503`, `:514`, `:561`, `:572`, `:587`, `:598`, `:613`, `:636`, `:647` — plus `id`).
- Prose like "Requires `mode` to be an HTTP mode" (`:98`, `:105`, `:112`, `:113`) and "The port to proxy if `mode` is `tcp` or `udp`" (`:106`) is description text only; enforcement lives in `checkConflicts`. tfplugindocs drops every validator, default, and plan modifier (`Between(1,65535)` `:630`, `OneOf(1,2)` `:650`, `UniqueValues()` `:578`/`:604`/`:619`, `RequiresReplace` `:413`/`:445`).

## API drift (`tests/env/config/openapi.yaml`)

- Resource paths in the pinned spec: create `/org/{orgId}/resource` `:3521`, `/resource/{resourceId}` `:2740`, users `:4205`, roles `:1838`, whitelist `:4639`, plus granular `whitelist/add` `:5507`, `whitelist/remove` `:5621`, `roles/add` `:5735`, `roles/remove` `:5848`, `users/add` `:5955`, `users/remove` `:6064` — the provider uses whole-list POSTs, never the add/remove variants.
- FIXED: the provider now speaks `mode` (`internal/client/resource.go:30`), not the legacy pair. The spec still marks `http`/`protocol` "Deprecated. Use `mode` instead. Legacy compatibility" (create body `:3550`/`:3559`, update `:3639`/`:3648`, proxy twin `:3721`/`:3730`) and introduces `mode` (create `:3576` enum `:3579`, update `:3652`, proxy `:3747`).
- The `/resource/{resourceId}` response and update body carry `requestHeaders` (`:2943`, `:3284`) and `responseHeaders` (`:2957`, `:3298`); the provider models `requestHeaders` (`internal/client/resource.go:31`) but **not** `responseHeaders` — see the ledger's SPEC-DRIFT row.
- `prompt.md` is no longer present in the repo, so its old create-requirement citations are dropped.
