# pangolin_ai_provider resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.26.0`.

## Registration

- Factory `NewAiProviderResource` at `provider/resource_ai_provider.go:29-31`; TypeName `_ai_provider` at `:130-132`; markers `resource.Resource` / `resource.ResourceWithImportState` at `:26-27`.
- Registered in `Resources()` at `provider/provider.go:96` (re-anchored 2026-12-17); the data source `NewAiProviderDataSource` in `DataSources()` at `provider/provider.go:109` (skill `pangolin-ai-provider-data-source`).

## Attribute table (`provider/resource_ai_provider.go`)

Model `aiProviderResourceModel` at `:37-55`; schema at `:134-262`; top description at `:136` — the long-form intro ("Manages a Pangolin organization AI provider: an upstream language-model endpoint ...", rewritten 2026-12-24; format: `provider-schema-descriptions` skill).

| tfsdk | kind | constraints / modifiers | lines |
|---|---|---|---|
| `id` | Computed Int64 | `UseStateForUnknown()` | 138-144 |
| `org_id` | Required String | `RequiresReplace()` | 145-151 |
| `name` | Required String | `LengthAtLeast(1)` | 152-158 |
| `nice_id` | Computed String | `UseStateForUnknown()`; server auto-generates (`^[a-zA-Z0-9-]+$` asserted in tests) | 159-165 |
| `type` | Required String | `OneOf(openai, anthropic, googleGemini, vertexAi, bedrock, microsoftFoundry, openRouter, vercelAiGateway, custom)` `:170`, `RequiresReplace()` `:172-174` | 166-175 |
| `upstream_url` | Optional+Computed String | none client-side | 176-180 |
| `api_key` | Optional String, Sensitive | none — config-owned, see below | 181-185 |
| `auth_type` | Optional+Computed String | `OneOf(bearer, x-api-key, x-goog-api-key, hec, cf-aig-authorization, none, passthrough)` `:191` | 186-193 |
| `routing_mode` | Optional+Computed String | `OneOf(url, target)` `:199` | 194-201 |
| `capabilities` | Optional+Computed List(String) | `SizeAtLeast(1)` `:207-209`, `UseStateForUnknown()` `:210-212` | 202-213 |
| `headers` | Optional+Computed ListNested `{name, value}`; `value` Sensitive `:226` | none | 214-231 |
| `skip_tls_verification` | Optional+Computed Bool | `booldefault.StaticBool(false)` `:235` | 232-237 |
| `enabled` | Optional+Computed Bool | `booldefault.StaticBool(true)` `:241` | 238-243 |
| `api_key_last_chars` | Computed String | — | 244-247 |
| `effective_upstream_url` | Computed String | — | 248-251 |
| `created_at` / `updated_at` | Computed Int64 (epoch ms) | — | 252-259 |

## api_key config-ownership (`applyAiProvider`, `provider/resource_ai_provider.go:278-:364`)

- Mapper comment `:293-:300`: the server echoes the stored plaintext key on create, read, and update, so only a still-unknown `api_key` is settled — from the response when answered, else null (`:316-:325`).
- Read (`:409-:449`) and Update (`:541-:569`, body built by `aiProviderUpdateBody` `:457-:487`) run the same mapper, so a config that omits `api_key` keeps the null the plan committed instead of refilling state with the echoed key.
- Update refuses to blank the stored key: rotation sends only a known, non-null changed value (`:467-:471`).
- Import seeds the key: `ImportState` calls `GetAiProvider` and sets `path.Root("api_key")` when non-empty (`:616-:626`); a failed lookup adds warning `Unable to read AI provider API key during import` (`:618-:621`) and lets the follow-up Read report.
- Upstream echo: single GET replies `toPublicAiProvider(provider, { includeApiKey: true })` (`pangolin@1.26.0` `server/routers/aiProvider/getAiProvider.ts:121-:129`); create replies the same way (`createAiProvider.ts:162`); update re-encrypts and returns the row (`updateAiProvider.ts:203-:207`). The list response omits `apiKey` (`internal/client/ai_provider.go:19-:23`).

## upstream_url rules

- Client schema says Optional+Computed "resolve to their default endpoint when unset" (`provider/resource_ai_provider.go:176-:180`; reworded 2026-12-24), but the create body is refined first: `refineProviderUpstreamFields` rejects a missing/empty `upstreamUrl` with `upstreamUrl is required for <type> providers` when `providerRequiresUpstreamUrl` holds — true for every url-routing type, i.e. everything except `custom` in `target` mode (`pangolin@1.26.0` `server/routers/aiProvider/validation.ts:94-:103`, `src/lib/aiProviderDefaults.ts:89-:95`).
- Create validates URL *format* only, via `z.url().optional().nullable()` (`createAiProvider.ts:38`). No DNS-resolution or SSRF check exists anywhere in the pinned 1.26.0 request path (grep for `dns`/`SSRF`/`lookup(` under `server/` → none); the stored URL is only consumed at gateway request time (`server/routers/aiGateway/pipeline.ts:1014-:1017`). The live test-stack image (`fosrl/pangolin:latest`, observed 2026-12-11) goes further and DNS-resolves `upstreamUrl` at create — unresolvable hosts answer 400 "Could not resolve …"; see `provider-test-env` for the fixture-grant probe consequence.
- Update can never clear the URL: `AiProviderUpdate.UpstreamURL` is `*string` with `omitempty` (`internal/client/ai_provider.go:87`), so an explicit null is unrepresentable, and the provider also skips a null plan value (`provider/resource_ai_provider.go:464-:466`). Recorded in the defect ledger §AI provider.

## capabilities

- Plan-time floor: `listvalidator.SizeAtLeast(1)` when set (`provider/resource_ai_provider.go:207-:209`); the list is Computed so an unset config takes the server-resolved default.
- `custom` requires capabilities server-side: `At least one capability is required for custom providers` (`pangolin@1.26.0` `server/routers/aiProvider/validation.ts:105-:114`); create fails with `At least one capability is required` when the resolved set is empty (`createAiProvider.ts:128-:135`).
- Emptying on update is intercepted provider-side with `Invalid AI Provider Capabilities` / `capabilities cannot be emptied; at least one capability is required.` (`provider/resource_ai_provider.go:499-:514`, in `aiProviderUpdateCapabilities`), mirroring the server's merged-row check (`updateAiProvider.ts:148-:163` re-runs the refine; message at `validation.ts:115-:125`).

## headers clear path

- Update sends `client.ClearNullableList[client.AiProviderHeader]()` (i.e. `[]`) when the list goes null/empty, and `NewNullableList` to replace (`provider/resource_ai_provider.go:526-:539`, in `aiProviderUpdateHeaders`; clear at `:531`, replace at `:537`); helpers at `internal/client/client.go:141-:167` (`NullableList` `:141`, `NewNullableList` `:160`, `ClearNullableList` `:165`).
- Upstream applies the list as soon as the key is present (`pangolin@1.26.0` `updateAiProvider.ts:209-:212`), so `[]` empties it. Header values are stored encrypted but returned decrypted (`internal/client/ai_provider.go:13-:16`, schema `:217`).
- Keep-known hazard: Read keeps a known `headers` list when the API answers none (`provider/resource_ai_provider.go:343-:349`) — out-of-band clearing is invisible. Ledger §AI provider.

## Client methods (`internal/client/ai_provider.go`)

- `CreateAiProvider` — `PUT /org/%s/ai-provider` `:99-:110` (201, plaintext key).
- `GetAiProvider` — `GET /ai-provider/%d` `:114-:125`; `GetAiProviderByNiceID` — `GET /org/%s/ai-provider/%s` `:130-:141` (same shape incl. plaintext key).
- `UpdateAiProvider` — `POST /ai-provider/%d` `:145-:156`; `DeleteAiProvider` — `DELETE /ai-provider/%d` `:161-:165` (404 arrives as `NotFoundError`).
- `ListAiProviders` — `GET /org/%s/ai-providers` `:170-:182`, implemented but never called (wave-2 list data source). Ledger §AI provider.
- `AiProviderUpdate.NiceID` (`:86`) exists on the wire type but the provider never sends it.

## Literal error strings (`provider/resource_ai_provider.go`)

- `Error creating AI provider` `:397`; `Error reading AI provider` `:439`; `Error updating AI provider` `:558`; `Error deleting AI provider` `:585`.
- Import shape error `Unexpected Import Identifier` / `Expected id to be an integer. Got: %q` `:596-:602`; key-seed warning `:618-:621`.
- Read out-of-band removal: `tflog.Warn` "AI provider %d was deleted out-of-band, removing it from state" `:419-:437`; Delete swallows not-found `:581-:584`.

## Acceptance tests (`provider/resource_ai_provider_test.go`)

- `TestAccAiProvider_Basic` `:20` — four steps: create (checks via `testAccAiProviderChecks` `:109-:127`, incl. `nice_id` regex and `ExpectSensitiveValue` on `api_key`), update (name, capabilities, headers, `skip_tls_verification`, key rotation `:51-:70`), type flip to `custom` with `plancheck.ExpectResourceAction(...Replace)` `:75-:94`, import with `ImportStateVerify` and no ignore list `:97-:101`.
- `TestAccAiProvider_ApiKeyRemoval` `:208` — regression: re-apply without `api_key` must settle the attribute to null (`:242-:245`) with a clean post-apply plan.
- `TestAccAiProvider_HeadersCleared` `:255` — regression: `headers = []` survives apply (`:286-:289`).
- `TestAccAiProvider_Disappears` `:358` — out-of-band delete → recreate; `CheckDestroy` `:401`.
- Every fixture sets `upstream_url` explicitly (`:141`, `:166`, `:194`, `:309`, `:337`) — consistent with the create-time required rule.

## Docs vs code

- Schema text claims known types resolve a default `upstream_url` when unset (`:179`); the create refine requires it anyway — practitioners must always set it except `custom` + `routing_mode = "target"`.
- tfplugindocs renders no defaults/validators/plan modifiers (systemic ledger row), so `RequiresReplace` on `type`, `SizeAtLeast(1)`, and the defaults at `:235`/`:241` are absent from `docs/resources/ai_provider.md`.
