# pangolin_api_key resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.28.3`.

## Registration

- Factory `NewApiKeyResource` at `provider/resource_api_key.go:24-26`; TypeName `_api_key` at `:131-:132`; markers `resource.Resource`, `ResourceWithImportState`, `ResourceWithValidateConfig` at `:20-:22`.
- Registered in `Resources()` at `provider/provider.go:99`. No data source.

## Attribute table (`provider/resource_api_key.go`)

Model `apiKeyResourceModel` at `:39-47`; schema at `:134-198`; top description carrying the root-key gate, the one-time plaintext, and the replace-whole-grant semantics at `:136-139`.

| tfsdk | kind | constraints / modifiers | lines |
|---|---|---|---|
| `id` | Computed **String** | `UseStateForUnknown()`; the server's `apiKeyId` | 141-147 |
| `org_id` | Required String | `RequiresReplace()` `:151-:153` | 148-154 |
| `name` | Required String | `LengthBetween(1,255)` `:158-:160`, `RequiresReplace()` `:161-:163` | 155-164 |
| `actions` | Optional+Computed Set(String) | `UseStateForUnknown()` `:170-:172`; the only mutable attribute | 165-173 |
| `api_key` | Computed String, Sensitive | `UseStateForUnknown()`; create-only plaintext | 174-181 |
| `last_chars` | Computed String | `UseStateForUnknown()` | 182-188 |
| `created_at` | Computed String | `UseStateForUnknown()`; ISO-8601 string, not epoch millis | 189-195 |

## Root-key gating and fixture visibility

- All five routes carry `verifyApiKeyIsRoot` (`pangolin@1.28.3` `server/routers/integration.ts:1395-1433`: GET keys `:1396-1397`, GET actions `:1403-1404`, POST actions `:1412-1413`, PUT create `:1419-1420`, DELETE `:1428-1429`) — managing keys requires a root API token; the client does not model the gate (`internal/client/api_key.go:14-17`).
- The org listing hides root keys: `eq(apiKeys.isRoot, false)` (`server/routers/apiKeys/listOrgApiKeys.ts:43`). The provider's fixture token IS a root key, so `GET /org/{org}/api-keys` never lists it — the fixture-grant utility reaches it through the dashboard session API instead (`provider/fixture_grant_test.go:386-398`), and `testAccCheckApiKeyGone` relies on every listed entry being a test-created key (`provider/resource_api_key_test.go:272-278`).

## Read path: list-scan, page until empty

- No single-key GET exists. `findApiKey` pages `GET /org/{org}/api-keys` filtering by id (`provider/resource_api_key.go:60-80`); `listApiKeyActionIDs` pages the actions listing the same way (`:109-128`); both advance the offset by the items actually returned and stop on an **empty** page (`:75-78`, `:123-126`) — `OffsetPagination.Total` counts the returned page only, never an org-wide count (`internal/client/api_key.go:52-58`; `listOrgApiKeys.ts:127-131` and `listApiKeyActions.ts:119-123` both compute `total` from the page), so it cannot signal the end. Page size `apiKeyPageSize = 1000` (`provider/resource_api_key.go:54`, the server default too, `listOrgApiKeys.ts:18`).
- Read picks the scan by org knowledge: state's `org_id` when present, org discovery when absent (`provider/resource_api_key.go:294-301`). A zero-action key answers the actions listing with an empty array, never 404 (`listApiKeyActions.ts:112-129` — the handler has no miss path), so the empty grant records as an empty set, not null (`provider/resource_api_key.go:334-347`).
- Out-of-band miss: `tflog.Warn` "Integration API key %s was deleted out-of-band, removing it from state" plus `RemoveResource` (`:306-325`).

## Plaintext lifecycle

- `PUT /org/{orgId}/api-key` creates and returns the plaintext `apiKey` exactly once (`pangolin@1.28.3` `server/routers/apiKeys/createOrgApiKey.ts:121-128`); the server stores `hashPassword(apiKey)` alone (`:101`) and no other endpoint ever returns it. The server answers **201** (`:132`, `HttpCode.CREATED`) although the checked-in `openapi.yaml:30339` records 200; `doRequest` accepts either (`internal/client/api_key.go:91-95`). The create response is the bare key object, no wrapper (`openapi.yaml:30346-30365`; body `{name}` 1-255 at `:30326-30337`).
- `last_chars` is the plaintext's last 4 characters (`createOrgApiKey.ts:102`, `apiKey.slice(-4)`); `created_at` is `moment().toISOString()` (`:103`) — an ISO-8601 string, unlike the epoch-millis `created_at` of `pangolin_virtual_api_key`.
- Create records the plaintext at `provider/resource_api_key.go:259-264`; Read keeps a known stored value and settles a still-unknown one to null (`:349-354`), so an imported key records `api_key` null and the import step ignores exactly that attribute (`provider/resource_api_key_test.go:118-129`, `ImportStateVerifyIgnore: []string{"api_key"}` at `:128`).

## Actions: replace-the-whole-grant, never empty

- `POST /org/{orgId}/api-key/{apiKeyId}/actions` replaces the key's whole grant: the server diffs the posted ids against the granted ones, removing those no longer listed and adding the rest (`pangolin@1.28.3` `server/routers/apiKeys/setApiKeyActions.ts:142-186`); the response is `data {}` (`internal/client/api_key.go:146-164`).
- The set must hold ≥1 id. Empty → 400 (the zod tuple parse fails, `setApiKeyActions.ts:51-55`, `:86-94`); unknown id → 400 `One or more actions do not exist` (`:110-122`). The checked-in `openapi.yaml:30189-30194` caps the body at `minItems: 1, maxItems: 1`, but the running server accepts any non-empty array of strings — `z.tuple([z.string()], z.string())`, deduplicated (`setApiKeyActions.ts:51-55`) — verified live 2026-12-15; recorded in the `provider-defects` ledger §API key.
- Schema semantics (`provider/resource_api_key.go`): omitted at create → the key stays inert, no POST is sent (`:222-234` decode-first, `:248-257` gated grant; a fresh key holds zero granted actions, `createOrgApiKey.ts:105-118` inserts the key and its org association only); attribute removed → the documented no-op keeping the stored grant (Update posts only a known, non-empty, changed set, `:384-400`); explicit empty literal → ValidateConfig rejection at plan time (`:449-472`); apply-time-resolved empty → the Update guard fails the apply (`:368-382`) so state never records an unexpressible empty grant.
- Create grants before recording state: a failed actions POST rolls the created key back with a DELETE, escalating the diagnostic if the rollback also fails (`:244-257`, `Error granting API key actions`).

## Import

- `ImportState` is `resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)` (`provider/resource_api_key.go:429-437`) — the identifier is the key's own string `apiKeyId`.
- The passthrough leaves `org_id` null and `ImportStateVerify` requires it to match, so Read discovers the organization by scanning every org: `findApiKeyInAnyOrg` (`:82-102`) iterates `ListOrganizations`, which pages `GET /orgs` to completeness with a duplicate-page guard (`internal/client/organization.go:63-121`) — the only read path is org-scoped and the API has no cross-org key listing. First hit wins; a key attached to several orgs resolves to the first the org listing returns (`:82-86`).

## Client methods (`internal/client/api_key.go`)

- `CreateApiKey` — `PUT /org/%s/api-key` `:96-105`; `ListApiKeys` — `GET /org/%s/api-keys` `:112-124`; `ListApiKeyActions` — `GET /org/%s/api-key/%s/actions` `:132-144`; `SetApiKeyActions` — the actions POST `:157-164`; `DeleteApiKey` — `DELETE /org/%s/api-key/%s` `:173-177`.
- `ApiKeyListOptions` renders `limit`/`offset` only (`:71-89`) — both list handlers parse the query with `z.strictObject` (`listOrgApiKeys.ts:14-27`, `listApiKeyActions.ts:18-31`), so an unknown parameter is a 400; zero values are left out to let the server defaults apply.
- Delete is NOT org-scoped server-side: the route deletes the key by `apiKeyId` outright (`deleteApiKey.ts:48-65`; a miss answers 404 `API Key with ID ... not found` `:56-63`, which `doRequest` maps to `NotFoundError`); the UI-route handler `deleteOrgApiKey.ts:66-84` instead detaches the key from one org and deletes it only once no org references it.

## Literal error strings (`provider/resource_api_key.go`)

- `Error creating API key` `:240`; `Error granting API key actions` `:254`; `Error reading API key` `:303`; `Error reading API key actions` `:339`; `Error updating API key actions` `:397`; `Error deleting API key` `:424`.
- Empty-actions rejections, both titled `Invalid API Key Actions`: ValidateConfig `:467-471` ("actions must list at least one action id: the server rejects an empty action set with 400...") and the Update apply-time guard `:375-382` ("actions resolved to an empty set during apply...").

## Acceptance tests (`provider/resource_api_key_test.go`)

- `TestAccApiKey_Basic` `:26` — five steps: inert create (actions settle to the empty set, `api_key` NotNull + Sensitive, `last_chars` a 4-char regexp, `created_at` an ISO-8601 regexp, `:65-83`); grant the ai_gateway example's set (`:87-94`); whole-set replacement proving none of the first set survives (`:97-103`); the attribute-removal no-op regression (`:111-117`); import ignoring only `"api_key"` (`:124-129`). `keyID` pins the string id across the steps so a silent destroy+recreate cannot pass (`:44-48`); `TerraformVersionChecks` SkipBelow 1.4.6 gates `ExpectSensitiveValue` (`:53-57`).
- `TestAccApiKey_NameChangeReplaces` `:139` — `compare.ValuesDiffer()` on the id proves the rename destroys and recreates rather than updating in place (`:150-153`).
- `TestAccApiKey_Disappears` `:207` — out-of-band DELETE issued through the client (`:196-203`), `ExpectNonEmptyPlan` recreate, and a CheckDestroy tolerating the 404.
- `TestAccApiKey_EmptyActionsExpectError` `:249` — `ExpectError` `(?i)actions must list at least one action id` (`:266`), rejected at validation time before any API call.
- Full suite green 2026-12-15.