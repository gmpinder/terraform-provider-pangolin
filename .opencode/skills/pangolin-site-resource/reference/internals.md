# pangolin_site_resource resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- TypeName built at `provider/resource_site_resource.go:321-323`: `resp.TypeName = req.ProviderTypeName + "_site_resource"`; provider TypeName is `pangolin` (`provider/provider.go:33`).
- Factory `NewSiteResourceResource` at `provider/resource_site_resource.go:277-279`; struct `siteResourceResource` holds `client *client.Client` (`:281-283`); registered in `Resources()` at `provider/provider.go:89`.
- Template scaffolding residue: `var _ resource.Resource/ResourceWithImportState/ResourceWithUpgradeState = &siteResourceResource{}` at `provider/resource_site_resource.go:26-28` — redundant with the provider registration, still legal.
- `Configure` casts `req.ProviderData` to `*client.Client`; mismatch yields `Unexpected Resource Configure Type` / `Expected *client.Client, got: %T` (`provider/resource_site_resource.go:336`).

## Schema versioning

- `var schemaV0` spans `provider/resource_site_resource.go:29-152` (no `Version:` key → implicit version 0).
- `var schemaV1` spans `provider/resource_site_resource.go:153-275`; `Version: 1` at `:154`; attribute map `:156-274`.
- `Schema()` serves `resp.Schema = schemaV1` (`provider/resource_site_resource.go:325-327`).
- `schemaV0` is referenced exactly once: `PriorSchema: &schemaV0` at `provider/resource_site_resource.go:555`.
- Model structs: V0 model `siteResourceResourceModelV0` (`:285-301`, `SiteID types.Int64 tfsdk:"site_id"` at `:291`); current model `site_ids` field at `:309`.

## Attribute table (schemaV1, map `provider/resource_site_resource.go:156-274`)

| tfsdk | Go field | Type | req/computed | constraints | lines |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.Int64Attribute` (`:157`) | Computed | `UseStateForUnknown` (`:161`) | 157-163 |
| `nice_id` | `NiceID` | String (`:164`) | Computed | `UseStateForUnknown` (`:168`) | 164-170 |
| `org_id` | `OrgID` | String (`:171`) | Required | `RequiresReplace` (`:175`) | 171-177 |
| `name` | `Name` | String (`:178`) | Required | — | 178-181 |
| `mode` | `Mode` | String (`:182`) | Required | `OneOf("host","cidr")` (`:186`) | 182-188 |
| `site_ids` | `SiteIDs` | `ListAttribute` of `Int64Type` (`:189`) | Required | `listplanmodifier.RequiresReplace` (`:194`) | 189-196 |
| `destination` | `Destination` | String (`:197`) | Required | — | 197-200 |
| `enabled` | `Enabled` | Bool (`:201`) | Optional+Computed | `Default: StaticBool(true)` (`:204`) | 201-206 |
| `alias` | `Alias` | String (`:207`) | Optional | `RegexMatches` FQDN-wildcard (`:212-214`) | 207-216 |
| `user_ids` | `UserIDs` | `ListAttribute` of String (`:217`) | Optional+Computed | `UseStateForUnknown` (`:223`) | 217-225 |
| `role_ids` | `RoleIDs` | `ListAttribute` of Int64 (`:226`) | Optional+Computed | `UseStateForUnknown` (`:232`) | 226-234 |
| `client_ids` | `ClientIDs` | `ListAttribute` of Int64 (`:235`) | Optional+Computed | `UseStateForUnknown` (`:241`) | 235-243 |
| `tcp_port_range_string` | `TCPPortRangeString` | String (`:244`) | Optional+Computed | `Default: ""` (`:247`); regex `^(?:(?:[0-9-]+,?)+\|\*)$` (`:251-253`) | 244-255 |
| `udp_port_range_string` | `UDPPortRangeString` | String (`:256`) | Optional+Computed | `Default: ""` (`:259`); same regex (`:266`) | 256-267 |
| `disable_icmp` | `DisableIcmp` | Bool (`:268`) | Optional+Computed | `Default: StaticBool(false)` (`:271`) | 268-273 |

No `Between`, `LengthBetween`, or `AlsoRequires` validators exist in this file. Top-level description text is at the `schemaV1` header region; no nested/composite attributes — the access lists are flat (`internal/client/site_resource.go:9-25` has no ingress/egress structs either).

## V0 vs V1 difference

Only the site reference changed; every other attribute appears in both, same order:

- V0: `"site_id"` `Int64Attribute`, Required, `int64planmodifier.RequiresReplace` — `provider/resource_site_resource.go:64-70`.
- V1: `"site_ids"` `ListAttribute` of `Int64Type`, Required, `listplanmodifier.RequiresReplace` — `provider/resource_site_resource.go:189-196`.
- V0 `user_ids` element type is String (`:92`), matching V1 (`:218`) — unchanged across versions.

## UpgradeState / priorSchema

- `UpgradeState` at `provider/resource_site_resource.go:552-589`; map key `0:` at `:554` → `PriorSchema: &schemaV0` at `:555`. No `OldSchema`-style helpers; no other version keys.
- The upgrader reads `siteResourceResourceModelV0` (`:557-563`) and rebuilds V1 with `SiteIDs = types.ListValueMust(Int64Type, []attr.Value{priorStateData.SiteID})` at `:566-568`; all other fields copied verbatim (`:569-582`); result set at `:585`.

## Operations and client endpoints (`internal/client/site_resource.go`)

- Create: `CreateSiteResource` → `PUT /org/%s/site-resource` (`internal/client/site_resource.go:49`, path `:67`, method `:68`), called at `provider/resource_site_resource.go:384`. It projects the `SiteResource` argument onto a flat `SiteResourceCreate` (`internal/client/site_resource.go:34-46`, built at `:54-66`) that omits `enabled` and `siteResourceId`; the provider still sets `Enabled` on the full struct at `provider/resource_site_resource.go:356`, but the projection drops it before the wire.
- Read: `GetSiteResource` has no endpoint of its own — it calls `ListSiteResources` → `GET /org/%s/site-resources` (`internal/client/site_resource.go:77`, GET `:79`) and scans the result for a match at `:96-100`; called from the resource at `provider/resource_site_resource.go:416`.
- Roles: `GetSiteResourceRoles` → `GET /site-resource/%d/roles` (`internal/client/site_resource.go:121-122`), called at `provider/resource_site_resource.go:436`. Deduped via a `seen` map; returns Go `int` (`:121`).
- Users: `GetSiteResourceUsers` → `GET /site-resource/%d/users` (`internal/client/site_resource.go:146-147`), called at `provider/resource_site_resource.go:446`; no dedup; returns `[]string` of `userId`.
- Clients: `GetSiteResourceClients` → `GET /site-resource/%d/clients` (`internal/client/site_resource.go:167-168`), called at `provider/resource_site_resource.go:456`; no dedup.
- Update: `UpdateSiteResource` → `POST /site-resource/%d` (`internal/client/site_resource.go:104-106`), called at `provider/resource_site_resource.go:501`.
- Delete: `DeleteSiteResource` → `DELETE /site-resource/%d` (`internal/client/site_resource.go:115-117`), called at `provider/resource_site_resource.go:520`.

## Read behavior details

- Miss from the list-scan is now `&NotFoundError{Body: "failed to find site resource %d for org %s"}` at `internal/client/site_resource.go:101`; Read's `client.IsNotFound` branch (`provider/resource_site_resource.go:419`) warns "Site resource %d for org %s was deleted out-of-band, removing it from state" (`:429-:437`, message `:432`) and removes state (`:438`); other failures add `Error reading site resource` (`:441`).
- Sub-fetch errors are added without `return` and rely on else-branches: roles at `:439`, users at `:448`, clients at `:458` — all three titled `Failed to get roles for site resource` (copy-paste). State is still set at `:465` alongside the diagnostics.

## ID handling

- Create: `data.ID = types.Int64PointerValue(created.ID)` (`provider/resource_site_resource.go:390`); `data.NiceID` from `created.NiceID` at `:391`. API JSON keys on the client wire struct: `siteResourceId` (`internal/client/site_resource.go:10`), `niceId` (`:11`).
- Read: ID is not re-set from the response; the state ID drives the lookup at `provider/resource_site_resource.go:416`.
- Update: preserved via `data.ID = state.ID` (`:507`) and `data.NiceID = state.NiceID` (`:508`); the `UpdateSiteResource` response is discarded (`:501`).

## ImportState (`provider/resource_site_resource.go:527-550`)

- Split on `"/"` at `:529`; guard `len(idParts) != 2 || idParts[0] == "" || idParts[1] == ""` at `:531`.
- AddError `Unexpected Import Identifier` / `Expected import identifier with format: org_id/id. Got: %q` at `:532-535`.
- `strconv.ParseInt(idParts[1], 10, 64)` at `:539`; AddError `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` at `:541-544`.
- Sets `path.Root("org_id")` at `:548` and `path.Root("id")` at `:549`.

## Literal error strings (AddError titles)

- `provider/resource_site_resource.go:336` `Unexpected Resource Configure Type`.
- `:386` `Error creating site resource`. `:418` `Error reading site resource`.
- `:439`, `:448`, `:458` all `Failed to get roles for site resource` (roles / users / clients).
- `:503` `Error updating site resource`. `:522` `Error deleting site resource`.
- `:533` and `:542` `Unexpected Import Identifier` (messages at `:534`, `:543`).

## Other behaviors

- `Update` re-sends `res.SiteIDs` (`provider/resource_site_resource.go:492`) although `site_ids` is `RequiresReplace` — dead code for that field.
- `GetSiteResourceRoles` / `GetSiteResourceClients` return Go `int`, not `int64` (`internal/client/site_resource.go:121`, `:167`), while the schema declares `Int64Type` elements.
- 404 tolerance now present: `doRequest` returns `NotFoundError` on HTTP 404 (`internal/client/client.go:89-:91`), and `Delete` returns quietly on `client.IsNotFound` (`provider/resource_site_resource.go:545-:547`); other failures add `Error deleting site resource` (`:549`).

## Acceptance tests (`provider/resource_site_resource_test.go`)

- Single test `TestAccSiteResource_Basic` (`:11-40`), gated on `TF_ACC` (`:13-14`).
- Step 1 (`:20-29`): creates from config, checks `name` / `mode` / `destination` / `alias` plus `TestCheckResourceAttrSet` on `id` (`:23-27`).
- Step 2 (`:30-37`): re-config with name `updated-app`, `mode = "cidr"`, `destination = "10.0.0.0/24"` — exercises `Update`; asserts nothing on `alias`.
- Config helper `testAccSiteResourceConfig` (`:42-79`) declares a helper `pangolin_site` (`:49-52`), uses `site_ids = [pangolin_site.test.id]` (`:56`), and declares a second untested `pangolin_site_resource.test_1` (`:70-77`).
- Destroy is now covered: `TestAccSiteResource_Disappears` (`:109`) with out-of-band delete (`testAccDeleteOutOfBand` call `:126`) and `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site_resource", testAccCheckSiteResourceGone)` (`:138`). No Import or UpgradeState acceptance coverage.

## Docs vs code (`docs/resources/site_resource.md`)

- tfplugindocs-generated (marker at `:2`, schema block at `:30`).
- FIXED: the example now uses the V1 form `site_ids = [pangolin_site.example.id]` at `docs/resources/site_resource.md:18` (mirrored in `examples/resources/pangolin_site_resource/resource.tf:3`); the stale `site_id = 123` is gone.
- Schema section is correct for V1: `site_ids (List of Number)` at `docs/resources/site_resource.md:41`.
- Example omits `tcp_port_range_string`, `udp_port_range_string`, `disable_icmp` (`:15-30`).
- Generated docs drop every validator, default, and plan modifier (same tfplugindocs limitation as elsewhere in this provider).

## API drift (`tests/env/config/openapi.yaml`)

- Create `PUT /org/{orgId}/site-resource` body spans `:11545-11672` and ends `additionalProperties: false` at `:11672`; its properties carry no top-level `enabled` (only nested inside `aiProviders` at `:11655`), so sending `enabled` yields `API error (400): ... Unrecognized key: "enabled"`. The client's `SiteResourceCreate` projection (`internal/client/site_resource.go:34-46`) avoids it.
- Update `POST /site-resource/{siteResourceId}` (path `:11872`) DOES accept `enabled` at `openapi.yaml:12017`, so the asymmetry is create-only.
