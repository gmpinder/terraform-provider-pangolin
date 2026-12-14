---
name: provider-defects
description: Maintenance ledger of every recorded hole across the provider — `IdpPost`, `Error reading site`, `no replacement role found` delete guard, `responseHeaders` unmodeled, objects with no test file, AI-wave keep-known drift blind spots and unwired `List*` clients.
metadata:
  ledger: all pangolin_* objects
---

# Provider defect ledger

One row per defect, each naming an action. `reference/defects.md` carries the evidence and status; this summary routes to it.

## Work the ledger in this order

1. **SEMANTIC — `IdpPost`**: **FIXED** — `IdpPost` (`internal/client/idp.go:31-:34`) now **embeds** the named `Idp`/`IdpOidcConfig` types; Go's JSON promotion builds the flat body both write endpoints demand (`additionalProperties: false`), and the live server accepts it — suite green, 2026-12-11. Adjudication in `reference/defects.md` §IDP.
2. **CRASHES** — clear: the `pangolin_idp` Read null-deref is FIXED (nil guards at `provider/resource_idp.go:276-:284`/`:286-:297`, 2026-12-12 — error-not-remove, `terraform state rm` hint, test-unreachable; §IDP); the `pangolin_rule` `GetRule` nil-deref was FIXED earlier (`internal/client/rule.go:99`).
3. **FAILS-RUN** — the systemic 404 hole is **FIXED**: `doRequest` answers `NotFoundError` (`internal/client/client.go:204-206`) and `IsNotFound` (`:58-61`) is the typed signal every resource branches on.
4. **SILENT-DRIFT** — plans that never converge: dropped `omitempty` fields (the resource's clearable `post_auth_path`/`tls_server_name`/`host_header` now send explicit nulls — §Resource), discarded Update responses, keep-known rebuild mappers (`headers`, `resource_ids` — §AI provider, §Virtual API key).
5. **SPEC-DRIFT** — unmodeled knobs (`responseHeaders`, `tags`, `sessionRevalidation`, `skipToIdpId`, the granular add/remove endpoints) and the unwired `ListAiProviders`/`ListAiModels`/`ListAiBudgets`/`ListVirtualApiKeys` clients.
6. **DOCS-GAP / TEST-GAP** — generated docs drop every default, validator, and plan modifier; only the role and site data sources still lack a test file.

## Ledger coverage

| Object | Top open task | Ledger section |
|---|---|---|
| `pangolin_resource` | model `responseHeaders`; add an `UpgradeState` test — Update clearing, admin-role validator, `ConflictsWith()` args, and server-side residue (ungated lists, W2 whitelist gate, headers clear-form) FIXED; subdomain omit-vs-clear decided (omit path kept) | §Resource |
| `pangolin_target` | health-check flag lost on rebuild — FIXED (`HCEnabled` + typed-null headers); residual: no clearing branch when the API returns no hostname/port | §Target |
| `pangolin_rule` | batch policy endpoint; per-category `value` validation — paging, nil-deref, import, destroy, and prose all FIXED | §Rule |
| `pangolin_idp` | Create is not atomic; `redirect_url` is a create-time snapshot (imported IdPs read it unset) — Read null-deref, `IdpPost`, and the optional-path churn are FIXED | §IDP |
| `pangolin_role` | delete replacement resolved per-org — FIXED | §Role |
| `pangolin_role` (data source) | resolve the `pangolin_role` TypeName collision experimentally | §Role data source |
| `pangolin_site` | carry the dropped `type`/`name` constraints in prose; role-shaped import messages — `nice_id` regex and its tests FIXED | §Site |
| `pangolin_site_resource` | no `UpgradeState`/state-compat test; create drops `enabled` — stale docs row FIXED | §Site resource |
| `pangolin_site` (data source) | the name scan is undocumented; only the numeric id is exposed | §Site data source |
| `pangolin_ai_provider` | keep-known blind spot hides out-of-band `headers` clears; `upstream_url` unnull-able on update; `ListAiProviders` unwired | §AI provider |
| `pangolin_ai_model` | `ListAiModels` unwired | §AI model |
| `pangolin_ai_budget` | `ListAiBudgets` unwired; `org_id` `RequiresReplace` untested (single `test-tf` org) | §AI budget |
| `pangolin_virtual_api_key` | keep-known blind spot for `resource_ids`; emails removal is a server-side no-op; `ListVirtualApiKeys` unwired; `org_id` replace untested | §Virtual API key |
| all | carry the constraints tfplugindocs drops in prose | §Systemic |

## Before acting on a row

- Re-read the anchor (`grep` the title, flag, or field) — anchors age; a row whose line no longer matches is stale, not fixed.
- Mark status in the ledger: `confirmed` (reproduced), `open-question` (needs a real plan), `fixed`, `wontfix`.
- One task per commit; Conventional Commits, `semantic.yml` gates the branch. After a code change, rerun `make docs` and `make test-acc` (`make test-acc-one TEST=<regex>` runs one case); after a docs change, regenerate rather than hand-edit `docs/`.
- When a new object skill is written, append its holes to this ledger in the same row shape — the ledger is the queue, the object references stay the detail.

## References

- `reference/defects.md` — the full ledger: every row with class, `path:line` evidence, task, and status; sections per object plus a §Systemic one. Read it to act; read an object's own reference for mechanics.

## See also

- The object skills — behavior and schema for each row; the roster lives in `.opencode/skills/README.md`.
- `provider-docs` — generated-docs rendering facts (example labels as `#` comments, no caption mechanism, no defaults/validators/modifiers).
