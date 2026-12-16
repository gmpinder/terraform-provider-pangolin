---
name: pangolin-resource-ai-provider
description: Terraform `resource "pangolin_resource_ai_provider"` — `provider/resource_resource_ai_provider.go`, AI provider attachments on inference resources; pair identity `<resource_id>/<provider_id>` (no server-side id; composite import); whole-list-replace set endpoint — creates sharing a resource serialize via `depends_on`; `AI providers can only be attached to inference-mode resources`.
metadata:
  provider-object: pangolin_resource_ai_provider (resource form)
---

# pangolin_resource_ai_provider resource

Manages an AI provider attachment on a `pangolin_resource` — how the resource consumes the attached provider's AI model catalog. Implemented in `provider/resource_resource_ai_provider.go`, registered as `NewResourceAiProviderResource` (`provider/provider.go:99`).

## Attributes

- Required: `resource_id` (Int64, RequiresReplace, `AtLeast(1)`) and `provider_id` (Int64, RequiresReplace, `AtLeast(1)`) — the pair is the attachment's identity; there is NO server-side id. Changing either half replaces the attachment.
- Optional+Computed: `access_mode` (String, default `inherit`, `OneOf(inherit, select)` — `inherit` uses the provider's own allow/block model lists, `select` serves the models chosen on the resource), `enabled` (Bool, default `true` — the attachment's own flag, distinct from the provider's).
- Computed echoes from the list item: `provider_name`, `provider_type`, `provider_nice_id`, `provider_enabled` (the provider's own enabled flag); they drift when the provider itself changes.
- Computed: `id` — the composite string `"<resource_id>/<provider_id>"`; the same string is the import identifier.

## Operations and endpoints

- Create and Update are a read-modify-write through `POST /resource/{id}/ai-providers` (whole-list replace): every sibling attachment is resent untouched, this provider's entry is replaced or appended. The server dedupes by provider (last entry wins) and an empty list clears every attachment.
- Read: `GET /resource/{id}/ai-providers` — list, then filter by `provider_id` (the list-and-filter dialect of `pangolin_rule`). Delete: `POST /resource/{id}/ai-providers/remove`.
- Error titles: `Error creating AI provider attachment`, `Error reading AI provider attachment`, `Error updating AI provider attachment`, `Error deleting AI provider attachment`; settle failures are titled `Error settling AI provider attachment`.
- Import identifier: the same composite `<resource_id>/<provider_id>`, digits-only halves parsed through `parseRuleImportPart`; import the parents first — an unimported parent leaves its id unknown and the RequiresReplace modifiers would destroy the just-imported attachment.

## Pitfalls

- Parent must use `mode = "inference"`: the three write routes (set/add/remove) 400 `AI providers can only be attached to inference-mode resources`; the LIST route has no mode check (a non-inference resource lists empty). The provider must exist in the resource's org (`One or more AI providers were not found in this organization`) and be enabled (`AI provider with ID %d is disabled`).
- Concurrent creates that share a resource race through the whole-list-replace endpoint — last-writer-wins can silently drop one attachment; serialize them with `depends_on` (the docs example and the tests do).
- The `add` endpoint forces the target provider to `accessMode inherit` + `enabled true` — it cannot express this resource's attributes; the client method exists for parity only, deliberately unwired (ledger §Resource AI provider).
- `remove` 404s `AI provider is not attached to this resource` when the attachment is absent; spec drift: the endpoint description says "At least one provider must remain" but the handler passes `requireAtLeastOne: false` — removing the last attachment is legal, and Delete tolerates the 404.
- `access_mode = "select"` attaches cleanly with no model subset; the subset itself rides the resource model-list API, which has no TF surface (ledger §Resource AI provider).
- Read removes state on both a 404 (parent gone) and a list-miss (detached out-of-band, or the provider deleted — the server list is an INNER JOIN); every attribute is re-seeded from the settled list item, so ImportStateVerify passes with no ignores.

## References

- `reference/internals.md` — full attribute table, the splice/settle mechanics, endpoints with openapi anchors, literal error strings, upstream citations, the seven test groups, the five examples; all `path:line`.

## See also

- `pangolin-resource` — the parent; must be `mode = "inference"` before any attachment can exist.
- `pangolin-ai-provider` — the parent provider; must be in the resource's org and enabled.
- `pangolin-rule` — the attachment-family template: list-and-filter read, composite import dialect.