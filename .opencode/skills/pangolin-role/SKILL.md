---
name: pangolin-role
description: Terraform `resource "pangolin_role"` — `provider/resource_role.go`, `Error reading role`, delete replacement resolution (`no replacement role found…`).
metadata:
  provider-object: pangolin_role (resource form)
---

# pangolin_role resource

Manages a Pangolin organization role. Implemented in `provider/resource_role.go`, factory `NewRoleResource`, registered in `Resources()` at `provider/provider.go:91`.

## Name collision — read this first

The resource and the `pangolin_role` data source both build the same TypeName `pangolin_role` (`provider/resource_role.go:39` and `provider/data_source_role.go:31`). Both are registered unconditionally — `NewRoleResource,` in `Resources()` (`provider/provider.go:91`) and `NewRoleDataSource,` in `DataSources()` (`:107`) — and the repo builds and ships both. Whether Terraform core tolerates a resource and a data source sharing a TypeName is reported inconsistently across reads; verify with a real plan before assuming either `resource "pangolin_role"` or `data "pangolin_role"` is usable alongside the other.

## Attributes (flat, four)

- `id` (Int64, Computed, `UseStateForUnknown`) — from wire field `roleId`.
- `org_id` (String, Required, **RequiresReplace**) — changing it destroys and recreates.
- `name` (String, Required) — free-form, no validators.
- `description` (String, Optional) — no default; when unset, Create still sends `description: ""`.

No regexes, defaults, or `OneOf` constraints exist anywhere in this schema.

## Operations and endpoints

- Create: `PUT /org/{org}/role` (singular path; the only endpoint that uses `org_id`).
- Read / Update / Delete: `GET|POST|DELETE /role/{id}` — **bare, not org-scoped**. The client's `orgID` parameter is dead code in `GetRole`/`UpdateRole` only: a wrong `org_id` attribute value has no effect on those requests. `DeleteRole` now uses it, for the per-org replacement lookup below.
- List: `GET /org/{org}/roles` (plural) — used by the data source and by `DeleteRole`'s replacement resolution (`internal/client/role.go:57`).
- Import identifier: `org_id/<numeric role_id>` — format `org_id/role_id`.

## Pitfalls

- Read removes state on a missing role: a `client.IsNotFound` branch (`provider/resource_role.go:120`) logs `tflog.Warn` ("Role %d of org %s was deleted out-of-band, removing it from state" with structured ids, `:130-:138`) and `resp.State.RemoveResource` (`:139`); other failures still add `Error reading role` (`:142`).
- Delete is idempotent for not-found: `client.IsNotFound` returns quietly (`:186-:188`); other failures add `Error deleting role` (`:190`).
- **Delete replacement-role now resolved per-org**: `DeleteRole` (`internal/client/role.go:52-:110`) calls `ListRoles(orgID)` (`:57`) and wraps any lookup failure as `role lookup failed: %s` (`:62`) — the wrap strips `NotFoundError`, so a roles-list 404 cannot masquerade as role-gone through the Delete handler's swallow and no DELETE is issued. It prefers benign roles by name, `Member` then `Guest` (`:71-:85`), else falls back to the lowest `roleId` excluding `Owner` and `Admin` (`:86-:97`); with no candidate it fails loudly (`no replacement role found in organization %s; cannot delete role %d without one`, `:99`). The body sends the resolved id as a JSON integer (`"roleId": replacementID`, `:106`), per the spec's `roleId: type integer` — the string coercion is gone.
- Read discards the response `roleId`; `id` is never refreshed from the server. Update re-reads only `name`/`description` via a hand-built map body, not the marshaled struct.
- Import errors share the title `Unexpected Import Identifier`; messages are `Expected import identifier with format: org_id/role_id. Got: %q` and `Expected role_id to be an integer. Got: %q`.
- Three spellings for the same thing: tfsdk `id`, import token `role_id`, wire `roleId`.
- Docs have no `## Import` section despite `ImportState` being implemented — the `org_id/role_id` format is undocumented for users.

## References

- `reference/internals.md` — full attribute table with line numbers, client endpoints and wire fields, literal error strings, the delete replacement resolution quoted verbatim, acceptance-test inventory, docs/code discrepancies, all cited `path:line`.

## See also

- `pangolin-site-data-source` — sites reference roles by id (`role_ids`).
- `pangolin-site-resource` — reads `GET /site-resource/{id}/roles` for this object's ids.
- `pangolin-role-data-source` — the `data "pangolin_role"` form, resolved by name.
- `pangolin-idp` — its `default_role_mapping` ships the literal `'Member'`, the same name `DeleteRole` now prefers for its replacement role; still nothing links that string to this object's ids.
