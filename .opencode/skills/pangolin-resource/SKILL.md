---
name: pangolin-resource
description: Terraform `resource "pangolin_resource"` — `provider/resource_resource.go`, `checkConflicts`, the http/proxy split.
metadata:
  provider-object: pangolin_resource (resource form)
---

# pangolin_resource resource

Manages a Pangolin org resource: `http = true` gives it an HTTP ingress (`domain_id`, `subdomain`), `http = false` makes it a TCP/UDP proxy port (`proxy_port`). Implemented in `provider/resource_resource.go`, registered in `Resources()` at `provider/provider.go:92`.

## Attributes

- Required: `org_id`, `name`, `protocol` (`OneOf("tcp","udp")`), `http`. `org_id`, `protocol` and `http` are `RequiresReplace` — changing one destroys and recreates.
- Computed for you (you may set them): `id`, `nice_id`, `enabled` (default `true`), `sticky_session`, `ssl`, `block_access`, `sso`, `email_whitelist_enabled`, `apply_rules`, `proxy_protocol`, `proxy_protocol_version` (`OneOf(1, 2)`), `email_whitelist`/`users` (String) and `roles` (Number) — the lists default `[]` and are unique.
- Config-only (never filled in for you): `domain_id`, `post_auth_path`, `tls_server_name`, `host_header`, `subdomain` (hostname regex), `proxy_port` (`Between(1, 65535)`), `headers` (list of required `name`/`value`).

## The two-mode split

`Schema` (`provider/resource_resource.go:80-99`) declares `proxyExpressions` (`proxy_port`, `proxy_protocol`, `proxy_protocol_version`) and `httpExpressions` (the 13 HTTP-side fields); members conflict across groups — except `subdomain` and `proxy_port`, whose `ConflictsWith()` calls carry **no arguments** (`:172`, `:343`): set one on the wrong mode and validation is silent, the create/update branch drops it, and the plan diffs forever.

`checkConflicts` (`:550-582`, run in Create `:392` and Update `:681`) does the real gating, with backtick-quoted field names as titles. Gates: `http` ⇒ `domain_id`; `!http` ⇒ `proxy_port`; `email_whitelist_enabled` ⇒ `http`; non-empty `email_whitelist` ⇒ `email_whitelist_enabled`; non-empty `roles`/`users` ⇒ `sso` **and** `http`. Schema `AlsoRequires` (`:287`, `:313`, `:328`, `:237-239`) only enforces one direction.

## Operations and endpoints

- Create is **two calls**: `PUT /org/{org}/resource` carries `name`/`protocol`/`http` plus `domain_id`/`subdomain`/`sticky_session`/`post_auth_path` (http mode) or `proxy_port` (proxy mode) (`:414-426`); `POST /resource/{id}` (`:489`) adds the rest, and "Error adding extra properties to resource during creation" (`:492`) does not abort creation.
- Read: `GET /resource/{id}`, plus `/resource/{id}/whitelist`, `/users` and `/roles` only under `email_whitelist_enabled` (`:618`) and `sso` (`:633`).
- Update: `POST /resource/{id}` (`:728`, response discarded) plus `POST` whitelist, `/roles`, `/users` (`:741`, `:756`, `:769`). Delete: `DELETE /resource/{id}` (`:788`).
- Import identifier: a bare integer id, no `org_id/` prefix (`:796`); it seeds only `id` (`:805`), so the follow-up `Read` must satisfy the required attributes.

## Pitfalls

- **Gated reads leave stale state**: `Read` skips the whitelist/users/roles fetches when `email_whitelist_enabled`/`sso` are false (`:618`, `:633`) — flip a flag and the old value stays in state.
- **`roles` loses id 1**: `GetResourceRoles` filters out `ADMIN_ID = 1` (`internal/client/resource.go:49`, `:199`), so a config that names the admin role never converges.
- **Update never clears**: it sends `name`/`nice_id`/`enabled` plus its mode's fields (`:703-725`); every other wire key is a nil pointer `omitempty` drops, so an attribute you delete from config stays server-side and the next `Read` restores it.
- **No 404 tolerance**: any non-2xx becomes `API error (%d): %s` (`internal/client/client.go:64-66`), so an out-of-band deletion fails `Read` and keeps state; `Delete` (`:788-790`) is not idempotent.
- **Create is not atomic**: failures after the first call add diagnostics but never `return` (`:492`–`:541`), and the roles/users sub-calls (`:526`, `:538`) run even when list conversion failed — Update guards the same calls. A half-built resource lands in state with the create call's `id`.

## References

- `reference/internals.md` — attribute table, endpoints and wire keys, literal error strings, acceptance tests, docs/code and openapi drift; all cited `path:line`.

## See also

- `pangolin-target` — stores this `resource_id`.
- `pangolin-rule` — rules attach here, gated by `apply_rules`.
- `pangolin-role` — supplies ids stored in `roles`.
- `pangolin-idp` — `sso` gates `roles`/`users`, but no attribute carries an IdP id.
- `pangolin-site` / `pangolin-site-resource` — per-site objects; `domain_id` has no construct of its own.
