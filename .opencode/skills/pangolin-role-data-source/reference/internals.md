# pangolin_role data source internals

All citations are workspace-relative `path:line`, from direct reads.

## Registration and TypeName

- Provider TypeName `pangolin` at `provider/provider.go:33`.
- TypeName built at `provider/data_source_role.go:31`: `resp.TypeName = req.ProviderTypeName + "_role"`.
- Marker `var _ datasource.DataSource = &roleDataSource{}` at `provider/data_source_role.go:13` — plain `DataSource`, no `DataSourceWithSearch`/`ListOptions` variant.
- Factory `NewRoleDataSource` at `:15-17`; struct `roleDataSource` holds `client *client.Client` (`:19-21`).
- Registered in `DataSources()` at `provider/provider.go:107` (`DataSources()` spans `:105-:111`, re-anchored 2026-12-17).
- Collision: the resource registers `NewRoleResource,` in `Resources()` at `provider/provider.go:91` and also builds TypeName `pangolin_role` (`provider/resource_role.go:39`). Both registrations ship in this repo; one explore read holds that they coexist via separate namespaces, another that Terraform core rejects the duplicate type name — unresolved; verify experimentally before relying on either.

## Model struct and attribute table (`provider/data_source_role.go`)

Model struct `roleDataSourceModel` at `:23-28`: `ID types.Int64` (`:24`), `OrgID types.String` (`:25`), `Name types.String` (`:26`), `Description types.String` (`:27`). Schema function at `:34-56`; top `MarkdownDescription: "Fetch an organization role by name."` at `:36`.

| tfsdk | Go field | Type call | kind | description (verbatim) | lines |
|---|---|---|---|---|---|
| `id` | `ID` (`:24`) | `schema.Int64Attribute` (`:38`) | Computed (`:39`) | `The ID of the role.` | 38-41 |
| `org_id` | `OrgID` (`:25`) | `schema.StringAttribute` (`:42`) | Required (`:43`) | `The ID of the organization.` | 42-45 |
| `name` | `Name` (`:26`) | `schema.StringAttribute` (`:46`) | Required (`:47`) | `The name of the role.` | 46-49 |
| `description` | `Description` (`:27`) | `schema.StringAttribute` (`:50`) | Computed (`:51`) | `The description of the role.` | 50-53 |

No `SearchBlock`, `filters`, validators, defaults, or sensitive flags anywhere in the schema.

## Read flow (`provider/data_source_role.go:70-93`)

- `:71` `var data roleDataSourceModel`; inputs read from **`req.Config`** at `:73` (`req.Config.Get`), early-return guard `:74-75`.
- `:77` `roles, err := d.client.ListRoles(data.OrgID.ValueString())` — the only client call this data source makes.
- `:78-81` failure wrap: title `"Error listing roles"`, message `err.Error()`.
- Envelope, outer layer: `doRequest` unmarshals `{ "data": ... }` — struct at `internal/client/client.go:28-33`, unmarshal at `:68-71`, returns `apiResp.Data` at `:77`.
- Envelope, inner layer: anonymous wrapper `struct { Roles []Role `json:"roles"` }` at `internal/client/role.go:118-120` (field at `:119`), unmarshal at `:121`, `return wrapper.Roles, err` at `:122`.
- `ListRoles` request: `GET /org/%s/roles` (plural, org-scoped) — `internal/client/role.go:112-114` (path `fmt.Sprintf` at `:113`, `doRequest("GET", path, nil)` at `:114`).
- Match loop `:83-90`: `for _, r := range roles` (`:83`); `if r.Name == data.Name.ValueString()` (`:84`) — Go `==`, exact and case-sensitive; on hit sets `data.ID = types.Int64Value(int64(r.ID))` (`:85`), `data.Description = types.StringValue(r.Description)` (`:86`), `resp.State.Set` at `:87`, then `return` at `:89` — first match wins, no ambiguity diagnostic.
- `data.OrgID`/`data.Name` are never re-set after the match; they pass through from `req.Config.Get` (`:73`).
- No-match: `:92` `AddError("Role not found", fmt.Sprintf("Could not find role with name %q in organization %q", data.Name.ValueString(), data.OrgID.ValueString()))`.

## Wire fields (`internal/client/role.go`)

- Marshal struct `Role` at `:9-13`: `ID int` → `json:"roleId,omitempty"` (`:10`) — this is the JSON field feeding `id` here (unmarshal direction); `Name` → `json:"name"` (`:11`); `Description` → `json:"description"` (`:12`).
- `roleId` carries `omitempty` (outbound-only quirk; Read here only unmarshals).
- Client functions `GetRole` (`:26-35`) and `UpdateRole` (`:37-50`) belong to the resource, not this data source.

## Literal diagnostics (`provider/data_source_role.go`)

Only two `AddError` sites in the file:
- `:64` title `"Unexpected Data Source Configure Type"`, message `Expected *client.Client, got: %T` (`fmt` of `req.ProviderData`).
- `:92` title `"Role not found"`, message per above.

Non-AddError diagnostic paths: `:73` (`req.Config.Get` append) and `:79` (`ListRoles` err wrapped under `Error listing roles`). No custom missing-input validation — schema `Required: true` (`:43`/`:47`) is enforced by the framework.

## API failure propagation

Same generic path as every other object: `internal/client/client.go:64-66` converts non-2xx to `API error (%d): %s` (raw un-trimmed body); `internal/client/client.go:73-75` converts envelope `success:false` to `API failure: %s` (`apiResp.Message`). This data source re-wraps either under title `Error listing roles` (`:79`). No not-found distinction is possible.

## Search/List support

`data_source_role.go` implements only `Metadata` (`:30`), `Schema` (`:34`), `Configure` (`:58-68`), `Read` (`:70`) — full-file read, `:1-93`; no `Search`/`List` methods. Filtering is fully client-side over the unfiltered role list.

## Tests

- `provider/data_source_role_test.go` does **not** exist (glob `**/*data_source_role_test*`: no files; `provider/*role*` yields only `resource_role.go`, `data_source_role.go`, `resource_role_test.go`).
- Test scaffolding exists and is unused by this object: `testAccProtoV6ProviderFactories` (`provider/test_utils_test.go:20-23`), `testAccPreCheck` (`:25-32`, `t.Fatalf("API unreachable or invalid credentials: %v", err)` at `:30` after a `ListSites` probe at `:28`).

## Docs vs code (`docs/data-sources/role.md`)

- Example at `:15-24` (copied from `examples/data-sources/pangolin_role/data-source.tf:1-8`): `data "pangolin_role" "admin"` with `org_id = "your-org-id"`, `name = "Admin"`, plus an `output` block echoing `data.pangolin_role.admin.id` (`:22`). Valid against the schema — top-level attrs, no search block.
- Schema sections at `:29-37`: Required `name` (`:31`), `org_id` (`:32`); Read-Only `description` (`:36`), `id` (`:37`) — fully consistent, no missing or misnamed attributes.
- Only soft discrepancy: the example's capitalized `"Admin"` invites a case-insensitive reading, while matching is `==` (`:84`).

## Unusual / notes

- Case-sensitive match with capitalized doc example (`:84` vs docs `:18`).
- First-wins duplicate handling with no diagnostic (`:88`+`:89`).
- Org-scoped here (`GET /org/{org}/roles`) while the resource's Read/Update/Delete are bare `/role/{id}` — different path families for the same logical object.
- `Configure` body is boilerplate-identical to the resource's (`resource_role.go:71-83`) — normal framework pattern.
- Related client-side behavior, not on this object's path: `DeleteRole` (`internal/client/role.go:52-:110`) resolves its replacement per-org — `ListRoles(orgID)` at `:57`, prefers `Member` then `Guest` by name (`:71-:85`), falls back to the lowest `roleId` excluding `Owner` and `Admin` (`:86-:97`), fails loudly if none (`:99`), and sends the resolved id as a JSON integer (`"roleId": replacementID` `:106`); the old hardcoded `"roleId": "2"` string is gone.
