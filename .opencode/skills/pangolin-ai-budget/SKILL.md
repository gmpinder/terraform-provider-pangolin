---
name: pangolin-ai-budget
description: Terraform `resource "pangolin_ai_budget"` — `resource_ai_budget.go`, at-most-one scope ("At most one scope attribute may be set"), unique (scope,unit,period) 409, Nullable scope clearing, one-POST scope switch.
metadata:
  provider-object: pangolin_ai_budget (resource form)
---

# pangolin_ai_budget resource

Manages an organization AI spend budget: a cap of `amount` `unit` per `period`, optionally scoped to one target. Implemented in `provider/resource_ai_budget.go`, registered as `NewAiBudgetResource` at `provider/provider.go:98`.

## Attributes

- Required: `org_id` (changing it forces replace — no move endpoint), `amount` (Float64, must be > 0), `unit` (`usd`|`tokens`).
- Scope — at most one of: `provider_id`, `model_id`, `resource_id`, `site_resource_id`, `role_id`, `virtual_api_key_id` (string). Setting none makes the budget org-wide.
- Optional+Computed: `period` (`monthly`/`yearly`/`lifetime`/`daily`/`hourly`/`weekly`; server default `monthly`), `enforcement` (`hard`|`soft`; server default `hard`), `enabled` (default true).
- Read-only: `id`, `created_at`, `updated_at`.

## Key behaviors

- Two scopes at once fail at plan time: ValidateConfig title `Invalid AI Budget Scope`, message "At most one scope attribute may be set on an AI budget, N were configured: ...". An attribute bound to a not-yet-resolved expression still counts as configured.
- A scope holds only one budget per `(unit, period)` pair: the server answers 409 `A <period> <unit> budget already exists for this scope`. There is no plan-time guard — org-wide fixtures in parallel tests collide unless they diversify `(unit, period)` (the weekly/usd Disappears fixture exists for exactly that reason).
- Scopes clear to null and switch atomically: removing a scope sends an explicit null (budget becomes org-wide), and swapping scope A→B travels in one POST — the new id on its column plus a null on the old one — which the server validates as a merged row.
- Clearing scope to org-wide still hits the 409 rule against any existing org-wide budget of the same `(unit, period)`.

## Operations and endpoints

- Create: `PUT /org/{org}/ai-budget` (201). Read: `GET /ai-budget/{id}` (404 removes state with a `tflog.Warn`). Update: `POST /ai-budget/{id}` (changed fields only, Nullable columns). Delete: `DELETE /ai-budget/{id}`, not-found returns quietly.
- Error titles: `Error creating AI budget`, `Error reading AI budget`, `Error updating AI budget`, `Error deleting AI budget`.
- Import: the numeric budget id, parsed to Int64; `ImportStateVerify` passes with no ignore list.

## References

- `reference/internals.md` — attribute table, scope diff helpers, literal error and 409 strings, fixture-race notes, all with `path:line`.

## See also

- `pangolin-ai-provider` / `pangolin-ai-model` — common scope parents.
- `pangolin-virtual-api-key` — the only scope that takes a string id.
