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
| `nice_id` | `NiceId` | String (`:79`) | Optional+Computed; `Regex: "^[a-z0-9-]+$"` (`:84`) — fixed 2026-12-12, was the single-char `"^[a-z0-9-]$"`; constraint also carried in `MarkdownDescription` (`:82`); `UseStateForUnknown` (`:86-88`) |
| `type` | `Type` | String (`:90`) | Optional+Computed; `Default: StaticString("newt")` (`:93`); `OneOf(newt,wireguard,local)` (`:94-96`); `RequiresReplace` (`:97-99`); no `MarkdownDescription` (`:90`) |
| `newt_id` | `NewtID` | String (`:103`) | read-only Computed |
| `pub_key` | `PubKey` | String (`:110`) | read-only Computed |
| `newt_secret` | `NewtSecret` | String (`:117`) | read-only Computed; `Sensitive: true` (`:119`) |
| `address` | `Address` | String (`:125`) | read-only Computed |
| `subnet` | `Subnet` | String (`:132`) | read-only Computed |

No nested inputs; top-level description at `provider/resource_site.go:54` — the long-form intro ("Manages a Pangolin site: a network segment reached through the Pangolin site connector ...", rewritten 2026-12-24; format: `provider-schema-descriptions` skill).

## Operations

Methods on the struct: `Metadata`, `Schema`, `Configure`, `Create` (`:157`), `Read` (`:229`), `Update` (`:278`), `Delete` (`:305`), `ImportState` (`:325`) (`provider/resource_site.go`). No List/Filter or Search-style ops, no versioned schema, no deprecation.

Client methods (`internal/client/site.go`, all through `c.doRequest`; base URL/token from provider config):

- `GetSiteDefaults(orgID)` → `GET /org/{org}/pick-site-defaults` (`internal/client/site.go:23-25`); returns `SiteDefaults` with JSON keys `exitNodeId`, `address`, `publicKey`, `name`, `listenPort`, `endpoint`, `subnet`, `clientAddress`, `newtId`, `newtSecret` (`internal/client/site.go:10-21`).
- `CreateSite(orgID, site)` → `PUT /org/{org}/site` (`internal/client/site.go:85-87`).
- `GetSite(orgID, siteID)` → `GET /site/{id}` (`internal/client/site.go:62-64`).
- `UpdateSite(siteID, site)` → `POST /site/{id}` (`internal/client/site.go:74-76`).
- `DeleteSite(siteID)` → `DELETE /site/{id}` (`internal/client/site.go:96-98`).
- `ListSites(orgID)` → `GET /org/{org}/sites`, unwraps `{"sites":[...]}` (`internal/client/site.go:49-60`) — used by the data source, not this resource.
- Wire field names on `Site` (`internal/client/site.go:36-47`): `siteId`, `orgId`, `name`, `niceId`, `newtId`, `pubKey`, `secret`, `address`, `subnet`, `type`.

## ID handling

- No `resp.NewID`/SetIdentifier: `id` is a plain Int64 attribute set from the API `siteId` at `provider/resource_site.go:202`; re-read at `:266`; preserved in Update via `data.ID = state.ID` (`:301`).
- Import parses `strconv.ParseInt(idParts[1], 10, 64)` (`provider/resource_site.go:337`).

## Literal error strings (AddError titles)

- Configure: `Unexpected Resource Configure Type` (`provider/resource_site.go:150`).
- Create: `Error retrieving site defaults` (`:174`), `Error creating site` (`:198`), `Error updating \`nice_id\`` (`:218` — added without `return`, flow continues).
- Read: `Error reading site` (`:261`) — the earlier `Error reading role` copy-paste artifact is fixed.
- Update: `Error updating site` (`:297`). Delete: `Error deleting site` (`:320`).
- ImportState: `Unexpected Import Identifier` twice; messages `Expected import identifier with format: org_id/role_id. Got: %q` (`:332`) and `Expected role_id to be an integer. Got: %q` (`:341`) — semantics is numeric site id despite "role" wording; comment at `:326` also says `org_id/role_id`.

## ImportState behavior

Split on `/`, exactly 2 non-empty parts required (`provider/resource_site.go:327-335`); sets `org_id = parts[0]` and `id = parsed int` (`:346-347`).

## Output sources

- Create (`:202-207`): `id`, `address`, `subnet` from the `CreateSite` response; `newt_id`, `newt_secret` (from `site.Secret`), `pub_key` copied from the defaults fetched when `type == "newt"` (`:170-194`).
- Read (`:265-273`): all fields including `org_id` and `type` re-read from `GET /site/{id}`.
- Create with explicit `nice_id`: follow-up `UpdateSite(*created.ID, ...)` gated on `!data.NiceId.IsUnknown()` (`provider/resource_site.go:209-224`).

## Other behaviors

- `Update` sends only `name` (+ `nice_id` if non-null) (`provider/resource_site.go:287-293`) and discards the update response (`:295`).
- `Delete` returns quietly on not-found (`client.IsNotFound` at `:315-:318`); other failures add `Error deleting site` (`:320`). Read's `client.IsNotFound` branch (`:239`) warns "Site %d under org %s was deleted out-of-band, removing it from state" (`:249-:257`) and removes state (`:258`).
- Test file `provider/resource_site_test.go` carries three acceptance tests (re-anchored 2026-12-12): `TestAccSite_Disappears` (`:48`) with an out-of-band delete during Check (`testAccDeleteOutOfBandStateCheck` call `:69`) and `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site", testAccCheckSiteGone)` (`:83`); `TestAccSite_Basic` (`:127`) round-trips a multi-char `nice_id` through create → Read → update with the numeric `id` pinned across steps via `statecheck.CompareValue(compare.ValuesSame())` (`:143`); `TestAccSite_InvalidNiceId` (`:191`) asserts plan-time rejection — four `ExpectError` steps, one composite out-of-class value plus one per single class boundary (uppercase, underscore, space); shared fixture `testAccSiteConfigNiceID` (`:235`). Helpers: `testAccDeleteSiteOutOfBand` (`:21`), `testAccCheckSiteGone` (`:103`).

## Docs vs code (`docs/resources/site.md`)

- tfplugindocs-generated (`:2`, `:22`); example uses `org_id` + `name` only (`:16-19`) — matches required set.
- Agrees on required `name`/`org_id` (`:27-28`), optional `nice_id` (`:32`), read-only list incl. Sensitive `newt_secret` (`:40`).
- Omits (tfplugindocs limitation): `type` default `"newt"`, `OneOf`, `RequiresReplace`, `name` length constraint; `type` listed with no description (`:33`). The `nice_id` character class is no longer omitted — it lives in the attribute description (`provider/resource_site.go:82`) and renders at `docs/resources/site.md:32` (regenerated 2026-12-12).
