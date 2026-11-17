---
name: pangolin-site-data-source
description: Terraform `data "pangolin_site"` — `data_source_site.go` name-to-id lookup, `Site not found`.
metadata:
  provider-object: pangolin_site (data source form)
---

# pangolin_site data source

`data "pangolin_site"` fetches a site by name to resolve its numeric id. Implemented in `provider/data_source_site.go`, registered as `NewSiteDataSource` in the provider's `DataSources()`.

## Attributes

- Required inputs: `org_id` (String), `name` (String).
- Output: `id` (Number) — the matched site's numeric id. Nothing else is populated.
- No nested inputs, no sensitive attributes. Top-level description: `Fetch a site by name.`

## Behavior

- Read-only data source: only `Read` is implemented (no Search/List ops), so it is re-read each plan rather than filtered.
- Read calls `ListSites` → `GET /org/{org}/sites`; `name` is **not** sent to the API. The match is a client-side exact string comparison against each site's `Name`; first match wins.
- On no match: error titled `Site not found` (`Could not find site with name %q in organization %q`).
- API failure: `Error listing sites`.
- Configure type mismatch: `Unexpected Data Source Configure Type` / `Expected *client.Client, got: %T`.

## When to use which form

- Use `data "pangolin_site"` to feed an existing site's id into another object (e.g. referencing a site managed elsewhere); you get only `id`.
- Use `resource "pangolin_site"` (skill `pangolin-site`) to create/monitor a site — it exposes `newt_id`, `pub_key`, `address`, `subnet`, sensitive `newt_secret`, etc.
- `GetSite` (`GET /site/{id}`) exists in the client but is **not** used by this data source — only `ListSites`.

## References

- `reference/internals.md` — schema, client calls, literal error strings, doc comparison, all with `path:line` citations.
