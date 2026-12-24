# pangolin_idp resource internals

Workspace-relative `path:line` unless labelled otherwise. Two external sources are pinned references: `terraform-plugin-docs@v0.25.0` (generated-docs renderer) and `pangolin@1.26.0` (upstream Integration API implementation, cited as `pangolin@1.26.0/...`, repo root `/var/home/jerry/.local/share/opencode/repos/github.com/fosrl/pangolin@1.26.0`). The captured spec `tests/env/config/openapi.yaml` was regenerated on the 2026-12-11 test-stack bring-up; all its citations below are re-anchored against the current file. All `provider/resource_idp.go` citations were re-anchored 2026-12-12 after the Read nil-guard insertion — a pure +30-line block at `:270` shifted every citation at or below old line 270 by +30. The 2026-12-24 description pass rewrote the schema description at `:58` in place (line-count-neutral; no anchor below moved); the §Cross-object linkage `pangolin_resource` anchors were re-anchored 2026-12-24 after the auth wave.

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_idp"` at `provider/resource_idp.go:53`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewIDPResource` at `provider/resource_idp.go:26` (returns `&idpResource{}` `:27`); markers `var _ resource.Resource = &idpResource{}` (`:23`) and `var _ resource.ResourceWithImportState = &idpResource{}` (`:24`); client struct `idpResource` at `:30-32`.
- Model `idpResourceModel` at `provider/resource_idp.go:34-50`; 15 fields at `:35-49`: `ID` (Int64), `Name`/`ClientID`/`ClientSecret`/`AuthURL`/`TokenURL`/`IdentifierPath`/`EmailPath`/`NamePath`/`Scopes` (String), `AutoProvision` (Bool), `DefaultRoleMapping`/`DefaultOrgMapping`/`Variant`/`RedirectUrl` (String).
- Registered `NewIDPResource,` in `Resources()` at `provider/provider.go:95` (`Resources()` signature `:86`; re-anchored 2026-12-17 after the resource-policy-rules registration shifted the block). `DataSources()` (`provider/provider.go:105`) registers `NewRoleDataSource,` (`:107`), `NewSiteDataSource,` (`:108`), and `NewAiProviderDataSource,` (`:109`) — no IDP data source, matching `docs/data-sources/` which contains only `role.md` and `site.md` (plus the ai-provider source's docs).
- Schema description at `provider/resource_idp.go:58` — the long-form intro ("Manages a Pangolin global OIDC identity provider: the login provider the platform authenticates single-sign-on users against ...", rewritten 2026-12-24; format: `provider-schema-descriptions` skill). Schema is a flat `map[string]schema.Attribute` (`:59`): no nested attributes, no `path.Expressions`, no `ConflictsWith`/`AlsoRequires` anywhere in the file. No `RequiresReplace` anywhere (no requires-replace plan-modifier import).

## Attribute schema (`provider/resource_idp.go`, schema block `:56-163`)

| tfsdk | Go field | schema entry | req/opt/computed | description line | validators / modifiers |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` `:60` | `Computed: true` `:61` | `:62` "The ID of the IdP." | `int64planmodifier.UseStateForUnknown()` `:63-65` |
| `name` | `Name` | String `:67` | `Required: true` `:68` | `:69` | `stringvalidator.LengthAtLeast(1)` `:70-72` |
| `client_id` | `ClientID` | String `:74` | Required `:75` | `:76` | `LengthAtLeast(1)` `:77-79` |
| `client_secret` | `ClientSecret` | String `:81` | Required `:82`, `Sensitive: true` `:83` | `:84` | `LengthAtLeast(1)` `:85-87` |
| `auth_url` | `AuthURL` | String `:89` | Required `:90` | `:91` | `LengthAtLeast(1)` `:92-94` |
| `token_url` | `TokenURL` | String `:96` | Required `:97` | `:98` | `LengthAtLeast(1)` `:99-101` |
| `identifier_path` | `IdentifierPath` | String `:103` | Required `:104` | `:105` | `LengthAtLeast(1)` `:106-108` |
| `email_path` | `EmailPath` | String `:110` | `Optional: true` `:111` + `Computed: true` `:112` | `:113` "The email path. When omitted, the value stored on the server is kept." | **none — no Default** (settle guards in Create/Update, below) |
| `name_path` | `NamePath` | String `:115` | Optional `:116` + Computed `:117` | `:118` "The name path. When omitted, the value stored on the server is kept." | **none — no Default** |
| `scopes` | `Scopes` | String `:120` | Required `:121` | `:122` | `LengthAtLeast(1)` `:123-125` |
| `auto_provision` | `AutoProvision` | Bool `:127` | `Optional: true` `:128` + `Computed: true` `:129` | `:131` | `Default: booldefault.StaticBool(false)` `:130` |
| `variant` | `Variant` | String `:133` | Optional `:134` + Computed `:135` | `:137` "The IdP variant (oidc, google, azure)." | `Default: stringdefault.StaticString("oidc")` `:136`; `stringvalidator.OneOf("oidc", "google", "azure")` `:138-140` |
| `default_role_mapping` | `DefaultRoleMapping` | String `:142` | Optional `:143` + Computed `:144` | `:146` (JMES link) | `Default: stringdefault.StaticString("'Member'")` `:145` |
| `default_org_mapping` | `DefaultOrgMapping` | String `:148` | Optional `:149` + Computed `:150` | `:152` (JMES link) | `Default: stringdefault.StaticString("'{{orgId}}'")` `:151` |
| `redirect_url` | `RedirectUrl` | String `:154` | `Computed: true` `:155` | `:156` "The redirect URL for this IDP." | `stringplanmodifier.UseStateForUnknown()` `:157-159` |

Validator asymmetry: the seven required strings all carry `LengthAtLeast(1)` (`:70-72`, `:77-79`, `:85-87`, `:92-94`, `:99-101`, `:106-108`, `:123-125`) while the two optional paths carry none (`:110-119`) — they are Optional+Computed **without** a Default, settled at apply time instead (Create flow below). Casing drift in descriptions: "IdP" at `:62`/`:69`/`:137` vs "IDP" at `:156`.

`variant` drift check: the provider's `OneOf` at `:139` matches the spec enum exactly (`tests/env/config/openapi.yaml:28999-29002` = `oidc/google/azure`, `default: oidc` `:29003`; update body `:29114-29119`, no default) — unlike `pangolin_rule`, whose `OneOf` omits values the API accepts.

## Operation signatures

Metadata `provider/resource_idp.go:52`, Schema `:56`, Configure `:165`, Create `:177`, Read `:237`, Update `:318`, Delete `:366`, ImportState `:384` (all eight present; operation anchors re-anchored 2026-12-12).

## Literal error strings

| site | title | message |
|---|---|---|
| `provider/resource_idp.go:171` | `Unexpected Resource Configure Type` | `Expected *client.Client, got: %T` |
| `:214` | `Error creating IdP` | `err.Error()` |
| `:231` | `Error updating Idp` — lowercase p, and it is Create's second call | `err.Error()` |
| `:266` | `Error reading IdP` — generic non-404 read failure | `err.Error()` |
| `:278` | `Error reading IdP` — Read nil guard, missing `idp` (`:276-284`) | `IdP %d: the API response is missing the required "idp" object` |
| `:288` | `Error reading IdP` — Read nil guard, null `idpOidcConfig` (`:286-297`) | `IdP %d has a null "idpOidcConfig" in the API response, so it is not an OIDC identity provider, which is the only kind this resource manages. This usually means the resource was imported against a non-OIDC IdP, which this resource cannot manage; to stop managing it, remove it from state with `terraform state rm <address>`.` |
| `:358` | `Error updating IdP` — same event family as `:231`, different casing | `err.Error()` |
| `:379` | `Error deleting IdP` | `err.Error()` |
| `:387-:390` | `Invalid IdP ID` | `Error parsing IDP ID: %s` — casing mismatch within one pair |
| `internal/client/client.go:209` | — (thrown error) | `API error (%d): %s` for any non-2xx (`client.go:208` guards `status < 200 \|\| >= 300`) |
| `internal/client/client.go:218` | — | `API failure: %s` on envelope-level failure |

## Create flow (`:177-235`)

- `:179` plan get, guard `:180-182`.
- **Settle guards**: comment `:184-186` — an omitted Optional+Computed attribute plans as unknown and an unknown string would marshal as `""`; `:187-189` settles `EmailPath` and `:190-192` settles `NamePath` to `types.StringNull()` so the keys are omitted from the body and the next Read stores the server's values.
- `:194-210` first `client.IdpPost`: `Idp{ Name :196, AutoProvision :197 }` + `IdpOidcConfig{ ClientID :200 … Variant :208, EmailPath :205, NamePath :206 }` — the two mappings are deliberately **absent**.
- `:212` `created, err := r.client.CreateIdP(ctx, idp)` → `PUT /idp/oidc` (`internal/client/idp.go:42-44`); `:214` AddError then `:215` `return`.
- `:218` `data.ID = types.Int64PointerValue(created.ID)`, `:219` `data.RedirectUrl = types.StringPointerValue(created.RedirectUrl)`.
- `:221-226` second `client.IdpPost` carrying **only** `DefaultRoleMapping` (`:223`) / `DefaultOrgMapping` (`:224`); `:228` `_, err = r.client.UpdateIdP(ctx, *created.ID, idp)` → `POST /idp/%d/oidc` (`internal/client/idp.go:66-68`), response discarded.
- `:230-232` AddError with **no `return`** — control falls through to `:234` `resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)`, so a failed mapping POST still records the resource.
- Reason for two phases: the create request schema has no mapping fields (`openapi.yaml:28944-29006` lists `name…variant`; required is **only** `name` at `:29004-29005` — the regenerated spec relaxed the old seven-field required list), while the update body accepts `defaultRoleMapping` (`openapi.yaml:29096-29097`) and `defaultOrgMapping` (`:29098-29099`). Upstream create seeds them server-side: `defaultOrgMapping: \`'{{orgId}}'\`` (`pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:130`), `defaultRoleMapping: \`'Member'\`` (`:131`) — the same literals as the provider's schema defaults at `provider/resource_idp.go:151` and `:145`.

## Read flow (`:237-316`)

- `:244` `idp, err := r.client.GetIdP(ctx, data.ID.ValueInt64())` → `GET /idp/%d` (`internal/client/idp.go:54-56`); a `client.IsNotFound` branch (`:246`) warns "IdP %d was deleted out-of-band, removing it from state" (`:255-262`, message `:258`, structured id `idp_id` `:249-251`) and removes state (`:263`); other failures add `Error reading IdP` (`:266`).
- **Nil guards (`:270-298`, added 2026-12-12)**: comment `:270-275` states the policy. `idp.Idp == nil` (`:276-:284`) adds `Error reading IdP` / `IdP %d: the API response is missing the required "idp" object` — the `idp` key is spec-required (`openapi.yaml:29357-:29358`), so nil there means a malformed response and gets no remediation hint. `idp.IdpOidcConfig == nil` (`:286-:297`) adds `Error reading IdP` with a message that names the import-a-non-OIDC-IdP scenario and carries the `terraform state rm <address>` hint (`:290-:293`). Both error rather than remove from state: removal would let the next plan silently recreate a fresh OIDC IdP. The null-config state cannot be produced through the Integration API (its only IdP create endpoint is `PUT /idp/oidc`), so no acceptance test exercises the guard — a defensive crash fix; the existing IdP tests pin the unchanged OIDC behavior.
- `:300-313` reassign **14 of 15** fields: `ID`/`Name`/`AutoProvision` from `idp.Idp` (`:300`, `:301`, `:310`), `ClientID`…`Scopes`/`Variant` from `idp.IdpOidcConfig` (`:302-309`, `:311`), and the mappings at `:312` `DefaultOrgMapping` then `:313` `DefaultRoleMapping` (declaration order swapped vs the model struct — harmless).
- **`RedirectUrl` is not reassigned** — the only model field Read leaves untouched (`internal/client/idp.go:14` marshals `redirectUrl` for the Create path). Upstream GET never returns it: `getIdp.ts` returns the raw join `data: idpRes` (`pangolin@1.26.0/server/routers/idp/getIdp.ts:94`) over `idp`/`idpOidcConfig`, and no `redirectUrl` column exists in either table; the value is generated on demand by `generateOidcRedirectUrl` (`pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:151`). Consequence: after `ImportState` (`:393` sets only `id`), `redirect_url` reads as unset.
- No conditional sub-fetches and no nil guard before `data.ID.ValueInt64()` (state always carries the id). The unguarded `idp.IdpOidcConfig` dereference that used to sit here — old `:272-279`/`:281`, while the spec allows the object to be null (`openapi.yaml:29301`) — is closed by the guard block above (ledger §IDP CRASHES row, **fixed** 2026-12-12).
- `:315` `resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)`.

## Update flow (`:318-364`)

- **Settle guards**: comment `:326-328` — an omitted Optional+Computed attribute is unknown in the plan; `:329-331` settles `EmailPath` and `:332-334` settles `NamePath` from the prior state, which is known, so an omitted attribute resends what the server already holds instead of the `""` an unknown would marshal as.
- `:336-354` request struct carries all 13 mutable fields: `Idp{ Name :338, AutoProvision :339, DefaultRoleMapping :340, DefaultOrgMapping :341 }` + full `IdpOidcConfig{ ClientID :344 … Variant :352, EmailPath :349, NamePath :350 }` — i.e. unlike `pangolin_resource`, Update sends the whole config.
- `:356` `_, err := r.client.UpdateIdP(ctx, state.ID.ValueInt64(), idp)` — response discarded. Upstream returns only `{ idpId }` (`pangolin@1.26.0/server/routers/idp/updateOidcIdp.ts:223-:230`), so nothing is lost.
- `:358` AddError + `:359` `return`; `:362` `data.ID = state.ID`; `:363` `resp.State.Set`.
- Upstream guards on the same path: 404 `"IdP not found"` when the row is gone (`pangolin@1.26.0/server/routers/idp/updateOidcIdp.ts:137`) and a rejection when `existingIdp.type !== "oidc"` (`:140`), so `Update` on an out-of-band deletion fails with `API error (404): IdP not found`.
- Upstream skips body keys the client omitted: `Object.keys(...).filter(...!== undefined)` at `pangolin@1.26.0/server/routers/idp/updateOidcIdp.ts:185-:186` (the `idp` row) and `:205-:207` (the `idpOidcConfig` row). Combined with the nil-pointer `omitempty` on `emailPath`/`namePath` (`internal/client/idp.go:25-26`), a null pointer omits the key; the Update settle guards make that omission carry the prior known value, so a config that drops the attribute converges instead of diffing forever (the old "optional paths never clear" churn is resolved — clearing via deletion is still impossible, and explicit `""` semantics are unverified).

## Delete flow (`:366-382`)

- `:373` `err := r.client.DeleteOIDCIdP(ctx, data.ID.ValueInt64())` → `DELETE /idp/%d` (`internal/client/idp.go:78-80`, body discarded); `:379` AddError + `:380` `return`.
- 404 tolerance: upstream 404s with `"IdP not found"` (`pangolin@1.26.0/server/routers/idp/deleteIdp.ts:71`) arrive as `NotFoundError` (`internal/client/client.go:204-206`), and `Delete` branches on `client.IsNotFound` (`:375`) returning quietly (`:377`), so the framework clears state (`terraform-plugin-framework@v1.19.0` `internal/fwserver/server_deleteresource.go:127-:129`); Read's branch (`:246`) removes state the same way, so an out-of-band deletion no longer survives.
- Scope asymmetry: writes are OIDC-specific (`PUT /idp/oidc` `internal/client/idp.go:42-44`, `POST /idp/%d/oidc` `:66-68`) and upstream update rejects rows whose stored `type` is not `oidc` (`updateOidcIdp.ts:140`), while `DELETE /idp/%d` is generic — so `pangolin_idp` can destroy IdPs it cannot manage. Upstream writes `type: "oidc"` only on its own create (`createOidcIdp.ts:128`).

## ImportState (`:384-394`)

- `:385` `strconv.ParseInt(req.ID, 10, 64)` — bare integer, no `/` split (contrast role/site_resource which split, `provider/resource_role.go:197`, `provider/resource_site_resource.go` ImportState).
- `:387-:390` error; `:393` sets only `path.Root("id")`. Everything else comes from the follow-up Read — which cannot supply `redirect_url`.
- Grep-search caution: searching `idp` across `provider/*.go` matches `idParts` in `resource_role.go:197-:218` and `resource_site_resource.go` identity parsing; those are identity-parsing hits, not IDP linkage.

## Wire structs and the request type (`internal/client/idp.go`)

- `Idp` struct `:10-17`, all `*`-fields with `omitempty`: `idpId` (`:11`), `name` (`:12`), `autoProvision` (`:13`), `redirectUrl` (`:14`), `defaultRoleMapping` (`:15`), `defaultOrgMapping` (`:16`).
- `IdpOidcConfig` `:19-29`, all `*string` with `omitempty`: `clientId`, `clientSecret`, `authUrl`, `tokenUrl`, `identifierPath`, `emailPath` (`:25`), `namePath` (`:26`), `scopes`, `variant` (`:20-28`).
- **`IdpPost` `:31-34` is fixed**: it now **embeds** the two named types — `Idp` (`:32`) and `IdpOidcConfig` (`:33`) — with no field names or `json:` tags of its own. Go's `encoding/json` promotes the embedded structs' fields into the top level, so an `IdpPost` marshals to the **flat** body both write endpoints require, and the call sites' `Idp:`/`IdpOidcConfig:` designators (`provider/resource_idp.go:195`, `:199`, `:222`, `:337`, `:343`) resolve to the embedded type names. This replaced the old bare-member struct that marshalled to an empty body; the suite is green against the live server (39 pass / 1 by-design skip, 2026-12-11).
- `IdpGet` `:36-39` keeps the **nested** read shape: `Idp *Idp` with `` `json:"idp,omitempty"` `` (`:37`), `IdpOidcConfig *IdpOidcConfig` with `` `json:"idpOidcConfig,omitempty"` `` (`:38`). The two shapes differ because the wire differs: GET responses really are nested (`getIdp.ts:94` returns the join built at `getIdp.ts:23-:27`, accessors `idpRes.idpOidcConfig!` at `getIdp.ts:86-:90`), while create/update bodies are flat strict objects (`pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:19-:33`, `updateOidcIdp.ts:24-:40` with `emailPath` optional at `:31`; this repo's spec agrees with `additionalProperties: false` at `openapi.yaml:29006` (create) and `:29120` (update)). Embedding gets the flat write shape without a hand-maintained duplicate field list.
- Response decodes: `CreateIdP` unmarshals into `Idp` (`:48-50`) — matches the create response `{idpId, redirectUrl}` (`pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:153-:157`; response type and data schema `:35-:42`; status 201 per the spec at `openapi.yaml:29008-29025`, tolerated by `client.go:208`); `GetIdP` decodes `IdpGet` (`:60-62`); `UpdateIdP` decodes `Idp` (`:72-74`) though the provider discards it at `provider/resource_idp.go:356`; `DeleteOIDCIdP` drops the body (`:80`).
- GET decrypts credentials on the wire: `idpRes.idpOidcConfig!.clientSecret = decrypt(...)` (`getIdp.ts:89-:90`), so `client_secret` in Terraform state is the live plaintext value (`Sensitive: true` at `provider/resource_idp.go:83` only masks display).

## email_path/name_path: live-server shape (verified 2026-12-11)

- Write bodies forbid explicit null for both fields: create `emailPath`/`namePath` are plain `type: string` with no default (`openapi.yaml:28972-28975`) inside `additionalProperties: false` (`:29006`); update the same (`:29072-29075`, `:29120`). The spec renders defaults where they exist (`clientId`/`clientSecret` `default: ''` `:28951`/`:28954`, `variant` `default: oidc` `:29003`) but none for the paths, so the seeding below is **not** spec-documented.
- `GET /idp/{idpId}` response: `idpOidcConfig` is nullable (`openapi.yaml:29301`, "Null for providers that are not OIDC" `:29356`) and when present lists `emailPath`/`namePath` among its **required** keys (`:29353-29354`) with `nullable: true` values (`:29333-29340`); `data` requires both `idp` and `idpOidcConfig` (`:29357-29359`).
- Observed against the live stack (not the pinned 1.26.0 source, whose `idpOidcConfig` columns are plain `text` with no default — `pangolin@1.26.0/server/db/sqlite/schema/schema.ts:1660-:1661`): storage seeds `emailPath`/`namePath` `"email"`/`"name"` when the create body omits them. The provider's settle guards are built around exactly this: omit the keys (null pointers), then let Read store whatever the server holds.

## Fields the API knows and Go does not

- `tags`: spec create `openapi.yaml:28995-28996`, update `:29112-29113`, GET response `:29264-29269`, list row `:29432-29434`; upstream column `tags: text("tags")` at `pangolin@1.26.0/server/db/sqlite/schema/schema.ts:1643`; no Go field, no tfsdk attribute.
- `sessionRevalidation`: **now in this repo's captured spec** — create body `openapi.yaml:28993-28994`, update body `:29092-29093`, GET response `:29255-29259` (required key `:29291`); upstream column `schema.ts:1638`, create body `createOidcIdp.ts:30`, update body `updateOidcIdp.ts:35`; `=== true` rewrites `scopes` via `scopesForSessionRevalidation` (`updateOidcIdp.ts:149`, `:161`) and `=== false` calls `clearIdpSessionGrants` (`:219-:220`). The old "zero hits in the captured spec" note is obsolete — the spec regeneration added it. No Go field, no attribute.
- The regenerated spec also exposes further unmodeled knobs on the IdP records: `apiIntegrationEnabled` (`:28981-28982`), `allowManualProvisioning` (`:28983-28984`), `directorySyncEnabled`/`directorySyncDeletions` (`:28985-28988`), `apiConfig` (`:28989-28992`), and on the update body `storeLoginClaims` (`:29094-29095`), `defaultCreateMissingRoles` (`:29100-29101`), the three `defaultSync*` keys (`:29102-29109`), `defaultMappingsLinked` (`:29110-29111`). None has a Go field or attribute.
- Upstream `idp` row also carries `type` (written `createOidcIdp.ts:128`) and `variant` lives on the `idpOidcConfig` row (`schema.ts:1651`, `.notNull().default("oidc")`) — the provider's `Variant` maps to the latter (`internal/client/idp.go:28`), which is correct for the nested read.
- No `enabled`/`userRegistration`/`deprecated` on IDP records: grep across `pangolin@1.26.0/server/routers/idp` for those words matches only a prose comment (`validateOidcCallback.ts:570`); the only record-level knobs upstream has are `autoProvision` (`schema.ts:1633`) and `sessionRevalidation` (`:1638`), alongside the mapping columns `defaultRoleMapping` (`:1631`) and `defaultOrgMapping` (`:1632`). Disabling an IdP therefore means deleting it.

## Endpoints: provider vs spec vs upstream

| spec path (`tests/env/config/openapi.yaml`) | methods | provider client |
|---|---|---|
| `/idp/oidc` `:28933` | `put:` `:28934` | `CreateIdP` `internal/client/idp.go:42`, `path := "/idp/oidc"` `:43`, PUT `:44` |
| `/idp/{idpId}/oidc` `:29040` | `post:` `:29041` | `UpdateIdP` `idp.go:66`, `"/idp/%d/oidc"` `:67`, POST `:68` |
| `/idp/{idpId}` `:29151` | `delete:` `:29152`, `get:` `:29189` | `DeleteOIDCIdP` `idp.go:78` (path `:79`, DELETE `:80`); `GetIdP` `idp.go:54` (path `:55`, GET `:56`) |
| `/idp` `:29374` | `get:` `:29375` "List all IDP in the system." | **not implemented** — `limit` default `'1000'` (`:29384`), `offset` `'0'` (`:29390`) |
| `/idp/{idpId}/org/{orgId}` `:29476` | `put:` `:29477`, `delete:` `:29544`, `post:` `:29586` | **not implemented** |
| `/idp/{idpId}/org` `:29653` | `get:` `:29654` | **not implemented** |

- Unlike the rule set, there is no list-and-scan fallback here: `GET /idp/{idpId}` is singular and used directly (`idp.go:55`), so paging limits do not affect `pangolin_idp` Read (contrast `pangolin_rule`, capped at the server's 1000-row page).
- Spec quirks, regenerated: DELETE `/idp/{idpId}` now declares only the `idpId` path parameter (`openapi.yaml:29158-29164`) — the old stray `orgId` parameter is gone — and still marks `idpId` `nullable: true` (`:29161`) / `required: false` (`:29162`); upstream coerces `idpId` to a number (`pangolin@1.26.0/server/routers/idp/deleteIdp.ts:16`) and the provider's `%d` matches. Same `idpId` quirk on `POST /idp/{idpId}/oidc` (`openapi.yaml:29047-29053`), so a malformed path can address the collection rather than error.
- The update body declares **no `required:` list at all** — `openapi.yaml:29057-29120` lists twenty-six optional properties with `additionalProperties: false` at `:29120` — so any field including `name`/`clientId`/`scopes` may be omitted, which is why Create needs the follow-up call for the two mappings and why `Update` patches only what it sends. The create body's required list is now only `name` (`:29004-29005`).
- The org-policy `delete:` is still mislabeled "Create an OIDC IdP for an organization." (`openapi.yaml:29545`) under `PUT/DELETE/POST /idp/{idpId}/org/{orgId}`.

## Acceptance tests

- Two tests: `TestAccIDPOidc_Basic` at `provider/resource_idp_test.go:17`, skipped unless `TF_ACC` (`:18-20`); two steps at `:34-49`. `TestAccIDPOidc_Disappears` (`:118`) runs create → out-of-band delete during the state checks (`testAccDeleteOutOfBandStateCheck` call `:140-142`) → `ExpectNonEmptyPlan` (`:143`) → recreate (`:145-149`), with `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_idp", testAccCheckIdpGone)` (`:153`).
- Create fixture `testAccIDPOidcConfig` (`:54-71`) sets only the seven required attributes (`name`/`client_id`/`client_secret` randomized via `testRandToken()` `:24-27`, `auth_url = "https://example.com/oauth2/auth"` `:65`, `token_url` `:66`, `identifier_path = "sub"` `:67`, `scopes = "openid"` `:68`).
- Update fixture `testAccIDPOidcConfigUpdated` (`:73-90`) changes `name` (updated name `:82`) and `scopes = "openid profile email"` `:87` in place — so `Update` (`provider/resource_idp.go:318-364`) is exercised, on the same instance, no recreate.
- Assertions: `name`/`client_id`/`client_secret` (`:37-39`) and `TestCheckResourceAttrSet`-style `id` NotNull (`:40`); step two asserts `name` (`:46`) and `scopes` (`:47`). Nothing asserts `auto_provision`, `variant`, `default_role_mapping`, `default_org_mapping`, `email_path`, `name_path`, or `redirect_url`; no `TestExpectError`, no import step.
- IDP helpers live in `resource_idp_test.go`: `testAccDeleteIdpOutOfBand` (`:95-102`, ctx-taking `issueDelete` shape), `testAccIDPOidcDisappearsChecks` (`:107-114`), `testAccCheckIdpGone` (`:159-173`, calls `GetIdP(context.Background(), own)` `:166` — the `TestCheckFunc` boundary carries no context).
- Never exercised: the create failure path, the second-call failure at `provider/resource_idp.go:231`, ImportState, the `variant = "google"/"azure"` branches, the settle guards' unknown paths (`email_path`/`name_path` are never set in any fixture), and any `tags`/`sessionRevalidation` interaction.
- Fixtures use shared constants `provider/test_utils_test.go:23` `testOrgID = "test-tf"`, `:24` `testToken`, `:25` `testEmail = "admin@example.com"`, `:26` `testPassword = "Passw0rd!"`, `:27` `testURL = "http://localhost:3003/v1" // Integration API port and prefix`; `testAccPreCheck` probes reachability via `c.ListSites(t.Context(), testOrgID)` (`provider/test_utils_test.go:41`), which needs the site stack seeded, so `make test-acc` (reset first) applies.

## Docs vs code (`docs/resources/idp.md`, 40 lines, regenerated 2026-12-24 by the description pass)

- Description matches at `:6`/`:11` == `provider/resource_idp.go:58`.
- **No `## Example Usage` section at all** — `:13-14` are blank — because `examples/resources/pangolin_idp/` does not exist (`glob examples/**` yields no idp directory). Add an example file to get a usage block; the acceptance fixtures above give valid values to copy (`identifier_path = "sub"`, `scopes = "openid"`).
- Required `:20-26` = `auth_url` `:20`, `client_id` `:21`, `client_secret` `:22` rendered `(String, Sensitive)`, `identifier_path` `:23`, `name` `:24`, `scopes` `:25`, `token_url` `:26` — agrees with the seven `Required: true` lines.
- Optional `:30-35` = `auto_provision` `:30`, `default_org_mapping` `:31`, `default_role_mapping` `:32`, `email_path` `:33`, `name_path` `:34`, `variant` `:35` — agrees with the six `Optional: true` lines; the regenerated docs now carry the new "When omitted, the value stored on the server is kept." text for the two paths.
- Read-Only `:37-40` = `id` `:39`, `redirect_url` `:40` — matches the two Computed-only attributes.
- Drift, four defaults never rendered: `provider/resource_idp.go:130` (`false`), `:136` (`"oidc"`), `:145` (`"'Member'"`), `:151` (`"'{{orgId}}'"`) — no docs line states a default value (the attribute lines `:30`, `:31`, `:32`, `:35` carry descriptions, and the `variant` line lists the enum, but none renders the default; the earlier "end at the bare type" note is obsolete — descriptions were added in a later docs pass). `tf-plugin-docs@v0.25.0` writes only Required/Optional/Sensitive/Deprecated markers (`internal/schemamd/write_attribute_description.go:27-:28`, `:32-:33`, `:47-:48`, `:54-:55`) — never `default:` — so the same gap applies to every attribute with a default in this provider.
- Same renderer drops validators and Computed flags: `LengthAtLeast(1)` (`:71`, `:78`, `:86`, `:93`, `:100`, `:107`, `:124`), `OneOf("oidc", "google", "azure")` (`:139`), and `Computed: true` (`:112`, `:117`, `:129`, `:135`, `:144`, `:150`) never render — the enum survives only as prose in the `variant` description (docs `:35`).
- Generated docs therefore hide that `variant` is validated, that `auto_provision` is always sent (`internal/client/idp.go:13` marshals the defaulted value), and that a plan deleting `default_role_mapping` changes nothing until the server default re-reads it.

## Cross-object linkage and version facts

- `pangolin_resource` `sso`: model field `provider/resource_resource.go:60` (`tfsdk:"sso"`), V1 schema entry `:575-585` "Allow Pangolin SSO auth." (`:578`), `AlsoRequires` on `users`/`roles` (`:666`, `:681`), gates "`sso` must be `true` to set `roles`" (`:1886`) and "…`users`" (`:1890`); docs line `docs/resources/resource.md:315` "- `sso` (Boolean) Allow Pangolin SSO auth." (all re-anchored 2026-12-24; the previous anchors predated the 2026-12-23 auth wave). **No construct stores an IdP id**, so `pangolin_idp` is currently un-referenced.
- The API does link IdPs: `skipToIdpId` appears in the `PUT /org/{orgId}/resource` body (`openapi.yaml:8539-8544`) — the regenerated spec finally documents it ("ID of an identity provider that users are sent to directly, skipping the login page."; the old copy/paste "Page number to retrieve" description is gone) — and in the access-control body of `/resource-policy/{resourcePolicyId}/access-control` (`:15782-15784`, "Default identity provider ID to skip to on login") next to `roleIds` (`:15780-15781`), required `sso, userIds, roleIds` (`:15785-15788`). The spec also wires IdPs into users — `idp_id` filters on `GET /org/{orgId}/users` (`openapi.yaml:18712`) and `GET /users` (`:19263`), `idpId` on user-by-username (`:19064`, endpoint `/org/{orgId}/user-by-username` `:19038`), and `idpId:` in the user record bodies (`:18455`) — but no `provider/resource_user.go` or `internal/client/user.go` exists (`glob **/*user*` → no matches), so none of it is reachable from Terraform.
- `default_role_mapping` is a JMES expression over the IdP's claims (docs `:31-:32`, schema `:146`/`:152`); it names a role by string, so it does not interact with `pangolin_role.id` — see `pangolin-role` for role ids.
- Compatibility: `README.md:25-28` table reads `>= v1.27.0` ↔ provider `>= 2.0.0` (`:27`); `AGENTS.md:51` now matches it — "Provider v2 supports Pangolin v1.27.0 and later." (re-read 2026-12-13; the old v1.18.0/v1.27.0 disagreement is resolved — see the `provider-defects` ledger's compat-floor row). The repo's spec has no version-conditional IDP note.
- Upstream note worth carrying into a data source: `GET /idp` is the one IDP endpoint whose Integration-API guards are commented out — the comment sits on the path entry at `pangolin@1.26.0/server/routers/integration.ts:1398` ("no guards on this because anyone can list idps for login purposes"), with the `verifyApiKeyHasAction(ActionsEnum.listIdps)` call itself commented at `:1401` and `idp.listIdps` registered at `:1402`. If a `pangolin_idp` data source is ever added to resolve IdPs by name, that list is reachable with no action-level check.