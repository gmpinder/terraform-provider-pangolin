# pangolin_site data source internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- `resp.TypeName = req.ProviderTypeName + "_site"` (`provider/data_source_site.go:30`); provider TypeName `pangolin` (`provider/provider.go:33`).
- Factory `NewSiteDataSource` returns `&siteDataSource{}` (`provider/data_source_site.go:15-17`); struct holds only `client *client.Client` (`provider/data_source_site.go:19-21`).
- Registered in `DataSources()`: `NewRoleDataSource, NewSiteDataSource` (`provider/provider.go:105-:111`, re-anchored 2026-12-17); data configured via `resp.DataSourceData = c` (`provider/provider.go:82`).

## Schema (`provider/data_source_site.go:33-51`)

| tfsdk | Go field | Type | Notes |
|---|---|---|---|
| `id` | `ID` (`Int64`) (`provider/data_source_site.go:23`) | `schema.Int64Attribute` (`:37-40`) | `Computed: true`; desc "The ID of the site." |
| `org_id` | `OrgID` (String) (`:24`) | `schema.StringAttribute` (`:41-44`) | `Required: true`; desc "The ID of the organization." |
| `name` | `Name` (String) (`:25`) | `schema.StringAttribute` (`:45-48`) | `Required: true`; desc "The name of the site." |

No nested groups; nothing `Sensitive`; `MarkdownDescription: "Fetch a site by name."` (`provider/data_source_site.go:35`).

## Operations

- Only `Metadata` (`:29`), `Schema` (`:33`), `Configure` (`:53`), `Read` (`:65`) defined (`provider/data_source_site.go`). No `Search`/`List`/`Filter`/`Annotate` — plain read-only data source, not a filterable one.
- `Configure` type-checks `req.ProviderData.(*client.Client)` (`provider/data_source_site.go:57`).

## Client call and query mapping

- `Read` calls `d.client.ListSites(data.OrgID.ValueString())` (`provider/data_source_site.go:72`).
- `ListSites` issues `GET /org/{orgID}/sites` via `c.doRequest("GET", path, nil)` (`internal/client/site.go:51`) — no query parameters; `name` is NOT sent to the API.
- Client-side linear match: `if *s.Name == data.Name.ValueString()` (`provider/data_source_site.go:78-80`); first match wins.
- Response unmarshalled from wrapper `{ "sites": [...] }` into `[]Site` (`internal/client/site.go:55-59`); `Site` wire fields `siteId`, `orgId`, `name`, `niceId`, `newtId`, `pubKey`, `secret`, `address`, `subnet`, `type` (`internal/client/site.go:36-47`).
- `GetSite` (`GET /site/{id}`, `internal/client/site.go:62-72`) exists but is unused by this data source.

## ID / result handling

- On match only `data.ID = types.Int64PointerValue(s.ID)` is set, then `resp.State.Set` (`provider/data_source_site.go:80-82`); `org_id`/`name` echo the inputs. No `nice_id`, newt material, or address exposure.

## Literal error strings (AddError)

- `Unexpected Data Source Configure Type` / `Expected *client.Client, got: %T` (`provider/data_source_site.go:59`).
- `Error listing sites` with `err.Error()` detail (`provider/data_source_site.go:74`).
- `Site not found` / `Could not find site with name %q in organization %q` (`provider/data_source_site.go:86`).

## Data source vs resource form

- Same TypeName, different object: the resource form (long-form description since 2026-12-24: "Manages a Pangolin site: ...") with `Create`/`Read`/`Update`/`Delete`/`ImportState` (`provider/resource_site.go:156`, `217`, `244`, `271`, `286`) and 10 attributes (`provider/resource_site.go:34-45`) vs 3 here.
- `data "pangolin_site"` yields only the numeric `id` looked up by exact name — no sensitive material.
- Resource `Read` uses `GetSite` by ID (`provider/resource_site.go:225`); the data source name-scans with `ListSites` instead.

## Docs (`docs/data-sources/site.md`)

- tfplugindocs-generated (`:2`, `:26`); title `pangolin_site (Data Source)` (`:9`), description matches code (`:11`).
- Required `name`/`org_id` (String) at `:31-32`, Read-Only `id` (Number) at `:36` — consistent with schema.
- Example reads `data.pangolin_site.main.id` (`docs/data-sources/site.md:16-23`).
- Omission (not contradiction): docs don't mention the client-side name scan over `GET /org/{org}/sites` (`provider/data_source_site.go:72-79` / `internal/client/site.go:51`).
