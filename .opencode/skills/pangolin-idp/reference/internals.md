# pangolin_idp resource internals

Workspace-relative `path:line` unless labelled otherwise. Two external sources are pinned references: `terraform-plugin-docs@v0.25.0` (generated-docs renderer) and `pangolin@1.26.0` (upstream Integration API implementation, cited as `pangolin@1.26.0/...`, repo root `/var/home/jerry/.local/share/opencode/repos/github.com/fosrl/pangolin@1.26.0`).

## Registration and TypeName

- TypeName: `resp.TypeName = req.ProviderTypeName + "_idp"` at `provider/resource_idp.go:52`; provider TypeName `pangolin` at `provider/provider.go:33`.
- Factory `NewIDPResource` at `provider/resource_idp.go:25` (returns `&idpResource{}` `:26`); markers `var _ resource.Resource = &idpResource{}` (`:22`) and `var _ resource.ResourceWithImportState = &idpResource{}` (`:23`); client struct `idpResource` at `:29-:31`.
- Model `idpResourceModel` at `provider/resource_idp.go:33-:49`; 15 fields at `:34-:48`: `ID` (Int64), `Name`/`ClientID`/`ClientSecret`/`AuthURL`/`TokenURL`/`IdentifierPath`/`EmailPath`/`NamePath`/`Scopes` (String), `AutoProvision` (Bool), `DefaultRoleMapping`/`DefaultOrgMapping`/`Variant`/`RedirectUrl` (String).
- Registered `NewIDPResource,` in `Resources()` at `provider/provider.go:94` (`Resources()` signature `:86`). `DataSources()` (`provider/provider.go:98`) registers only `NewRoleDataSource,` (`:100`) and `NewSiteDataSource,` (`:101`) — no IDP data source, matching `docs/data-sources/` which contains only `role.md` and `site.md`.
- Schema description `"Manages a global OIDC Identity Provider."` at `provider/resource_idp.go:57`. Schema is a flat `map[string]schema.Attribute` (`:58`): no nested attributes, no `path.Expressions`, no `ConflictsWith`/`AlsoRequires` anywhere in the file. No `RequiresReplace` anywhere (no requires-replace plan-modifier import).

## Attribute schema (`provider/resource_idp.go`, schema block `:56-:159`)

| tfsdk | Go field | schema entry | req/opt/computed | description line | validators / modifiers |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` `:59` | `Computed: true` `:60` | `:61` "The ID of the IdP." | `int64planmodifier.UseStateForUnknown()` `:62-:64` |
| `name` | `Name` | String `:66` | `Required: true` `:67` | `:68` | `stringvalidator.LengthAtLeast(1)` `:69-:71` |
| `client_id` | `ClientID` | String `:73` | Required `:74` | `:75` | `LengthAtLeast(1)` `:76-:78` |
| `client_secret` | `ClientSecret` | String `:80` | Required `:81`, `Sensitive: true` `:82` | `:83` | `LengthAtLeast(1)` `:84-:86` |
| `auth_url` | `AuthURL` | String `:88` | Required `:89` | `:90` | `LengthAtLeast(1)` `:91-:93` |
| `token_url` | `TokenURL` | String `:95` | Required `:96` | `:97` | `LengthAtLeast(1)` `:98-:100` |
| `identifier_path` | `IdentifierPath` | String `:102` | Required `:103` | `:104` | `LengthAtLeast(1)` `:105-:107` |
| `email_path` | `EmailPath` | String `:109` | `Optional: true` `:110` | `:111` "The email path (nullable)." | **none** |
| `name_path` | `NamePath` | String `:113` | `Optional: true` `:114` | `:115` "The name path (nullable)." | **none** |
| `scopes` | `Scopes` | String `:117` | Required `:118` | `:119` | `LengthAtLeast(1)` `:120-:122` |
| `auto_provision` | `AutoProvision` | Bool `:124` | `Optional: true` `:125` + `Computed: true` `:126` | `:128` | `Default: booldefault.StaticBool(false)` `:127` |
| `variant` | `Variant` | String `:130` | Optional `:131` + Computed `:132` | `:134` "The IdP variant (oidc, google, azure)." | `Default: stringdefault.StaticString("oidc")` `:133`; `stringvalidator.OneOf("oidc", "google", "azure")` `:135-:137` |
| `default_role_mapping` | `DefaultRoleMapping` | String `:139` | Optional `:140` + Computed `:141` | `:143` (JMES link) | `Default: stringdefault.StaticString("'Member'")` `:142` |
| `default_org_mapping` | `DefaultOrgMapping` | String `:145` | Optional `:146` + Computed `:147` | `:149` (JMES link) | `Default: stringdefault.StaticString("'{{orgId}}'")` `:148` |
| `redirect_url` | `RedirectUrl` | String `:151` | `Computed: true` `:152` | `:153` "The redirect URL for this IDP." | `stringplanmodifier.UseStateForUnknown()` `:154-:156` |

Validator asymmetry: the seven required strings all carry `LengthAtLeast(1)` (`:69-:71`, `:76-:78`, `:84-:86`, `:91-:93`, `:98-:100`, `:105-:107`, `:120-:122`) while the two optional paths carry none (`:109-:116`). Casing drift in descriptions: "IdP" at `:61`/`:68`/`:134` vs "IDP" at `:153`.

`variant` drift check: the provider's `OneOf` at `:136` matches the spec enum exactly (`tests/env/config/openapi.yaml:7545-:7547` = `oidc/google/azure`, `default: oidc` `:7548`; update body `:7639-:7642`, no default) — unlike `pangolin_rule`, whose `OneOf` omits values the API accepts.

## Operation signatures

Metadata `provider/resource_idp.go:51`, Schema `:55`, Configure `:162`, Create `:174`, Read `:224`, Update `:255`, Delete `:293`, ImportState `:307` (all eight present).

## Literal error strings

| site | title | message |
|---|---|---|
| `provider/resource_idp.go:168` | `Unexpected Resource Configure Type` | `Expected *client.Client, got: %T` |
| `:201` | `Error creating IdP` | `err.Error()` |
| `:218` | `Error updating Idp` — lowercase p, and it is Create's second call | `err.Error()` |
| `:233` | `Error reading IdP` | `err.Error()` |
| `:285` | `Error updating IdP` — same event family as `:218`, different casing | `err.Error()` |
| `:302` | `Error deleting IdP` | `err.Error()` |
| `:310-:313` | `Invalid IdP ID` | `Error parsing IDP ID: %s` — casing mismatch within one pair |
| `internal/client/client.go:65` | — (thrown error) | `API error (%d): %s` for any non-2xx (`client.go:64` guards `status < 200 \|\| >= 300`) |
| `internal/client/client.go:74` | — | `API failure: %s` on envelope-level failure |

## Create flow (`:174-:222`)

- `:176` plan get, guard `:177-:179`.
- `:181-:197` first `client.IdpPost`: `Idp{ Name :183, AutoProvision :184 }` + `IdpOidcConfig{ ClientID :187 … Variant :195 }` — the two mappings are deliberately **absent**.
- `:199` `created, err := r.client.CreateIdP(idp)` → `PUT /idp/oidc` (`internal/client/idp.go:42-:43`); `:201` AddError then `:202` `return`.
- `:205` `data.ID = types.Int64PointerValue(created.ID)`, `:206` `data.RedirectUrl = types.StringPointerValue(created.RedirectUrl)`. No `IsUnknown()` backfill anywhere in the file (grep → zero hits, contrast `provider/resource_resource.go:451-:452`).
- `:208-:213` second `client.IdpPost` carrying **only** `DefaultRoleMapping` (`:210`) / `DefaultOrgMapping` (`:211`); `:215` `_, err = r.client.UpdateIdP(*created.ID, idp)` → `POST /idp/%d/oidc` (`internal/client/idp.go:66-:67`), response discarded.
- `:217-:219` AddError with **no `return`** — control falls through to `:221` `resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)`, so a failed mapping POST still records the resource.
- Reason for two phases: the create request schema has no mapping fields (`openapi.yaml:7513-:7548` lists `name…variant`; required `name, clientId, clientSecret, authUrl, tokenUrl, identifierPath, scopes` at `:7549-:7556`), while the update body accepts `defaultRoleMapping` (`openapi.yaml:7631-:7632`) and `defaultOrgMapping` (`:7633-:7634`). Upstream create seeds them server-side: `defaultOrgMapping: \`'{{orgId}}'\`` (`pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:130`), `defaultRoleMapping: \`'Member'\`` (`:131`) — the same literals as the provider's schema defaults at `provider/resource_idp.go:148` and `:142`.

## Read flow (`:224-:253`)

- `:232` `idp, err := r.client.GetIdP(data.ID.ValueInt64())` → `GET /idp/%d` (`internal/client/idp.go:54-:55`); a `client.IsNotFound` branch (`:234`) warns "IdP %d was deleted out-of-band, removing it from state" (`:243-:250`, message `:246`, structured id `idp_id`) and removes state (`:251`); other failures add `Error reading IdP` (`:254`).
- `:237-:250` reassign **14 of 15** fields: `ID`/`Name`/`AutoProvision` from `idp.Idp` (`:237`, `:238`, `:247`), `ClientID`…`Scopes`/`Variant` from `idp.IdpOidcConfig` (`:239-:246`, `:248`), and the mappings at `:249` `DefaultOrgMapping` then `:250` `DefaultRoleMapping` (declaration order swapped vs the model struct — harmless).
- **`RedirectUrl` is not reassigned** — the only model field Read leaves untouched (`internal/client/idp.go:13` marshals `redirectUrl` for the Create path). Upstream GET never returns it: `getIdp.ts` returns the raw join `data: idpRes` (`pangolin@1.26.0/server/routers/idp/getIdp.ts:94`) over `idp`/`idpOidcConfig`, and no `redirectUrl` column exists in either table; the value is generated on demand by `generateOidcRedirectUrl` (`pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:151`). Consequence: after `ImportState` (`:316` sets only `id`), `redirect_url` reads as unset.
- No conditional sub-fetches, no nil guard before `data.ID.ValueInt64()`.
- `:252` `resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)`.

## Update flow (`:255-:291`)

- `:263-:281` request struct carries all 13 mutable fields: `Idp{ Name :265, AutoProvision :266, DefaultRoleMapping :267, DefaultOrgMapping :268 }` + full `IdpOidcConfig{ ClientID :271 … Variant :279 }` — i.e. unlike `pangolin_resource`, Update sends the whole config, so nil is only possible for the two optional paths.
- `:283` `_, err := r.client.UpdateIdP(state.ID.ValueInt64(), idp)` — response discarded. Upstream returns only `{ idpId }` (`pangolin@1.26.0/server/routers/idp/updateOidcIdp.ts:223-:230`), so nothing is lost.
- `:285` AddError + `:286` `return`; `:289` `data.ID = state.ID`; `:290` `resp.State.Set`.
- Upstream guards on the same path: 404 `"IdP not found"` when the row is gone (`pangolin@1.26.0/server/routers/idp/updateOidcIdp.ts:137`) and a rejection when `existingIdp.type !== "oidc"` (`:140`), so `Update` on an out-of-band deletion fails with `API error (404): IdP not found`.
- Upstream skips body keys the client omitted: `Object.keys(...).filter(...!== undefined)` at `pangolin@1.26.0/server/routers/idp/updateOidcIdp.ts:185-:186` (the `idp` row) and `:205-:207` (the `idpOidcConfig` row). Combined with the nil-pointer `omitempty` on `emailPath`/`namePath` (`internal/client/idp.go:24-:25`), deleting one from config leaves the server value in place, which Read then restores at `provider/resource_idp.go:244`/`:245` — the plan diffs forever.

## Delete flow (`:293-:305`)

- `:321` `err := r.client.DeleteOIDCIdP(data.ID.ValueInt64())` → `DELETE /idp/%d` (`internal/client/idp.go:78-:79`, body discarded); `:327` AddError + `:328` `return`.
- 404 tolerance now present: upstream 404s with `"IdP not found"` (`pangolin@1.26.0/server/routers/idp/deleteIdp.ts:71`) arrive as `NotFoundError` (`internal/client/client.go:89-:91`), and `Delete` branches on `client.IsNotFound` (`:323`) returning quietly (`:325`), so the framework clears state (`terraform-plugin-framework@v1.19.0` `internal/fwserver/server_deleteresource.go:127-:129`); Read's branch (`:234`) removes state the same way, so an out-of-band deletion no longer survives.
- Scope asymmetry: writes are OIDC-specific (`PUT /idp/oidc` `internal/client/idp.go:42`, `POST /idp/%d/oidc` `:66`) and upstream update rejects rows whose stored `type` is not `oidc` (`updateOidcIdp.ts:140`), while `DELETE /idp/%d` is generic — so `pangolin_idp` can destroy IdPs it cannot manage. Upstream writes `type: "oidc"` only on its own create (`createOidcIdp.ts:128`).

## ImportState (`:307-:317`)

- `:308` `strconv.ParseInt(req.ID, 10, 64)` — bare integer, no `/` split (contrast role/site_resource which split, `provider/resource_role.go:170`, `provider/resource_site_resource.go:529`).
- `:310-:313` error; `:316` sets only `path.Root("id")`. Everything else comes from the follow-up Read — which cannot supply `redirect_url`.
- Grep-search caution: searching `idp` across `provider/*.go` matches `idParts` in `resource_role.go:170-:189` and `resource_site_resource.go:529-:548`; those are identity-parsing hits, not IDP linkage.

## Wire structs and the broken request type (`internal/client/idp.go`)

- `Idp` struct `:9-:16`, all `*`-fields with `omitempty`: `idpId` (`:10`), `name` (`:11`), `autoProvision` (`:12`), `redirectUrl` (`:13`), `defaultRoleMapping` (`:14`), `defaultOrgMapping` (`:15`).
- `IdpOidcConfig` `:18-:28`, all `*string` with `omitempty`: `clientId`, `clientSecret`, `authUrl`, `tokenUrl`, `identifierPath`, `emailPath`, `namePath`, `scopes`, `variant` (`:19-:27`).
- **`IdpPost` `:30-:33` is broken** — read byte-exact: `type IdpPost struct {` then two members written as bare identifiers `Idp` (`:31`) and `IdpOidcConfig` (`:32`), i.e. no field type and no `json:` annotation. It is the only definition (grep `IdpPost` → `internal/client/idp.go:30`, `:41`, `:65` and the three use sites `provider/resource_idp.go:181`, `:208`, `:263`). As written this is not valid Go and the designators those call sites use do not exist, so the package cannot typecheck: `go build -o terraform-provider-pangolin`, `make docs` and `make test-acc` all fail while it stays this way. (Build could not be run in-session — shell denied — the claim rests on the quoted source.)
- `IdpGet` `:35-:38` is the intact sibling showing the intended members: `Idp *Idp` with `` `json:"idp,omitempty"` `` (`:36`), `IdpOidcConfig *IdpOidcConfig` with `` `json:"idpOidcConfig,omitempty"` `` (`:37`).
- Fix direction is **not** a copy of `IdpGet`: the GET response really is nested (`getIdp.ts:94` returns the join built at `getIdp.ts:23-:27`, accessors `idpRes.idpOidcConfig!` at `getIdp.ts:86-:90`), but create/update bodies are flat `z.strictObject` (extra top-level keys rejected): `pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:19-:32`, `updateOidcIdp.ts:24` (`emailPath` optional `:31`); the provider spec agrees with `additionalProperties: false` at `openapi.yaml:7557` (create) and `:7643` (update). So the request type must flatten both structs into one anonymous flat struct, while `IdpGet` keeps the nesting.
- Response decodes: `CreateIdP` unmarshals into `Idp` (`:47-:48`) — matches the create response `{idpId, redirectUrl}` (`pangolin@1.26.0/server/routers/idp/createOidcIdp.ts:155-:156`; declared `:36-:41`; status `HttpCode.CREATED` `:161` = 201, tolerated by `client.go:64`); `GetIdP` decodes `IdpGet` (`:59-:60`); `UpdateIdP` decodes `Idp` (`:71-:72`) though the provider discards it at `provider/resource_idp.go:283`; `DeleteOIDCIdP` drops the body (`:79`).
- GET decrypts credentials on the wire: `idpRes.idpOidcConfig!.clientSecret = decrypt(...)` (`getIdp.ts:89-:90`), so `client_secret` in Terraform state is the live plaintext value (`Sensitive: true` at `provider/resource_idp.go:82` only masks display).
- `IdpGet` can decode `idpOidcConfig: null` because upstream left-joins it (`getIdp.ts:26`; join built at `:23-:27`, returned verbatim at `:94`); the provider dereferences `idp.IdpOidcConfig.*` unconditionally at `provider/resource_idp.go:239-:246` and `:248`, so a row with no `idpOidcConfig` (a non-OIDC IdP, `idp.type !== "oidc"`) nils the whole provider process rather than adding a diagnostic.

## Fields the API knows and Go does not

- `tags`: spec create `openapi.yaml:7540-:7541`, update `:7635-:7636`, list row `openapi.yaml:7811`; upstream column `tags: text("tags")` at `pangolin@1.26.0/server/db/sqlite/schema/schema.ts:1643`; no Go field, no tfsdk attribute.
- `sessionRevalidation`: upstream column `schema.ts:1638`, create body `createOidcIdp.ts:30`, update body `updateOidcIdp.ts:35`; `=== true` rewrites `scopes` via `scopesForSessionRevalidation` (`updateOidcIdp.ts:149`, `:161`) and `=== false` calls `clearIdpSessionGrants` (`:219-:220`, imported `:16`). Grep in `tests/env/config/openapi.yaml` → **zero hits**, so this repo's captured spec predates it; no Go field, no attribute, no example, no test.
- Upstream `idp` row also carries `type` (written `createOidcIdp.ts:128`) and `variant` lives on the `idpOidcConfig` row (`schema.ts:1651`, `.notNull().default("oidc")`) — the provider's `Variant` maps to the latter (`internal/client/idp.go:27`), which is correct for the nested read.
- No `enabled`/`userRegistration`/`deprecated` on IDP records: grep across `pangolin@1.26.0/server/routers/idp` for those words matches only a prose comment (`validateOidcCallback.ts:570`); the only record-level knobs upstream has are `autoProvision` (`schema.ts:1633`) and `sessionRevalidation` (`:1638`), alongside the mapping columns `defaultRoleMapping` (`:1631`) and `defaultOrgMapping` (`:1632`). Disabling an IdP therefore means deleting it.

## Endpoints: provider vs spec vs upstream

| spec path (`tests/env/config/openapi.yaml`) | methods | provider client |
|---|---|---|
| `/idp/oidc` `:7500` | `put:` `:7501` | `CreateIdP` `internal/client/idp.go:41`, `path := "/idp/oidc"` `:42`, PUT `:43` |
| `/idp/{idpId}/oidc` `:7591` | `post:` `:7592` | `UpdateIdP` `idp.go:65`, `"/idp/%d/oidc"` `:66`, POST `:67` |
| `/idp/{idpId}` `:7674` | `delete:` `:7675`, `get:` `:7720` | `DeleteOIDCIdP` `idp.go:77` (path `:78`, DELETE `:79`); `GetIdP` `idp.go:53` (path `:54`, GET `:55`) |
| `/idp` `:7760` | `get:` `:7761` "List all IDP in the system." | **not implemented** — `limit` default `'1000'` (`:7770`), `offset` `'0'` (`:7776`) |
| `/idp/{idpId}/org/{orgId}` `:7852` | `put:` `:7853`, `delete:` `:7908`, `post:` `:7953` | **not implemented** |
| `/idp/{idpId}/org` `:8008` | `get:` `:8009` | **not implemented** |

- Unlike the rule set, there is no list-and-scan fallback here: `GET /idp/{idpId}` is singular and used directly (`idp.go:54`), so paging limits do not affect `pangolin_idp` Read (contrast `pangolin_rule`, capped at the server's 1000-row page).
- Spec quirk on DELETE `/idp/{idpId}`: it declares a path parameter `orgId` (`openapi.yaml:7685`) that is not in the path template, and marks `idpId` `nullable: true` (`:7689`) / `required: false` (`:7690`); upstream treats `orgId` as optional (`pangolin@1.26.0/server/routers/idp/deleteIdp.ts:15`) and coerces `idpId` to a number (`:16`) — the provider's `%d` matches.
- Same spec quirk on `POST /idp/{idpId}/oidc`: `idpId` `required: false` (`openapi.yaml:7602`), so a malformed path can address the collection rather than error.
- The update body declares **no `required:` list at all** — `openapi.yaml:7609-:7643` lists fourteen optional properties with `additionalProperties: false` at `:7643` — so any field including `name`/`clientId`/`scopes` may be omitted, which is why Create needs the follow-up call for the two mappings and why `Update` patches only what it sends.
- `prompt.md` (the v1 API dump) mirrors the six path keys and their quirks: `/idp/oidc` `:4346`, `/idp/{idpId}/oidc` `:4412`, `/idp/{idpId}` `:4473` described "Delete IDP." `:4475`, `/idp` `:4521`, `/idp/{idpId}/org/{orgId}` `:4549` whose `delete:` is mislabeled "Create an OIDC IdP for an organization." (`:4588`), `/idp/{idpId}/org` `:4650`.

## Acceptance tests

- One test: `TestAccIDPOidc_Basic` at `provider/resource_idp_test.go:11`, skipped unless `TF_ACC` (`:12-:14`); two steps at `:20-:35`.
- Create fixture `testAccIDPOidcConfig` (`:40-:57`) sets only the seven required attributes: `name = "test-idp"` `:48`, `client_id = "test-client-id"` `:49`, `client_secret = "test-client-secret"` `:50`, `auth_url = "https://example.com/oauth2/auth"` `:51`, `token_url = "https://example.com/oauth2/token"` `:52`, `identifier_path = "sub"` `:53`, `scopes = "openid"` `:54`.
- Update fixture `testAccIDPOidcConfigUpdated` (`:59-:76`) changes `name = "test-idp-updated"` `:67` and `scopes = "openid profile email"` `:73` in place — so `Update` (`provider/resource_idp.go:255-:291`) is exercised, on the same instance, no recreate.
- Assertions: `name`/`client_id`/`client_secret` (`:23-:25`) and `TestCheckResourceAttrSet(..., "id")` `:26`; step two asserts `name` `:32` and `scopes` `:33`. Nothing asserts `auto_provision`, `variant`, `default_role_mapping`, `default_org_mapping`, `email_path`, `name_path`, or `redirect_url`; no `TestExpectError`, no import step; destroy is now asserted by `TestAccIDPOidc_Disappears` (`provider/resource_idp_test.go:105`) via `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_idp", testAccCheckIdpGone)` (`:134`).
- Never exercised: the create failure path, the second-call failure at `provider/resource_idp.go:218`, ImportState, the `variant = "google"/"azure"` branches, and any `tags`/`sessionRevalidation` interaction; `Delete` is now exercised by `TestAccIDPOidc_Disappears`' destroy (`CheckDestroy` `:134`).
- Fixtures use shared constants `provider/test_utils_test.go:12` `testOrgID = "test-tf"`, `:14` `testEmail = "admin@example.com"`, `:15` `testPassword = "Passw0rd!"`, `:16` `testURL = "http://localhost:3003/v1" // Integration API port and prefix`; `testAccPreCheck` probes reachability via `c.ListSites(testOrgID)` (`provider/test_utils_test.go:28`), which needs the site stack seeded, so `make test-acc` (reset first) applies.
- No IDP-specific helper in `test_utils_test.go`; both helpers live in `resource_idp_test.go`.

## Docs vs code (`docs/resources/idp.md`, 40 lines)

- Description matches at `:6`/`:11` == `provider/resource_idp.go:57`.
- **No `## Example Usage` section at all** — `:13-:15` are blank — because `examples/resources/pangolin_idp/` does not exist (`glob examples/**` yields `pangolin_site`, `pangolin_rule`, `pangolin_target`, `pangolin_site_resource`, `pangolin_role`, `pangolin_resource` plus the two data-source examples). Add an example file to get a usage block; the acceptance fixtures above give valid values to copy (`identifier_path = "sub"`, `scopes = "openid"`).
- Required `:18-:26` = `auth_url` `:20`, `client_id` `:21`, `client_secret` `:22` rendered `(String, Sensitive)`, `identifier_path` `:23`, `name` `:24`, `scopes` `:25`, `token_url` `:26` — agrees with the seven `Required: true` lines.
- Optional `:28-:35` = `auto_provision` `:30`, `default_org_mapping` `:31`, `default_role_mapping` `:32`, `email_path` `:33`, `name_path` `:34`, `variant` `:35` — agrees with the six `Optional: true` lines.
- Read-Only `:37-:40` = `id` `:39`, `redirect_url` `:40` — matches the two Computed-only attributes.
- Drift, four defaults never rendered: `provider/resource_idp.go:127` (`false`), `:133` (`"oidc"`), `:142` (`"'Member'"`), `:148` (`"'{{orgId}}'"`) appear nowhere in the docs, whose lines `:30`, `:31`, `:32`, `:35` end at the bare type. `tf-plugin-docs@v0.25.0` writes only Required/Optional/Sensitive/Deprecated markers (`internal/schemamd/write_attribute_description.go:27-:28`, `:32-:33`, `:47-:48`, `:54-:55`) — never `default:` — so the same gap applies to every attribute with a default in this provider.
- Same renderer drops validators and Computed flags: `LengthAtLeast(1)` (`:69`, `:76`, `:84`, `:91`, `:98`, `:105`, `:120`), `OneOf("oidc", "google", "azure")` (`:136`), and `Computed: true` (`:126`, `:132`, `:141`, `:147`) never render — the enum survives only as prose in the `variant` description (docs `:35`).
- Generated docs therefore hide that `variant` is validated, that `auto_provision` is always sent (`internal/client/idp.go:12` marshals the defaulted value), and that a plan deleting `default_role_mapping` changes nothing until the server default re-reads it.

## Cross-object linkage and version facts

- `pangolin_resource` `sso`: model field `provider/resource_resource.go:55` (`tfsdk:"sso"`), schema entry `:222` "Allow Pangolin SSO auth.", `AlsoRequires` on `users`/`roles` (`:313`, `:328`), gates "`sso` must be `true` to set `roles`" (`:567-:568`) and "…`users`" (`:571-:572`); docs line `docs/resources/resource.md:53` "- `sso` (Boolean) Allow Pangolin SSO auth." **No construct stores an IdP id**, so `pangolin_idp` is currently un-referenced.
- The API does link IdPs: `skipToIdpId` appears in resource PUT bodies (`openapi.yaml:2024`) and in the access-control body of `POST /resource-policy/{resourcePolicyId}/access-control` (`openapi.yaml:3694`) next to `sso` (`:3686-:3687`) and `roleIds` (`:3692-:3693`), required `sso, userIds, roleIds` (`:3698-:3700`) — and its description there is the copy/paste leftover "Page number to retrieve" (`:3696`), so the field's meaning is not documented in this spec. The spec also wires IdPs into users — `idp_id` filters on `GET /org/{orgId}/users` (`openapi.yaml:4528`) and `GET /users` (`:4820`), `idpId` on user-by-username (`:4728`, described `:4705-:4707`), and `idpId:` in the `PUT /org/{orgId}/user` body (`:5031`) — but no `provider/resource_user.go` or `internal/client/user.go` exists (`glob **/*user*` → no matches), so none of it is reachable from Terraform.
- `default_role_mapping` is a JMES expression over the IdP's claims (docs `:31-:32`, schema `:143`/`:149`); it names a role by string, so it does not interact with `pangolin_role.id` — see `pangolin-role` for role ids.
- Compatibility: `README.md:25-:28` table, `>= v1.18.0` ↔ provider `>= 2.0.0` (`:27`); `AGENTS.md:38` "Provider v2 supports Pangolin v1.18.0 and later." The repo's spec has no `1.18`-conditional IDP note, so nothing says IdPs are unavailable on 1.16.x — treat that as unverified rather than absent.
- Upstream note worth carrying into a fix: `GET /idp` is the one IDP endpoint whose Integration-API guards are commented out — the comment sits on the path entry at `pangolin@1.26.0/server/routers/integration.ts:1398` ("no guards on this because anyone can list idps for login purposes"), with the `verifyApiKeyHasAction(ActionsEnum.listIdps)` call itself commented at `:1401` and `idp.listIdps` registered at `:1402`. If a `pangolin_idp` data source is ever added to resolve IdPs by name, that list is reachable with no action-level check.
