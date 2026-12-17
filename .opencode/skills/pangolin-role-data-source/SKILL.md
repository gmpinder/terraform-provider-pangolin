---
name: pangolin-role-data-source
description: Terraform `data "pangolin_role"` — `provider/data_source_role.go` exact name lookup, `Role not found`.
metadata:
  provider-object: pangolin_role (data source form)
---

# pangolin_role data source

`data "pangolin_role"` fetches an existing organization role by name to resolve its numeric id (plus its description). Implemented in `provider/data_source_role.go`, factory `NewRoleDataSource`, registered in `DataSources()` at `provider/provider.go:107`.

## Attributes

- Required top-level inputs: `org_id` (String), `name` (String).
- Computed outputs: `id` (Int64, from wire field `roleId`) and `description` (String).
- No SearchBlock, no `filters`/search-term machinery — a plain flat schema (`provider/data_source_role.go:34-56`); top description `Fetch an organization role by name.`
- Unlike `data "pangolin_site"`, this one also surfaces `description`.

## Behavior

- Only `Read` is implemented (no `Search`/`List` methods in the file) — re-read each plan.
- Read pulls inputs from `req.Config` (`:73`); calls `ListRoles` → `GET /org/{org}/roles` (`provider/data_source_role.go:77`); `name` is **not** sent to the API.
- Envelope unwraps twice: outer `data` field in `doRequest` (`internal/client/client.go:28-33`), inner `roles` wrapper in `ListRoles` (`internal/client/role.go:118-120`).
- Match: sequential scan, `r.Name == data.Name` — **exact, case-sensitive** (`:84`). First match wins silently (`:88-89` returns); duplicates are ambiguous.
- On match: `id` and `description` set from the role (`:85-87`); `org_id`/`name` pass through from config unchanged.

## Pitfalls

- Match is case-sensitive: `name = "admin"` vs API `Admin` fails with title `Role not found`, message `Could not find role with name %q in organization %q` (`:92`) — no normalization despite the docs' capitalized `"Admin"` example.
- API failure surfaces as title `Error listing roles` wrapping `API error (500): <body>` / `API failure: <msg>` — same generic `doRequest` conversion as every other object.
- Mis-typed `Configure` yields `Unexpected Data Source Configure Type` / `Expected *client.Client, got: %T` (`:64`).
- TypeName collision: this data source builds `pangolin_role` (`:31`) and the resource builds the same (`provider/resource_role.go:39`), registered at `provider/provider.go:91` and `:107`. The repo compiles and ships this way; treat the pair as latent and check behavior before assuming both are usable in one plan.
- No acceptance tests exist for this data source — `provider/data_source_role_test.go` is absent (only the resource has `resource_role_test.go`).
- Unlike the resource's Read/Update/Delete (bare `/role/{id}`), this object *is* org-scoped — it goes through `ListRoles`.
- Docs (`docs/data-sources/role.md`) match the schema exactly; example is valid (`:15-24`).

## References

- `reference/internals.md` — full attribute table with line ranges, Read flow and envelope unwraps, every literal AddError, wire fields, docs/tests inventory, all cited `path:line`.

## See also

- `pangolin-role` — the `resource "pangolin_role"` form (managed lifecycle, `org_id/role_id` import).
- `pangolin-site-data-source` — sibling name-resolution data source; same voice.
- `pangolin-target` — targets reference roles; ids resolved by this object feed those.
