# pangolin_resource resource internals

All citations are workspace-relative `path:line`. Re-anchored 2026-12-11 after the lint remediation (ctx threading in `internal/client/`, Create refactored into helpers, `tests/env/config/openapi.yaml` regenerated on the test-stack bring-up).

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
| `subdomain` | 455 | — | — | hostname regex `:459-461`; `ConflictsWith(proxyExpressions...)` `:463` |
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
| `roles` | 612 | — | `:614` | `ElementType: types.Int64Type` `:615`, default `[]` `:616`, `UniqueValues()` `:620`, `AlsoRequires(sso)` `:619`; conflicts `:621`, `UseStateForUnknown` `:624` |
| `proxy_port` | 627 | — | — | `Between(1, 65535)` `:631`; `ConflictsWith(httpExpressions...)` `:632` |
| `proxy_protocol` | 635 | — | `:637` | `ConflictsWith(httpExpressions...)` `:640`, `UseStateForUnknown` `:643` |
| `proxy_protocol_version` | 646 | — | `:648` | `OneOf(1, 2)` `:651`, `ConflictsWith(httpExpressions...)` `:652`, `UseNonNullStateForUnknown()` `:655` |

## Expression groups and ConflictsWith (`provider/resource_resource.go`)

- `proxyExpressions` built at `:76`, members at `:77-79`: `proxy_port`, `proxy_protocol`, `proxy_protocol_version`.
- `httpExpressions` built at `:81`, 13 members at `:82-94`: `domain_id`, `subdomain`, `sticky_session`, `post_auth_path`, `sso`, `tls_server_name`, `headers`, `host_header`, `email_whitelist_enabled`, `block_access`, `email_whitelist`, `users`, `roles`.
- `ConflictsWith(proxyExpressions...)` on http fields: `:463` `:470` `:478` `:488` `:496` `:507` `:518` `:531` `:538` `:557` `:565` `:580` `:591` `:606` `:621`.
- `ConflictsWith(httpExpressions...)` on proxy fields: `:632` (`proxy_port`), `:640` (`proxy_protocol`), `:652` (`proxy_protocol_version`).
- FIXED: `subdomain` carries `ConflictsWith(proxyExpressions...)` at `:463` and `proxy_port` carries `ConflictsWith(httpExpressions...)` at `:632` — the old empty calls are gone. (The V0 schema `:101-368` mirrors the same real args at `:172`/`:341`.)
- Because `ssl` (`:496`) and `apply_rules` (`:591`) conflict only with the `proxyExpressions` trio, and `proxy_protocol`/`proxy_protocol_version` conflict only with the 13 `httpExpressions` members, `ssl = true` alongside `proxy_protocol = true` is schema-legal; `ssl = true` alongside `proxy_port` is not.

## AlsoRequires (one-directional)

- `email_whitelist` → `email_whitelist_enabled`: `provider/resource_resource.go:578`.
- `users` → `sso`: `provider/resource_resource.go:604`; `roles` → `sso`: `provider/resource_resource.go:619`.
- `tls_server_name` → `ssl`: expression at `provider/resource_resource.go:528-530`.

## checkConflicts (`provider/resource_resource.go:883`)

Conditions and matching `AddError` title/message pairs (title, message in literal backticks); `rawMode()` (`:879-881`) is true for `tcp`/`udp`:

- `:884` `!rawMode(data.Mode.ValueString()) && data.DomainID.IsNull()` → `:885` "`domain_id` is null" / "`domain_id` must not be null if `mode` is not `tcp` or `udp`."
- `:888` `rawMode(...) && data.ProxyPort.IsNull()` → `:889` "`proxy_port` is null" / "`proxy_port` must not be null if `mode` is `tcp` or `udp`."
- `:892` `rawMode(...) && data.EmailWhitelistEnabled.ValueBool()` → `:893` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` if `email_whitelist_enabled` is `true`"
- `:896` `!data.EmailWhitelistEnabled.ValueBool() && len(data.EmailWhiteList.Elements()) > 0` → `:897` "`email_whitelist_enabled` is `false`" / "`email_whitelist_enabled` must be `true` to set `email_whitelist`"
- `:900` `!data.Sso.ValueBool() && len(data.Roles.Elements()) > 0` → `:901` "`sso` is `false`" / "`sso` must be `true` to set `roles`"
- `:904` `!data.Sso.ValueBool() && len(data.Users.Elements()) > 0` → `:905` "`sso` is `false`" / "`sso` must be `true` to set `users`"
- `:908` `rawMode(...) && len(data.Roles.Elements()) > 0` → `:909` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` to set `roles`"
- `:912` `rawMode(...) && len(data.Users.Elements()) > 0` → `:913` "`mode` is a raw proxy mode" / "`mode` must not be `tcp` or `udp` to set `users`"

Called from Create at `provider/resource_resource.go:682` and Update at `:1034`.

## Operation signatures

Metadata `provider/resource_resource.go:97`, Schema `:398`, Configure `:662`, Create `:675`, `checkConflicts` `:883`, Read `:917`, Update `:1029`, Delete `:1134`, ImportState `:1152`, UpgradeState `:1165`. Configure errors `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` at `:669`.

## Client endpoints (`internal/client/resource.go`)

| function | sig | path (`fmt.Sprintf`) | verb |
|---|---|---|---|
| `CreateResource(ctx, orgID, *Resource)` | `:125` | `"/org/%s/resource"` `:126` | `PUT` `:127` |
| `GetResource(ctx, resID)` | `:136` | `"/resource/%d"` `:137` | `GET` `:138` |
| `UpdateResource(ctx, resID, *Resource)` | `:147` | `"/resource/%d"` `:148` | `POST` `:149` |
| `UpdateResourceUsers(ctx, resID, users)` | `:156` | `"/resource/%d/users"` `:157` | `POST` `:161` |
| `UpdateResourceRoles(ctx, resID, roles)` | `:168` | `"/resource/%d/roles"` `:169` | `POST` `:173` |
| `GetResourceUsers(ctx, resID)` | `:180` | `"/resource/%d/users"` `:181` | `GET` `:182` |
| `GetResourceRoles(ctx, resID)` | `:204` | `"/resource/%d/roles"` `:205` | `GET` `:206` |
| `DeleteResource(ctx, resID)` | `:229` | `"/resource/%d"` `:230` | `DELETE` `:231` |
| `GetEmailWhiteList(ctx, resdID)` (param typo) | `:235` | `"/resource/%d/whitelist"` with `resdID` `:236` | `GET` `:237` |
| `UpdateEmailWhitelist(ctx, resID, emailAddresses)` | `:262` | `"/resource/%d/whitelist"` `:263` | `POST` `:268` |

The transport special-cases 404: `doRequest` (`internal/client/client.go:175`, `body any`, `http.NewRequestWithContext` `:185`) returns `&NotFoundError{Status, Body}` on HTTP 404 (`internal/client/client.go:204-206`), `API error (%d): %s` for other non-2xx (`:208-:210`), and `API failure: %s` for envelope-level failure (`:217-:219`); `NotFoundError` (`:42-48`) and `IsNotFound` (`:58-61`) let callers branch on "not found" instead of matching text. Bearer auth set at `internal/client/client.go:190`; envelope struct `apiResponse` `:32-37` with keys `data` `:33`, `success` `:34`, `error` `:35`, `message` `:36`.

## Wire keys (`internal/client/resource.go`)

`*Resource` fields carry `json:` annotations at `:10-33` (all `*pointer` + `omitempty`): `name`, `emailWhitelistEnabled`, `subdomain`, `applyRules`, `domainId` (`DomainID`), `resourceId` (`ID`), `orgId`, `niceId`, `ssl`, `blockAccess`, `sso`, `proxyPort`, `enabled`, `stickySession`, `tlsServerName`, `setHostHeader` (Go field `SetHostHeader`, a String), `headers` (`Headers`, a `ResourceHeaders`), `proxyProtocol`, `proxyProtocolVersion`, `postAuthPath`, `mode` (`Mode` `:31`), `requestHeaders` (`RequestHeaders`, a `ResourceHeaders` `:32`). There is **no** `http` or `protocol` key any more.

- `ResourceHeader` name/value at `:35-38`; list type `ResourceHeaders` `:40`.
- `ResourceUsers.userIds` `:42`, `ResourceRoles.roleIds` `:46`.
- `const ADMIN_ID int64 = 1` at `:50`, filtered out of `GetResourceRoles` results at `:222`.
- Response decode wrappers: `userId`/`users` at `:187-190`, `roleId`/`roles` at `:210-213`, `email`/`whitelist` at `:242`/`:245`; whitelist request wrapper `emails` at `:264`.
- Custom `UnmarshalJSON` for `ResourceHeaders` at `:56-88`: explanatory comment `:52-55`, `null` payload handled `:57-59`, `switch input[0]` `:61-62`; `case '"'` double-decodes a stringified JSON array via `readToResourceHeaders` at `:70`; `case '['` parses directly at `:76`; fallthrough error `unable to read into ResourceHeader: %b` at `:87`; helper `readToResourceHeaders` at `:90`.
- `decodeResource` at `:109-121` (comment `:101-108`): unmarshals the row, then mirrors `requestHeaders` into `Headers` only when `Headers` is empty and `RequestHeaders` is not (`:116-118`). `responseHeaders` is **not** modeled — no `ResponseHeaders` field exists (see ledger).

## Create flow (`provider/resource_resource.go:675-729`, helpers `:733-875`)

The lint pass decomposed Create into helpers; the flow is unchanged, the addresses moved.

- `:682` `checkConflicts`. `:684` `resourceHeaders(ctx, data.Headers)` (helper `:733-750`: nil slice for a null list so the key is omitted).
- `createResource` built at `:690-693` (`Name` `:691`, `Mode: data.Mode.ValueStringPointer()` `:692`); `:695` branch on `!rawMode(data.Mode.ValueString())` adds `DomainID`/`Subdomain`/`StickySession`/`PostAuthPath` (`:696-699`); else-branch `:700` sets `ProxyPort` (`:701`).
- `:704` `r.client.CreateResource(ctx, data.OrgID.ValueString(), createResource)`; hard-stop error at `:706` `Error creating resource`.
- `:710` `resourceSettleCreated(&data, created)` (helper `:755-791`): `IsUnknown()` backfills from the create response — `NiceId` `:756`, `StickySession` `:760`, `Ssl` `:764`, `BlockAccess` `:768`, `Sso` `:772`, `EmailWhitelistEnabled` `:776`, `ApplyRules` `:780`, `ProxyProtocol` `:784`, `ProxyProtocolVersion` `:788`.
- Second call: body built by `resourcePostCreateUpdate` (helper `:796-815` — `Enabled` `:798`, `NiceID` `:799`; `if !rawMode(...)` `:801` adds `EmailWhitelistEnabled`/`ApplyRules`/`Ssl`/`BlockAccess`/`Sso`/`TlsServerName`/`SetHostHeader`/`Headers` `:802-809`, else `ProxyProtocol`/`ProxyProtocolVersion` `:810-813`); called at `:712`, issued at `:714` `r.client.UpdateResource(ctx, *created.ID, updateResource)`; failure adds `Error adding extra properties to resource during creation` at `:717` with no `return`; the else-branch `:718-720` calls `resourceApplyPostCreateUpdate` (helper `:819-828`), which backfills `NiceId` `:820`/`EmailWhitelistEnabled` `:821`/`ApplyRules` `:822`/`StickySession` `:823`/`Ssl` `:824`/`BlockAccess` `:825`/`Sso` `:826`/`ProxyProtocol` `:827` from `updated`.
- Whitelist: `:722` `r.createEmailWhitelist(ctx, data, *created.ID, &resp.Diagnostics)` (helper `:833-847`): guard `if data.EmailWhitelistEnabled.ValueBool()` `:834`, conversion diags `:838-842`, `:843` `UpdateEmailWhitelist`, error `error updating email whitelist` at `:845` (no abort).
- Roles/users: `:724` `r.createSSOAccess(...)` (helper `:852-875`): guard `if data.Sso.ValueBool()` `:853`; role conversion diags `:857-860` (fall through), `:861` `UpdateResourceRoles`, error `error updating roles` `:863`; user conversion diags `:867-870`, `:871` `UpdateResourceUsers`, error `error updating users` `:873`.
- `:726` `data.ID = types.Int64PointerValue(created.ID)`; `:728` `resp.State.Set`.

## Read flow (`provider/resource_resource.go:917-1027`)

- `:924` `GetResource(ctx, data.ID.ValueInt64())`; a `client.IsNotFound` branch (`:926`) warns "Resource %d was deleted out-of-band, removing it from state" (`:935-942`, message `:938`) and removes state (`:943`); other failures add `Error reading resource` at `:946`.
- 20 model assignments from the response at `:950-969` — includes `data.Mode = ...res.Mode` at `:958`; still never `Headers`, `EmailWhiteList`, `Roles`, or `Users`.
- `:971` `if data.EmailWhitelistEnabled.ValueBool()`: fetch `:972`, `error reading email whitelist` at `:974`, `types.ListValueFrom(ctx, types.StringType, emails)` at `:976`, assign `data.EmailWhiteList` at `:981`.
- `:986` `if data.Sso.ValueBool()` wraps both list fetches: users `:987` `GetResourceUsers(*res.ID)`, error `error getting user list` `:989`, assign `:996`; roles `:1000` `GetResourceRoles(*res.ID)`, error also titled `error getting user list` at `:1002` (copy-paste label), assign `:1009`.
- Headers rebuild at `:1014-1024`, gated on a non-empty response `Headers` (which `decodeResource` may have mirrored from `requestHeaders`) — when the API returns none, the planned `headers` stay.

## Update flow (`provider/resource_resource.go:1029-1132`)

- `:1034` `checkConflicts`. Headers marshalled inline `:1036-1050`. `res` from plan: `Name` `:1057`, `NiceID` `:1058`, `Enabled` `:1059`; `if !rawMode(data.Mode.ValueString())` at `:1062` sets http-side fields `:1063-1074` (incl. `Sso` `:1069`, `StickySession` `:1070`); else branch sets `ProxyPort`/`ProxyProtocol`/`ProxyProtocolVersion` at `:1075-1079`. Everything else stays a nil pointer and is dropped by `omitempty` on the wire.
- `:1081` `_, err := r.client.UpdateResource(ctx, state.ID.ValueInt64(), res)` — response discarded; error `Error updating resource` `:1083`.
- Whitelist guard `:1087`, call `:1094`, error `:1097`; roles guard `:1102`, call `:1109`, error `error updating roles` `:1112`; users call `:1122`, error `error updating users` `:1125`. `:1130` `data.ID = state.ID`; `:1131` `resp.State.Set`.

## Delete and ImportState

- Delete: `:1141` `DeleteResource(ctx, data.ID.ValueInt64())`; a `client.IsNotFound` branch returns quietly (`:1143-1146`); other failures add `Error deleting resource` at `:1147`.
- ImportState at `:1152`: `strconv.ParseInt(req.ID, 10, 64)` on a bare integer at `:1153`; on failure `AddError(` at `:1155` with title `Unexpected Import Identifier` and message `Expected id to be an integer. Got: %q`; sets only `path.Root("id")` at `:1162` — no GET, no other attribute seeded.

## UpgradeState (`provider/resource_resource.go:1165-1224`)

- Map key `0:` at `:1167` → `PriorSchema: &resourceSchemaV0` at `:1168`. `resourceSchemaV0` (`Version: 0`, `:101-368`) carries the legacy `protocol` (`:141-150`, `OneOf("tcp","udp")` `:145`) and `http` (`:157-163`) pair; `resourceResourceModelV0` struct at `:370-396` (`Protocol` `:374`, `Http` `:375`).
- The upgrader reads `resourceResourceModelV0` (`:1170`) and maps the pair to `mode`: `if priorStateData.Http.ValueBool()` at `:1179` → `mode = "http"`; else `protocol == "tcp"` `:1181` → `tcp`; `protocol == "udp"` `:1183` → `udp`; else AddError `Unable to upgrade resource state` / `Legacy \`http\`/\`protocol\` state does not map to a \`mode\`…` at `:1186-1189` with `return`.
- Builds `upgradedStateData` (`resourceResourceModel`) at `:1193-1218` with `Mode: types.StringValue(mode)` at `:1197`; all other fields copied verbatim; result set at `:1220`.

## Acceptance tests (`provider/resource_resource_test.go`)

Eleven `TestAccResource_*` functions, all gated on `TF_ACC`. Every fixture sets `mode` (no `http`/`protocol`) and randomizes identities via `testRandToken()`:
- `TestAccResource_BasicHTTP` `:17`: asserts `name`/`mode http`/`subdomain`/`domain_id local`/`id`/`nice_id`/`enabled true` at `:38-44`; update step asserts `name` updated `:51`, `ssl true` `:52`, `sticky_session true` `:53`, `block_access false` `:54`, `sso false` `:55`.
- `TestAccResource_TCPNonHTTP` `:62`: asserts `name` `:80`, `mode tcp` `:81`, `proxy_port 8080` `:82`, `proxy_protocol false` `:83`, `enabled true` `:84`; updated asserts `proxy_port 9090` `:91`, `proxy_protocol true` `:92`, `proxy_protocol_version 2` `:93`.
- `TestAccResource_UDPNonHTTP` `:100`: asserts `mode udp` `:119`, `proxy_port 8081` `:120`; updated asserts `mode udp` `:129`, `proxy_port 9091` `:130`.
- `TestAccResource_WithRoles` `:137`: asserts `sso true` `:159`, `name` `:160`, `roles` size 1 `:161`; updated asserts `sso true` `:168`, `name` `:169`, `roles` size 0 `:170`.
- `TestAccResource_WithHeaders` `:177`: asserts `headers` size 2 `:197` plus a `listContains` `ObjectPartial` membership check `:200-203` — **create-only** (single step).
- `TestAccResource_SSH` `:210` (mode `:230`), `_RDP` `:242` (mode `:262`), `_VNC` `:274` (mode `:294`), `_Inference` `:306` (mode `:326`) — each **create-only**, asserting `name`/`mode`/`domain_id`/`subdomain`/`id`/`nice_id`/`enabled`.
- `TestAccResource_WithEmailWhitelist` `:734`.
- `TestAccResource_Disappears` `:353`: create → out-of-band delete during the state checks (`testAccDeleteOutOfBandStateCheck` call `:376`) → `ExpectNonEmptyPlan` `:378` → recreate, `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone)` `:388`; shared checks `testAccResourceDisappearsChecks` `:341`; helpers `testAccDeleteResourceOutOfBand` `:569` (ctx-taking `issueDelete` shape), `testAccCheckResourceGone` `:580` (calls `GetResource(context.Background(), own)` `:587`).
- Config builders: `WithRolesUpdated` `:392`, `WithRoles` `:411`, `WithEmailWhitelistUpdated` `:437`, `UDPNonHTTPUpdated` `:457`, `UDPNonHTTP` `:474`, `TCPNonHTTPUpdated` `:491`, `TCPNonHTTP` `:510`, `Updated` `:527`, `Disappears` `:549`, `Basic` `:596`, `WithEmailWhitelist` `:613`, `WithHeaders` `:633`, `Inference` `:662`, `VNC` `:680`, `RDP` `:698`, `SSH` `:716`; the roles builder declares a sibling `pangolin_role` with `org_id` at `:419`.
- No fixture sets `users`; no test covers `ImportState` or the `UpgradeState` V0→V1 path (grep `UpgradeState`/`upgrade` across `provider/*_test.go` → zero hits, re-checked 2026-12-11); the four new-mode tests (SSH/RDP/VNC/Inference) and `WithHeaders` are create-only, so the `RequiresReplace` path and a Read round-trip for those modes are uncovered.
- Fixtures (`provider/test_utils_test.go`): `testOrgID = "test-tf"` `:23`, `testToken` `:24`, `testEmail = "admin@example.com"` `:25`, `testPassword = "Passw0rd!"` `:26`, `testURL = "http://localhost:3003/v1"` `:27` (comment `// Integration API port and prefix`); factories map `:30-34`; `testAccPreCheck` `:36` pings `client.NewClient(testURL, testToken)` `:40` via `ListSites(t.Context(), testOrgID)` `:41`; `testRandToken()` `:52`.

## Docs vs code (`docs/resources/resource.md`)

- The example is regenerated to `mode`: seven example blocks (`:16-23` http, `:26-33` inference, `:36-44` tcp, `:47-54` rdp, `:57-64` ssh, `:67-73` udp, `:76-83` vnc), each setting `mode` (e.g. `mode = "http"` at `:19`). `examples/resources/pangolin_resource/resource.tf` uses `mode = "http"` at `:4`.
- Required list `:90-92` matches the schema's three Required attrs (`mode`, `name`, `org_id`); nested `headers` Required `name`/`value` `:126-:127` matches `provider/resource_resource.go:545`/`:549`.
- Read-Only list shows only `id` at `:119`, though 13 schema attrs are `Computed: true` (`:404`, `:426`, `:475`, `:493`, `:504`, `:515`, `:562`, `:573`, `:588`, `:599`, `:614`, `:637`, `:648` — plus `id`).
- Prose like "Requires `mode` to be an HTTP mode" (`:98`, `:105`, `:112`, `:113`) and "The port to proxy if `mode` is `tcp` or `udp`" (`:106`) is description text only; enforcement lives in `checkConflicts`. tfplugindocs drops every validator, default, and plan modifier (`Between(1,65535)` `:631`, `OneOf(1,2)` `:651`, `UniqueValues()` `:579`/`:605`/`:620`, `RequiresReplace` `:414`/`:446`).

## API drift (`tests/env/config/openapi.yaml`, regenerated 2026-12-11)

- Resource paths in the current spec: create `/org/{orgId}/resource` `:8280`, `/resource/{resourceId}` `:6326`, users `:9918`, roles `:4601`, whitelist `:10428`, plus granular `whitelist/add` `:11790`, `whitelist/remove` `:11902`, `roles/add` `:12014`, `roles/remove` `:12125`, `users/add` `:12230`, `users/remove` `:12337` — the provider uses whole-list POSTs, never the add/remove variants.
- FIXED: the provider speaks `mode` (`internal/client/resource.go:31`), not the legacy pair. The spec still marks `http`/`protocol` "Deprecated. Use `mode` instead. Legacy compatibility" (create body `:8307-:8321`, `deprecated: true` at `:8309`/`:8318`) and introduces `mode` (create `:8335-:8344` enum, update body `:7126-:7135`).
- The `/resource/{resourceId}` GET response and the `POST /resource/{resourceId}` spec carry `requestHeaders` (`:6566`, `:7048`) and `responseHeaders` (`:6582`, required `:6641`; `:7054`); the provider models `requestHeaders` (`internal/client/resource.go:32`) but **not** `responseHeaders` — see the ledger's SPEC-DRIFT row.
- `prompt.md` is not present in the repo (despite `AGENTS.md:49` still naming it), so its old citations are dropped.