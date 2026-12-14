# pangolin_resource resource internals

All citations are workspace-relative `path:line`. Re-anchored 2026-12-13 after `6df19a1` (three-state `ResourceUpdate` update body, plan-time admin-role validator) and its uncommitted follow-ups (state-aware `resourceClearableString`, subdomain rationale comment, `subdomain`/`roles` description edits); prior re-anchor 2026-12-11 after the lint remediation (ctx threading in `internal/client/`, Create refactored into helpers, `tests/env/config/openapi.yaml` regenerated on the test-stack bring-up).

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_resource"` at `provider/resource_resource.go:98`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewResourceResource` at `provider/resource_resource.go:36`; markers `var _ resource.Resource` / `ResourceWithImportState` / `ResourceWithUpgradeState` at `:32-34`; struct `:40-42` holds `client *client.Client`.
- Model `resourceResourceModel` fields `provider/resource_resource.go:44-69` (has `Mode` `:48`, no `Http`/`Protocol`); nested header model struct `:71-74`.
- Registered `NewResourceResource,` in `Resources()` at `provider/provider.go:92` (`Resources()` spans `:86-100`).
- Schema description: "Manages an app-style resource (HTTP/TCP/UDP)." at `provider/resource_resource.go:103` (V0) and `:401` (V1).
- Framework dependency: terraform-plugin-framework v1.19.0, `go.mod:8`.

## Attribute table (V1 schema, `provider/resource_resource.go`, Schema at `:398`)

Attribute blocks run from one declaration line to the next; all constraints below are inside that range.

| tfsdk | declared | req | Computed | constraints / modifiers |
|---|---|---|---|---|
| `id` (Int64) | 403 | — | `:404` | `UseStateForUnknown` `:407` |
| `org_id` | 410 | `:411` | — | `RequiresReplace` `:414` |
| `name` | 417 | `:418` | — | `LengthBetween(1, 255)` `:421` |
| `nice_id` | 424 | — | `:426` | `LengthBetween(1, 255)` `:429`, regex `^[a-zA-Z0-9-]+$` `:430-433`, `UseStateForUnknown` `:436` |
| `mode` | 439 | `:440` | — | `OneOf("http","ssh","rdp","vnc","tcp","udp","inference")` `:443`, `RequiresReplace` `:446` |
| `enabled` | 449 | — | `:451` | `booldefault.StaticBool(true)` `:452` |
| `subdomain` | 455 | — | — | re-addressing description `:457`; hostname regex `:459-461`; `ConflictsWith(proxyExpressions...)` `:463` |
| `domain_id` | 466 | — | — | `ConflictsWith(proxyExpressions...)` `:470` |
| `sticky_session` | 473 | — | `:475` | `UseStateForUnknown` `:481`; conflicts `:478` |
| `post_auth_path` | 484 | — | — | conflicts `:488` |
| `ssl` | 491 | — | `:493` | `UseStateForUnknown` `:499`; conflicts `:496` |
| `block_access` | 502 | — | `:504` | `UseStateForUnknown` `:510`; conflicts `:507` |
| `sso` | 513 | — | `:515` | `UseStateForUnknown` `:521`; conflicts `:518` |
| `tls_server_name` | 524 | — | — | `AlsoRequires` `:528-530` (`path.MatchRoot("ssl")` `:529`); conflicts `:531` |
| `host_header` | 534 | — | — | conflicts `:538` |
| `headers` | 541 | — | — | children: `name` `:544` Required `:545`, `value` `:548` Required `:549`; conflicts `:557` |
| `email_whitelist_enabled` | 560 | — | `:562` | `UseStateForUnknown` `:568`; conflicts `:565` |
| `email_whitelist` | 571 | — | `:573` | `ElementType: types.StringType` `:576`, default `[]` `:575`, `UniqueValues()` `:579`, `AlsoRequires(email_whitelist_enabled)` `:578`; conflicts `:580`, `UseStateForUnknown` `:583` |
| `apply_rules` | 586 | — | `:588` | conflicts `:591`, `UseStateForUnknown` `:594` |
| `users` | 597 | — | `:599` | `ElementType: types.StringType` `:600`, default `[]` `:601`, `UniqueValues()` `:605`, `AlsoRequires(sso)` `:604`; conflicts `:606`, `UseStateForUnknown` `:609` |
| `roles` | 612 | — | `:614` | admin-role description `:617`, `ElementType: types.Int64Type` `:615`, default `[]` `:616`, `UniqueValues()` `:620`, `AlsoRequires(sso)` `:619`; conflicts `:621`, `resourceNoAdminRoleValidator{}` `:622`, `UseStateForUnknown` `:625` |
| `proxy_port` | 628 | — | — | `Between(1, 65535)` `:632`; `ConflictsWith(httpExpressions...)` `:633` |
| `proxy_protocol` | 636 | — | `:638` | `ConflictsWith(httpExpressions...)` `:641`, `UseStateForUnknown` `:644` |
| `proxy_protocol_version` | 647 | — | `:649` | `OneOf(1, 2)` `:652`, `ConflictsWith(httpExpressions...)` `:653`, `UseNonNullStateForUnknown()` `:656` |

## Expression groups and ConflictsWith (`provider/resource_resource.go`)

- `proxyExpressions` built at `:76`, members at `:77-79`: `proxy_port`, `proxy_protocol`, `proxy_protocol_version`.
- `httpExpressions` built at `:81`, 13 members at `:82-94`: `domain_id`, `subdomain`, `sticky_session`, `post_auth_path`, `sso`, `tls_server_name`, `headers`, `host_header`, `email_whitelist_enabled`, `block_access`, `email_whitelist`, `users`, `roles`.
- `ConflictsWith(proxyExpressions...)` on http fields: `:463` `:470` `:478` `:488` `:496` `:507` `:518` `:531` `:538` `:557` `:565` `:580` `:591` `:606` `:621`.
- `ConflictsWith(httpExpressions...)` on proxy fields: `:633` (`proxy_port`), `:641` (`proxy_protocol`), `:653` (`proxy_protocol_version`).
- FIXED: `subdomain` carries `ConflictsWith(proxyExpressions...)` at `:463` and `proxy_port` carries `ConflictsWith(httpExpressions...)` at `:633` — the old empty calls are gone. (The V0 schema `:101-368` mirrors the same real args at `:172`/`:341`.)
- Because `ssl` (`:496`) and `apply_rules` (`:591`) conflict only with the `proxyExpressions` trio, and `proxy_protocol`/`proxy_protocol_version` conflict only with the 13 `httpExpressions` members, `ssl = true` alongside `proxy_protocol = true` is schema-legal; `ssl = true` alongside `proxy_port` is not.

## AlsoRequires (one-directional)

- `email_whitelist` → `email_whitelist_enabled`: `provider/resource_resource.go:578`.
- `users` → `sso`: `provider/resource_resource.go:604`; `roles` → `sso`: `provider/resource_resource.go:619`.
- `tls_server_name` → `ssl`: expression at `provider/resource_resource.go:528-530`.

## checkConflicts (`provider/resource_resource.go:970-1002`)

Conditions and matching `AddError` title/message pairs (title, message in literal backticks); `rawMode()` (`:925-927`) is true for `tcp`/`udp`:

- `:971` `!rawMode(data.Mode.ValueString()) && data.DomainID.IsNull()` → `:972` "`domain_id` is null" / "`domain_id` must not be null if `mode` is not `tcp` or `udp`."
- `:975` `rawMode(...) && data.ProxyPort.IsNull()` → `:976` "`proxy_port` is null" / "`proxy_port` must not be null if `mode` is `tcp` or `udp`."
- `:979` `rawMode(...) && data.EmailWhitelistEnabled.ValueBool()` → `:980` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` if `email_whitelist_enabled` is `true`"
- `:983` `!data.EmailWhitelistEnabled.ValueBool() && len(data.EmailWhiteList.Elements()) > 0` → `:984` "`email_whitelist_enabled` is `false`" / "`email_whitelist_enabled` must be `true` to set `email_whitelist`"
- `:987` `!data.Sso.ValueBool() && len(data.Roles.Elements()) > 0` → `:988` "`sso` is `false`" / "`sso` must be `true` to set `roles`"
- `:991` `!data.Sso.ValueBool() && len(data.Users.Elements()) > 0` → `:992` "`sso` is `false`" / "`sso` must be `true` to set `users`"
- `:995` `rawMode(...) && len(data.Roles.Elements()) > 0` → `:996` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` to set `roles`"
- `:999` `rawMode(...) && len(data.Users.Elements()) > 0` → `:1000` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` to set `users`"

Called from Create at `provider/resource_resource.go:683` and Update at `:1121`.

## Plan-time admin-role validator (`provider/resource_resource.go:934`)

`resourceNoAdminRoleValidator` (comment `:929-933`) is wired into the `roles` Validators at `:622`. `ValidateList` (`:946-968`) skips null/unknown lists (`:947-949`), scans each `types.Int64` element (`:951-955`), and on `client.ADMIN_ID` (`internal/client/resource.go:102`, `const ADMIN_ID int64 = 1`) adds an `AddAttributeError` titled `Invalid roles` (`:959`) with message `roles must not include the admin role (id 1): the admin role is attached to every resource automatically` (`:961-963`, `fmt.Sprintf` over `ADMIN_ID`) and returns on the first hit (`:965`). Basis (comment `:929-933`): id 1 is the org's admin role by Pangolin convention — `GetResourceRoles` filters it out of reads (`internal/client/resource.go:278`) and the API refuses to assign it ("Admin role cannot be assigned to resources"), so a config naming it can never converge. `Description`/`MarkdownDescription` (`:938-944`) render "list of role IDs must not include the admin role" — validators never reach generated docs, so the `roles` attribute prose carries the restriction too (`:617`, rendered at `docs/resources/resource.md:116`). Proven by `TestAccResource_RolesRejectAdminRole` (`provider/resource_resource_test.go:840`; `ExpectError` regexp `:856`, config with `roles = [1]` and `sso = true` `:910-928`).

## Three-state update body (`internal/client/resource.go:42-92`)

`UpdateResource` (`:203-210`) now takes a `*ResourceUpdate` (comment `:42-71`, struct `:72-92`) instead of the shared `*Resource`. The body is a strict object (`z.strictObject`, pangolin@1.28.3 `server/routers/resource/updateResource.ts:62-166`; mirrored spec `tests/env/config/openapi.yaml:6712` onward): an omitted key leaves the field unchanged server-side (Drizzle `.set()` writes only present keys, `updateResource.ts:901-905`), and `Nullable`/`NullableList` fields are three-state — nil pointer omits, a value writes, `{Null: true}` sends an explicit JSON null that clears. Nullable strings: `subdomain` `:75`, `tlsServerName` `:85`, `setHostHeader` `:86`, `postAuthPath` `:90` (`.nullable()` upstream at `updateResource.ts:78`, `:114`, `:115`, `:154`; spec `openapi.yaml:6728-6730`, `:6780-6785`, `:6873-6875`). `headers`/`requestHeaders` are `*NullableList` `:87`/`:91`. The boolean policy fields are NOT nullable upstream (`updateResource.ts:79-107`) and stay plain pointers. Provider-side wrappers: `resourceNullableString` (`provider/resource_resource.go:822-827`, never sends null), `resourceClearableString` (`:839-850`, see Update flow), `resourceNullableHeaders` (`:856-861`, empty list omits the key).

## Operation signatures

Metadata `provider/resource_resource.go:97`, Schema `:398`, Configure `:663`, Create `:676`, `checkConflicts` `:970`, Read `:1004`, Update `:1116`, Delete `:1233`, ImportState `:1251`, UpgradeState `:1264`. Configure errors `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` at `:670`.

## Client endpoints (`internal/client/resource.go`)

| function | sig | path (`fmt.Sprintf`) | verb |
|---|---|---|---|
| `CreateResource(ctx, orgID, *Resource)` | `:177` | `"/org/%s/resource"` `:178` | `PUT` `:179` |
| `GetResource(ctx, resID)` | `:188` | `"/resource/%d"` `:189` | `GET` `:190` |
| `UpdateResource(ctx, resID, *ResourceUpdate)` | `:203` | `"/resource/%d"` `:204` | `POST` `:205` |
| `UpdateResourceUsers(ctx, resID, users)` | `:212` | `"/resource/%d/users"` `:213` | `POST` `:217` |
| `UpdateResourceRoles(ctx, resID, roles)` | `:224` | `"/resource/%d/roles"` `:225` | `POST` `:229` |
| `GetResourceUsers(ctx, resID)` | `:236` | `"/resource/%d/users"` `:237` | `GET` `:238` |
| `GetResourceRoles(ctx, resID)` | `:260` | `"/resource/%d/roles"` `:261` | `GET` `:262` |
| `DeleteResource(ctx, resID)` | `:285` | `"/resource/%d"` `:286` | `DELETE` `:287` |
| `GetEmailWhiteList(ctx, resdID)` (param typo) | `:291` | `"/resource/%d/whitelist"` with `resdID` `:291-292` | `GET` `:293` |
| `UpdateEmailWhitelist(ctx, resID, emailAddresses)` | `:318` | `"/resource/%d/whitelist"` `:319` | `POST` `:324` |

The transport special-cases 404: `doRequest` (`internal/client/client.go:175`, `body any`, `http.NewRequestWithContext` `:185`) returns `&NotFoundError{Status, Body}` on HTTP 404 (`internal/client/client.go:204-206`), `API error (%d): %s` for other non-2xx (`:208-:210`), and `API failure: %s` for envelope-level failure (`:217-:219`); `NotFoundError` (`:42-48`) and `IsNotFound` (`:58-61`) let callers branch on "not found" instead of matching text. Bearer auth set at `internal/client/client.go:190`; envelope struct `apiResponse` `:32-37` with keys `data` `:33`, `success` `:34`, `error` `:35`, `message` `:36`.

## Wire keys (`internal/client/resource.go`)

`*Resource` fields carry `json:` annotations at `:10-33` (all `*pointer` + `omitempty`): `name`, `emailWhitelistEnabled`, `subdomain`, `applyRules`, `domainId` (`DomainID`), `resourceId` (`ID`), `orgId`, `niceId`, `ssl`, `blockAccess`, `sso`, `proxyPort`, `enabled`, `stickySession`, `tlsServerName`, `setHostHeader` (Go field `SetHostHeader`, a String), `headers` (`Headers`, a `ResourceHeaders`), `proxyProtocol`, `proxyProtocolVersion`, `postAuthPath`, `mode` (`Mode` `:31`), `requestHeaders` (`RequestHeaders`, a `ResourceHeaders` `:32`). There is **no** `http` or `protocol` key any more.

- `ResourceHeader` name/value at `:35-38`; list type `ResourceHeaders` `:40`.
- `ResourceUpdate` (the update body) at `:72-92`, comment `:42-71` — see §Three-state update body above.
- `ResourceUsers.userIds` `:95`, `ResourceRoles.roleIds` `:99`.
- `const ADMIN_ID int64 = 1` at `:102`, filtered out of `GetResourceRoles` results at `:278`.
- Response decode wrappers: `userId`/`users` at `:243-247`, `roleId`/`roles` at `:266-270`, `email`/`whitelist` at `:298-303`; whitelist request wrapper `emails` at `:320-322`.
- Custom `UnmarshalJSON` for `ResourceHeaders` at `:108-140`: explanatory comment `:104-107`, `null` payload handled `:109-111`, `switch input[0]` `:113-114`; `case '"'` double-decodes a stringified JSON array via `readToResourceHeaders` at `:115-127` (call `:122`); `case '['` parses directly at `:128-134`; fallthrough error `unable to read into ResourceHeader: %b` at `:139`; helper `readToResourceHeaders` at `:142-151`.
- `decodeResource` at `:161-173` (comment `:153-160`): unmarshals the row, then mirrors `requestHeaders` into `Headers` only when `Headers` is empty and `RequestHeaders` is not (`:168-170`). `responseHeaders` is **not** modeled — no `ResponseHeaders` field exists (only the comments at `:68` and `:155` mention it; see ledger).

## Create flow (`provider/resource_resource.go:676-730`, helpers `:732-921`)

The lint pass decomposed Create into helpers; `6df19a1` switched the follow-up body to `ResourceUpdate`. The addresses below are current.

- `:683` `checkConflicts`. `:685` `resourceHeaders(ctx, data.Headers)` (helper `:734-751`, comment `:732-733`: nil slice for a null list so the key is omitted).
- `createResource` built at `:691-694` (`Name` `:692`, `Mode: data.Mode.ValueStringPointer()` `:693`); `:696` branch on `!rawMode(data.Mode.ValueString())` adds `DomainID`/`Subdomain`/`StickySession`/`PostAuthPath` (`:697-700`); else-branch `:701` sets `ProxyPort` (`:702`).
- `:705` `r.client.CreateResource(ctx, data.OrgID.ValueString(), createResource)`; hard-stop error at `:707` `Error creating resource`.
- `:711` `resourceSettleCreated(&data, created)` (helper `:756-792`, comment `:753-755`): `IsUnknown()` backfills from the create response — `NiceId` `:758`, `StickySession` `:762`, `Ssl` `:766`, `BlockAccess` `:770`, `Sso` `:774`, `EmailWhitelistEnabled` `:778`, `ApplyRules` `:782`, `ProxyProtocol` `:786`, `ProxyProtocolVersion` `:790`.
- Second call: body built by `resourcePostCreateUpdate` (helper `:797-816`, comment `:794-796` — returns a `*client.ResourceUpdate`; `Enabled` `:799`, `NiceID` `:800`; `if !rawMode(...)` `:802` adds `EmailWhitelistEnabled`/`ApplyRules`/`Ssl`/`BlockAccess`/`Sso` `:803-807` plus `TlsServerName`/`SetHostHeader` via `resourceNullableString` `:808-809` and `Headers` via `resourceNullableHeaders` `:810`; else `ProxyProtocol`/`ProxyProtocolVersion` `:811-813`); called at `:713`, issued at `:715` `r.client.UpdateResource(ctx, *created.ID, updateResource)`; failure adds `Error adding extra properties to resource during creation` at `:718` with no `return`; the else-branch `:719-721` calls `resourceApplyPostCreateUpdate` (helper `:865-874`), which backfills `NiceId` `:866`/`EmailWhitelistEnabled` `:867`/`ApplyRules` `:868`/`StickySession` `:869`/`Ssl` `:870`/`BlockAccess` `:871`/`Sso` `:872`/`ProxyProtocol` `:873` from `updated`.
- Whitelist: `:723` `r.createEmailWhitelist(ctx, data, *created.ID, &resp.Diagnostics)` (helper `:879-893`, comment `:876-878`): guard `if data.EmailWhitelistEnabled.ValueBool()` `:880`, conversion diags `:884-888`, `:889` `UpdateEmailWhitelist`, error `error updating email whitelist` at `:891` (no abort).
- Roles/users: `:725` `r.createSSOAccess(...)` (helper `:898-921`, comment `:895-897`): guard `if data.Sso.ValueBool()` `:899`; role conversion diags `:902-906` (fall through), `:907` `UpdateResourceRoles`, error `error updating roles` `:909`; user conversion diags `:912-916`, `:917` `UpdateResourceUsers`, error `error updating users` `:919`.
- `:727` `data.ID = types.Int64PointerValue(created.ID)`; `:729` `resp.State.Set`.

## Read flow (`provider/resource_resource.go:1004-1114`)

- `:1011` `GetResource(ctx, data.ID.ValueInt64())`; a `client.IsNotFound` branch (`:1013`) warns "Resource %d was deleted out-of-band, removing it from state" (`:1022-1029`, message `:1025`) and removes state (`:1030`); other failures add `Error reading resource` at `:1033`.
- 20 model assignments from the response at `:1037-1056` — includes `data.Mode = ...res.Mode` at `:1045`; still never `Headers`, `EmailWhiteList`, `Roles`, or `Users`.
- `:1058` `if data.EmailWhitelistEnabled.ValueBool()`: fetch `:1059`, `error reading email whitelist` at `:1061`, `types.ListValueFrom(ctx, types.StringType, emails)` at `:1063`, assign `data.EmailWhiteList` at `:1068`.
- `:1073` `if data.Sso.ValueBool()` wraps both list fetches: users `:1074` `GetResourceUsers(*res.ID)`, error `error getting user list` `:1076`, assign `:1083`; roles `:1087` `GetResourceRoles(*res.ID)`, error also titled `error getting user list` at `:1089` (copy-paste label), assign `:1096`.
- Headers rebuild at `:1101-1111`, gated on a non-empty response `Headers` (which `decodeResource` may have mirrored from `requestHeaders`) — when the API returns none, the planned `headers` stay.

## Update flow (`provider/resource_resource.go:1116-1231`)

- `:1121` `checkConflicts`. Headers marshalled inline `:1123-1137`. `res` is a `*client.ResourceUpdate` built at `:1143-1147`: `Name` `:1144`, `NiceID` `:1145`, `Enabled` `:1146`.
- `if !rawMode(data.Mode.ValueString())` at `:1149` sets the http-side fields `:1162-1173`. The rationale comment `:1150-1161` records the subdomain decision: the server recomputes the address whenever `domainId` is in the body and treats an omitted and an explicit-null `subdomain` identically (both resolve `fullDomain` to the domain's base address — pangolin@1.28.3 `server/routers/resource/updateResource.ts:645` gating on `updateData.domainId`, `server/lib/domainUtils.ts:134-149`/`:153-169`), so `subdomain` stays on the omit wire path via `resourceNullableString` `:1162` and removing it from config re-addresses the resource to the base address (409 when reserved or taken). Bool policy fields `:1164-1169` (`Sso` `:1168`, `StickySession` `:1169`); the three clearable strings `TlsServerName`/`SetHostHeader`/`PostAuthPath` go through the state-aware `resourceClearableString(data.X, state.X)` `:1170-1172`; `Headers` via `resourceNullableHeaders` `:1173`. Else branch sets `ProxyPort`/`ProxyProtocol`/`ProxyProtocolVersion` at `:1175-1177`.
- `resourceClearableString` (`:839-850`, comment `:829-838`) maps a planned Optional-only string plus its prior state value: a set planned value sends the string (`:849`); a null planned value sends an explicit JSON null **only when prior state held a non-null value** (`:843-848`) — when both are null the key is omitted, because sending explicit null for a never-set attribute would rely on the request schema accepting it, which the minimum supported Pangolin v1.27.0 does not guarantee (the pinned v1.28.3 update schema does mark these fields `.nullable()`, `updateResource.ts:114`/`:115`/`:154`). Unknown values cannot reach an Optional-only attribute; omit the key (`:840-842`). Proven by `TestAccResource_UpdateClearsRemovedOptionalAttribute` (`provider/resource_resource_test.go:786`): step 2 removes `post_auth_path` and pins it `knownvalue.Null()` (`:821`) with the required empty refresh plan.
- `:1180` `_, err := r.client.UpdateResource(ctx, state.ID.ValueInt64(), res)` — response discarded; error `Error updating resource` `:1182`, then `return` (`:1183`).
- Whitelist guard `:1186`, call `:1193`, error `:1196`; roles guard `:1201`, call `:1208`, error `error updating roles` `:1211`; users call `:1221`, error `error updating users` `:1224`. `:1229` `data.ID = state.ID`; `:1230` `resp.State.Set`.

## Delete and ImportState

- Delete: `:1240` `DeleteResource(ctx, data.ID.ValueInt64())`; a `client.IsNotFound` branch returns quietly (`:1242-1245`); other failures add `Error deleting resource` at `:1246`.
- ImportState at `:1251`: `strconv.ParseInt(req.ID, 10, 64)` on a bare integer at `:1252`; on failure `AddError(` at `:1254` with title `Unexpected Import Identifier` (`:1255`) and message `Expected id to be an integer. Got: %q` (`:1256`); sets only `path.Root("id")` at `:1261` — no GET, no other attribute seeded.

## UpgradeState (`provider/resource_resource.go:1264-1323`)

- Map key `0:` at `:1266` → `PriorSchema: &resourceSchemaV0` at `:1267`. `resourceSchemaV0` (`Version: 0`, `:101-368`) carries the legacy `protocol` (`:141-150`, `OneOf("tcp","udp")` `:145`) and `http` (`:157-163`) pair; `resourceResourceModelV0` struct at `:370-396` (`Protocol` `:374`, `Http` `:375`).
- The upgrader reads `resourceResourceModelV0` (`:1269`) and maps the pair to `mode`: `if priorStateData.Http.ValueBool()` at `:1278` → `mode = "http"`; else `protocol == "tcp"` `:1280` → `tcp`; `protocol == "udp"` `:1282` → `udp`; else AddError `Unable to upgrade resource state` / `Legacy \`http\`/\`protocol\` state does not map to a \`mode\`…` at `:1285-1288` with `return`.
- Builds `upgradedStateData` (`resourceResourceModel`) at `:1292-1317` with `Mode: types.StringValue(mode)` at `:1296`; all other fields copied verbatim; result set at `:1319`.

## Acceptance tests (`provider/resource_resource_test.go`)

Thirteen `TestAccResource_*` functions, all gated on `TF_ACC`. Every fixture sets `mode` (no `http`/`protocol`) and randomizes identities via `testRandToken()`:
- `TestAccResource_BasicHTTP` `:18`: asserts `name`/`mode http`/`subdomain`/`domain_id local`/`id`/`nice_id`/`enabled true` at `:39-45`; update step asserts `name` updated `:52`, `ssl true` `:53`, `sticky_session true` `:54`, `block_access false` `:55`, `sso false` `:56`.
- `TestAccResource_TCPNonHTTP` `:63`: asserts `name` `:81`, `mode tcp` `:82`, `proxy_port 8080` `:83`, `proxy_protocol false` `:84`, `enabled true` `:85`; updated asserts `proxy_port 9090` `:92`, `proxy_protocol true` `:93`, `proxy_protocol_version 2` `:94`.
- `TestAccResource_UDPNonHTTP` `:101`: asserts `mode udp` `:120`, `proxy_port 8081` `:121`; updated asserts `mode udp` `:130`, `proxy_port 9091` `:131`.
- `TestAccResource_WithRoles` `:138`: asserts `sso true` `:160`, `name` `:161`, `roles` size 1 `:162`; updated asserts `sso true` `:169`, `name` `:170`, `roles` size 0 `:171`.
- `TestAccResource_WithHeaders` `:178`: asserts `headers` size 2 `:198` plus a `listContains` `ObjectPartial` membership check `:201-204` — **create-only** (single step).
- `TestAccResource_SSH` `:211` (mode `:231`), `_RDP` `:243` (mode `:263`), `_VNC` `:275` (mode `:295`), `_Inference` `:307` (mode `:327`) — each **create-only**, asserting `name`/`mode`/`domain_id`/`subdomain`/`id`/`nice_id`/`enabled`.
- `TestAccResource_WithEmailWhitelist` `:735`.
- `TestAccResource_Disappears` `:354`: create → out-of-band delete during the state checks (`testAccDeleteOutOfBandStateCheck` call `:377`) → `ExpectNonEmptyPlan` `:379` → recreate, `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone)` `:389`; shared checks `testAccResourceDisappearsChecks` `:342`; helpers `testAccDeleteResourceOutOfBand` `:570` (ctx-taking `issueDelete` shape), `testAccCheckResourceGone` `:581` (calls `GetResource(context.Background(), own)` `:588`).
- `TestAccResource_UpdateClearsRemovedOptionalAttribute` `:786` (comment `:778-785`, added by `6df19a1`): step 1 creates with `post_auth_path = "/post-auth-path"` and pins it (`:809`); step 2 removes the attribute from config (`:819`) and pins `post_auth_path` `knownvalue.Null()` (`:821`) — the required empty refresh plan is what a resurrected value would fail. `CheckDestroy` `:827`. Builders `testAccResourceConfigPostAuthPath` `:873`, `testAccResourceConfigPostAuthPathRemoved` `:892`.
- `TestAccResource_RolesRejectAdminRole` `:840` (comment `:831-839`, added by `6df19a1`): single step with `roles = [1]` and `sso = true` (`testAccResourceConfigWithAdminRole` `:910-928`), `ExpectError` regexp `roles must not include the admin role` `:856` — the plan must fail with the validator's message (`provider/resource_resource.go:961-963`), never reaching the API's apply-time "Admin role cannot be assigned to resources".
- Config builders: `WithRolesUpdated` `:393`, `WithRoles` `:412`, `WithEmailWhitelistUpdated` `:438`, `UDPNonHTTPUpdated` `:458`, `UDPNonHTTP` `:475`, `TCPNonHTTPUpdated` `:492`, `TCPNonHTTP` `:511`, `Updated` `:528`, `Disappears` `:550`, `Basic` `:597`, `WithEmailWhitelist` `:614`, `WithHeaders` `:634`, `Inference` `:663`, `VNC` `:681`, `RDP` `:699`, `SSH` `:717`; the roles builder declares a sibling `pangolin_role` with `org_id` at `:419-423`.
- No fixture sets `users`; no test covers `ImportState` or the `UpgradeState` V0→V1 path (grep `UpgradeState`/`upgrade` across `provider/*_test.go` → zero hits, re-checked 2026-12-13); the four new-mode tests (SSH/RDP/VNC/Inference) and `WithHeaders` are create-only, so the `RequiresReplace` path and a Read round-trip for those modes are uncovered. `tls_server_name`/`host_header` clearing rides on the same `resourceClearableString` path as the proven `post_auth_path` clear but has no dedicated test.
- Fixtures (`provider/test_utils_test.go`): `testOrgID = "test-tf"` `:23`, `testToken` `:24`, `testEmail = "admin@example.com"` `:25`, `testPassword = "Passw0rd!"` `:26`, `testURL = "http://localhost:3003/v1"` `:27` (comment `// Integration API port and prefix`); factories map `:30-34`; `testAccPreCheck` `:36` pings `client.NewClient(testURL, testToken)` `:40` via `ListSites(t.Context(), testOrgID)` `:41`; `testRandToken()` `:52`.

## Docs vs code (`docs/resources/resource.md`)

- The example is regenerated to `mode`: seven example blocks (`:16-23` http, `:27-34` inference, `:38-46` tcp, `:50-57` rdp, `:61-68` ssh, `:72-78` udp, `:82-89` vnc), each setting `mode` (e.g. `mode = "http"` at `:20`). `examples/resources/pangolin_resource/resource.tf` uses `mode = "http"` at `:5`.
- Required list `:97-99` matches the schema's three Required attrs (`mode`, `name`, `org_id`); nested `headers` Required `name`/`value` `:133-134` matches `provider/resource_resource.go:545`/`:549`.
- Read-Only list shows only `id` at `:126`, though 13 schema attrs are `Computed: true` (`:404`, `:426`, `:475`, `:493`, `:504`, `:515`, `:562`, `:573`, `:588`, `:599`, `:614`, `:638`, `:649` — plus `id`).
- Prose like "Requires `mode` to be an HTTP mode" (`:105`, `:112`, `:119`, `:120`) and "The port to proxy if `mode` is `tcp` or `udp`" (`:113`) is description text only; enforcement lives in `checkConflicts`. The admin-role restriction is carried in prose because validators never render: `roles` description `:116` (schema `:617`) and the `subdomain` re-addressing note `:120` (schema `:457`), both regenerated with the follow-ups. tfplugindocs drops every validator, default, and plan modifier (`Between(1,65535)` `:632`, `OneOf(1,2)` `:652`, `UniqueValues()` `:579`/`:605`/`:620`, `RequiresReplace` `:414`/`:446`).

## Cross-object linkage

- `pangolin_target` stores this `resource_id`; `pangolin_rule` attaches here, gated by `apply_rules`; `pangolin_role` supplies ids stored in `roles`.
- `pangolin_idp` — `sso` gates `roles`/`users`, but no attribute carries an IdP id; `pangolin_site`/`pangolin_site_resource` are per-site objects, and `domain_id` has no construct of its own.

## API drift (`tests/env/config/openapi.yaml`, regenerated 2026-12-11)

- Resource paths in the current spec: create `/org/{orgId}/resource` `:8280`, `/resource/{resourceId}` `:6326`, users `:9918`, roles `:4601`, whitelist `:10428`, plus granular `whitelist/add` `:11790`, `whitelist/remove` `:11902`, `roles/add` `:12014`, `roles/remove` `:12125`, `users/add` `:12230`, `users/remove` `:12337` — the provider uses whole-list POSTs, never the add/remove variants.
- FIXED: the provider speaks `mode` (`internal/client/resource.go:31`), not the legacy pair. The spec still marks `http`/`protocol` "Deprecated. Use `mode` instead. Legacy compatibility" (create body `:8307-:8321`, `deprecated: true` at `:8309`/`:8318`) and introduces `mode` (create `:8335-:8344` enum, update body `:7126-:7135`).
- The `/resource/{resourceId}` GET response and the `POST /resource/{resourceId}` spec carry `requestHeaders` (`:6566`, `:7048`) and `responseHeaders` (`:6582`, required `:6641`; `:7054`); the provider models `requestHeaders` (`internal/client/resource.go:32`) but **not** `responseHeaders` — see the ledger's SPEC-DRIFT row.
- The update body (`POST /resource/{resourceId}`, requestBody `:6712`) marks `subdomain` (`:6728-6730`), `tlsServerName`/`setHostHeader` (`:6780-6785`), and `postAuthPath` (`:6873-6875`) `nullable: true` in the pinned spec; the boolean policy fields are not nullable. Upstream mirrors this (`pangolin@1.28.3` `server/routers/resource/updateResource.ts:78`, `:114`, `:115`, `:154`).
- Subdomain omit-vs-clear (verified 2026-12-13): the server recomputes the address whenever `domainId` is present (`updateResource.ts:645`), and an omitted and an explicit-null `subdomain` resolve `fullDomain` identically to the domain's base address (`server/lib/domainUtils.ts:134-149`, `:153-169`). Removing `subdomain` therefore re-addresses the resource to the base address, which 409s when that address is reserved (`server/lib/reservedHosts.ts:68-85` — dashboard host on every build `:68-71`, login page only on non-OSS builds, gate `:73`; check wired at `updateResource.ts:753-762`) or already taken (uniqueness 409, `updateResource.ts:718-739`). In the test stack the dashboard runs on the base domain (`tests/env/config/config.yml:9` `dashboard_url: "http://localhost:3002"`; `domains.local.base_domain: "localhost"` `:16`), so apex resources are unreachable at BOTH create and update — future test authors cannot create an apex resource against these fixtures. Decision: keep the omit wire path (explicit null changes nothing server-side); rationale comment `provider/resource_resource.go:1150-1161`, schema description `:457`.