---
name: pangolin-ai-provider-data-source
description: Terraform `data "pangolin_ai_provider"` — `data_source_ai_provider.go` nice_id lookup, `AI provider not found`, api_key deliberately never exposed (api_key_last_chars is the display field).
metadata:
  provider-object: pangolin_ai_provider (data source form)
---

# pangolin_ai_provider data source

`data "pangolin_ai_provider"` fetches an organization AI provider by its org-scoped human-readable id. Implemented in `provider/data_source_ai_provider.go`, registered as `NewAiProviderDataSource` at `provider/provider.go:106`.

## Attributes

- Required inputs: `org_id`, `nice_id` (unique within the organization).
- Outputs: `id` (numeric), `name`, `type`, `upstream_url`, `auth_type`, `routing_mode`, `capabilities`, `headers` (value Sensitive), `skip_tls_verification`, `enabled`, `api_key_last_chars`, `effective_upstream_url`, `created_at`, `updated_at`.
- **No `api_key` attribute, by design**: `GET /org/{org}/ai-provider/{niceId}` echoes the plaintext upstream key, and the mapper simply never copies it, so the secret cannot land in state; `api_key_last_chars` is the display field.

## Behavior

- Read calls `GetAiProviderByNiceID` → `GET /org/{org}/ai-provider/{niceId}`; no list scan, no query parameters.
- A miss fails with `AI provider not found` / `Could not find AI provider with nice_id %q in organization %q` — covering both the 404 and the successful-envelope-with-empty-provider shape (`providerId == 0` means the reply carried no row).
- Other API failures: `Error reading AI provider` (same title as the resource's Read).
- Unlike `data "pangolin_site"` / `data "pangolin_role"`, this source is a true singular endpoint, so matching is exact and there is no first-match-wins ambiguity.

## References

- `reference/internals.md` — schema, client call, literal error strings, all with `path:line`.

## See also

- `pangolin-ai-provider` — the resource form; it manages `api_key` as config-owned state, so feed this source's `id` there rather than reaching for the key.
