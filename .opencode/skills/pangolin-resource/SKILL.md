---
name: pangolin-resource
description: Terraform `resource "pangolin_resource"` — `provider/resource_resource.go`, the required `mode` attribute, `checkConflicts`/`rawMode`, the V0→V1 `UpgradeState`.
metadata:
  provider-object: pangolin_resource (resource form)
---

# pangolin_resource resource

Manages a Pangolin org resource. One required `mode` attribute (seven values, `RequiresReplace`) replaces the old `http`/`protocol` pair: HTTP-family modes take the ingress fields (`domain_id`, `subdomain`); the raw proxy modes (`tcp`,`udp`) take `proxy_port`. Registered at `provider/provider.go:92`.

## Attributes

Required: `org_id` (`RequiresReplace`), `name`, `mode`. Most other attributes are Computed and settable by config; `domain_id`, `post_auth_path`, `tls_server_name`, `host_header`, `subdomain`, `proxy_port`, `headers` are config-only (never filled in for you). Full inventory and constraints: `reference/internals.md` §Attribute table.

## The two-mode split

`checkConflicts` (`provider/resource_resource.go:1037-1069`, Create `:683`, Update `:1203`) does the real gating, branching on `rawMode()` (`:992-994`, true for `tcp`/`udp`) against the **planned** `mode`; the V1 schema sits at `:398-661`, `resourceSchemaV0` feeds the V0→V1 `UpgradeState`, and schema `AlsoRequires`/`ConflictsWith` only enforce one direction.

## Operations and endpoints

Full flow detail and anchors: `reference/internals.md`.

- Create is **two calls**: `PUT /org/{org}/resource` (`name`/`mode` plus the non-raw ingress fields or `proxy_port`) then a follow-up `POST` whose failure does not abort (§Pitfalls).
- Read: `GET /resource/{id}`; whitelist sub-fetch gated (gate off ⇒ state cleared to `[]`, no fetch), users/roles ungated, headers propagate from the response.
- Update: `POST /resource/{id}` (response discarded) plus `POST` whitelist (gate on only) and `/roles`, `/users` (always, planned lists, ungated). Delete: `DELETE /resource/{id}`.
- Import: bare integer id, no `org_id/` prefix; seeds only `id` — the follow-up `Read` must satisfy the required attributes.

## Pitfalls

- **Server-side residue behind the list attributes** (fixed 2026-12-14): Update's final `State.Set` writes the planned model (`provider/resource_resource.go:1315`), so state always converges — the real holes were invisible server-side residue. `headers`: omitting the key RETAINS `requestHeaders` and stale headers keep injecting into proxied traffic; `resourceUpdateHeaders` (`:883-891`) sends `[]` when planned empty + prior non-empty, and Read propagates API headers with state-aware `[]`-vs-null rendering (`resourceHeadersList` `:913-928`). `roles`/`users`: setters accept writes even when `sso=false`, so Read fetches and Update POSTs the planned lists ungated (empty planned clears residue at flip-off); `GetResourceRoles` filters the auto-attached admin role (id 1) out. `email_whitelist` (W2): the server 400s every write while the gate is off — Read clears to `[]` without fetching, Update POSTs only when the gate is on. Detail: `reference/internals.md` §Read/§Update flow.
- **`roles` rejects the admin role at plan time**: `resourceNoAdminRoleValidator` (`provider/resource_resource.go:1001-1035`, wired at `:622`) fails the plan on any roles list containing `client.ADMIN_ID` (1) — `roles must not include the admin role (id 1): the admin role is attached to every resource automatically`. Record: `reference/internals.md` §Plan-time admin-role validator.
- **Update clears removed Optional-only attributes**: `post_auth_path`, `tls_server_name`, `host_header` ride the three-state `ResourceUpdate` body (`internal/client/resource.go:72-92`); state-aware `resourceClearableString` (`provider/resource_resource.go:844-855`) sends explicit JSON null only when prior state held a non-null value, both-null omits. Proven by `TestAccResource_UpdateClearsRemovedOptionalAttribute` (`provider/resource_resource_test.go:786`); detail: `reference/internals.md` §Three-state update body.
- **Removing `subdomain` re-addresses the resource**: an omitted subdomain and an explicit null both resolve to the domain's base address (the server recomputes whenever `domainId` is in the body); the update 409s when that address is reserved or taken. Keep `subdomain` on the omit wire path — do not fold it into `resourceClearableString` (rationale `provider/resource_resource.go:1232-1243`, description `:457`); full finding: `reference/internals.md` §API drift.
- **404 tolerance**: `Read` removes state with a `tflog.Warn` on out-of-band deletion; `Delete` returns quietly; 404 arrives as `NotFoundError` via `client.IsNotFound`.
- **Create is not atomic**: failures after the first call add diagnostics but never `return`, and the roles/users sub-calls run even when list conversion failed — a half-built resource lands in state. Anchors: `reference/internals.md` §Create flow.
- **No nil-pointer crash**: Create/Update branch on `rawMode()` of the **planned** `mode`, never a response member.

## References

- `reference/internals.md` — attribute table, gate matrix, endpoints and wire keys, literal error strings, Create/Read/Update flows, acceptance tests and the API-level check pattern, docs/code and openapi drift; all cited `path:line`.