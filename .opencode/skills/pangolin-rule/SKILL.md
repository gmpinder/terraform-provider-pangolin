---
name: pangolin-rule
description: Terraform `resource "pangolin_rule"` — `provider/resource_rule.go`, the `action`/`match` enums, `Failed to get rule`, rules past the 1000-rule page.
metadata:
  provider-object: pangolin_rule (resource form)
---

# pangolin_rule resource

Manages a block/allow rule attached to a `pangolin_resource`: take `action` on `value` when the request matches the `match` category, evaluated in `priority` order (lower first). Implemented in `provider/resource_rule.go`, registered in `Resources()` at `provider/provider.go:93`. There is **no rule data source** — `DataSources()` (`provider/provider.go:98`) registers only role and site.

## Attributes

- Required: `resource_id` (Int64, `RequiresReplace`), `action` (`OneOf("ACCEPT","DROP","PASS")` `:67`), `match` (`OneOf("CIDR","IP","PATH","COUNTRY","ASN")` `:74`), `value` (`LengthAtLeast(1)` `:81`), `priority` (Int32, `AtLeast(0)` `:88`).
- Optional+Computed: `enabled` (default `true` `:94`; the attribute carries no description of its own).
- Computed: `id` (Int64 — wire key `ruleId`).

## How a rule takes effect

- Scope is the URL, not the body: `resource_id` is a path parameter (`internal/client/rule.go:20`); the JSON body never mentions the resource.
- The parent gates rules entirely: `apply_rules` on `pangolin_resource` (`provider/resource_resource.go:295`, "Apply block list rules." `:298`) — and it `ConflictsWith` the proxy fields (`:300`), so a proxy-mode resource cannot use rules at all.

## Operations and endpoints

- Create: one call, `PUT /resource/{resource_id}/rule` (`internal/client/rule.go:19-21`); `id` comes back in the response (`:137`).
- Read: **there is no singular GET endpoint**. `GetRule` lists `GET /resource/{resource_id}/rules` and scans for the id (`internal/client/rule.go:55`, `:61`); a miss is an error, not a removal.
- Update: `POST /resource/{resource_id}/{rule_id}` (`:184`), response discarded, `id` re-taken from state (`:190`).
- Delete: `DELETE /resource/{resource_id}/{rule_id}` (`internal/client/rule.go:69-70`).
- Import identifier: a bare integer rule id — no `resource_id/` prefix (`:210`).

## Pitfalls

- **The published example is invalid**: `action = "ALLOW"` (`examples/resources/pangolin_rule/resource.tf:3`, mirrored at `docs/resources/rule.md:18`) violates `OneOf("ACCEPT","DROP","PASS")` (`:67`) — copying it fails at parse.
- **Import is unusable as shipped**: `ImportState` sets only `path.Root("id")` (`:219`), so `resource_id` stays null and the next `Read` calls `GetRule(0, …)` (`:149`) → "Failed to get rule". Declare rules in config instead.
- **`match` is stricter than the API**: the spec accepts `REGION` on create (`tests/env/config/openapi.yaml:2813`) and `COUNTRY_IS_NOT` on update (`:2945`); the provider's `OneOf` (`:74`) omits both, so region rules can't be expressed.
- **Rules past 1000 break Read**: `ListRules` sends no `limit`/`offset` (`internal/client/rule.go:43`) and the API defaults `limit` to `'1000'` (`openapi.yaml:3003`), so a rule outside the first page makes Read fail with `failed to get rule %d on resource %d` (`internal/client/rule.go:65`).
- **Policy-backed resources null out `resource_id`**: when a resource inherits rules from a default policy, the list items carry `resourceId: null`, so Read writes `resource_id = null` (`:160`) and Update/Delete then address resource 0.
- **No 404 tolerance**: an out-of-band deletion fails Read and keeps state; a failed Delete keeps state too (the framework clears state only when the handler adds no error — `terraform-plugin-framework@v1.19.0` `internal/fwserver/server_deleteresource.go:127-129`).
- `enabled` is always serialized: the wire field is a plain `bool` with no `omitempty` (`internal/client/rule.go:16`), so the default `true` ships even if you never set it.
- `resource_id`'s description is a copy/paste leftover — "The ID of the resource this **target** belongs to." (`:58`), and it shows up in the generated docs (`docs/resources/rule.md:42`).

## References

- `reference/internals.md` — attribute/schema map, endpoint-to-spec comparison, literal error strings, docs drift, upstream list-response behavior; all cited `path:line`.

## See also

- `pangolin-resource` — the parent that carries `apply_rules` and supplies `resource_id`.
- `pangolin-target` — the other object hanging off the same resource.
