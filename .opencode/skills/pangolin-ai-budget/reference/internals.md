# pangolin_ai_budget resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.26.0`. Re-anchored 2026-12-24: the description pass collapsed the 4-line schema intro to one line, shifting every citation below it by −3; all anchors re-verified against the current file.

## Registration

- Factory `NewAiBudgetResource` at `provider/resource_ai_budget.go:28-30`; TypeName `_ai_budget` at `:159-:161`; markers `resource.Resource`, `ResourceWithImportState`, `ResourceWithValidateConfig` at `:24-:26`.
- Registered in `Resources()` at `provider/provider.go:98` (re-anchored 2026-12-17). No data source.

## Attribute table (`provider/resource_ai_budget.go`)

Model `aiBudgetResourceModel` at `:39-55` (six scope fields `:42-:47`); schema at `:163-:269`; top description at `:165` — the long-form intro (rewritten 2026-12-24; carries the at-most-one-scope and duplicate-budget rules, without the literal 409 wording; format: `provider-schema-descriptions` skill).

| tfsdk | kind | constraints / modifiers | lines |
|---|---|---|---|
| `id` | Computed Int64 | `UseStateForUnknown()` | 167-173 |
| `org_id` | Required String | `RequiresReplace()` `:177-:179` | 174-180 |
| `provider_id` | Optional Int64 | `AtLeast(1)` | 181-187 |
| `model_id` | Optional Int64 | `AtLeast(1)` | 188-194 |
| `resource_id` | Optional Int64 | `AtLeast(1)` | 195-201 |
| `site_resource_id` | Optional Int64 | `AtLeast(1)` | 202-208 |
| `role_id` | Optional Int64 | `AtLeast(1)` | 209-215 |
| `virtual_api_key_id` | Optional String | `LengthAtLeast(1)` | 216-222 |
| `amount` | Required Float64 | custom `aiBudgetPositiveAmount` (`Invalid Amount` / `amount must be greater than zero. Got: %v`) | 223-229, validator `:57-:81` |
| `unit` | Required String | `OneOf(usd, tokens)` `:234` | 230-236 |
| `period` | Optional+Computed String | `OneOf(monthly, yearly, lifetime, daily, hourly, weekly)` `:242`; server default `monthly` | 237-244 |
| `enforcement` | Optional+Computed String | `OneOf(hard, soft)` `:250`; server default `hard` | 245-252 |
| `enabled` | Optional+Computed Bool | `booldefault.StaticBool(true)` `:256` | 253-258 |
| `created_at` / `updated_at` | Computed Int64 (epoch ms) | — | 259-266 |

- The `amount` floor mirrors the wire contract (`openapi.yaml:18331-:18334`, exclusiveMinimum 0; comment at `provider/resource_ai_budget.go:57-:59`).

## At-most-one scope

- ValidateConfig (function `:526-:569`, wired via the `ResourceWithValidateConfig` marker `:26`): counts non-null scope attributes and errors with title `Invalid AI Budget Scope` and message `At most one scope attribute may be set on an AI budget, %d were configured: %s. Set one scope, or none of them for an org-wide budget.` (`:559-:568`). An unknown-valued scope counts (`:522-:525` comment).
- Server mirror: `refineBudgetScopeFields` answers 400 `Only one of providerId, modelId, resourceId, siteResourceId, roleId, or virtualApiKeyId may be set on a budget` (`pangolin@1.26.0` `server/routers/aiBudget/validation.ts:16`, `:44`; applied on create `createAiBudget.ts:46` and on the merged update row `updateAiBudget.ts:150`).

## Unique (scope, unit, period) → 409

- Create builds a `scopeCondition` over the one set scope column — or the all-null six-column match for org-wide (`pangolin@1.26.0` `server/routers/aiBudget/createAiBudget.ts:211-:232`) — plus `eq(unit)` and `eq(period)` (`:238-:242`), and answers `HttpCode.CONFLICT`, `A ${period} ${unit} budget already exists for this scope` (`:245-:252`); update repeats it (`updateAiBudget.ts:321-:322`).
- The provider has no plan-time guard: the 409 arrives raw under `Error creating AI budget` (`provider/resource_ai_budget.go:366`) / `Error updating AI budget` (`:471`).
- Fixture trap: `TestAccAiBudget_Basic` is org-wide monthly/usd, so any parallel org-wide monthly/usd fixture 409s against it — spelled out at `provider/resource_ai_budget_test.go:196-:200`; `testAccAiBudgetConfigDisappears` therefore uses `period = "weekly"`, unit usd org-wide (`:201-:215`), and the Scoped test's cleared shape retunes to tokens/monthly to stay unique (`:120-:134`, `:305-:308`).

## Nullable scope clearing and one-POST switch

- `aiBudgetIntScope` / `aiBudgetStringScope` (`:125-:147`): nil = omit (column untouched), `Nullable{Null: true}` = explicit null (clears toward org-wide), value = re-point; unknown plan values are skipped.
- Update gates all six scope columns into one body (`:430-:452`), so A→B carries new-on-A-column + null-on-B-column in a single `POST /ai-budget/{id}`; the server validates the merged row (`updateAiBudget.ts:150`), so the at-most-one rule holds mid-flight. Comment at `:430-:434`.
- `Nullable` marshals an explicit JSON null (`internal/client/client.go:120-:131`).
- Regression tests: one-step scope switch provider→role (`provider/resource_ai_budget_test.go:106-:119`) and both-scopes-cleared→org-wide (`:120-:134`).

## Mapper (`applyAiBudget`, `provider/resource_ai_budget.go:285-:336`)

- The API returns the raw DB row: `Amount` and timestamps always answered (`:313`, `:334-:335`); a null scope column is a null attribute via `aiBudgetInt64Value` (`:152-:157`); the settle-only-when-unknown discipline as elsewhere.

## Client methods (`internal/client/ai_budget.go`)

- `CreateAiBudget` — `PUT /org/%s/ai-budget` `:71-:82` (201); `GetAiBudget` — `GET /ai-budget/%d` `:86-:97`; `UpdateAiBudget` — `POST /ai-budget/%d` `:100-:111`; `DeleteAiBudget` — `DELETE /ai-budget/%d` `:115-:119` (404 → `NotFoundError`).
- `ListAiBudgets` — `GET /org/%s/ai-budgets` `:123-:135` (that endpoint declares no query filter), implemented but never called (wave-2 list data source). Ledger §AI budget.
- Row wrapper `{budget}` on every endpoint.

## Literal error strings (`provider/resource_ai_budget.go`)

- `Error creating AI budget` `:366`; `Error reading AI budget` `:405`; `Error updating AI budget` `:471`; `Error deleting AI budget` `:495`.
- Read out-of-band removal: `tflog.Warn` "AI budget %d was deleted out-of-band, removing it from state" `:385-:404`; Delete swallows not-found `:491-:494`.
- Import: `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` `:506-:510`; sets `path.Root("id")` `:513`.

## Acceptance tests (`provider/resource_ai_budget_test.go`)

- `TestAccAiBudget_Basic` `:19` — create org-wide monthly/usd with server defaults asserted (`:38-:47`), update amount/period/enforcement (`:52-:59`), import `ImportStateVerify` no ignores (`:61-:67`).
- `TestAccAiBudget_Scoped` `:75` — provider-scoped usd/monthly/hard + role-scoped tokens/yearly/soft fixtures (`:88-:105`); scope-switch regression (`:106-:119`); scope-clear-to-org-wide regression (`:120-:134`).
- `TestAccAiBudget_MultipleScopes` `:142` — plan-time rejection, `ExpectError: (?i)(at most one|no more than one)` (`:155-:159`).
- `TestAccAiBudget_Disappears` `:408` — weekly/usd org-wide fixture (`:201-:215`), out-of-band delete, recreate, `CheckDestroy` (`:437`).
- No test changes `org_id`, so the RequiresReplace path (`:177-:179`) is untested — single `test-tf` org fixture. Ledger §AI budget.
