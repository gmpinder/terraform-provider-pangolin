---
name: pangolin-ai-model
description: Terraform `resource "pangolin_ai_model"` — `resource_ai_model.go`, provider_id RequiresReplace, `Model with key ... already exists for this provider` (409), list_type allow|block server-defaulted allow, model_key updatable in place.
metadata:
  provider-object: pangolin_ai_model (resource form)
---

# pangolin_ai_model resource

Manages an AI model allow/block-list entry under an AI provider. Implemented in `provider/resource_ai_model.go`, registered as `NewAiModelResource` at `provider/provider.go:97`.

## Attributes

- Required: `provider_id` (Int64; changing it forces replace — models live under a provider and the server pins uniqueness to the pair), `model_key` (the upstream identifier, e.g. `gpt-4o`), `name` (LengthAtLeast(1)).
- Optional+Computed: `list_type` (`allow`|`block`; the server defaults unset rows to `allow`), `enabled` (default true).
- Read-only: `id`, `created_at`, `updated_at`.

## Key behaviors

- Uniqueness is `(providerId, modelKey)`, enforced server-side on both create and update: a duplicate answers 409 `Model with key <key> already exists for this provider`. The provider has no plan-time guard, so it surfaces as a raw API error under `Error creating AI model` / `Error updating AI model`.
- `model_key` is updatable **in place**: a changed key is sent as-is and the row keeps its id — no replace, unlike `provider_id`.
- `list_type` is never cleared: a null or unknown plan value is skipped, leaving the stored/server-default value.

## Operations and endpoints

- Create: `PUT /ai-provider/{providerId}/model` (201). Read: `GET /ai-model/{id}` (404 removes state with a `tflog.Warn`). Update: `POST /ai-model/{id}` (changed, known fields only). Delete: `DELETE /ai-model/{id}`, not-found returns quietly.
- Error titles: `Error creating AI model`, `Error reading AI model`, `Error updating AI model`, `Error deleting AI model`.
- Import: the numeric model id, parsed to Int64; `ImportStateVerify` passes with no ignore list.

## References

- `reference/internals.md` — attribute table, client methods, literal error strings and 409 citations, all with `path:line`.

## See also

- `pangolin-ai-provider` — the parent; its `type` is immutable (replace), and `provider_id` here inherits that pin.
- `pangolin-ai-budget` — may scope a budget to a model.
