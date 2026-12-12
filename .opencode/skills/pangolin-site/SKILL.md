---
name: pangolin-site
description: Terraform `resource "pangolin_site"` — `resource_site.go`, `nice_id` validation (`^[a-z0-9-]+$`), `Error reading site`.
metadata:
  provider-object: pangolin_site (resource form)
---

# pangolin_site resource

Manages a Pangolin site. Implemented in `provider/resource_site.go`, registered as `NewSiteResource` in the provider's `Resources()`.

## Attributes

- Required: `org_id` (String, changing it forces replace), `name` (String, length 1–255).
- Optional: `nice_id` (String; plan-time validated `^[a-z0-9-]+$` — one or more lowercase letters, digits, hyphens; the constraint lives in the attribute description because generated docs never render validators), `type` (String, default `"newt"`, one of `newt` / `wireguard` / `local`, changing it forces replace).
- Read-only outputs: `id` (Int64 — the API `siteId`, numeric), `newt_id`, `pub_key`, `address`, `subnet`, `newt_secret` (Sensitive).

## Operations and endpoints

- Create: `GET /org/{org}/pick-site-defaults` then `PUT /org/{org}/site`; for `type = "newt"` the newt credentials come from the defaults call. If `nice_id` is set on create, an extra `POST /site/{id}` update fires afterwards.
- Read: `GET /site/{id}`.
- Update: `POST /site/{id}`, sending only `name` (and `nice_id` when set); the response is discarded.
- Delete: `DELETE /site/{id}`; a not-found now returns quietly (`provider/resource_site.go:315-:318`), other failures error. Read likewise removes state on a 404 with a `tflog.Warn` (`:239-:259`).
- Import identifier: `org_id/<numeric site id>`. The provider's error text misleadingly says `org_id/role_id`.

## Pitfalls

- `Read` failures are reported under the title `Error reading site` (`provider/resource_site.go:261`) — the earlier `Error reading role` copy-paste artifact is fixed.
- Import error messages mention `role_id` where a numeric site id is actually required.
- A failed post-create `nice_id` update adds a diagnostic but does not abort the create.
- `type` has no documentation text in the schema and its default/`OneOf`/`RequiresReplace` constraints never appear in generated docs.

## References

- `reference/internals.md` — full attribute table, client methods, literal error strings, doc/code discrepancies, all with `path:line` citations.

## See also

- `pangolin-site-data-source` — `data "pangolin_site"`, resolves an existing site's numeric id by name.
- `pangolin-site-resource` — the distinct type `pangolin_site_resource`.
