---
name: pangolin-site-resource
description: Terraform `resource "pangolin_site_resource"` — `site_ids`, `Failed to get roles for site resource`.
metadata:
  provider-object: pangolin_site_resource (resource form)
---

# pangolin_site_resource resource

Manages a Pangolin site resource (the ingress/egress thing attached to a site). Implemented in `provider/resource_site_resource.go`, registered as `NewSiteResourceResource` (`provider/provider.go:89`).

## Versioned schema — read this first

The file declares two schemas: `schemaV0` (implicit version 0, `provider/resource_site_resource.go:29-152`) and `schemaV1` (`Version: 1`, `:153-275`). `Schema()` serves `schemaV1` (`:326`). The only difference is the site reference: V0 has `site_id` (Int64, `:64-70`), V1 has `site_ids` (List of Int64, `:189-196`). `UpgradeState` (`:552-589`) maps key `0` → `PriorSchema: &schemaV0` (`:555`) and wraps the old scalar into a one-element list (`:566-568`), so old state migrates automatically.

The docs example is now regenerated to the V1 form: `examples/resources/pangolin_site_resource/resource.tf` and `docs/resources/site_resource.md:18` use `site_ids = [pangolin_site.example.id]`. The stale `site_id = 123` is gone.

## Attributes (schemaV1)

- Required: `org_id` (String, RequiresReplace), `name` (String), `mode` (String, `OneOf("host","cidr")`), `site_ids` (List of Int64, RequiresReplace), `destination` (String — host name or CIDR per `mode`).
- Optional+Computed: `enabled` (Bool, default `true`), `user_ids` (List of String), `role_ids` / `client_ids` (List of Int64), `tcp_port_range_string` / `udp_port_range_string` (String, default `""`, regex `^(?:(?:[0-9-]+,?)+\|\*)$`), `disable_icmp` (Bool, default `false`).
- Optional only: `alias` (String, FQDN-wildcard regex).
- Computed outputs: `id` (Int64 — API `siteResourceId`), `nice_id`.

## Operations and endpoints

- Create: `PUT /org/{org}/site-resource` — the client projects the model onto a flat `SiteResourceCreate` (`internal/client/site_resource.go:34-46`) that omits `enabled` and `siteResourceId`, because that body is `additionalProperties: false` (`openapi.yaml:11672`) and rejects `enabled`.
- Read: no single-object endpoint — `GetSiteResource` scans `GET /org/{org}/site-resources` for a matching id (`internal/client/site_resource.go:39-62`), then fetches `GET /site-resource/{id}/roles`, `/users`, `/clients`.
- Update: `POST /site-resource/{id}`. Delete: `DELETE /site-resource/{id}`.
- Import identifier: `org_id/<numeric id>`.

## Pitfalls

- Missing on Read now removes state: the scan miss raises `NotFoundError` "failed to find site resource %d for org %s" (`internal/client/site_resource.go:101`), and Read's `client.IsNotFound` branch logs `tflog.Warn` and calls `resp.State.RemoveResource` (`provider/resource_site_resource.go:419-:438`).
- All three sub-fetch errors in Read share the title `Failed to get roles for site resource` (`:439`, `:448`, `:458`) and are added without `return` — a partial Read still succeeds with diagnostics.
- `user_ids` is a list of strings; `role_ids` and `client_ids` are lists of numbers.
- Update re-sends `site_ids` although that attribute is `RequiresReplace` — that branch can never fire.
- **`enabled` is create-blind**: the create body forbids it (`additionalProperties: false`), so the client's `SiteResourceCreate` projection drops it and a config that sets `enabled = false` is ignored on create; only `POST /site-resource/{id}` accepts `enabled` (`openapi.yaml:12017`).
- Import errors read `Expected import identifier with format: org_id/id` / `Expected id to be an integer. Got: %q`.

## References

- `reference/internals.md` — full attribute table with line numbers, client endpoints, literal error strings, upgrade path, doc/code discrepancies, all cited `path:line`.

## See also

- `pangolin-target` — targets attach to a site resource via `resource_id`.
- `pangolin-site` / `pangolin-site-data-source` — supply the ids put in `site_ids`.
- `pangolin-role` — roles referenced by `role_ids`.
