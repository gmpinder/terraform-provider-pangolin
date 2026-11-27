# pangolin_role resource internals

All citations are workspace-relative `path:line`.

## Registration and TypeName

- Provider TypeName `pangolin` at `provider/provider.go:33`.
- TypeName built at `provider/resource_role.go:38`: `resp.TypeName = req.ProviderTypeName + "_role"`.
- Factory `NewRoleResource` at `provider/resource_role.go:22-24`; markers `resource.Resource` and `resource.ResourceWithImportState` at `:19-20`; struct `roleResource` holds `client *client.Client` (`:26-28`, field at `:27`).
- Registered in `Resources()` at `provider/provider.go:91` (`Resources()` spans `:86-96`).
- The data source `NewRoleDataSource` is registered in `DataSources()` at `provider/provider.go:100` and also builds TypeName `pangolin_role` (`provider/data_source_role.go:31`) — same TypeName in both namespaces.

## Model struct and attribute table (`provider/resource_role.go`)

Model struct `roleResourceModel` at `:30-35`. Schema function `:41-69`; `Attributes:` opens at `:44`; top-level `MarkdownDescription: "Manages an organization role."` at `:43`.

| tfsdk | Go field | Type call | req/computed | constraints / plan modifiers | lines |
|---|---|---|---|---|---|
| `id` | `ID types.Int64` (`:31`) | `schema.Int64Attribute` (`:45`) | Computed (`:46`) | `UseStateForUnknown()` (`:48-50`) | 45-51 |
| `org_id` | `OrgID types.String` (`:32`) | `schema.StringAttribute` (`:52`) | Required (`:53`) | `RequiresReplace()` (`:55-57`) | 52-58 |
| `name` | `Name types.String` (`:33`) | `schema.StringAttribute` (`:59`) | Required (`:60`) | none | 59-62 |
| `description` | `Description types.String` (`:34`) | `schema.StringAttribute` (`:63`) | Optional (`:64`) | none | 63-66 |

No validators, defaults, or `OneOf` sets exist in this schema.

## Operations and client endpoints (`internal/client/role.go`)

- Create: provider call `CreateRole(data.OrgID...)` at `provider/resource_role.go:98` (function `:85-107`); client `CreateRole` at `:15-24`, `doRequest("PUT", ...)` at `:16-17`, path `fmt.Sprintf("/org/%s/role", orgID)` at `:16`. Body: marshaled whole `client.Role` struct (`ID` omitted when 0 via `omitempty`).
- Read: provider call `GetRole(data.OrgID..., int(data.ID...))` at `provider/resource_role.go:117` (function `:109-127`); client `GetRole` at `:26-35`, GET at `:27-28`, path `fmt.Sprintf("/role/%d", roleID)` at `:27` — `orgID` parameter never used.
- Update: provider call `UpdateRole(..., int(state.ID...))` at `provider/resource_role.go:143` (function `:129-151`), response discarded (`_`); client `UpdateRole` at `:37-50`, POST at `:43`, path `/role/%d` at `:38`; body is a hand-built map `{ "name": ..., "description": ... }` at `:39-42`, not the marshaled struct. `orgID` unused.
- Delete: provider call `DeleteRole` at `provider/resource_role.go:161` (function `:153-166`); client `DeleteRole` at `:52-61`, DELETE at `:59`, path `/role/%d` at `:53`; `orgID` unused; sends body (below).
- `ListRoles` at `:63-74`, GET `/org/%s/roles` (plural) at `:64` — used only by the data source (`provider/data_source_role.go:77`).

## Wire fields (`internal/client/role.go`)

- Marshal struct `Role` at `:9-13`: `ID int` → `json:"roleId,omitempty"` (`:10`), `Name` → `json:"name"` (`:11` — no `omitempty`, so Create always sends `"description"` too at `:12`... note `Description` maps to `json:"description"`).
- List envelope: wrapper `struct { Roles []Role `json:"roles"` }` at `:69-71`.
- Update body keys: `"name"` (`:40`), `"description"` (`:41`). Delete body key: `"roleId"` (`:57`).
- Envelope fields parsed in `doRequest`, `internal/client/client.go:28-33`: `data`, `success`, `error`, `message`.

## The delete workaround (verbatim, `internal/client/role.go:54-58`)

```go
// Workaround: Pangolin requires a replacement role ID for users in the deleted role.
// We use ID 2 (Member) which is standard in a fresh org.
body := map[string]interface{}{
    "roleId": "2",
}
```

The DELETE always sends `{"roleId": "2"}` (string value) reassigning users of the deleted role to role ID 2 ("Member"). Type inconsistency: `Role.ID` marshals `roleId` as int (`:10`) but the workaround sends a string. Orgs without a Member role at id 2 have undefined behavior.

## ID semantics

- Create: `data.ID = types.Int64Value(int64(created.ID))` at `provider/resource_role.go:104`; `created` is the unmarshaled response of `CreateRole` (`internal/client/role.go:21-23`), fed by wire field `roleId` (`:10`).
- Read: provider never re-sets `id`; it stays from state (`req.State.Get` at `provider/resource_role.go:112`). `GetRole`'s unmarshaled `Role.ID` is discarded — only `role.Name` (`:123`) and `role.Description` (`:124`) are re-read.
- Update: `data.ID = state.ID` at `provider/resource_role.go:149` — redundant, `req.Plan.Get` (`:132`) already carries `id`.

## Read behavior on missing role

State removal, not hard failure. `provider/resource_role.go:120` branches on `client.IsNotFound(err)`: `tflog.Warn` "Role %d of org %s was deleted out-of-band, removing it from state" (`:130-138`, message at `:133`, structured ids `role_id`/`org_id`) then `resp.State.RemoveResource(ctx)` (`:139`). Only other failures add title `"Error reading role"` (`:142`). The signal comes from `doRequest`, `internal/client/client.go:89-91`:

```go
if resp.StatusCode == 404 {
    return nil, &NotFoundError{Status: resp.StatusCode, Body: string(respBody)}
}
```

`NotFoundError` (`internal/client/client.go:39-45`) and `IsNotFound` (`:55-58`) distinguish "not found" without text matching; other non-2xx still yield `API error (%d): %s` (`:93-95`) and envelope failure `API failure: %s` (`:102-104`).

## ImportState (`provider/resource_role.go:168-191`)

- Comment at `:169` states format `org_id/role_id`; split at `:170` (`strings.Split(req.ID, "/")`).
- Shape error at `:172-178`: title `"Unexpected Import Identifier"`, message `Expected import identifier with format: org_id/role_id. Got: %q` (`:175`).
- Integer parse of the second part at `:180-187` (`strconv.ParseInt(idParts[1], 10, 64)`); error at `:183-185`: same title, message `Expected role_id to be an integer. Got: %q`.
- Sets `path.Root("org_id")` at `:189` and `path.Root("id")` at `:190`; `name`/`description` filled by the framework's follow-up Read.

## Literal error strings (AddError titles, `provider/resource_role.go`)

- `:97` (Create) `Error creating role`. `:118` `Error reading role`. `:145` `Error updating role`. `:162` `Error deleting role`.
- `:174` and `:183` both `Unexpected Import Identifier` (messages at `:175`, `:184`).
- (Titles line-numbered from the AddError calls; see functions above for the exact call sites.)

## Delete idempotency

Idempotent for not-found: `provider/resource_role.go:186-188` returns quietly on `client.IsNotFound(err)`; other failures add `Error deleting role` (`:190`).

## Other behaviors / bugs

- Dead parameter: `orgID` unused in `GetRole`/`UpdateRole`/`DeleteRole` (`internal/client/role.go:26`, `:37`, `:52`) — Read/Update/Delete are not org-scoped; a wrong `org_id` attribute value silently no-ops on those requests. Only `CreateRole` uses it (`:16`).
- Path naming asymmetry: Create `/org/%s/role` (singular, `:16`); List `/org/%s/roles` (plural, `:64`); Read/Update/Delete bare `/role/%d` (`:27`, `:38`, `:53`).
- Body-marshaling asymmetry: Create marshals the whole `Role` struct; Update sends a hand-built map (`:39-42`); Delete sends the hardcoded replacement body (`:56-58`).
- Read never refreshes `id` from the server (see ID semantics).
- Naming: tfsdk attr `id`, import token `role_id`, wire field `roleId` — three spellings.

## Acceptance tests (`provider/resource_role_test.go`)

- Single test `TestAccRole_Basic` at `:10-35`; `PreCheck: testAccPreCheck(t)` at `:12` — defined in `provider/test_utils_test.go:25-32`, which `t.Fatalf("API unreachable or invalid credentials: %v", err)` (`:30`) on a failed `ListSites` probe (`:28`). No explicit `TF_ACC` skip line in this file.
- Step 1 ("Create and Read testing", comment `:15`): asserts `name` = `Test Role` (`:19`), `description` = `Test Description` (`:20`), `id` set (`:21`) on `pangolin_role.test`.
- Step 2 ("Update and Read testing", comment `:24`): asserts `name` = `Updated Role` (`:28`), `description` = `Updated Description` (`:29`); no `id` re-check.
- No import step; no `org_id` change (RequiresReplace path untested); destroy is now asserted: `TestAccRole_Disappears` (`:89`) with out-of-band delete via `testAccDeleteOutOfBand` (`:105`) and `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_role", testAccCheckRoleGone)` (`:118`).
- Config helper `testAccRoleConfig(name, description string)` at `:37-50`: declares only a `provider "pangolin"` block (`:39-42`, `base_url = %[1]q`, `token = %[2]q`) and the role under test (`:44-48`, `org_id = %[3]q`, `name = %[4]q`, `description = %[5]q`), formatted with `testURL, testToken, testOrgID` (`:49`). Constants `testOrgID = "test-tf"` (`provider/test_utils_test.go:12`), `testURL = "http://localhost:3003/v1"` (`:16`).

## Docs vs code (`docs/resources/role.md`)

- Example (`:15-21`) uses `org_id = "your-org-id"`, `name`, `description` — matches the schema.
- Generated attribute list (`:24-37`) matches requiredness and types exactly; no missing/misnamed attributes.
- No `## Import` section despite `ImportState` implemented — file ends at `:37`.
- Plan modifiers invisible in docs: `org_id` RequiresReplace (`provider/resource_role.go:56`) and `id` UseStateForUnknown (`:49`) are not surfaced; tfplugindocs does not render those fields.
