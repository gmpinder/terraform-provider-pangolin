---
name: pangolin-target
description: Terraform `resource "pangolin_target"` — `provider/resource_target.go`, `health_check`, `AlsoRequires` pairs.
metadata:
  provider-object: pangolin_target (resource form)
---

# pangolin_target resource

Manages a Pangolin target (an upstream a site resource proxies to). Implemented in `provider/resource_target.go`, registered as `NewTargetResource` (`provider/provider.go:90`).

## Attributes

- Required: `resource_id` (Int64, RequiresReplace — the owning `pangolin_resource`), `site_id` (Int64, RequiresReplace), `ip` (String), `port` (Int32, `Between(1, 65535)`).
- Optional+Computed: `method` (String, default `http`, `OneOf(http, https, h2c)`), `enabled` (Bool, default `true`), `priority` (Int32, default `100`, `Between(1, 100)`).
- Optional only, paired by `AlsoRequires`: `path` ↔ `path_match_type` (`OneOf(prefix, exact, regex)`) and `rewrite_path` ↔ `rewrite_path_type` (`OneOf(prefix, exact, regex, stripPrefix)`). Set one without the other and planning fails.
- Computed output: `id` (Int64 — API `targetId`, not `resourceId`).

## Nested `health_check` (SingleNestedAttribute, optional)

Required children: `hostname` (String), `port` (Int32, 1–65535). Optional: `enabled` (default `false`), `path` (`LengthAtLeast(1)`), `scheme` (default `http`, `OneOf(http, https)`), `mode` (default `http`, single-valued `OneOf("http")`), `interval` and `unhealthy_interval` (Int32, default 5, `AtLeast(5)`), `timeout` (default 1, `AtLeast(1)`), `follow_redirects` (default `true`), `method` (default `GET`, `OneOf(GET, PUT, POST, HEAD, DELETE)`), `status` (Int32, `AtLeast(1)` — optional but *not* Computed, so it is not filled in for you), `tls_server_name`, and `headers` (ListNestedAttribute of required `name`/`value`).

## Operations and endpoints

- Create: `PUT /resource/{resource_id}/target` — keyed by `resource_id`, not by the target's own id.
- Read: `GET /target/{id}`. Update: `POST /target/{id}` (response discarded). Delete: `DELETE /target/{id}`.
- Import identifier: a bare integer target id — no `org_id` prefix, unlike the other objects in this provider.

## Pitfalls

- **Read corrupts `health_check.enabled`**: the health-check block is rebuilt from `target.Enabled` — the top-level target's enabled flag — instead of the health-check's own field (`provider/resource_target.go:389`). Create and Update use the correct field, so `health_check.enabled` flips on the first re-read after you set it.
- `health_check` is only rebuilt from the API when both the hostname and port come back non-null (`provider/resource_target.go:387-388`); otherwise the block in the plan is echoed back. The `headers` sub-block has an additional non-null guard (`:405`), so absent headers stay null.
- 404 tolerance now present: a missing target removes state from `Read` with a `tflog.Warn` ("Target %d of resource %d was deleted out-of-band, removing it from state", `provider/resource_target.go:371-:390`) and `Delete` returns quietly on not-found (`:534`); other errors still hard-fail.
- `Update` discards the server response and re-applies only `id`; every other attribute comes from the plan, so create and read can disagree.
- Import seeds only `id`; the follow-up `Read` must populate the other required attributes.

## References

- `reference/internals.md` — full attribute table with line numbers, client endpoints, literal error strings, doc/code discrepancies, all cited `path:line`.

## See also

- `pangolin-resource` — the parent whose `resource_id` this type stores.
- `pangolin-site` / `pangolin-site-resource` — supply `site_id`.
- `pangolin-role` — roles gate which clients reach a site resource.
