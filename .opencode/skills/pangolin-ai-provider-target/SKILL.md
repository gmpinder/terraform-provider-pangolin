---
name: pangolin-ai-provider-target
description: Terraform `resource "pangolin_ai_provider_target"` — `resource_ai_provider_target.go`, targets of an AI provider in target routing mode; `AI provider must use target routing mode`, `Only custom AI providers support targets`, priority 1-1000, state-aware update nulls, `headers = []` clear sentinel.
metadata:
  provider-object: pangolin_ai_provider_target (resource form)
---

# pangolin_ai_provider_target resource

Manages a target of an AI provider that routes requests through targets. Implemented in `provider/resource_ai_provider_target.go`, registered as `NewAiProviderTargetResource` (`provider/provider.go:98`).

## Attributes

- Required: `provider_id` (Int64, RequiresReplace — the owning `pangolin_ai_provider`), `site_id` (Int64, RequiresReplace), `ip` (String — an IP or a hostname), `port` (Int32, `Between(1, 65535)`).
- Optional+Computed: `method` (String, default `https`, `OneOf(http, https)` — `h2c` is resource-targets only), `enabled` (Bool, default `true`), `priority` (Int32, default `100`, `Between(1, 1000)` — provider targets allow 1-1000, wider than `pangolin_target`'s 1-100; higher wins when several targets match).
- Optional only, paired by `AlsoRequires`: `path` ↔ `path_match_type` (`OneOf(prefix, exact, regex)`) and `rewrite_path` ↔ `rewrite_path_type` (`OneOf(prefix, exact, regex, stripPrefix)`).
- Nested `health_check` (SingleNestedAttribute, optional): the same shape as `pangolin_target`'s — required `hostname`/`port`, `headers` `{name, value}` pairs. Top-level `mode` is not an attribute; `health_check.mode` is forced `"http"` server-side for provider targets and carries no meaning.
- Computed output: `id` (the API `targetId`), `internal_port` (allocated on the site at create, reassigned on update; null for local sites), `hc_health` (`healthy`/`unhealthy`/`unknown`).

## Operations and endpoints

- Create: `PUT /ai-provider/{provider_id}/target` (201) — keyed by provider id; every PUT inserts a new target (no upsert: a duplicate only warns server-side).
- Read: `GET /target/{id}`. Update: `POST /target/{id}` with a state-aware `TargetUpdate` body. Delete: `DELETE /target/{id}`. The generic routes accept provider-owned targets (`verifyApiKeyTargetAccess`).
- Error titles: `Error creating AI provider target`, `Error reading AI provider target`, `Error updating AI provider target`, `Error deleting AI provider target`.
- Import identifier: a bare integer target id — the same dialect as `pangolin_target`.

## Pitfalls

- Provider prerequisites: the provider must be type `custom` with `routing_mode = "target"`, else the server 400s `AI provider must use target routing mode` / `Only custom AI providers support targets`. Target-routed providers carry no `upstream_url` — the server clears it when target routing is on.
- Update semantics: the server RETAINS omitted nullable hc fields (only `hcEnabled` coerces false and `hcHeaders` clears on omission), so the provider resends the full body with state-aware explicit nulls — plan-null + prior-non-null → null; whole `health_check` removal → `hcEnabled=false` + nulls for all 12 hc nullables + a null headers list. `headers = []` is the clear sentinel (`ClearNullableList`) and round-trips as an empty list.
- Read 404 removes state with a warn; Delete tolerates 404. The health-check rebuild is gated on `hcHostname`/`hcPort` non-null and emits typed-null headers (as in `pangolin_target`).
- Known gap: create-time `health_check.headers = []` cannot be expressed — the create body's `omitempty` drops the empty slice, the server stores NULL, Read emits a typed null, and the null-vs-`[]` diff self-heals only on the first update via `ClearNullableList`. Ledger §AI provider target.

## References

- `reference/internals.md` — full attribute table, the update omit-vs-null table, client endpoints, literal error strings, upstream rule citations, all with `path:line`.

## See also

- `pangolin-target` — the house template: shared `health_check` shape and the generic `/target/{targetId}` routes.
- `pangolin-ai-provider` — the parent; must be `type = "custom"` with `routing_mode = "target"` before any target can exist.