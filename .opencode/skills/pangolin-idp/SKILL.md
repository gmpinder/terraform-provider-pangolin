---
name: pangolin-idp
description: Terraform `resource "pangolin_idp"` — `provider/resource_idp.go`, the broken `IdpPost` struct, `Error updating Idp`, `redirect_url`, mapping defaults.
metadata:
  provider-object: pangolin_idp (resource form)
---

# pangolin_idp resource

Manages a **global** OIDC identity provider: trade `client_id`/`client_secret` at `auth_url`/`token_url`, then map signed-in users with the JMES-style `identifier_path`/`email_path`/`name_path` and the two `default_*_mapping` strings. Implemented in `provider/resource_idp.go`, registered in `Resources()` at `provider/provider.go:94`. No IDP data source — `DataSources()` (`provider/provider.go:98`) registers only role and site.

## Attributes

- Required, each `LengthAtLeast(1)`: `name`, `client_id`, `client_secret` (`Sensitive: true` `:82`), `auth_url`, `token_url`, `identifier_path`, `scopes` (one space-separated string).
- Optional, **no validator**: `email_path`, `name_path` (described "nullable", `:111`, `:115`).
- Optional+Computed, defaulted: `auto_provision` (`false` `:127`), `variant` (`"oidc"`, `OneOf("oidc","google","azure")` `:136`), `default_role_mapping` (`"'Member'"` `:142`), `default_org_mapping` (`"'{{orgId}}'"` `:148`) — the quotes are part of the value, as the server seeds them.
- Computed-only: `id` (Int64, wire key `idpId`), `redirect_url` (server-generated, never re-read).

## Operations and endpoints

- Create is **two calls**: `PUT /idp/oidc` (`internal/client/idp.go:42-:43`) sends everything except the mappings, then `POST /idp/{id}/oidc` (`:215`) applies only `defaultRoleMapping`/`defaultOrgMapping` — the create body has no such fields (`openapi.yaml:7513-:7548`).
- Read: `GET /idp/{id}` (`:231`) decodes the **nested** `{idp, idpOidcConfig}` (`internal/client/idp.go:36-:37`), reassigns 14 of 15 fields (`:237-:250`, `redirect_url` untouched), and **panics** on a row with no `idpOidcConfig`.
- Update: `POST /idp/{id}/oidc` (`:283`), response discarded. Delete: `DELETE /idp/{id}` (`:300`).
- Import identifier: bare integer (`strconv.ParseInt` `:308`), seeding only `id` (`:316`).
- One acceptance test, `TestAccIDPOidc_Basic` (`provider/resource_idp_test.go:11`): create, then update `name`/`scopes`; it asserts no computed field.

## Pitfalls

- **The construct does not build.** `IdpPost` (`internal/client/idp.go:30-:33`) declares its two members as bare names — no type, no `json:` key — while Create/Update write `Idp:`/`IdpOidcConfig:` designators (`:181-:197`, `:263-:281`), so `go build`, `make docs` and `make test-acc` all fail. Restoring it as a mirror of `IdpGet` (`:36-:37`) is only half the fix: both request bodies are **flat** and forbid extra properties (`openapi.yaml:7557`, `:7643`), so nested wrapper keys 400.
- **Create is not atomic**: the mapping POST adds `"Error updating Idp"` (`:218`) and never `return`s, so an IdP left on server defaults is written to state anyway (`:221`) and the next `Read` reports nothing.
- **`redirect_url` is a create-time snapshot**: assigned only from the create response (`:206`) and absent from the Read assignments (`:237-:250`) — upstream never returns it on `GET /idp/{id}`, so an imported IdP reads it unset.
- **404 tolerance now present**: `Read` removes state with a `tflog.Warn` ("IdP %d was deleted out-of-band, removing it from state" with structured ids, `provider/resource_idp.go:234-:251`) and `Delete` returns quietly on not-found (`:323`); `Update` still fails on a 404 (`API error (404): IdP not found`).
- **Optional paths never clear**: `email_path`/`name_path` ship as nil `omitempty` pointers (`internal/client/idp.go:24-:25`) and the update skips keys the body omitted, so deleting one from config leaves it server-side — the next Read restores it and the diff never converges.
- **Nothing consumes an IDP id**: `sso` on `pangolin_resource` (`provider/resource_resource.go:222`) gates `roles`/`users` but stores no IdP id, and `default_role_mapping` matches roles by name rather than `pangolin_role.id`. The `skipToIdpId` and org-policy endpoints have no client function — IDP is manage-only today.
- **`tags` and `sessionRevalidation` are invisible**: neither has an attribute, and `sessionRevalidation` is absent from this repo's captured spec, so out-of-band values never show as drift.

## References

- `reference/internals.md` — attribute/schema map, per-operation flow, literal error strings, wire keys vs upstream DB columns, endpoint/spec comparison, docs and test drift; all cited `path:line`.

## See also

- `pangolin-resource` — `sso` gates `roles`/`users` but carries no IdP id.
- `pangolin-role` — `default_role_mapping` names a role in prose; ids are never linked.
