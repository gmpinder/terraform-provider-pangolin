# pangolin_role resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- Provider TypeName `pangolin` at `provider/provider.go:33`.
- TypeName built at `provider/resource_role.go:39`: `resp.TypeName = req.ProviderTypeName + "_role"`.
- Factory `NewRoleResource` at `provider/resource_role.go:23-25`; markers `resource.Resource` and `resource.ResourceWithImportState` at `:20-21`; struct `roleResource` holds `client *client.Client` (`:27-29`, field at `:28`).
- Registered in `Resources()` at `provider/provider.go:91` (`Resources()` spans `:86-103`, re-anchored 2026-12-17).
- The data source `NewRoleDataSource` is registered in `DataSources()` at `provider/provider.go:107` and also builds TypeName `pangolin_role` (`provider/data_source_role.go:31`) — same TypeName in both namespaces.

## Model struct and attribute table (`provider/resource_role.go`)

Model struct `roleResourceModel` at `:31-36`. Schema function `:42-70`; `Attributes:` opens at `:45`; top-level `MarkdownDescription` at `:44` — the long-form intro ("Manages a Pangolin organization role: an access group the platform identity checks name against ...", rewritten 2026-12-24; format: `provider-schema-descriptions` skill).

| tfsdk | Go field | Type call | req/computed | constraints / plan modifiers | lines |
|---|---|---|---|---|---|
| `id` | `ID types.Int64` (`:32`) | `schema.Int64Attribute` (`:46`) | Computed (`:47`) | `UseStateForUnknown()` (`:49-51`) | 46-52 |
| `org_id` | `OrgID types.String` (`:33`) | `schema.StringAttribute` (`:53`) | Required (`:54`) | `RequiresReplace()` (`:56-58`) | 53-59 |
| `name` | `Name types.String` (`:34`) | `schema.StringAttribute` (`:60`) | Required (`:61`) | none | 60-63 |
| `description` | `Description types.String` (`:35`) | `schema.StringAttribute` (`:64`) | Optional (`:65`) | none | 64-67 |

No validators, defaults, or `OneOf` sets exist in this schema.

## Operations and client endpoints (`internal/client/role.go`)

- Create: provider call `CreateRole(data.OrgID...)` at `provider/resource_role.go:99` (function `:86-108`); client `CreateRole` at `:15-24`, `doRequest("PUT", ...)` at `:16-17`, path `fmt.Sprintf("/org/%s/role", orgID)` at `:16`. Body: marshaled whole `client.Role` struct (`ID` omitted when 0 via `omitempty`).
- Read: provider call `GetRole(data.OrgID..., int(data.ID...))` at `provider/resource_role.go:118` (function `:110-150`); client `GetRole` at `:26-35`, GET at `:27-28`, path `fmt.Sprintf("/role/%d", roleID)` at `:27` — `orgID` parameter never used.
- Update: provider call `UpdateRole(..., int(state.ID...))` at `provider/resource_role.go:166` (function `:152-174`), response discarded (`_`); client `UpdateRole` at `:37-50`, POST at `:43`, path `/role/%d` at `:38`; body is a hand-built map `{ "name": ..., "description": ... }` at `:39-42`, not the marshaled struct. `orgID` unused.
- Delete: provider call `DeleteRole` at `provider/resource_role.go:184` (function `:176-193`); client `DeleteRole` at `:52-:110`, DELETE at `:108`, path `/role/%d` at `:102`; `orgID` now used for the replacement lookup (below).
- `ListRoles` at `:112-:123`, path `/org/%s/roles` (plural) at `:113`, GET at `:114` — used by the data source (`provider/data_source_role.go:77`) and by `DeleteRole` (`:57`).

## Wire fields (`internal/client/role.go`)

- Marshal struct `Role` at `:9-13`: `ID int` → `json:"roleId,omitempty"` (`:10`), `Name` → `json:"name"` (`:11` — no `omitempty`, so Create always sends `"description"` too at `:12`... note `Description` maps to `json:"description"`).
- List envelope: wrapper `struct { Roles []Role `json:"roles"` }` at `:118-120`.
- Update body keys: `"name"` (`:40`), `"description"` (`:41`). Delete body key: `"roleId"` (`:106`).
- Envelope fields parsed in `doRequest`, `internal/client/client.go:28-33`: `data`, `success`, `error`, `message`.

## Delete replacement resolution (verbatim, `internal/client/role.go:52-:110`)

```go
// Pangolin requires a replacement role ID for users in the deleted role
// (DELETE /role/{roleId} takes {roleId} in the body). Look it up per-org
// instead of hardcoding an ID: prefer the role named "Member", otherwise
// fall back to the lowest roleId that is not the role being deleted.
roles, err := c.ListRoles(orgID)
if err != nil {
	// A failed lookup must not masquerade as "role gone": the provider's
	// Delete handler swallows any NotFoundError, so only the DELETE's own
	// 404 may stay typed as NotFoundError.
	return fmt.Errorf("role lookup failed: %s", err.Error())
}
...
	// Prefer benign roles by name (Member, then Guest) before any id-based fallback.
	for _, name := range []string{"Member", "Guest"} {
...
	// Fall back to the lowest roleId whose name is not Owner or Admin.
	for _, r := range roles {
		if r.ID == roleID || r.Name == "Owner" || r.Name == "Admin" {
...
	// The spec declares the DELETE /role/{roleId} body as roleId: type integer
	// with additionalProperties: false, so send the id as a JSON integer.
body := map[string]interface{}{
	"roleId": replacementID,
}
```

`DeleteRole` resolves the replacement per-org: `ListRoles(orgID)` (`:57`, function `:112-:123`, GET `/org/{org}/roles` at `:114`), wrapping any lookup failure as `role lookup failed: %s` (`:62`) so a roles-list 404 cannot masquerade as role-gone through the Delete handler's `IsNotFound` swallow; it prefers benign roles by name `Member` then `Guest` (`:71-:85`), else falls back to the lowest `roleId` excluding `Owner` and `Admin` (`:86-:97`); with no candidate it fails loudly — `no replacement role found in organization %s; cannot delete role %d without one` (`:99`) — and never issues the DELETE. The type inconsistency is now closed: `Role.ID` marshals `roleId` as int (`:10`) and the body sends the resolved id as a JSON integer (`"roleId": replacementID`, `:106`), matching the spec's `roleId: type integer`.

## ID semantics

- Create: `data.ID = types.Int64Value(int64(created.ID))` at `provider/resource_role.go:105`; `created` is the unmarshaled response of `CreateRole` (`internal/client/role.go:21-23`), fed by wire field `roleId` (`:10`).
- Read: provider never re-sets `id`; it stays from state (`req.State.Get` at `provider/resource_role.go:113`). `GetRole`'s unmarshaled `Role.ID` is discarded — only `role.Name` (`:146`) and `role.Description` (`:147`) are re-read.
- Update: `data.ID = state.ID` at `provider/resource_role.go:172` — redundant, `req.Plan.Get` (`:155`) already carries `id`.

## Read behavior on missing role

State removal, not hard failure. `provider/resource_role.go:120` branches on `client.IsNotFound(err)`: `tflog.Warn` "Role %d of org %s was deleted out-of-band, removing it from state" (`:130-138`, message at `:133`, structured ids `role_id`/`org_id`) then `resp.State.RemoveResource(ctx)` (`:139`). Only other failures add title `"Error reading role"` (`:142`). The signal comes from `doRequest`, `internal/client/client.go:89-91`:

```go
if resp.StatusCode == 404 {
    return nil, &NotFoundError{Status: resp.StatusCode, Body: string(respBody)}
}
```

`NotFoundError` (`internal/client/client.go:39-45`) and `IsNotFound` (`:55-58`) distinguish "not found" without text matching; other non-2xx still yield `API error (%d): %s` (`:93-95`) and envelope failure `API failure: %s` (`:102-104`).

## ImportState (`provider/resource_role.go:195-218`)

- Comment at `:196` states format `org_id/role_id`; split at `:197` (`strings.Split(req.ID, "/")`).
- Shape error at `:199-204`: title `"Unexpected Import Identifier"`, message `Expected import identifier with format: org_id/role_id. Got: %q` (`:202`).
- Integer parse of the second part at `:207-214` (`strconv.ParseInt(idParts[1], 10, 64)`); error at `:209-212`: same title, message `Expected role_id to be an integer. Got: %q`.
- Sets `path.Root("org_id")` at `:216` and `path.Root("id")` at `:217`; `name`/`description` filled by the framework's follow-up Read.

## Literal error strings (AddError titles, `provider/resource_role.go`)

- `:101` (Create) `Error creating role`. `:142` `Error reading role`. `:168` `Error updating role`. `:190` `Error deleting role`.
- `:201` and `:210` both `Unexpected Import Identifier` (messages at `:202`, `:211`).
- (Titles line-numbered from the AddError calls; see functions above for the exact call sites.)

## Delete idempotency

Idempotent for not-found: `provider/resource_role.go:186-188` returns quietly on `client.IsNotFound(err)`; other failures add `Error deleting role` (`:190`).

## Other behaviors / bugs

- Dead parameter: `orgID` unused in `GetRole`/`UpdateRole` (`internal/client/role.go:26`, `:37`) — Read/Update are not org-scoped; a wrong `org_id` attribute value silently no-ops on those requests. `CreateRole` uses it (`:16`) and `DeleteRole` (`:52`) now uses it via `ListRoles` (`:57`).
- Path naming asymmetry: Create `/org/%s/role` (singular, `:16`); List `/org/%s/roles` (plural, `:113`); Read/Update/Delete bare `/role/%d` (`:27`, `:38`, `:102`).
- Body-marshaling asymmetry: Create marshals the whole `Role` struct; Update sends a hand-built map (`:39-42`); Delete builds its body from the resolved replacement (`:105-:107`).
- Read never refreshes `id` from the server (see ID semantics).
- Naming: tfsdk attr `id`, import token `role_id`, wire field `roleId` — three spellings.

## Acceptance tests (`provider/resource_role_test.go`)

- Single test `TestAccRole_Basic` at `:13-44`; `PreCheck: testAccPreCheck(t)` at `:19` — defined in `provider/test_utils_test.go:28-35`, which `t.Fatalf("API unreachable or invalid credentials: %v", err)` (`:33`) on a failed `ListSites` probe (`:31`). Explicit `TF_ACC` skip guards at `:14-16` (and `:95-97` in `TestAccRole_Disappears`).
- Step 1 ("Create and Read testing", comment `:22`): asserts `name` = `Test Role` (`:27`), `description` = `Test Description` (`:28`), `id` set (`:29`) on `pangolin_role.test`.
- Step 2 ("Update and Read testing", comment `:32`): asserts `name` = `Updated Role` (`:37`), `description` = `Updated Description` (`:38`); no `id` re-check.
- No import step; no `org_id` change (RequiresReplace path untested); destroy is now asserted: `TestAccRole_Disappears` (`:94`) with out-of-band delete via `testAccDeleteOutOfBand` (`:114`) and `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_role", testAccCheckRoleGone)` (`:127`).
- Config helper `testAccRoleConfig(name, description string)` at `:46-59`: declares only a `provider "pangolin"` block (`:48-51`, `base_url = %[1]q`, `token = %[2]q`) and the role under test (`:53-57`, `org_id = %[3]q`, `name = %[4]q`, `description = %[5]q`), formatted with `testURL, testToken, testOrgID` (`:58`). Constants `testOrgID = "test-tf"` (`provider/test_utils_test.go:15`), `testURL = "http://localhost:3003/v1"` (`:19`).

## Docs vs code (`docs/resources/role.md`)

- Example (`:15-21`) uses `org_id = "your-org-id"`, `name`, `description` — matches the schema.
- Generated attribute list (`:24-37`) matches requiredness and types exactly; no missing/misnamed attributes.
- No `## Import` section despite `ImportState` implemented — file ends at `:37`.
- Plan modifiers invisible in docs: `org_id` RequiresReplace (`provider/resource_role.go:57`) and `id` UseStateForUnknown (`:50`) are not surfaced; tfplugindocs does not render those fields.
