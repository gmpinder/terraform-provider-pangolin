# pangolin_site resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- TypeName built at `provider/resource_site.go:47-49`: `resp.TypeName = req.ProviderTypeName + "_site"`; provider TypeName is `pangolin` (`provider/provider.go:33`).
- Factory `NewSiteResource` at `provider/resource_site.go:26-28`; struct `siteResource` holds `client *client.Client` (`provider/resource_site.go:30-32`); registered in `Resources()` at `provider/provider.go:88`.
- `Configure` casts `req.ProviderData` to `*client.Client`; mismatched type yields `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` (`provider/resource_site.go:142-154`).

## Attribute table (schema `provider/resource_site.go:51-140`)

| tfsdk | Go field | Type | Notes |
|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` (`:55`) | Computed only; `UseStateForUnknown` (`:58-60`) |
| `org_id` | `OrgID` | String (`:64`) | Required; `RequiresReplace` (`:67-69`) |
| `name` | `Name` | String (`:71`) | Required; `LengthBetween(1,255)` (`:74-76`) |
| `nice_id` | `NiceId` | String (`:78`) | Optional+Computed; `Regex: "^[a-z0-9-]$"` (`:83`) — single-char class, missing `+`, likely a provider bug; `UseStateForUnknown` (`:85-87`) |
| `type` | `Type` | String (`:89`) | Optional+Computed; `Default: StaticString("newt")` (`:92`); `OneOf(newt,wireguard,local)` (`:93-95`); `RequiresReplace` (`:96-98`); no `MarkdownDescription` (`:89`) |
| `newt_id` | `NewtID` | String (`:102`) | read-only Computed |
| `pub_key` | `PubKey` | String (`:109`) | read-only Computed |
| `newt_secret` | `NewtSecret` | String (`:116`) | read-only Computed; `Sensitive: true` (`:118`) |
| `address` | `Address` | String (`:124`) | read-only Computed |
| `subnet` | `Subnet` | String (`:131`) | read-only Computed |

No nested inputs; top-level description `Manages a site.` (`provider/resource_site.go:53`).

## Operations

Methods on the struct: `Metadata`, `Schema`, `Configure`, `Create` (`:156`), `Read` (`:217`), `Update` (`:244`), `Delete` (`:271`), `ImportState` (`:286`) (`provider/resource_site.go`). No List/Filter or Search-style ops, no versioned schema, no deprecation.

Client methods (`internal/client/site.go`, all through `c.doRequest`; base URL/token from provider config):

- `GetSiteDefaults(orgID)` → `GET /org/{org}/pick-site-defaults` (`internal/client/site.go:22-24`); returns `SiteDefaults` with JSON keys `exitNodeId`, `address`, `publicKey`, `name`, `listenPort`, `endpoint`, `subnet`, `clientAddress`, `newtId`, `newtSecret` (`internal/client/site.go:9-20`).
- `CreateSite(orgID, site)` → `PUT /org/{org}/site` (`internal/client/site.go:84-86`).
- `GetSite(orgID, siteID)` → `GET /site/{id}` (`internal/client/site.go:61-63`).
- `UpdateSite(siteID, site)` → `POST /site/{id}` (`internal/client/site.go:73-75`).
- `DeleteSite(siteID)` → `DELETE /site/{id}` (`internal/client/site.go:95-97`).
- `ListSites(orgID)` → `GET /org/{org}/sites`, unwraps `{"sites":[...]}` (`internal/client/site.go:48-59`) — used by the data source, not this resource.
- Wire field names on `Site` (`internal/client/site.go:35-46`): `siteId`, `orgId`, `name`, `niceId`, `newtId`, `pubKey`, `secret`, `address`, `subnet`, `type`.

## ID handling

- No `resp.NewID`/SetIdentifier: `id` is a plain Int64 attribute set from the API `siteId` at `provider/resource_site.go:190`; re-read at `:232`; preserved in Update via `data.ID = state.ID` (`:267`).
- Import parses `strconv.ParseInt(idParts[1], 10, 64)` (`provider/resource_site.go:298`).

## Literal error strings (AddError titles)

- Configure: `Unexpected Resource Configure Type` (`provider/resource_site.go:149`).
- Create: `Error retrieving site defaults` (`:173`), `Error creating site` (`:186`), `Error updating \`nice_id\`` (`:206` — added without `return`, flow continues).
- Read: `Error reading role` (`:227`) — says "role", copy-paste bug.
- Update: `Error updating site` (`:263`). Delete: `Error deleting site` (`:281`).
- ImportState: `Unexpected Import Identifier` twice; messages `Expected import identifier with format: org_id/role_id. Got: %q` (`:293`) and `Expected role_id to be an integer. Got: %q` (`:302`) — semantics is numeric site id despite "role" wording; comment at `:287` also says `org_id/role_id`.

## ImportState behavior

Split on `/`, exactly 2 non-empty parts required (`provider/resource_site.go:288-295`); sets `org_id = parts[0]` and `id = parsed int` (`:307-308`).

## Output sources

- Create (`:190-195`): `id`, `address`, `subnet` from the `CreateSite` response; `newt_id`, `newt_secret` (from `site.Secret`), `pub_key` copied from the defaults fetched when `type == "newt"` (`:169-182`).
- Read (`:231-239`): all fields including `org_id` and `type` re-read from `GET /site/{id}`.
- Create with explicit `nice_id`: follow-up `UpdateSite(*created.ID, ...)` gated on `!data.NiceId.IsUnknown()` (`provider/resource_site.go:197-212`).

## Other behaviors

- `Update` sends only `name` (+ `nice_id` if non-null) (`provider/resource_site.go:253-259`) and discards the update response (`:261`).
- `Delete` returns quietly on not-found (`client.IsNotFound` at `:304-:306`); other failures add `Error deleting site` (`:309`). Read's `client.IsNotFound` branch (`:228`) warns "Site %d under org %s was deleted out-of-band, removing it from state" (`:238-:246`) and removes state (`:247`).
- `pangolin_site` now has its first test file, `provider/resource_site_test.go`: `TestAccSite_Disappears` (`:38`) with an out-of-band delete during Check (`testAccDeleteOutOfBand` call `:55`) and `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site", testAccCheckSiteGone)` (`:69`); helpers `testAccDeleteSiteOutOfBand` (`:15`), `testAccCheckSiteGone` (`:89`).

## Docs vs code (`docs/resources/site.md`)

- tfplugindocs-generated (`:2`, `:22`); example uses `org_id` + `name` only (`:16-19`) — matches required set.
- Agrees on required `name`/`org_id` (`:27-28`), optional `nice_id` (`:32`), read-only list incl. Sensitive `newt_secret` (`:40`).
- Omits (tfplugindocs limitation): `type` default `"newt"`, `OneOf`, `RequiresReplace`, length and regex constraints; `type` listed with no description (`:33`).
