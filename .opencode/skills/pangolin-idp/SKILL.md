---
name: pangolin-idp
description: Terraform `resource "pangolin_idp"` — `resource_idp.go`, the embedded `IdpPost` flat body, `email_path`/`name_path` settle guards, `Error updating Idp`, `Error reading IdP` null guards, mapping defaults.
metadata:
  provider-object: pangolin_idp (resource form)
---

# pangolin_idp resource

Manages a **global** OIDC identity provider: trade `client_id`/`client_secret` at `auth_url`/`token_url`, then map users with the JMES-style paths and the two `default_*_mapping` strings. Implemented in `provider/resource_idp.go`, registered at `provider/provider.go:94`. No IDP data source — `DataSources()` (`provider/provider.go:102`) is role/site/ai-provider only.

## Attributes

- Required, each `LengthAtLeast(1)`: `name`, `client_id`, `client_secret` (`Sensitive: true` `:83`), `auth_url`, `token_url`, `identifier_path`, `scopes` (space-separated string).
- Optional+Computed, **no Default**: `email_path` (`:110-114`), `name_path` (`:115-119`) — "When omitted, the value stored on the server is kept." Create settles an unknown to null (`:187-192`); Update settles it from prior state (`:329-334`), so the keys are omitted instead of marshalling as `""`.
- Optional+Computed, defaulted: `auto_provision` (`false` `:130`), `variant` (`"oidc"`, `OneOf("oidc","google","azure")` `:139`), `default_role_mapping` (`"'Member'"` `:145`), `default_org_mapping` (`"'{{orgId}}'"` `:151`) — the quotes are part of the value, as the server seeds them.
- Computed-only: `id` (Int64, wire key `idpId`), `redirect_url` (server-generated, never re-read).

## Operations and endpoints

- Create is **two calls**: `PUT /idp/oidc` (`internal/client/idp.go:42-44`) sends everything except the mappings; `POST /idp/{id}/oidc` (`:66-68`) then applies only `defaultRoleMapping`/`defaultOrgMapping` (the create body has no such fields, `openapi.yaml:28944-29006`). `IdpPost` (`internal/client/idp.go:31-34`) **embeds** `Idp`/`IdpOidcConfig`; Go JSON-promotes them into the flat body both endpoints demand (`additionalProperties: false`, `openapi.yaml:29006`, `:29120`). Suite green, 2026-12-11.
- Read: `GET /idp/{id}` (`:54-56`) decodes the **nested** `{idp, idpOidcConfig}` (`IdpGet` `:36-39`); two nil guards (`:276-284`, `:286-297`) turn a missing `idp` or a null `idpOidcConfig` into an `Error reading IdP` diagnostic before the 14-of-15 field reassignments (`provider/resource_idp.go:300-313`, `redirect_url` untouched).
- Update: `POST /idp/{id}/oidc` (`:66-68`), response discarded. Delete: `DELETE /idp/{id}` (`:78-80`). Import: bare integer (`:385`), seeds only `id` (`:393`).
- Acceptance tests: `TestAccIDPOidc_Basic` (`provider/resource_idp_test.go:17`) and `TestAccIDPOidc_Disappears` (`:118`, out-of-band delete → recreate, `CheckDestroy` `:153`).

## Pitfalls

- **Create is not atomic**: the mapping POST adds `"Error updating Idp"` (`:231`) and never `return`s, so an IdP left on server defaults is written to state anyway (`:234`).
- **Read null-deref — fixed (2026-12-12)**: nil guards at `:276-284` (nil `idp` → `Error reading IdP`: the response is missing the required `"idp"` object; no hint — the key is spec-required, `openapi.yaml:29357-29358`) and `:286-297` (nil `idpOidcConfig` → `Error reading IdP` naming the import-a-non-OIDC-IdP scenario, with the `terraform state rm <address>` hint; the spec allows null, `openapi.yaml:29301`). Error rather than drop from state — removal would let the next plan silently recreate a fresh OIDC IdP. The null-config state is unreachable through the Integration API (its only IdP create endpoint is `PUT /idp/oidc`), so no acceptance test exercises the guard; it is a defensive crash fix, and the existing IdP tests pin the unchanged OIDC behavior.
- **`redirect_url` is a create-time snapshot**: assigned from the create response (`:219`), never reassigned by Read (`:300-313`) — upstream never returns it, so an imported IdP reads it unset.
- **The `email_path`/`name_path` wire shape is strict, and deletion cannot clear**: write bodies forbid explicit null (`openapi.yaml:28972-28975` + `:29006`, `:29072-29075` + `:29120`); GET returns them as required, nullable keys (`:29333-29340`); observed live (not in the spec): storage seeds `"email"`/`"name"` when they are omitted. Deleting an attribute makes Update resend the prior state (`:329-334`) — the plan converges, but the value stays server-side; explicit `""` semantics are unverified. Details in `reference/internals.md`.
- **404 tolerance present**: `Read` removes state with a `tflog.Warn` ("…deleted out-of-band, removing it from state", `:246-264`), `Delete` returns quietly (`:375-378`); `Update` still fails on a 404 (`API error (404): IdP not found`).
- **Nothing consumes an IDP id**: `sso` on `pangolin_resource` (`provider/resource_resource.go:513`) gates `roles`/`users` but stores no IdP id; `skipToIdpId` and the org-policy endpoints have no client function — IDP is manage-only today.
- **`tags` and `sessionRevalidation` have no attribute**, though both are now in the captured spec (`openapi.yaml:28993-28996`, `:29255-29269`).

## References

- `reference/internals.md` — attribute/schema map, per-operation flow, literal error strings, wire keys vs upstream DB columns, endpoint/spec comparison, docs and test drift; all cited `path:line`.

## See also

- `pangolin-resource` — `sso` gates `roles`/`users` but carries no IdP id.
- `pangolin-role` — `default_role_mapping` names a role in prose; ids are never linked.