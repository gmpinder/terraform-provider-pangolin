---
name: pangolin-resource
description: Terraform `resource "pangolin_resource"` — `provider/resource_resource.go`, the required `mode` attribute, `checkConflicts`/`rawMode`, the V0→V1 `UpgradeState`.
metadata:
  provider-object: pangolin_resource (resource form)
---

# pangolin_resource resource

Manages a Pangolin org resource. One required `mode` StringAttribute (`OneOf("http","ssh","rdp","vnc","tcp","udp","inference")`, `RequiresReplace`) replaces the old `http`/`protocol` pair: HTTP-family modes (`http`,`ssh`,`rdp`,`vnc`,`inference`) take the ingress fields (`domain_id`, `subdomain`); the raw proxy modes (`tcp`,`udp`) take `proxy_port`. Implemented in `provider/resource_resource.go`, registered in `Resources()` at `provider/provider.go:92`.

## Attributes

- Required: `org_id`, `name`, `mode`. `org_id` and `mode` are `RequiresReplace` — changing one destroys and recreates. There is no `http` or `protocol` attribute any more.
- Computed for you (you may set them): `id`, `nice_id`, `enabled` (default `true`), `sticky_session`, `ssl`, `block_access`, `sso`, `email_whitelist_enabled`, `apply_rules`, `proxy_protocol`, `proxy_protocol_version` (`OneOf(1, 2)`), `email_whitelist`/`users` (String) and `roles` (Number) — the lists default `[]` and are unique.
- Config-only (never filled in for you): `domain_id`, `post_auth_path`, `tls_server_name`, `host_header`, `subdomain` (hostname regex), `proxy_port` (`Between(1, 65535)`), `headers` (list of required `name`/`value`).

## The two-mode split

The current schema is `Version: 1` (`provider/resource_resource.go:397-659`); it declares `proxyExpressions` (`:75-79`) and `httpExpressions` (the 13 HTTP-side fields, `:80-94`) and members conflict across groups. `subdomain` and `proxy_port` now carry **real** `ConflictsWith()` arguments (`proxyExpressions...` at `:462`, `httpExpressions...` at `:631`) — the old empty calls are gone. A package-level `resourceSchemaV0` (`Version: 0`, `:100-367`) keeps the legacy `http`/`protocol` pair so old state upgrades.

`checkConflicts` (`:844-876`, run in Create `:681` and Update `:975`) does the real gating, branching on `rawMode()` (`:840-842`, true for `tcp`/`udp`) against the **planned** `mode`. Gates: non-raw mode ⇒ `domain_id`; raw mode ⇒ `proxy_port`; raw mode ⇒ no `email_whitelist_enabled`/`roles`/`users`; non-empty `email_whitelist` ⇒ `email_whitelist_enabled`; non-empty `roles`/`users` ⇒ `sso`. Schema `AlsoRequires` (`:577`, `:603`, `:618`, `:527-529`) only enforces one direction.

## Operations and endpoints

- Create is **two calls**: `PUT /org/{org}/resource` carries `name`/`mode` plus `domain_id`/`subdomain`/`sticky_session`/`post_auth_path` (non-raw mode) or `proxy_port` (raw mode) (`:703-715`); `POST /resource/{id}` (`:777`) adds the rest, and "Error adding extra properties to resource during creation" (`:780`) does not abort creation.
- Read: `GET /resource/{id}`, plus `/resource/{id}/whitelist`, `/users` and `/roles` only under `email_whitelist_enabled` (`:912`) and `sso` (`:927`).
- Update: `POST /resource/{id}` (`:1022`, response discarded) plus `POST` whitelist, `/roles`, `/users` (`:1035`, `:1050`, `:1063`). Delete: `DELETE /resource/{id}` (`:1082`).
- Import identifier: a bare integer id, no `org_id/` prefix (`:1090`); it seeds only `id` (`:1099`), so the follow-up `Read` must satisfy the required attributes.

## Pitfalls

- **Gated reads leave stale state**: `Read` skips the whitelist/users/roles fetches when `email_whitelist_enabled`/`sso` are false (`:912`, `:927`) — flip a flag and the old value stays in state.
- **`roles` loses id 1**: `GetResourceRoles` filters out `ADMIN_ID = 1` (`internal/client/resource.go:49`, `:221`), so a config that names the admin role never converges.
- **Update never clears**: it sends `name`/`nice_id`/`enabled` plus its mode's fields (`:997-1020`); every other wire key is a nil pointer `omitempty` drops, so an attribute you delete from config stays server-side and the next `Read` restores it.
- **404 tolerance now present**: `Read` removes state and logs `tflog.Warn` ("Resource %d was deleted out-of-band, removing it from state" with structured ids, `provider/resource_resource.go:888-:905`); `Delete` returns quietly on not-found (`:1105`). HTTP 404 arrives as `NotFoundError` from `internal/client/client.go` and is tested by `client.IsNotFound`.
- **Create is not atomic**: failures after the first call add diagnostics but never `return` (`:780`–`:830`), and the roles/users sub-calls (`:814`, `:826`) run even when list conversion failed — Update guards the same calls. A half-built resource lands in state with the create call's `id`.
- **No nil-pointer crash on the response**: Create/Update branch on `rawMode()` of the **planned** `mode` (`:708`, `:763`, `:1003`), never on a response member, so the old `if *created.Http {` deref is gone.

## References

- `reference/internals.md` — attribute table, endpoints and wire keys, literal error strings, acceptance tests, docs/code and openapi drift; all cited `path:line`.

## See also

- `pangolin-target` — stores this `resource_id`.
- `pangolin-rule` — rules attach here, gated by `apply_rules`.
- `pangolin-role` — supplies ids stored in `roles`.
- `pangolin-idp` — `sso` gates `roles`/`users`, but no attribute carries an IdP id.
- `pangolin-site` / `pangolin-site-resource` — per-site objects; `domain_id` has no construct of its own.
