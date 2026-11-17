# pangolin_resource resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_resource"` at `provider/resource_resource.go:76`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewResourceResource` at `provider/resource_resource.go:34`; markers `var _ resource.Resource` / `ResourceWithImportState` at `:31-32`; struct `:38-40` holds `client *client.Client`.
- Model `resourceResourceModel` fields `provider/resource_resource.go:42-67`; nested header model struct `:70-73`.
- Registered `NewResourceResource,` in `Resources()` at `provider/provider.go:92` (`Resources()` spans `:88-94`).
- Schema description: "Manages an app-style resource (HTTP/TCP/UDP)." at `provider/resource_resource.go:101`.
- Framework dependency: terraform-plugin-framework v1.19.0, `go.mod:8`.

## Attribute table (`provider/resource_resource.go`, Schema at `:79`)

Attribute blocks run from one declaration line to the next; all constraints below are inside that range.

| tfsdk | declared | req | Computed | constraints / modifiers |
|---|---|---|---|---|
| `id` (Int64) | 103 | — | `:104` | `UseStateForUnknown` `:107` |
| `org_id` | 110 | `:111` | — | `RequiresReplace` `:114` |
| `name` | 117 | `:118` | — | `LengthBetween(1, 255)` `:121` |
| `nice_id` | 124 | — | `:126` | `LengthBetween(1, 255)` `:129`, regex `^[a-zA-Z0-9-]+$` `:130-132`, `UseStateForUnknown` `:135` |
| `protocol` | 139 | `:140` | — | `OneOf("tcp","udp")` `:143`, `RequiresReplace` `:146`, `UseStateForUnknown` `:145` |
| `enabled` | 149 | — | `:151` | `booldefault.StaticBool(true)` `:152` |
| `http` | 155 | `:156` | — | `RequiresReplace` `:159` |
| `subdomain` | 164 | — | — | hostname regex `:168-170`; `ConflictsWith()` EMPTY `:172` |
| `domain_id` | 175 | — | — | `ConflictsWith(proxyExpressions...)` `:179` |
| `sticky_session` | 182 | — | `:184` | `UseStateForUnknown` `:189`; conflicts `:187` |
| `post_auth_path` | 193 | — | — | conflicts `:197` |
| `ssl` | 200 | — | `:202` | `UseStateForUnknown` `:207`; conflicts `:205` |
| `block_access` | 211 | — | `:213` | `UseStateForUnknown` `:218`; conflicts `:216` |
| `sso` | 222 | — | `:224` | `UseStateForUnknown` `:229`; conflicts `:227` |
| `tls_server_name` | 233 | — | — | `AlsoRequires` `:237-239` (`path.MatchRoot("ssl")` `:238`); conflicts `:240` |
| `host_header` | 243 | — | — | conflicts `:247` |
| `headers` | 250 | — | — | children: `name` `:253` Required `:254`, `value` `:257` Required `:258`; conflicts `:266` |
| `email_whitelist_enabled` | 269 | — | `:271` | `UseStateForUnknown` `:276`; conflicts `:274` |
| `email_whitelist` | 280 | — | `:282` | `ElementType: types.StringType` `:285`, default `[]` `:284`, `UniqueValues()` `:288`, `AlsoRequires(email_whitelist_enabled)` `:287`; conflicts `:289`, `UseStateForUnknown` `:291` |
| `apply_rules` | 295 | — | `:297` | conflicts `:300`, `UseStateForUnknown` `:302` |
| `users` | 306 | — | `:308` | `ElementType: types.StringType` `:309`, default `[]` `:310`, `UniqueValues()` `:314`, `AlsoRequires(sso)` `:313`; conflicts `:315`, `UseStateForUnknown` `:317` |
| `roles` | 321 | — | `:323` | `ElementType: types.Int64Type` `:324`, default `[]` `:325`, `UniqueValues()` `:329`, `AlsoRequires(sso)` `:328`; conflicts `:330`, `UseStateForUnknown` `:332` |
| `proxy_port` | 338 | — | — | `Between(1, 65535)` `:342`; `ConflictsWith()` EMPTY `:343` |
| `proxy_protocol` | 346 | — | `:348` | `ConflictsWith(httpExpressions...)` `:351`, `UseStateForUnknown` `:353` |
| `proxy_protocol_version` | 357 | — | `:359` | `OneOf(1, 2)` `:362`, `ConflictsWith(httpExpressions...)` `:363`, `UseNonNullStateForUnknown()` `:365-366` |

## Expression groups and ConflictsWith (`provider/resource_resource.go`)

- `proxyExpressions` built at `:80`, members at `:81-83`: `proxy_port`, `proxy_protocol`, `proxy_protocol_version`.
- `httpExpressions` built at `:85`, 13 members at `:86-98`: `domain_id`, `subdomain`, `sticky_session`, `post_auth_path`, `sso`, `tls_server_name`, `headers`, `host_header`, `email_whitelist_enabled`, `block_access`, `email_whitelist`, `users`, `roles`.
- `ConflictsWith(proxyExpressions...)` on: `:179` `:187` `:197` `:205` `:216` `:227` `:240` `:247` `:266` `:274` `:289` `:300` `:315` `:330`.
- `ConflictsWith(httpExpressions...)` on proxy fields: `:351` (`proxy_protocol`), `:363` (`proxy_protocol_version`).
- Anomalies: `subdomain` `ConflictsWith()` with no args `:172`; `proxy_port` `int32validator.ConflictsWith()` with no args `:343`.
- Because `ssl` (`:205`) and `apply_rules` (`:300`) conflict only with the `proxyExpressions` trio, and `proxy_protocol`/`proxy_protocol_version` conflict only with the 13 `httpExpressions` members, `ssl = true` alongside `proxy_protocol = true` is schema-legal; `ssl = true` alongside `proxy_port` is not.

## AlsoRequires (one-directional)

- `email_whitelist` → `email_whitelist_enabled`: `provider/resource_resource.go:287`.
- `users` → `sso`: `provider/resource_resource.go:313`; `roles` → `sso`: `provider/resource_resource.go:328`.
- `tls_server_name` → `ssl`: expression at `provider/resource_resource.go:237-239`.

## checkConflicts (`provider/resource_resource.go:550`)

Conditions and matching `AddError` title/message pairs (title, message in literal backticks):

- `:551` `data.Http.ValueBool() && data.DomainID.IsNull()` → `:552` "`domain_id` is null" / "`domain_id` must not be null if `http` is true."
- `:555` `!data.Http.ValueBool() && data.ProxyPort.IsNull()` → `:556` "`proxy_port` is null" / "`proxy_port` must not be null if `http` is false."
- `:559` `!data.Http.ValueBool() && data.EmailWhitelistEnabled.ValueBool()` → `:560` "`http` is `false`" / "`http` must be `true` if `email_whitelist_enabled` is `true`"
- `:563` `!data.EmailWhitelistEnabled.ValueBool() && len(data.EmailWhiteList.Elements()) > 0` → `:564` "`email_whitelist_enabled` is `false`" / "`email_whitelist_enabled` must be `true` to set `email_whitelist`"
- `:567` `!data.Sso.ValueBool() && len(data.Roles.Elements()) > 0` → `:568` "`sso` is `false`" / "`sso` must be `true` to set `roles`"
- `:571` `!data.Sso.ValueBool() && len(data.Users.Elements()) > 0` → `:572` "`sso` is `false`" / "`sso` must be `true` to set `users`"
- `:575` `!data.Http.ValueBool() && len(data.Roles.Elements()) > 0` → `:576` "`http` is `false`" / "`http` must be `true` to set `roles`"
- `:579` `!data.Http.ValueBool() && len(data.Users.Elements()) > 0` → `:580` "`http` is `false`" / "`http` must be `true` to set `users`"

Called from Create at `provider/resource_resource.go:392` and Update at `:681`.

## Operation signatures

Metadata `provider/resource_resource.go:75`, Schema `:79`, Configure `:373`, Create `:385`, `checkConflicts` `:550`, Read `:584`, Update `:676`, Delete `:781`, ImportState `:795`. Configure errors `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` at `:379`.

## Client endpoints (`internal/client/resource.go`)

| function | sig | path (`fmt.Sprintf`) | verb |
|---|---|---|---|
| `CreateResource(orgID, *Resource)` | `:100` | `"/org/%s/resource"` `:101` | `PUT` `:102` |
| `GetResource(resID)` | `:111` | `"/resource/%d"` `:112` | `GET` `:113` |
| `UpdateResource(resID, *Resource)` | `:122` | `"/resource/%d"` `:123` | `POST` `:124` |
| `UpdateResourceUsers(resID, users)` | `:133` | `"/resource/%d/users"` `:134` | `POST` `:138` |
| `UpdateResourceRoles(resID, roles)` | `:145` | `"/resource/%d/roles"` `:146` | `POST` `:150` |
| `GetResourceUsers(resID)` | `:157` | `"/resource/%d/users"` `:158` | `GET` `:159` |
| `GetResourceRoles(resID)` | `:181` | `"/resource/%d/roles"` `:182` | `GET` `:183` |
| `DeleteResource(resID)` | `:206` | `"/resource/%d"` `:207` | `DELETE` `:208` |
| `GetEmailWhiteList(resdID)` (param typo) | `:212` | `"/resource/%d/whitelist"` with `resdID` `:213` | `GET` `:214` |
| `UpdateEmailWhitelist(resID, emailAddresses)` | `:239` | `"/resource/%d/whitelist"` `:240` | `POST` `:245` |

No client function special-cases 404: `doRequest` (`internal/client/client.go:35`, `body any`) turns every non-2xx into `API error (%d): %s` at `internal/client/client.go:64-65`, and an envelope-level failure into `API failure: %s` at `:74`. Bearer auth set at `internal/client/client.go:50`; envelope struct `apiResponse` `:28-32` with keys `data` `:29`, `success` `:30`, `error` `:31`, `message` `:32`.

## Wire keys (`internal/client/resource.go`)

`*Resource` fields carry `json:` annotations at `:10-31` (all `*pointer` + `omitempty`): `name`, `http`, `protocol`, `emailWhitelistEnabled`, `subdomain`, `applyRules`, `domainId` (`DomainID`), `resourceId` (`ID`), `orgId`, `niceId`, `ssl`, `blockAccess`, `sso`, `proxyPort`, `enabled`, `stickySession`, `tlsServerName`, `setHostHeader` (Go field `SetHostHeader`, a String), `headers`, `proxyProtocol`, `proxyProtocolVersion`, `postAuthPath`.

- `ResourceHeader` name/value at `:34-37`; list type `ResourceHeaders` `:39`.
- `ResourceUsers.userIds` `:42`, `ResourceRoles.roleIds` `:46`.
- `const ADMIN_ID int64 = 1` at `:49`, filtered out of `GetResourceRoles` results at `:199`.
- Response decode wrappers: `userId`/`users` at `:166-167`, `roleId`/`roles` at `:189-190`, `email`/`whitelist` at `:220`/`:223`; whitelist request wrapper `emails` at `:242`.
- Custom `UnmarshalJSON` for `ResourceHeaders` at `:55-87`: explanatory comment `:51-54`, `null` payload handled `:56-58`, `switch input[0]` `:61-62`; `case '"'` double-decodes a stringified JSON array via `readToResourceHeaders` at `:69`; `case '['` parses directly at `:76`; fallthrough error `unable to read into ResourceHeader: %b` at `:86`; helper `readToResourceHeaders` at `:89`.

## Create flow (`provider/resource_resource.go:385-548`)

- `:392` `checkConflicts`. `createResource` gets `Http: data.Http.ValueBoolPointer()` at `:417` (plus `Name`, `Protocol`); `:420` branch on `data.Http.ValueBool()` adds `DomainID`/`Subdomain`/`StickySession` (`:421-424`, incl. `:423` `StickySession`) /`PostAuthPath`; else-branch `:426` sets `ProxyPort`.
- `:429` `r.client.CreateResource(data.OrgID.ValueString(), createResource)`; hard-stop error at `:431` `Error creating resource`.
- `IsUnknown()` backfills from the create response: `NiceId` `:435`, `StickySession` `:439`, `Ssl` `:443`, `BlockAccess` `:447`, `Sso` `:451`, `EmailWhitelistEnabled` `:455-456`, `ApplyRules` `:459`, `ProxyProtocol` `:463`, `ProxyProtocolVersion` `:467`.
- Second call: `updateResource` built at `:472-486` — `Enabled` `:472`, `if *created.Http` at `:475` adds `EmailWhitelistEnabled`/`ApplyRules`/`Ssl`/`BlockAccess`/`Sso` (`:476-480`), else `ProxyProtocol` (`:485`); `:489` `r.client.UpdateResource(*created.ID, updateResource)`; failure adds `Error adding extra properties to resource during creation` at `:492` with no `return`; `:495` backfills `EmailWhitelistEnabled` from `updated`.
- Whitelist: guard `if data.EmailWhitelistEnabled.ValueBool()` at `:504`, conversion diags, `:511` `UpdateEmailWhitelist(*created.ID, emails)`, error `error updating email whitelist` at `:514` (no `return`).
- Roles/users share guard `if data.Sso.ValueBool()` at `:519`: role conversion diags `:521-524` (fall through), `:526` `UpdateResourceRoles`, error `error updating roles` `:529`; user conversion diags `:533-536`, `:538` `UpdateResourceUsers`, error `error updating users` `:541`.

## Read flow (`provider/resource_resource.go:584-674`)

- `:591` `GetResource(data.ID.ValueInt64())`; error `Error reading resource` at `:593`.
- 20 model assignments from the response at `:597-616` — never `Http`, `Headers`, `EmailWhiteList`, `Roles`, or `Users`.
- `:618` `if data.EmailWhitelistEnabled.ValueBool()`: fetch + `error reading email whitelist` at `:621`, `types.ListValueFrom(ctx, types.StringType, emails)` at `:623`, assign `data.EmailWhiteList` at `:628`.
- `:633` `if data.Sso.ValueBool()` wraps both list fetches: users `:634` `GetResourceUsers(*res.ID)`, error `error getting user list` `:636`, list build `:638`, assign `:643`; roles `:647` `GetResourceRoles(*res.ID)`, error also titled `error getting user list` at `:649` (copy-paste label), `ListValueFrom(..., types.Int64Type, roles)` `:651`, assign `:656`.
- Headers rebuild at `:661-670`, gated on a non-empty response `Headers` — when the API returns none, the planned `headers` stay.

## Update flow (`provider/resource_resource.go:676-779`)

- `:681` `checkConflicts`. `res` from plan: `Enabled` `:706`; `if data.Http.ValueBool()` at `:709-725` sets http-side fields `:712-717` (incl. `Sso` `:716`, `StickySession` `:717`); else branch sets `ProxyProtocol` at `:724`. Everything else stays a nil pointer and is dropped by `omitempty` on the wire.
- `:728` `_, err := r.client.UpdateResource(state.ID.ValueInt64(), res)` — response discarded; error `Error updating resource` `:730`.
- Whitelist guard `:734`, call `:741`, error `:744`; roles guard `:749`, call `:756`, error `error updating roles` `:759`; users call `:769`, error `error updating users` `:772`.

## Delete and ImportState

- Delete: `:788` `DeleteResource(data.ID.ValueInt64())`; any failure adds `Error deleting resource` at `:790`; not idempotent.
- ImportState at `:795`: `strconv.ParseInt(req.ID, 10, 64)` on a bare integer at `:796`; on failure `AddError(` at `:798` with title `Unexpected Import Identifier` and message `Expected id to be an integer. Got: %q`; sets only `path.Root("id")` at `:805` — no GET, no other attribute seeded.

## Acceptance tests (`provider/resource_resource_test.go`)

- `TestAccResource_BasicHTTP` `:11` (skip guard `:12-14`): asserts `name`/`protocol tcp`/`http true`/`subdomain test-http`/`domain_id local`/`id` set/`nice_id` set/`enabled true` at `:23-30`; update step asserts `name` updated and `ssl true` at `:36-37` and `sso false` at `:40`.
- `TestAccResource_TCPNonHTTP` `:47` (guard `:48-50`): asserts `protocol` `:60`, `proxy_port 8080` `:62`, `proxy_protocol false` `:63`; updated asserts `proxy_port 9090` `:70`, `proxy_protocol true` `:71`, `proxy_protocol_version 2` `:72`.
- `TestAccResource_WithEmailWhitelist` `:79` (guard `:80-82`): asserts `email_whitelist_enabled true` `:91`, `email_whitelist.# 2` `:92`, set elems `test@example.com` and `admin@example.com` `:93-94`; updated asserts `email_whitelist.# 1` `:100` with elem `admin@example.com` `:101`.
- `TestAccResource_WithRoles` `:108` (guard `:109-111`): asserts `sso true` `:120`, `roles.# 1` `:121`; updated asserts `sso true` `:127`, `roles.# 0` `:128`.
- `TestAccResource_WithHeaders` `:135` (guard `:136-138`): asserts `headers.# 2` `:147` via `TestCheckTypeSetElemNestedAttrs` on `headers.*` `:148`.
- Config builders: `testAccResourceConfigBasic` `:158`, `Updated` `:176`, `TCPNonHTTP(port)` `:199`, `TCPNonHTTPUpdated(port)` `:217`, `WithEmailWhitelist` `:237`, `...Updated` `:258`, `WithHeaders` `:279`, `WithRoles` `:309`, `...Updated` `:336`; the roles builder declares a sibling `pangolin_role` with `org_id` at `:317`. Fixture attribute blocks sit around `:166-171` (incl. `subdomain = "test-http"` `:170`, `domain_id = "local"` `:171`), `:184-193`, `:207-211`, `:225-231`, `:245-252`, `:266-273`, `:287-295` (headers block opens at `:295`), `:323-331`, `:344-351`.
- No fixture sets `users`; no test covers `Delete` or `ImportState`.
- Fixtures (`provider/test_utils_test.go`): `testOrgID = "test-tf"` `:12`, `testEmail = "admin@example.com"` `:14`, `testPassword = "Passw0rd!"` `:15`, `testURL = "http://localhost:3003/v1"` `:16` (comment `// Integration API port and prefix`); factories map `:20`; `testAccPreCheck` `:25` pings `client.NewClient(testURL, testToken)` `:27` via `ListSites(testOrgID)` `:28`.

## Docs vs code (`docs/resources/resource.md`)

- Example block `:16-22` uses only `org_id`/`name`/`protocol`/`http`/`subdomain`/`domain_id` (`org_id` `:17`, `name` `:18`, `protocol "tcp"` `:19`, `http = true` `:20`, `subdomain` `:21`, `domain_id` `:22`).
- Required list `:31-34` matches the schema's four Required attrs; nested `headers` Required `name`/`value` `:66-:69` matches `provider/resource_resource.go:254`/`:258`.
- Read-Only list shows only `id` at `:61`, though 14 schema attrs are `Computed: true` (`:126`, `:151`, `:184`, `:202`, `:213`, `:224`, `:271`, `:282`, `:297`, `:308`, `:323`, `:348`, `:359` — plus `id`).
- Prose like "Requires `http` to be true" (`:40`, `:47`, `:54`, `:55`) and "The port to proxy if `http` is false" (`:48`) is description text only; enforcement lives in `checkConflicts`. tfplugindocs drops every validator, default, and plan modifier (`Between(1,65535)` `:342`, `OneOf(1,2)` `:362`, `UniqueValues()` `:288`/`:314`/`:329`, `RequiresReplace` `:114`/`:146`/`:159`).

## API drift (`tests/env/config/openapi.yaml`, `prompt.md`)

- Resource paths in the pinned spec: create `/org/{orgId}/resource` `:2148`, `/resource/{resourceId}` `:1869`, users `:2456`, roles `:1251`, whitelist `:2674`, plus granular `whitelist/add` `:3108`, `whitelist/remove` `:3165`, `roles/add` `:3222`, `roles/remove` `:3279`, `users/add` `:3333`, `users/remove` `:3388` — the provider uses whole-list POSTs, never the add/remove variants.
- The spec marks legacy `http`/`protocol` "Deprecated. Use `mode` instead. Legacy compatibility" at `:2179` and `:2188` (proxy-side twin at `:2235` and `:2244`) and introduces a `mode` field at `:2197` with enum at `:2199`. The provider still speaks `http`/`protocol` only (`internal/client/resource.go:11-12`).
- `prompt.md` create requirements list `- domainId` at `:2248` and `- proxyPort` at `:2271`, confirming the http/proxy split the provider models via `checkConflicts`.
