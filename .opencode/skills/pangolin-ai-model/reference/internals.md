# pangolin_ai_model resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.26.0`.

## Registration

- Factory `NewAiModelResource` at `provider/resource_ai_model.go:24-26`; TypeName `_ai_model` at `:43-45`; markers at `:21-22`.
- Registered in `Resources()` at `provider/provider.go:97` (re-anchored 2026-12-17 after the resource-policy-rules registration shifted the block). No data source (`DataSources()` spans `provider/provider.go:105-:111`).

## Attribute table (`provider/resource_ai_model.go`)

Model `aiModelResourceModel` at `:32-41`; schema at `:47-100`; top description at `:49` — the long-form intro ("Manages a Pangolin AI model entry: one row of a provider model catalog ...", rewritten 2026-12-24; format: `provider-schema-descriptions` skill).

| tfsdk | kind | constraints / modifiers | lines |
|---|---|---|---|
| `id` | Computed Int64 | `UseStateForUnknown()` | 51-57 |
| `provider_id` | Required Int64 | `int64planmodifier.RequiresReplace()` `:61-:63` | 58-64 |
| `model_key` | Required String | none (mutable in place) | 65-68 |
| `name` | Required String | `LengthAtLeast(1)` | 69-75 |
| `list_type` | Optional+Computed String | `OneOf(allow, block)` `:81` | 76-83 |
| `enabled` | Optional+Computed Bool | `booldefault.StaticBool(true)` `:87` | 84-89 |
| `created_at` / `updated_at` | Computed Int64 (epoch ms) | — | 90-97 |

## Unique (providerId, modelKey) → 409

- Create: the server pre-selects `and(eq(providerId), eq(modelKey))` and answers `HttpCode.CONFLICT`, `Model with key ${modelKey} already exists for this provider` (`pangolin@1.26.0` `server/routers/aiProvider/createAiModel.ts:94-:112`).
- Update: same check on the changed key (`updateAiModel.ts:114`).
- The provider adds no guard or translation: the 409 text rides through `doRequest`'s `API error (%d): %s` under `Error creating AI model` (`provider/resource_ai_model.go:167`) / `Error updating AI model` (`:247`).
- Body schema: `modelKey`/`name` nonempty, `listType` `modelListTypeSchema.optional().default("allow")` (`createAiModel.ts:18-:23`) — the `allow` default is server-side, the provider models no default (`:76-:83`).

## In-place model_key update

- Update sends a changed, known, non-null `model_key` as a pointer (`provider/resource_ai_model.go:232-:234`); upstream accepts `modelKey` on `POST /ai-model/{modelId}` (`internal/client/ai_model.go:37`, `updateAiModel.ts`).
- Regression test step 3 pins the created `id` and moves `gpt-4o` → `gpt-4o-mini` (`provider/resource_ai_model_test.go:63-:74`) — a replace would change the pinned id.

## Mapper (`applyAiModel`, `provider/resource_ai_model.go:116-:148`)

- Same "settle only when unknown" discipline as `applyAiProvider`: known values are kept, still-unknown ones resolve to null; `ID`/`ModelKey`/`Name` are always taken from the row (`:128`, `:134-:135`).

## Client methods (`internal/client/ai_model.go`)

- `CreateAiModel` — `PUT /ai-provider/%d/model` `:44-:55` (201); `GetAiModel` — `GET /ai-model/%d` `:59-:70`; `UpdateAiModel` — `POST /ai-model/%d` `:73-:84`; `DeleteAiModel` — `DELETE /ai-model/%d` `:88-:92` (404 → `NotFoundError`).
- `ListAiModels` — `GET /ai-provider/%d/models` `:96-:108`, implemented but never called (wave-2 list data source). Ledger §AI model.
- Row wrapper `{model}` on every endpoint (`:50-:53`, `:65-:68`, `:80-:83`).

## Literal error strings (`provider/resource_ai_model.go`)

- `Error creating AI model` `:167`; `Error reading AI model` `:206`; `Error updating AI model` `:247`; `Error deleting AI model` `:271`.
- Read out-of-band removal: `tflog.Warn` "AI model %d was deleted out-of-band, removing it from state" `:186-:205`; Delete swallows not-found `:267-:270`.
- Import: `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` `:282-:286`; sets `path.Root("id")` `:289`.

## Acceptance tests (`provider/resource_ai_model_test.go`)

- `TestAccAiModel_Basic` `:17` — four steps: create (`list_type = "allow"` asserted `:46`), update (`block`, `enabled = false` `:59-:60`), in-place `model_key` move with pinned `modelID` (`:63-:74`), import with `ImportStateVerify` `:77-:81`.
- `TestAccAiModel_Disappears` `:195` — out-of-band delete → recreate; `CheckDestroy` `:234`.
- Fixtures parent every model on a fresh `pangolin_ai_provider` fixture with `type = "openai"` and `upstream_url = "https://api.openai.com/v1"` (`:95-:102`); parallel-safe via `testRandToken()` embedded in the provider, model, and key identities (`:22-:27`), and `modelID` pins the created id across steps (`:30-:32`).
- No test exercises the 409 path (no duplicate-key fixture).
