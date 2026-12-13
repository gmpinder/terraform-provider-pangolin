---
name: pangolin-resource
description: Terraform `resource "pangolin_resource"` — `provider/resource_resource.go`, the required `mode` attribute, `checkConflicts`/`rawMode`, the V0→V1 `UpgradeState`.
metadata:
  provider-object: pangolin_resource (resource form)
---

# pangolin_resource resource

Manages a Pangolin org resource. One required `mode` StringAttribute (`OneOf("http","ssh","rdp","vnc","tcp","udp","inference")`, `RequiresReplace`) replaces the old `http`/`protocol` pair: HTTP-family modes take the ingress fields (`domain_id`, `subdomain`); the raw proxy modes (`tcp`,`udp`) take `proxy_port`. Implemented in `provider/resource_resource.go`, registered at `provider/provider.go:92`.

## Attributes

- Required: `org_id`, `name`, `mode` — `org_id` and `mode` are `RequiresReplace`, so changing one destroys and recreates.
- Computed (you may set them): `id`, `nice_id`, `enabled` (default `true`), `sticky_session`, `ssl`, `block_access`, `sso`, `email_whitelist_enabled`, `apply_rules`, `proxy_protocol`, `proxy_protocol_version` (`OneOf(1, 2)`), `email_whitelist`/`users` (String) and `roles` (Number) — the lists default `[]` and are unique.
- Config-only (never filled in for you): `domain_id`, `post_auth_path`, `tls_server_name`, `host_header`, `subdomain` (hostname regex; removing it re-addresses the resource to the domain's base address), `proxy_port` (`Between(1, 65535)`), `headers` (list of required `name`/`value`).

## The two-mode split

The schema is `Version: 1` (`provider/resource_resource.go:398-661`); a package-level `resourceSchemaV0` (`Version: 0`, `:101-368`) keeps the legacy `http`/`protocol` pair for state upgrades. `checkConflicts` (`:970-1002`, run in Create `:683` and Update `:1121`) does the real gating, branching on `rawMode()` (`:925-927`, true for `tcp`/`udp`) against the **planned** `mode`; schema `AlsoRequires` (`:578`, `:604`, `:619`, `:528-530`) only enforces one direction; `subdomain`/`proxy_port` carry real `ConflictsWith()` arguments (`:463`, `:633`). The full gate matrix, expression groups, and `AlsoRequires` lines live in `reference/internals.md`.

## Operations and endpoints

- Create is **two calls**: `PUT /org/{org}/resource` carries `name`/`mode` (`:692-693`) plus the non-raw ingress fields or `proxy_port` (`:696-702`); the follow-up `POST` body is built by `resourcePostCreateUpdate` (`:797-816`, a three-state `client.ResourceUpdate`), issued at `:715`, and "Error adding extra properties to resource during creation" (`:718`) does not abort creation. Helpers at `:732-921` — details in `reference/internals.md`.
- Read: `GET /resource/{id}`; the whitelist/users/roles sub-fetches are gated on `email_whitelist_enabled` (`:1058`) and `sso` (`:1073`).
- Update: `POST /resource/{id}` (`:1180`, response discarded) plus `POST` whitelist, `/roles`, `/users` (`:1193`, `:1208`, `:1221`). Delete: `DELETE /resource/{id}` (`:1240`).
- Import identifier: bare integer id, no `org_id/` prefix (`:1252`); seeds only `id` (`:1261`), so the follow-up `Read` must satisfy the required attributes.

## Pitfalls

- **Gated reads leave stale state**: `Read` skips the whitelist/users/roles fetches when `email_whitelist_enabled`/`sso` are false (`:1058`, `:1073`) — flip a flag and the old value stays in state.
- **`roles` rejects the admin role at plan time**: `resourceNoAdminRoleValidator` (`provider/resource_resource.go:934-968`, wired at `:622`) fails the plan on any roles list containing `client.ADMIN_ID` (1) with `roles must not include the admin role (id 1): the admin role is attached to every resource automatically`. Basis: Pangolin auto-attaches the org's admin role by convention, `GetResourceRoles` filters id 1 out of reads (`internal/client/resource.go:278`), and the API refuses to assign it ("Admin role cannot be assigned to resources"). The `roles` description carries the restriction too (`:617`) — validators never render in docs.
- **Update clears removed Optional-only attributes**: `post_auth_path`, `tls_server_name`, `host_header` travel in the three-state `ResourceUpdate` body (`internal/client/resource.go:72-92`). The state-aware `resourceClearableString` (`provider/resource_resource.go:839-850`) sends an explicit JSON null only when prior state held a non-null value; both-null omits the key — null-acceptance in the minimum supported Pangolin v1.27.0 schema is unverified, so the blast radius stays bounded to real clears. Proven by `TestAccResource_UpdateClearsRemovedOptionalAttribute` (`provider/resource_resource_test.go:786`).
- **Removing `subdomain` re-addresses the resource**: the server recomputes the address whenever `domainId` is in the body and treats an omitted subdomain identically to an explicit null — both resolve to the domain's base address; the update 409s when that address is reserved (dashboard, every build) or already taken. `subdomain` stays on the omit wire path — do not fold it into `resourceClearableString` (rationale `provider/resource_resource.go:1150-1161`, description `:457`).
- **404 tolerance**: `Read` removes state with a `tflog.Warn` ("…deleted out-of-band, removing it from state", `provider/resource_resource.go:1013-:1031`); `Delete` returns quietly (`:1242`); 404 arrives as `NotFoundError` (`internal/client/client.go`), tested by `client.IsNotFound`.
- **Create is not atomic**: failures after the first call add diagnostics but never `return` (`:718`, helper errors `:891`, `:909`, `:919`), and the roles/users sub-calls (`:907`, `:917`) run even when list conversion failed. A half-built resource lands in state with the create call's `id`.
- **No nil-pointer crash**: Create/Update branch on `rawMode()` of the **planned** `mode` (`:696`, `:802`, `:1149`), never a response member.

## References

- `reference/internals.md` — attribute table, endpoints and wire keys, literal error strings, acceptance tests, docs/code and openapi drift; all cited `path:line`.

## See also

- `pangolin-target` — stores this `resource_id`.
- `pangolin-rule` — rules attach here, gated by `apply_rules`.
- `pangolin-role` — supplies ids stored in `roles`.
- `pangolin-idp` — `sso` gates `roles`/`users`, but no attribute carries an IdP id.
- `pangolin-site` / `pangolin-site-resource` — per-site objects; `domain_id` has no construct of its own.
