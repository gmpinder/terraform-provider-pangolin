---
name: pangolin-idp
description: Terraform `resource "pangolin_idp"` — `resource_idp.go`, the embedded `IdpPost` flat body, `email_path`/`name_path` settle guards, `Error updating Idp`, `Error reading IdP` null guards, mapping defaults.
metadata:
  provider-object: pangolin_idp (resource form)
---

# pangolin_idp resource

Manages a **global** OIDC identity provider: trade `client_id`/`client_secret` at `auth_url`/`token_url`, then map users with the JMES-style paths and the two `default_*_mapping` strings. Implemented in `provider/resource_idp.go`, registered at `provider/provider.go:94`; no IDP data source (`DataSources()`, `:102`).

## Attributes

- Required, each `LengthAtLeast(1)`: `name`, `client_id`, `client_secret` (`Sensitive: true` `:83`), `auth_url`, `token_url`, `identifier_path`, `scopes` (space-separated string).
- Optional+Computed, **no Default**: `email_path` (`:110-114`), `name_path` (`:115-119`). Create settles an unknown to null (`:187-192`), Update settles from prior state (`:329-334`), so the keys are omitted instead of marshalling as `""`.
- Optional+Computed, defaulted: `auto_provision` (`false` `:130`), `variant` (`"oidc"`, `OneOf("oidc","google","azure")` `:139`), `default_role_mapping` (`"'Member'"` `:145`), `default_org_mapping` (`"'{{orgId}}'"` `:151`) — the quotes are part of the value.
- Computed-only: `id` (Int64, wire key `idpId`), `redirect_url` (server-generated, never re-read).

## Operations and endpoints

- Create is **two calls**: `PUT /idp/oidc` (`internal/client/idp.go:42-44`) sends everything except the mappings; `POST /idp/{id}/oidc` (`:66-68`) then applies only `defaultRoleMapping`/`defaultOrgMapping` (create body lacks them, `openapi.yaml:28944-29006`). `IdpPost` (`internal/client/idp.go:31-34`) **embeds** `Idp`/`IdpOidcConfig`; Go JSON-promotes them into the flat body both endpoints demand.
- Read: `GET /idp/{id}` (`:54-56`) decodes the **nested** `{idp, idpOidcConfig}` (`IdpGet` `:36-39`); nil guards (§Pitfalls) run before the 14-of-15 field reassignments (`:300-313`, `redirect_url` untouched).
- Update: `POST /idp/{id}/oidc` (`:66-68`), response discarded. Delete: `DELETE /idp/{id}` (`:78-80`). Import: bare integer (`:385`), seeds only `id` (`:393`).

## Pitfalls

- **Create is not atomic**: the mapping POST adds `"Error updating Idp"` (`:231`) and never `return`s, so an IdP left on server defaults is written to state anyway (`:234`).
- **Read null-deref — fixed (2026-12-12)**: nil guards at `:276-284`/`:286-297` raise `Error reading IdP` on a missing `idp` or null `idpOidcConfig` instead of panicking — error, not remove, so a non-OIDC import is never silently recreated; the null-config state is API-unreachable, hence untested. Messages, spec anchors, reasoning: `reference/internals.md` §Read flow, §Literal error strings.
- **`redirect_url` is a create-time snapshot**: assigned from the create response (`:219`), never reassigned by Read (`:300-313`) — upstream never returns it, so an imported IdP reads it unset.
- **The `email_path`/`name_path` wire shape is strict, and deletion cannot clear**: write bodies forbid explicit null, GET returns them required-nullable, and storage seeds `"email"`/`"name"` when omitted (live observation, not spec). Deleting an attribute makes Update resend the prior state (`:329-334`) — the plan converges, but the value stays server-side. Spec anchors and the full wire record: `reference/internals.md` §email_path/name_path; the `""` caveat: §Update flow.
- **404 tolerance present**: `Read` removes state with a `tflog.Warn` (`:246-264`), `Delete` returns quietly (`:375-378`); `Update` still fails on a 404 (`API error (404): IdP not found`).
- **Nothing consumes an IDP id**: `sso` on `pangolin_resource` (`provider/resource_resource.go:513`) gates `roles`/`users` but stores no IdP id; `skipToIdpId` and the org-policy endpoints have no client function — IDP is manage-only today.
- **`tags` and `sessionRevalidation` have no attribute**, though both are now in the captured spec (`openapi.yaml:28993-28996`, `:29255-29269`).

## References

- `reference/internals.md` — attribute/schema map, per-operation flow, literal error strings, endpoint/spec comparison, docs and test drift; all cited `path:line`.

## See also

- `pangolin-resource` — `sso` gates `roles`/`users` but carries no IdP id.
- `pangolin-role` — `default_role_mapping` names a role in prose; ids are never linked.