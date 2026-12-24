# pangolin_api_key resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.28.3`, and harness citations name the pinned `terraform-plugin-framework@v1.19.0` and `terraform-plugin-go@v0.31.0` reference repos. Re-anchored 2026-12-24: the description pass collapsed the 4-line schema intro to one line, shifting every citation below the schema band by −3; all anchors re-verified against the current file.

## Registration

- Factory `NewApiKeyResource` at `provider/resource_api_key.go:25-27`; TypeName `_api_key` at `:152`; markers `resource.Resource`, `ResourceWithImportState`, `ResourceWithValidateConfig` at `:21-23`.
- Registered in `Resources()` at `provider/provider.go:101` (re-anchored 2026-12-17). No data source.

## Attribute table (`provider/resource_api_key.go`)

Model `apiKeyResourceModel` at `:43-51` (doc `:33-42` carries the composite-bearer framing); schema at `:155-216`; top description at `:157` (long-form, rewritten 2026-12-24; still carries the root-key gate, the create-only composite bearer, the replace-whole-grant semantics, and the import-null-bearer fact; format: `provider-schema-descriptions` skill).

| tfsdk | kind | constraints / modifiers | lines |
|---|---|---|---|
| `id` | Computed **String** | `UseStateForUnknown()`; the server's `apiKeyId` | 159-165 |
| `org_id` | Required String | `RequiresReplace()` `:169-171` | 166-172 |
| `name` | Required String | `LengthBetween(1,255)` `:176-178`, `RequiresReplace()` `:179-181` | 173-182 |
| `actions` | Optional+Computed Set(String) | `UseStateForUnknown()` `:188-190`; the only mutable attribute | 183-191 |
| `api_key` | Computed String, Sensitive | `UseStateForUnknown()`; create-only composite bearer | 192-199 |
| `last_chars` | Computed String | `UseStateForUnknown()` | 200-206 |
| `created_at` | Computed String | `UseStateForUnknown()`; ISO-8601 string, not epoch millis | 207-213 |

## Root-key gating and fixture visibility

- All five routes carry `verifyApiKeyIsRoot` (`pangolin@1.28.3` `server/routers/integration.ts:1395-1433`: GET keys `:1395-1400`, POST actions `:1402-1409`, GET actions `:1411-1416`, PUT create `:1418-1425`, DELETE `:1427-1433`) — managing keys requires a root API token; the client does not model the gate (`internal/client/api_key.go:15-17`).
- The org listing hides root keys: `eq(apiKeys.isRoot, false)` (`server/routers/apiKeys/listOrgApiKeys.ts:43`). The provider's fixture token IS a root key, so `GET /org/{org}/api-keys` never lists it; its grant is therefore provisioned operationally through the Integration API (`make api`: key create + actions POST, full grant list each time) and persisted with `make test-save-gold` — the old `provider/fixture_grant_test.go` dashboard-session utility was deleted (2026-12-17); the procedure lives in `provider-test-env`. And `testAccCheckApiKeyGone` relies on every listed entry being a test-created key (`provider/resource_api_key_test.go:276-282` — the comment there records the root-key hiding).

## Read path: list-scan, page until empty

- No single-key GET exists. `findApiKey` pages `GET /org/{org}/api-keys` filtering by id (`provider/resource_api_key.go:64-84`); `listApiKeyActionIDs` pages the actions listing the same way (`:113-132`); both advance the offset by the items actually returned and stop on an **empty** page (`:79-82`, `:127-130`) — `OffsetPagination.Total` counts the returned page only, never an org-wide count (`internal/client/api_key.go:86-97`; `listOrgApiKeys.ts:127-131` and `listApiKeyActions.ts:119-123` both compute `total` from the page), so it cannot signal the end. Page size `apiKeyPageSize = 1000` (`provider/resource_api_key.go:58`, the server default too, `listOrgApiKeys.ts:18`).
- Read picks the scan by org knowledge: state's `org_id` when present, org discovery when absent (`provider/resource_api_key.go:314-321`). A zero-action key answers the actions listing with an empty array, never 404 (`listApiKeyActions.ts:112-129` — the handler has no miss path), so the empty grant records as an empty set, not null (`provider/resource_api_key.go:354-367`).
- Out-of-band miss: `tflog.Warn` "Integration API key %s was deleted out-of-band, removing it from state" plus `RemoveResource` (`:326-345`).

## Composite bearer lifecycle

- The Integration API authenticates with the composite bearer `<apiKeyId>.<secret>`: `verifyApiKey` splits the Bearer token on "." (`pangolin@1.28.3` `server/middlewares/integration/verifyApiKey.ts:25`), looks the first half up as `apiKeys.apiKeyId` (`:27-31`), and argon2-verifies the second half via `verifyPassword` (`:40`; `server/auth/password.ts:3-14`, @node-rs/argon2), answering 401 `Invalid API key` on either miss (`:33-37`, `:42-46`). Neither half can contain the separator: the id is `generateId(15)` over the alphabet a-z0-9 and the secret is `generateIdFromEntropySize(25)`, base32 lowercase without padding (`createOrgApiKey.ts:99-100`; `server/auth/sessions/app.ts:220-228`). A bare secret authenticates nothing.
- `PUT /org/{orgId}/api-key` returns the two halves as separate wire fields — `apiKeyId` and `apiKey` (`createOrgApiKey.ts:121-128`; response schema `:32-38`) — the only place both are ever handed out; the server stores `hashPassword(apiKey)` alone (`:101`) and no other endpoint ever returns the secret (list items carry ID but never Secret: `openapi.yaml:30261-30281`, selected at `listOrgApiKeys.ts:33-45`). The server answers **201** (`:132`, `HttpCode.CREATED`, sent via `server/lib/response.ts:8`) although the checked-in `openapi.yaml:30339` records 200; `doRequest` accepts either (`internal/client/api_key.go:125-132`). The create response is the bare key object, no wrapper (`openapi.yaml:30346-30365`; body `{name}` 1-255 at `:30326-30337`).
- The client helpers are the single definition of the wire format: `ApiKeyBearerToken(apiKeyID, secret)` (`internal/client/api_key.go:62-70`) and the `ApiKey.BearerToken()` convenience method (`:44-60`).
- `last_chars` is the secret half's last 4 characters (`createOrgApiKey.ts:102`, `apiKey.slice(-4)`); `created_at` is `moment().toISOString()` (`:103`) — an ISO-8601 string, unlike the epoch-millis `created_at` of `pangolin_virtual_api_key`.
- Create records `created.BearerToken()` at `provider/resource_api_key.go:277-282`. Read keeps the stored value, settles a still-unknown one to null, and normalizes a known one through `normalizeApiKeyBearerToken(data.ID, stored)` (`:369-380`): empty→empty, contains "."→unchanged, else `apiKeyId + "." + stored` (`:134-149`) — pre-fix bare-secret state self-heals on the next refresh with NO replacement. An imported key records null and stays null: no endpoint returns the bearer after create, so an imported key yields no usable bearer and consumers must mint a new key (stated in the schema description `:195` and the `ImportState` comment `:456-462`); the import step ignores exactly that attribute (`provider/resource_api_key_test.go:128-133`, `ImportStateVerifyIgnore: []string{"api_key"}` at `:132`).

## Actions: replace-the-whole-grant, never empty

- `POST /org/{orgId}/api-key/{apiKeyId}/actions` replaces the key's whole grant: the server diffs the posted ids against the granted ones, removing those no longer listed and adding the rest (`pangolin@1.28.3` `server/routers/apiKeys/setApiKeyActions.ts:142-186`); the response is `data {}` (`internal/client/api_key.go:183-201`).
- The set must hold ≥1 id. Empty → 400 (the zod tuple parse fails, `setApiKeyActions.ts:51-55`, `:86-94`); unknown id → 400 `One or more actions do not exist` (`:110-122`). The checked-in `openapi.yaml:30189-30194` caps the body at `minItems: 1, maxItems: 1`, but the running server accepts any non-empty array of strings — `z.tuple([z.string()], z.string())`, deduplicated (`setApiKeyActions.ts:51-55`) — verified live 2026-12-15; recorded in the `provider-defects` ledger §API key.
- Schema semantics (`provider/resource_api_key.go`): omitted at create → the key stays inert, no POST is sent (`:240-252` decode-first, `:262-275` gated grant; a fresh key holds zero granted actions, `createOrgApiKey.ts:105-118` inserts the key and its org association only); attribute removed → the documented no-op keeping the stored grant (Update posts only a known, non-empty, changed set, `:410-426`); explicit empty literal → ValidateConfig rejection at plan time (`:476-499`); apply-time-resolved empty → the Update guard fails the apply (`:394-408`) so state never records an unexpressible empty grant.
- Create grants before recording state: a failed actions POST rolls the created key back with a DELETE, escalating the diagnostic if the rollback also fails (`:262-275`, `Error granting API key actions` at `:272`).

## Import

- `ImportState` is `resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)` (`provider/resource_api_key.go:455-464`) — the identifier is the key's own string `apiKeyId`, and the comment (`:456-462`) carries the consequence: `api_key` stays null, so an imported key yields no usable bearer and consumers must mint a new key.
- The passthrough leaves `org_id` null and `ImportStateVerify` requires it to match, so Read discovers the organization by scanning every org: `findApiKeyInAnyOrg` (`:86-106`) iterates `ListOrganizations`, which pages `GET /orgs` to completeness with a duplicate-page guard (`internal/client/organization.go:63-121`) — the only read path is org-scoped and the API has no cross-org key listing. First hit wins; a key attached to several orgs resolves to the first the org listing returns (`:96-104`).

## Client methods (`internal/client/api_key.go`)

- `CreateApiKey` — `PUT /org/%s/api-key` `:133-142` (doc `:125-132`: the 200/201 note and the composite contract); `ListApiKeys` — `GET /org/%s/api-keys` `:149-161`; `ListApiKeyActions` — `GET /org/%s/api-key/%s/actions` `:169-181`; `SetApiKeyActions` — the actions POST `:194-201`; `DeleteApiKey` — `DELETE /org/%s/api-key/%s` `:210-214`.
- `ApiKeyBearerToken` `:68-70` and `ApiKey.BearerToken()` `:58-60` — the single definition of the composite wire format.
- `ApiKeyListOptions` renders `limit`/`offset` only (`:99-123`) — both list handlers parse the query with `z.strictObject` (`listOrgApiKeys.ts:14-27`, `listApiKeyActions.ts:18-31`), so an unknown parameter is a 400; zero values are left out to let the server defaults apply.
- Delete is NOT org-scoped server-side: the route deletes the key by `apiKeyId` outright (`deleteApiKey.ts:48-65`; a miss answers 404 `API Key with ID ... not found` `:56-63`, which `doRequest` maps to `NotFoundError`); the UI-route handler `deleteOrgApiKey.ts:66-84` instead detaches the key from one org and deletes it only once no org references it.

## Literal error strings (`provider/resource_api_key.go`)

- `Error creating API key` `:258`; `Error granting API key actions` `:272`; `Error reading API key` `:323`; `Error reading API key actions` `:359`; `Error updating API key actions` `:423`; `Error deleting API key` `:450`.
- Empty-actions rejections, both titled `Invalid API Key Actions`: ValidateConfig `:494-498` ("actions must list at least one action id: the server rejects an empty action set with 400...") and the Update apply-time guard `:401-408` ("actions resolved to an empty set during apply...").

## Acceptance tests (`provider/resource_api_key_test.go`)

- `TestAccApiKey_Basic` `:26` — five steps: inert create (actions settle to the empty set, `api_key` NotNull + Sensitive, the composite shape check at `:80`, `last_chars` a 4-char regexp, `created_at` an ISO-8601 regexp, `:65-87`); grant the ai_gateway example's set (`:91-98`); whole-set replacement proving none of the first set survives (`:101-107`); the attribute-removal no-op regression (`:115-121`); import ignoring only `"api_key"` (`:128-133`). `keyID` pins the string id across the steps so a silent destroy+recreate cannot pass (`:44-48`); `TerraformVersionChecks` SkipBelow 1.4.6 gates `ExpectSensitiveValue` (`:53-57`).
- `TestAccApiKey_NameChangeReplaces` `:143` — `compare.ValuesDiffer()` on the id proves the rename destroys and recreates rather than updating in place (`:154-157`).
- `TestAccApiKey_Disappears` `:211` — out-of-band DELETE issued through the client (`:200-207`), `ExpectNonEmptyPlan` recreate (`:235`), and a CheckDestroy tolerating the 404 (`:246`).
- `TestAccApiKey_EmptyActionsExpectError` `:253` — `ExpectError` `(?i)actions must list at least one action id` (`:270`), rejected at validation time before any API call.

## Composite-bearer tests (`provider/resource_api_key_composite_test.go`)

- The file header (`:19-68`) documents the contract and the harness limitation. `apiKeyCompositeBearerCheck` + `testAccCheckApiKeyCompositeBearer` (`:70-130`): the state-recorded `api_key` has exactly one dot and its prefix equals the resource `id`; an optional probe turns the check into a live-auth one.
- `testAccCheckApiKeyBearerAuthenticates` (`:132-146`): builds a client from the state-recorded bearer — never the fixture token — and calls `ListSites` (granted in the fixture), so a bare-secret bearer would answer 401 `Invalid API key` instead of 200.
- `apiKeyBearerStableCheck` (`:148-183`): the cross-step pin replacing `compare.ValuesSame`, whose failure message would echo the secret into test output; it names neither value on failure.
- `TestAccApiKey_CompositeBearerAuthenticate` (`:193-254`): step 1 creates with `listSites` granted and runs the authenticating probe; step 2 re-applies the identical config so repeated refreshes must leave the bearer unchanged; both steps pin the id.
- `TestNormalizeApiKeyBearerToken` (`:263-303`): unit test for the Read self-heal (bare secret gains the prefix, composite passes through, empty stays empty). The harness cannot inject a bare secret into state mid-test, so the acceptance route is inexpressible and the unit test is the honest coverage.
- Harness limitation (`:44-68`) — do NOT re-add a two-provider bootstrap acceptance test: terraform-plugin-testing's reattach mode maps one provider address to one in-process provider server (a single unix socket for the TF_REATTACH config), and terraform-plugin-framework v1.19.0 stores the configure response in a single server-level slot (`terraform-plugin-framework@v1.19.0` `internal/fwserver/server_configureprovider.go:39`, `s.ResourceConfigureData = resp.ResourceData`); the protocol's `ConfigureProvider_Request` carries no provider-config identifier (`terraform-plugin-go@v0.31.0` `tfprotov6/internal/tfplugin6/tfplugin6.pb.go:4414-4421` — only TerraformVersion, Config, ClientCapabilities), so with two `provider "pangolin"` blocks the second ConfigureProvider overwrites the first and every later operation runs with the last-configured client. Observed symptom (TF_LOG=trace, 2026-12-15): the role delete through the minted ops key succeeded while the api key delete, bound to the default/root config, answered 403 `Key does not have root access`. Real terraform/tofu does not share one server across configs, so the production pattern works; the signed-off `examples/resources/pangolin_api_key/resource_bootstrap.tf` (worked from `bootstrap.tf`, renamed because tfplugindocs only renders `resource*.tf`) remains production documentation.
- Full suite green 2026-12-15.
