---
name: pangolin-resource
description: Terraform `resource "pangolin_resource"` — `provider/resource_resource.go`, the required `mode` attribute, `checkConflicts`/`rawMode`, the V0→V1 `UpgradeState`.
metadata:
  provider-object: pangolin_resource (resource form)
---

# pangolin_resource resource

Manages a Pangolin org resource. One required `mode` StringAttribute (`OneOf("http","ssh","rdp","vnc","tcp","udp","inference")`, `RequiresReplace`) replaces the old `http`/`protocol` pair: HTTP-family modes take the ingress fields (`domain_id`, `subdomain`); the raw proxy modes (`tcp`,`udp`) take `proxy_port`. Implemented in `provider/resource_resource.go`, registered at `provider/provider.go:92`.

## Attributes

- Required: `org_id`, `name`, `mode`. `org_id` and `mode` are `RequiresReplace` — changing one destroys and recreates. There is no `http` or `protocol` attribute any more.
- Computed for you (you may set them): `id`, `nice_id`, `enabled` (default `true`), `sticky_session`, `ssl`, `block_access`, `sso`, `email_whitelist_enabled`, `apply_rules`, `proxy_protocol`, `proxy_protocol_version` (`OneOf(1, 2)`), `email_whitelist`/`users` (String) and `roles` (Number) — the lists default `[]` and are unique.
- Config-only (never filled in for you): `domain_id`, `post_auth_path`, `tls_server_name`, `host_header`, `subdomain` (hostname regex), `proxy_port` (`Between(1, 65535)`), `headers` (list of required `name`/`value`).

## The two-mode split

The schema is `Version: 1` (`provider/resource_resource.go:398-660`) with a package-level `resourceSchemaV0` (`Version: 0`, `:101-368`) keeping the legacy `http`/`protocol` pair for state upgrades. `checkConflicts` (`:883-915`, run in Create `:682` and Update `:1034`) does the real gating, branching on `rawMode()` (`:879-881`, true for `tcp`/`udp`) against the **planned** `mode`: non-raw ⇒ `domain_id` required; raw ⇒ `proxy_port` required and no `email_whitelist_enabled`/`roles`/`users`; non-empty `email_whitelist` ⇒ `email_whitelist_enabled`; non-empty `roles`/`users` ⇒ `sso`. Schema `AlsoRequires` (`:578`, `:604`, `:619`, `:528-530`) only enforces one direction; `subdomain`/`proxy_port` carry real `ConflictsWith()` arguments (`:463`, `:632`), and the `proxyExpressions`/`httpExpressions` groups live in `reference/internals.md`.

## Operations and endpoints

- Create is **two calls**: `PUT /org/{org}/resource` carries `name`/`mode` (`:691-692`) plus the non-raw ingress fields (`:696-699`) or `proxy_port` (`:701`); the follow-up body is built by `resourcePostCreateUpdate` (`:796-815`), issued at `:714`, and "Error adding extra properties to resource during creation" (`:717`) does not abort creation. The lint pass split Create into helpers at `:733-875`: `resourceHeaders`, `resourceSettleCreated` (settles unknown Optional+Computed attrs from the create response), `resourceApplyPostCreateUpdate`, `createEmailWhitelist`, `createSSOAccess` — details in `reference/internals.md`.
- Read: `GET /resource/{id}`; the whitelist/users/roles sub-fetches are gated on `email_whitelist_enabled` (`:971`) and `sso` (`:986`).
- Update: `POST /resource/{id}` (`:1081`, response discarded) plus `POST` whitelist, `/roles`, `/users` (`:1094`, `:1109`, `:1122`). Delete: `DELETE /resource/{id}` (`:1141`).
- Import identifier: a bare integer id, no `org_id/` prefix (`:1153`); it seeds only `id` (`:1162`), so the follow-up `Read` must satisfy the required attributes.

## Pitfalls

- **Gated reads leave stale state**: `Read` skips the whitelist/users/roles fetches when `email_whitelist_enabled`/`sso` are false (`:971`, `:986`) — flip a flag and the old value stays in state.
- **`roles` loses id 1**: `GetResourceRoles` filters out `ADMIN_ID = 1` (`internal/client/resource.go:50`, `:222`), so a config that names the admin role never converges.
- **Update never clears**: it sends `name`/`nice_id`/`enabled` plus its mode's fields (`:1056-1079`); every other wire key is a nil pointer `omitempty` drops, so an attribute you delete from config stays server-side and the next `Read` restores it.
- **404 tolerance**: `Read` removes state with a `tflog.Warn` ("…deleted out-of-band, removing it from state", `provider/resource_resource.go:926-:944`); `Delete` returns quietly (`:1143`); 404 arrives as `NotFoundError` (`internal/client/client.go`), tested by `client.IsNotFound`.
- **Create is not atomic**: failures after the first call add diagnostics but never `return` (`:717`, plus the helper errors `:845`, `:863`, `:873`), and the roles/users sub-calls (`:861`, `:871`) run even when list conversion failed — Update guards the same calls. A half-built resource lands in state with the create call's `id`.
- **No nil-pointer crash**: Create/Update branch on `rawMode()` of the **planned** `mode` (`:695`, `:801`, `:1062`), never a response member.

## References

- `reference/internals.md` — attribute table, endpoints and wire keys, literal error strings, acceptance tests, docs/code and openapi drift; all cited `path:line`.

## See also

- `pangolin-target` — stores this `resource_id`.
- `pangolin-rule` — rules attach here, gated by `apply_rules`.
- `pangolin-role` — supplies ids stored in `roles`.
- `pangolin-idp` — `sso` gates `roles`/`users`, but no attribute carries an IdP id.
- `pangolin-site` / `pangolin-site-resource` — per-site objects; `domain_id` has no construct of its own.
