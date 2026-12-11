---
name: pangolin-ai-provider
description: Terraform `resource "pangolin_ai_provider"` — `resource_ai_provider.go`, `Error updating AI provider`, api_key config-ownership (settled-only-when-unknown), `upstreamUrl is required`, capabilities SizeAtLeast, `headers = []` clears.
metadata:
  provider-object: pangolin_ai_provider (resource form)
---

# pangolin_ai_provider resource

Manages an organization AI provider. Implemented in `provider/resource_ai_provider.go`, registered as `NewAiProviderResource` at `provider/provider.go:95`.

## Attributes

- Required: `org_id` (changing it forces replace), `name` (LengthAtLeast(1)), `type` (one of `openai`/`anthropic`/`googleGemini`/`vertexAi`/`bedrock`/`microsoftFoundry`/`openRouter`/`vercelAiGateway`/`custom`; changing it forces replace — the API treats type as immutable).
- Config secret: `api_key` (Optional, Sensitive, no plan modifier — config-owned).
- Optional+Computed: `upstream_url`, `auth_type` (resolved server-side from `type` when unset), `routing_mode` (`url`|`target`; only `custom` may use `target`), `capabilities` (set-valued list, `SizeAtLeast(1)` at plan time when set), `headers` (`{name, value}` pairs, value Sensitive), `skip_tls_verification` (default false), `enabled` (default true).
- Read-only: `id`, `nice_id` (server-generated), `api_key_last_chars`, `effective_upstream_url`, `created_at`, `updated_at`.

## Key behaviors

- `api_key` is settled only while unknown: Create/Import seed it, Read and Update never refill an already-settled value because the server echoes the stored plaintext key on create, single GET, and update. Removing `api_key` from config forgets it in state and leaves the stored key untouched (never rotates it to blank).
- `upstream_url` is effectively required at create for every url-routing type — that is every type except `custom` with `routing_mode = "target"`; the server answers 400 `upstreamUrl is required for <type> providers`. It is format-checked (`z.url()`); the pinned 1.26.0 does not DNS-resolve it, but the newer live image does (see `provider-test-env`).
- `custom` requires a capability set server-side (`At least one capability is required for custom providers`); an empty `capabilities` list set in config is rejected at plan time by `SizeAtLeast(1)` and can never be emptied later (the provider answers a local `Invalid AI Provider Capabilities` error rather than a guaranteed 400).
- `headers = []` clears the stored list: Update sends `[]` via `client.ClearNullableList`, which the server applies as soon as the key is present.

## Operations and endpoints

- Create: `PUT /org/{org}/ai-provider` (201, response carries the plaintext key). Read: `GET /ai-provider/{id}` (plaintext key included; 404 removes state with a `tflog.Warn`). Update: `POST /ai-provider/{id}` — sends only changed, known fields. Delete: `DELETE /ai-provider/{id}`, not-found returns quietly.
- Error titles: `Error creating AI provider`, `Error reading AI provider`, `Error updating AI provider`, `Error deleting AI provider`.
- Import: the numeric provider id; the id string is parsed (Int64 attribute) and `api_key` is seeded from the single GET, because Read never refills it. A failed lookup warns, not errors. `ImportStateVerify` passes with no ignore list.

## References

- `reference/internals.md` — attribute table, client methods, literal error strings, upstream rule citations, all with `path:line`.

## See also

- `pangolin-ai-provider-data-source` — `data "pangolin_ai_provider"`, nice_id lookup that deliberately never exposes `api_key`.
- `pangolin-ai-model` — allow/block-list entries live under an AI provider.
- `pangolin-ai-budget` — may scope a budget to a provider.
