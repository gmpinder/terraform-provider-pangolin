---
name: provider-defects
description: Maintenance ledger of every recorded hole across the provider — `IdpPost`, `Error reading site`, `no replacement role found` delete guard, `responseHeaders` unmodeled, objects with no test file, AI-wave keep-known drift blind spots, unwired `List*` clients, the concurrent site-create subnet-lock 500 flake, the API key actions spec-vs-server drift (openapi `maxItems: 1` vs any non-empty `actionIds`), and the framework set-defaults bug binding SetNestedAttribute defaults (the `ModifyPlan` reconstructions are load-bearing).
metadata:
  ledger: all pangolin_* objects
---

# Provider defect ledger

One row per defect, each naming an action. `reference/defects.md` carries the evidence and status; this summary routes to it.

## Classes and work order

Every row is shaped **Class — hole — evidence — task — status**. Class vocabulary: BLOCKS-BUILD, CRASHES, FAILS-RUN, SILENT-DRIFT, MISLABEL, DEAD-CODE, SPEC-DRIFT, DOCS-GAP, TEST-GAP, CLEANUP, INFO. Triage classes highest first: **SEMANTIC → CRASHES → FAILS-RUN → SILENT-DRIFT → SPEC-DRIFT → DOCS-GAP/TEST-GAP**. Per-row evidence, `path:line` anchors, and fix history live in `reference/defects.md`, not here.

## Ledger coverage

Each object maps to a ledger section; read the section for its rows, evidence, and status — this table only routes.

| Object | Ledger section |
|---|---|
| `pangolin_resource` | §Resource |
| `pangolin_target` | §Target |
| `pangolin_rule` | §Rule |
| `pangolin_resource_policy_rules` | §Resource policy rules |
| `pangolin_idp` | §IDP |
| `pangolin_role` | §Role |
| `pangolin_role` (data source) | §Role data source |
| `pangolin_site` | §Site |
| `pangolin_site_resource` | §Site resource |
| `pangolin_site` (data source) | §Site data source |
| `pangolin_ai_provider` | §AI provider |
| `pangolin_ai_model` | §AI model |
| `pangolin_ai_budget` | §AI budget |
| `pangolin_virtual_api_key` | §Virtual API key |
| `pangolin_api_key` | §API key |
| `pangolin_ai_provider_target` | §AI provider target |
| `pangolin_resource_ai_provider` (removed pre-release) | §Resource AI provider (closed — history) |
| `pangolin_resource` + `pangolin_site_resource` (AI gateway attributes) | §AI gateway attributes |
| all | §Systemic |

## Before acting on a row

- Re-read the anchor (`grep` the title, flag, or field) — anchors age; a row whose line no longer matches is stale, not fixed.
- Mark status in the ledger: `confirmed` (reproduced), `recorded` (carried, anchors not re-read), `open-question` (needs a real plan), `fixed`, `wontfix`.
- One task per commit; Conventional Commits, `semantic.yml` gates the branch. After a code change, rerun `make docs` and `make test-acc` (`make test-acc-one TEST=<regex>` runs one case); after a docs change, regenerate rather than hand-edit `docs/`.
- When a new object skill is written, append its holes to this ledger in the same row shape — the ledger is the queue, the object references stay the detail.

## References

- `reference/defects.md` — the full ledger: every row with class, `path:line` evidence, task, and status; sections per object plus a §Systemic one. Read it to act; read an object's own reference for mechanics.

## See also

- The object skills — behavior and schema for each row; the roster lives in `.opencode/skills/README.md`.
- `provider-docs` — generated-docs rendering facts (example labels as `#` comments, no caption mechanism, no defaults/validators/modifiers).
