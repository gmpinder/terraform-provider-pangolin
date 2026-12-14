---
name: pangolin-resource
description: Terraform `resource "pangolin_resource"` — `provider/resource_resource.go`, the required `mode` attribute, `checkConflicts`/`rawMode`, the V0→V1 `UpgradeState`.
metadata:
  provider-object: pangolin_resource (resource form)
---

# pangolin_resource resource

Manages a Pangolin org resource. One required `mode` attribute (`OneOf("http","ssh","rdp","vnc","tcp","udp","inference")`, `RequiresReplace`) replaces the old `http`/`protocol` pair: HTTP-family modes take the ingress fields (`domain_id`, `subdomain`); the raw proxy modes (`tcp`,`udp`) take `proxy_port`. Implemented in `provider/resource_resource.go`, registered at `provider/provider.go:92`.

## Attributes

Required: `org_id`, `name`, `mode` (`org_id` is `RequiresReplace`). Computed, settable by config: `id`, `nice_id`, `enabled`, `sticky_session`, `ssl`, `block_access`, `sso`, `email_whitelist_enabled`, `apply_rules`, `proxy_protocol`, `proxy_protocol_version`, `email_whitelist`/`users` (String), `roles` (Number). Config-only (never filled in for you): `domain_id`, `post_auth_path`, `tls_server_name`, `host_header`, `subdomain`, `proxy_port`, `headers`. Defaults and per-attribute constraints: `reference/internals.md` §Attribute table.

## The two-mode split

`checkConflicts` (`provider/resource_resource.go:970-1002`, Create `:683`, Update `:1121`) does the real gating, branching on `rawMode()` (`:925-927`, true for `tcp`/`udp`) against the **planned** `mode`; the V1 schema sits at `:398-661`, `resourceSchemaV0` feeds the V0→V1 `UpgradeState`, and schema `AlsoRequires`/`ConflictsWith` only enforce one direction.

## Operations and endpoints

Endpoints below; full flow detail and anchors: `reference/internals.md`.

- Create is **two calls**: `PUT /org/{org}/resource` (`name`/`mode` plus the non-raw ingress fields or `proxy_port`) then a follow-up `POST` whose failure does not abort (§Pitfalls).
- Read: `GET /resource/{id}`; the whitelist/users/roles sub-fetches are gated on `email_whitelist_enabled` and `sso`.
- Update: `POST /resource/{id}` (response discarded) plus `POST` whitelist, `/roles`, `/users`. Delete: `DELETE /resource/{id}`.
- Import: bare integer id, no `org_id/` prefix; seeds only `id` — the follow-up `Read` must satisfy the required attributes.

## Pitfalls

- **Gated reads leave stale state**: `Read` skips the whitelist/users/roles fetches when `email_whitelist_enabled`/`sso` are false — flip a flag and the old value stays in state.
- **`roles` rejects the admin role at plan time**: `resourceNoAdminRoleValidator` (`provider/resource_resource.go:934-968`, wired at `:622`) fails the plan on any roles list containing `client.ADMIN_ID` (1) — `roles must not include the admin role (id 1): the admin role is attached to every resource automatically`. Basis: Pangolin auto-attaches the org's admin role, `GetResourceRoles` filters id 1 out of reads (`internal/client/resource.go:278`), and the API refuses to assign it; the `roles` description carries the restriction (`:617`) since validators never render. Record: `reference/internals.md` §Plan-time admin-role validator.
- **Update clears removed Optional-only attributes**: `post_auth_path`, `tls_server_name`, `host_header` travel in the three-state `ResourceUpdate` body (`internal/client/resource.go:72-92`); state-aware `resourceClearableString` (`provider/resource_resource.go:839-850`) sends an explicit JSON null only when prior state held a non-null value, both-null omits the key — null-acceptance in the minimum supported Pangolin v1.27.0 schema is unverified, so the blast radius stays bounded to real clears. Proven by `TestAccResource_UpdateClearsRemovedOptionalAttribute` (`provider/resource_resource_test.go:786`); wire detail: `reference/internals.md` §Three-state update body.
- **Removing `subdomain` re-addresses the resource**: the server recomputes the address whenever `domainId` is in the body and treats an omitted subdomain identically to an explicit null — both resolve to the domain's base address; the update 409s when that address is reserved (dashboard, every build) or taken. Keep `subdomain` on the omit wire path — do not fold it into `resourceClearableString` (rationale `provider/resource_resource.go:1150-1161`, description `:457`); full finding: `reference/internals.md` §API drift.
- **404 tolerance**: `Read` removes state with a `tflog.Warn` on out-of-band deletion; `Delete` returns quietly; 404 arrives as `NotFoundError`, branched via `client.IsNotFound`.
- **Create is not atomic**: failures after the first call add diagnostics but never `return`, and the roles/users sub-calls run even when list conversion failed — a half-built resource lands in state with the create call's `id`. Anchors: `reference/internals.md` §Create flow.
- **No nil-pointer crash**: Create/Update branch on `rawMode()` of the **planned** `mode`, never a response member.

## References

- `reference/internals.md` — attribute table, gate matrix and expression groups, endpoints and wire keys, literal error strings, acceptance tests, docs/code and openapi drift; all cited `path:line`.