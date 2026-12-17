---
name: pangolin-api-key
description: Terraform `resource "pangolin_api_key"` — `resource_api_key.go`, root-key gated routes, no single-key GET (Read lists-and-filters), composite bearer `<apiKeyId>.<secret>` recorded in `api_key` at create (Read self-heals pre-fix bare secrets; import records null — no usable bearer), actions POST replaces the whole grant, `actions must list at least one action id`.
metadata:
  provider-object: pangolin_api_key (resource form)
---

# pangolin_api_key resource

Manages an organization Integration API key: the org-scoped credential the Pangolin Integration API authenticates requests with. Implemented in `provider/resource_api_key.go`, registered as `NewApiKeyResource` at `provider/provider.go:101`.

## Attributes

- Required: `org_id` (changing it forces replace — no endpoint moves a key between orgs), `name` (LengthBetween(1,255); changing it forces replace — there is no update endpoint for the key itself).
- Optional+Computed: `actions` (set of action ids — the only mutable attribute).
- Read-only: `id` (the server's `apiKeyId`, a **string**), `api_key` (Sensitive composite bearer `<apiKeyId>.<secret>`, handed out exactly once at create), `last_chars` (the secret half's last 4 characters), `created_at` (an ISO-8601 **string**, not epoch millis like the virtual key).

## Key behaviors

- All five routes are root-key gated (`verifyApiKeyIsRoot`): managing keys needs a root token. The provider's fixture token is a root key and is itself hidden from `GET /org/{org}/api-keys` (the `isRoot=false` filter), so that listing only ever carries non-root keys.
- There is no single-key GET: Read lists-and-filters, paging until an **empty** page, because `OffsetPagination.Total` counts the returned page only, never the org-wide count.
- The server authenticates Integration API requests with the COMPOSITE bearer `<apiKeyId>.<secret>`: it splits the Bearer token on "." and argon2-verifies the second half, so neither half may contain a dot. `PUT /org/{org}/api-key` (201 though openapi.yaml records 200) is the only place both halves are ever handed out; create records the composite via `created.BearerToken()` (`client.ApiKeyBearerToken` is the single definition of the wire format). Read keeps the stored value and self-heals pre-fix bare-secret state to the composite form with NO replacement; an imported key records null and stays null — no usable bearer, so mint a new key.
- The actions POST **replaces the whole grant** — any id left out is revoked — and needs ≥1 id: empty → 400, unknown id → 400 `One or more actions do not exist`. Schema semantics: omitted at create → inert key, no POST; removed from the config → documented no-op keeping the grant; explicit empty literal → ValidateConfig rejection at plan time; apply-time-resolved empty → Update fails the apply (guard), so state never records an unexpressible empty grant.
- A failed create-time actions grant rolls the new key back with a DELETE before the error is reported.

## Operations and endpoints

- Create: `PUT /org/{org}/api-key` (201, both bearer halves). Grant: `POST /org/{org}/api-key/{id}/actions` (`data {}` — nothing to map back). Read: `GET /org/{org}/api-keys` + `GET .../actions` (list-scan). Delete: `DELETE /org/{org}/api-key/{id}` — the server deletes by `apiKeyId` alone, not scoped by org; not-found returns quietly.
- Error titles: `Error creating API key`, `Error granting API key actions`, `Error reading API key`, `Error reading API key actions`, `Error updating API key actions`, `Error deleting API key`, and `Invalid API Key Actions` (both empty-set rejections).
- Import: `apiKeyId` passthrough; `org_id` is discovered by scanning every org via `ListOrganizations` (paged to completeness) because `ImportStateVerify` requires it to match and the only read path is org-scoped.

## References

- `reference/internals.md` — attribute table, root-key gating, paging/scan mechanics, composite-bearer lifecycle (create/self-heal/import), actions semantics with the openapi `maxItems: 1` vs running-server discrepancy, literal error strings, all with `path:line`.
- `provider/resource_api_key_composite_test.go:44-68` — file header: why a two-provider bootstrap acceptance test is INFEASIBLE under terraform-plugin-testing (single-connection reattach + the framework's single configure-data slot); the signed-off `examples/resources/pangolin_api_key/resource_bootstrap.tf` stays production documentation.

## See also

- `pangolin-virtual-api-key` — the other key resource: AI-gateway credential, secret returned by the single GET, epoch-millis `created_at`.
- `provider-test-env` — fixture credentials; the fixture token is a root key the org listing hides.