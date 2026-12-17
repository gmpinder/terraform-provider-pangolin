# pangolin_virtual_api_key resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.26.0`.

## Registration

- Factory `NewVirtualApiKeyResource` at `provider/resource_virtual_api_key.go:26-28`; TypeName `_virtual_api_key` at `:131-:133`; markers `resource.Resource`, `ResourceWithImportState`, `ResourceWithValidateConfig` at `:22-:24`.
- Registered in `Resources()` at `provider/provider.go:100` (re-anchored 2026-12-17). No data source.

## Attribute table (`provider/resource_virtual_api_key.go`)

Model `virtualApiKeyResourceModel` at `:39-54` (request-only fields noted at `:34-:38`); schema at `:135-:221`; top description carrying the secret lifecycle at `:137-:139`.

| tfsdk | kind | constraints / modifiers | lines |
|---|---|---|---|
| `id` | Computed **String** | `UseStateForUnknown()` | 141-147 |
| `org_id` | Required String | `RequiresReplace()` `:151-:153` | 148-154 |
| `name` | Required String | `LengthAtLeast(1)` | 155-161 |
| `description` | Optional String | null clears via Nullable update | 162-165 |
| `user_id` | Optional String | null clears via Nullable update | 166-169 |
| `all_resources` | Optional+Computed Bool | server default false | 170-174 |
| `resource_ids` | Optional List(Int64) — **not** Computed | emptying only legal alongside `all_resources = true` | 175-179 |
| `valid_for_seconds` | Optional Int64 | `AtLeast(1)`; remove clears expiry | 180-186 |
| `send_email` | Optional Bool | request-only, server default false | 187-190 |
| `send_to_attributed_user` | Optional Bool | request-only, server default false | 191-194 |
| `emails` | Optional List(String) | `SizeAtMost(20)` `:200` | 195-202 |
| `secret` | Computed String, Sensitive | `UseStateForUnknown()` | 203-210 |
| `expires_at` | Computed Int64 | null = never expires | 211-214 |
| `created_at` | Computed Int64 | — | 215-218 |

## Secret lifecycle

- Upstream `toPublicVirtualApiKey(row, { includeSecret })` decrypts on demand (`pangolin@1.26.0` `server/lib/virtualApiKey.ts:54-:65`); create (`createVirtualApiKey.ts:199`) and the single GET (`getVirtualApiKey.ts:81`) include it, update and list do not (`internal/client/virtual_api_key.go:14-:18`).
- Mapper keeps a known secret and only settles an unknown one (`provider/resource_virtual_api_key.go:291-:295`); the update response omitting the secret is therefore harmless (`:490-:496` comment).
- Import: single GET refills the secret, so `TestAccVirtualApiKey_Basic`'s import step verifies it — "ignoring secret would mask nothing, so it is deliberately not in the ignore list" (`provider/resource_virtual_api_key_test.go:92-:104`).

## Import

- `ImportState` is `resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)` (`provider/resource_virtual_api_key.go:526-:531`) — right here, unlike the numeric-id constructs, because the API assigns a string id (`internal/client/virtual_api_key.go:20`, an 8-character id per `:12-:13`).
- The test import step ignores only `"emails"` (`provider/resource_virtual_api_key_test.go:99-:104`) because the GET never returns them.

## emails: mail-only semantics

- The key row has no emails column (`virtualApiKeys` table, `pangolin@1.26.0` `server/db/sqlite/schema/schema.ts:1705` — no `emails` column; the response is built from the row plus `resourceIds`, `getVirtualApiKey.ts:79-:84`).
- On update, `body.emails` feeds only `resolveVirtualApiKeyEmailRecipients` (`updateVirtualApiKey.ts:157-:162`) — nothing is written to `updates`, so removing or clearing the list server-side is a no-op.
- The provider mirrors that: it sends only a known, non-null, changed emails list and never "clears" it (`provider/resource_virtual_api_key.go:462-:473`); schema text "recipients for that request rather than stored state" at `:198`.
- Cap: `listvalidator.SizeAtMost(20)` (`:200`); upstream create body also caps at 20 (`internal/client/virtual_api_key.go:38-:40`). Test: `TestAccVirtualApiKey_TooManyEmails` expects the error to name 20 (`provider/resource_virtual_api_key_test.go:163-:178`).

## Scope rules

- Bindings must be public inference resources in the org: `assertManualKeyResourcesInOrg` selects `eq(resources.mode, "inference")` and compares counts, rejecting with `One or more resources are invalid public inference resources for this organization` (`pangolin@1.26.0` `server/lib/virtualApiKey.ts:67-:107`, mode check `:93`, message `:98-:104`); zero-scope rejection `Select at least one public inference resource, or enable all public inference resources` (`:78-:84`), 400 on create and update (`updateVirtualApiKey.ts:142-:152`).
- While `allResources` resolves true the server ignores `body.resourceIds` and stores `[]` (`updateVirtualApiKey.ts:135-:140`), which is why the two scopes are mutually exclusive.
- ValidateConfig rejects known-true `all_resources` + known-non-empty `resource_ids` with `Invalid Virtual API Key Scope` / "...mutually exclusive..." (`provider/resource_virtual_api_key.go:551-:577`, message `:572-:576`); the Update backstop catches Optional+Computed carry-forward (`:410-:418`, comment `:401-:409`). Empty-list-plus-all-scope stays legal — that is the scope-drop flow (`:541-:543`).
- Update gates `allResources` and `resourceIds` independently into one body (`:436-:461`); a cleared/absent list sends `ClearNullableList` = `[]` (`:451-:460`) because null is rejected for both lists on the wire (`internal/client/virtual_api_key.go:76-:80`).

## Keep-known mapper and its blind spot (`applyVirtualApiKey`, `provider/resource_virtual_api_key.go:251-:298`)

- A known `resource_ids`, empty or not, survives a Read answering the empty assignments array — otherwise a config `[]` would churn against a refreshed null (`:266-:290`).
- The one exception: a known NON-empty list on a key the response reports all-scope is settled to `[]`, since such a list claims scope the key does not have (`:271-:287`).
- Blind spot: a key-scoped resource whose list someone emptied out-of-band never comes back — out-of-band drift of `resource_ids` is invisible. Ledger §Virtual API key.

## Client methods (`internal/client/virtual_api_key.go`)

- `CreateVirtualApiKey` — `PUT /org/%s/virtual-api-key` `:129-:140` (201, plaintext secret); `GetVirtualApiKey` — `GET /virtual-api-key/%s` `:144-:155`; `UpdateVirtualApiKey` — `POST /virtual-api-key/%s` `:159-:170`; `DeleteVirtualApiKey` — `DELETE /virtual-api-key/%s` `:175-:179` (404 → `NotFoundError`).
- `ListVirtualApiKeys` — `GET /org/%s/virtual-api-keys` `:183-:195` with its own options type (`search`/`userId`/`resourceId` filters, `:100-:106`), implemented but never called (wave-2 list data source). Ledger §Virtual API key.
- Row wrapper `{virtualApiKey}`; id field `virtualApiKeyId`.

## Literal error strings (`provider/resource_virtual_api_key.go`)

- `Error creating virtual API key` `:333`; `Error reading virtual API key` `:377`; `Error updating virtual API key` `:486`; `Error deleting virtual API key` `:521`.
- Scope conflict (both sites): `Invalid Virtual API Key Scope` `:412-:417` (backstop) and `:572-:576` (ValidateConfig).
- Read out-of-band removal: `tflog.Warn` "Virtual API key %s was deleted out-of-band, removing it from state" `:357-:375`; Delete swallows not-found `:516-:519`.

## Acceptance tests (`provider/resource_virtual_api_key_test.go`)

- `TestAccVirtualApiKey_Basic` `:19` — all-scope shape, `keyID` pins the string id across steps (`:33-:36`); update moves name/description/resource_ids/emails (`:67-:77`); description-removal regression (`:79-:91`); import verifies the secret, ignores `emails` (`:92-:104`).
- `TestAccVirtualApiKey_Scoped` `:112` — scoped + expiry fixture (`:131-:141`); the `resource_ids = []` + `all_resources = true` same-apply drop regression comment (`:142-:148`).
- `TestAccVirtualApiKey_TooManyEmails` `:163` — 21 addresses rejected at plan time (`ExpectError` regex naming 20 at `:177`).
- `TestAccVirtualApiKey_AllResourcesWithIdsExpectError` `:186` — plan-time scope conflict, `ExpectError: (?i)mutually exclusive` (`:201`).
- `TestAccVirtualApiKey_Disappears` `:432`.
- No test changes `org_id`, so the RequiresReplace path (`:151-:153`) is untested — single `test-tf` org fixture. Ledger §Virtual API key.
