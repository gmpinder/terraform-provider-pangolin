# pangolin_ai_provider data source internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.26.0`.

## Registration

- Factory `NewAiProviderDataSource` at `provider/data_source_ai_provider.go:15-17`; marker `datasource.DataSource` at `:13` (plain interface — no Search/List/Configure-list variants).
- TypeName `_ai_provider` at `:42-44` — same TypeName as the resource, different namespace, like `pangolin_role` (the ledger's open question there).
- Registered in `DataSources()` at `provider/provider.go:109` (block spans `:105-:111`, re-anchored 2026-12-17).

## Schema (`provider/data_source_ai_provider.go:46-:130`)

- Required: `org_id` `:54-:57`, `nice_id` `:58-:61`. Everything else Computed: `id` `:50-:53`, `name`, `type`, `upstream_url`, `auth_type`, `routing_mode`, `capabilities`, `headers` (nested `{name, value}` with `value` Sensitive `:96-:100`), `skip_tls_verification`, `enabled`, `api_key_last_chars` `:112-:115`, `effective_upstream_url`, `created_at`, `updated_at`.
- The absence of `api_key` is deliberate; the attribute's own text carries the reason: "The key itself is deliberately not exposed: the lookup echoes the plaintext upstream key, which must not land in state." (`:114`).
- Model `aiProviderDataSourceModel` `:23-:40` has no `ApiKey` field; `Read` maps every other wire field (`:178-:199`).

## Client call

- `GetAiProviderByNiceID` at `internal/client/ai_provider.go:129-:140`: `GET /org/%s/ai-provider/%s` (`url.PathEscape` on nice_id `:130`); response wrapper `{provider}` `:135-:137`. Upstream route registered at `pangolin@1.26.0` `server/routers/aiProvider/getAiProvider.ts:66-:83`; the reply runs `toPublicAiProvider(provider, { includeApiKey: true })` (`:121-:129`) — the plaintext key crosses the wire and the provider discards it.

## Miss handling (`provider/data_source_ai_provider.go:152-:176`)

- `notFound` closure `:157-:162`: title `AI provider not found`, message `Could not find AI provider with nice_id %q in organization %q`.
- Two shapes reach it: the `IsNotFound` 404 branch `:166-:169`, and `provider.ID == 0` — the API's own key absent from an otherwise-successful envelope `:173-:176`.
- Other errors: `Error reading AI provider` `:170`.

## Acceptance tests (`provider/data_source_ai_provider_test.go`)

- `TestAccAiProviderDataSource_Basic` `:16` — creates a `pangolin_ai_provider` fixture (config carries `api_key` `:95`) and reads it back through `data`; not-found path asserted with `ExpectError: regexp.MustCompile("(?i)not found.*")` `:59`.

## Cross-object notes

- The resource's `nice_id` is Computed-only (`provider/resource_ai_provider.go:159-:165`); the update wire type carries `niceId` (`internal/client/ai_provider.go:85`) but the provider never sends it, so renaming is not modeled.
