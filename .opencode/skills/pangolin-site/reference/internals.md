# pangolin_site resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- TypeName built at `provider/resource_site.go:48-50`: `resp.TypeName = req.ProviderTypeName + "_site"`; provider TypeName is `pangolin` (`provider/provider.go:33`).
- Factory `NewSiteResource` at `provider/resource_site.go:27-29`; struct `siteResource` holds `client *client.Client` (`provider/resource_site.go:31-33`); registered in `Resources()` at `provider/provider.go:88`.
- `Configure` casts `req.ProviderData` to `*client.Client`; mismatched type yields `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` (`provider/resource_site.go:143-155`).

## Attribute table (schema `provider/resource_site.go:52-141`)

| tfsdk | Go field | Type | Notes |
|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` (`:56`) | Computed only; `UseStateForUnknown` (`:59-61`) |
| `org_id` | `OrgID` | String (`:65`) | Required; `RequiresReplace` (`:68-70`) |
| `name` | `Name` | String (`:72`) | Required; `LengthBetween(1,255)` (`:75-77`) |
| `nice_id` | `NiceId` | String (`:79`) | Optional+Computed; `Regex: "^[a-z0-9-]$"` (`:84`) — single-char class, missing `+`, likely a provider bug; `UseStateForUnknown` (`:86-88`) |
| `type` | `Type` | String (`:90`) | Optional+Computed; `Default: StaticString("newt")` (`:93`); `OneOf(newt,wireguard,local)` (`:94-96`); `RequiresReplace` (`:97-99`); no `MarkdownDescription` (`:90`) |
| `newt_id` | `NewtID` | String (`:103`) | read-only Computed |
| `pub_key` | `PubKey` | String (`:110`) | read-only Computed |
| `newt_secret` | `NewtSecret` | String (`:117`) | read-only Computed; `Sensitive: true` (`:119`) |
| `address` | `Address` | String (`:125`) | read-only Computed |
| `subnet` | `Subnet` | String (`:132`) | read-only Computed |

No nested inputs; top-level description `Manages a site.` (`provider/resource_site.go:54`).

## Operations

Methods on the struct: `Metadata`, `Schema`, `Configure`, `Create` (`:157`), `Read` (`:218`), `Update` (`:267`), `Delete` (`:294`), `ImportState` (`:314`) (`provider/resource_site.go`). No List/Filter or Search-style ops, no versioned schema, no deprecation.

Client methods (`internal/client/site.go`, all through `c.doRequest`; base URL/token from provider config):

- `GetSiteDefaults(orgID)` → `GET /org/{org}/pick-site-defaults` (`internal/client/site.go:22-24`); returns `SiteDefaults` with JSON keys `exitNodeId`, `address`, `publicKey`, `name`, `listenPort`, `endpoint`, `subnet`, `clientAddress`, `newtId`, `newtSecret` (`internal/client/site.go:9-20`).
- `CreateSite(orgID, site)` → `PUT /org/{org}/site` (`internal/client/site.go:84-86`).
- `GetSite(orgID, siteID)` → `GET /site/{id}` (`internal/client/site.go:61-63`).
- `UpdateSite(siteID, site)` → `POST /site/{id}` (`internal/client/site.go:73-75`).
- `DeleteSite(siteID)` → `DELETE /site/{id}` (`internal/client/site.go:95-97`).
- `ListSites(orgID)` → `GET /org/{org}/sites`, unwraps `{"sites":[...]}` (`internal/client/site.go:48-59`) — used by the data source, not this resource.
- Wire field names on `Site` (`internal/client/site.go:35-46`): `siteId`, `orgId`, `name`, `niceId`, `newtId`, `pubKey`, `secret`, `address`, `subnet`, `type`.

## ID handling

- No `resp.NewID`/SetIdentifier: `id` is a plain Int64 attribute set from the API `siteId` at `provider/resource_site.go:191`; re-read at `:255`; preserved in Update via `data.ID = state.ID` (`:290`).
- Import parses `strconv.ParseInt(idParts[1], 10, 64)` (`provider/resource_site.go:326`).

## Literal error strings (AddError titles)

- Configure: `Unexpected Resource Configure Type` (`provider/resource_site.go:150`).
- Create: `Error retrieving site defaults` (`:174`), `Error creating site` (`:187`), `Error updating \`nice_id\`` (`:207` — added without `return`, flow continues).
- Read: `Error reading site` (`:250`) — the earlier `Error reading role` copy-paste artifact is fixed.
- Update: `Error updating site` (`:286`). Delete: `Error deleting site` (`:309`).
- ImportState: `Unexpected Import Identifier` twice; messages `Expected import identifier with format: org_id/role_id. Got: %q` (`:319`) and `Expected role_id to be an integer. Got: %q` (`:328`) — semantics is numeric site id despite "role" wording; comment at `:315` also says `org_id/role_id`.

## ImportState behavior

Split on `/`, exactly 2 non-empty parts required (`provider/resource_site.go:316-323`); sets `org_id = parts[0]` and `id = parsed int` (`:335-336`).

## Output sources

- Create (`:191-196`): `id`, `address`, `subnet` from the `CreateSite` response; `newt_id`, `newt_secret` (from `site.Secret`), `pub_key` copied from the defaults fetched when `type == "newt"` (`:170-183`).
- Read (`:254-262`): all fields including `org_id` and `type` re-read from `GET /site/{id}`.
- Create with explicit `nice_id`: follow-up `UpdateSite(*created.ID, ...)` gated on `!data.NiceId.IsUnknown()` (`provider/resource_site.go:198-213`).

## Other behaviors

- `Update` sends only `name` (+ `nice_id` if non-null) (`provider/resource_site.go:276-282`) and discards the update response (`:284`).
- `Delete` returns quietly on not-found (`client.IsNotFound` at `:304-:306`); other failures add `Error deleting site` (`:309`). Read's `client.IsNotFound` branch (`:228`) warns "Site %d under org %s was deleted out-of-band, removing it from state" (`:238-:246`) and removes state (`:247`).
- `pangolin_site` now has its first test file, `provider/resource_site_test.go`: `TestAccSite_Disappears` (`:38`) with an out-of-band delete during Check (`testAccDeleteOutOfBand` call `:55`) and `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site", testAccCheckSiteGone)` (`:69`); helpers `testAccDeleteSiteOutOfBand` (`:15`), `testAccCheckSiteGone` (`:89`).

## Docs vs code (`docs/resources/site.md`)

- tfplugindocs-generated (`:2`, `:22`); example uses `org_id` + `name` only (`:16-19`) — matches required set.
- Agrees on required `name`/`org_id` (`:27-28`), optional `nice_id` (`:32`), read-only list incl. Sensitive `newt_secret` (`:40`).
- Omits (tfplugindocs limitation): `type` default `"newt"`, `OneOf`, `RequiresReplace`, length and regex constraints; `type` listed with no description (`:33`).
