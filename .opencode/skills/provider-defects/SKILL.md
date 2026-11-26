---
name: provider-defects
description: Maintenance ledger of every recorded hole across the provider — `IdpPost`, `Error reading role`, hardcoded `{"roleId": "2"}`, `responseHeaders` unmodeled, objects with no test file.
metadata:
  ledger: all pangolin_* objects
---

# Provider defect ledger

Every hole recorded while writing the object skills, as a maintenance queue: one row per defect, each naming an action. Detail lives in each object's `reference/internals.md`; this ledger points at it and adds the task.

## Work the ledger in this order

1. **BLOCKS-BUILD** — only one: `IdpPost` (`internal/client/idp.go:30-:33`) declares its two members with no type and no `json:` key, while Create/Update write `Idp:`/`IdpOidcConfig:` designators (`provider/resource_idp.go:181-:186`, `:208`, `:263-:270`). Re-read this session: the bare members are **still** there, so the package still does not typecheck — and shell was denied, so the build could not be run to confirm otherwise. Mirroring `IdpGet` (`:36-:37`) is wrong, because both request bodies forbid extra properties (`openapi.yaml:7557`, `:7643`). Treat as still open, not fixed.
2. **CRASHES** — nil-pointer paths, not diagnostics: `pangolin_idp` Read dereferences `idp.IdpOidcConfig.*` (`provider/resource_idp.go:239-:246`) on a row the left-join left null; `pangolin_rule` Read compares `*rule.ID` (`internal/client/rule.go:61`) on a list item with no `ruleId`.
3. **FAILS-RUN** — systemic: no construct tolerates 404. `doRequest` maps every non-2xx to `API error (%d): %s` (`internal/client/client.go:64-:66`), so out-of-band deletion fails Read and Delete and keeps state everywhere. Fix once in the transport, not per object.
4. **SILENT-DRIFT** — the plan never converges: no-op validators, nil-pointer `omitempty` fields the update drops so server values persist and Read restores them, discarded Update responses, rebuild guards that keep planned values.
5. **SPEC-DRIFT** — the API has knobs no attribute exposes: `responseHeaders` (the provider now models `mode` and `requestHeaders`, but not `responseHeaders`), `tags`, `sessionRevalidation`, `skipToIdpId`, the granular add/remove endpoints, searchable data sources.
6. **DOCS-GAP / TEST-GAP** — generated docs drop every default, validator, and plan modifier; four objects still have no test file (rule's gap is closed); role and site data sources have none either.

## Ledger coverage

| Object | Top open task | Ledger section |
|---|---|---|
| `pangolin_resource` | model `responseHeaders` (SPEC-DRIFT); add an `UpgradeState` test (TEST-GAP) — the `ConflictsWith()` args are FIXED | §Resource |
| `pangolin_target` | rebuild writes `Enabled` from the wrong row — health-check flag lost | §Target |
| `pangolin_rule` | page `ListRules`; nil-deref `GetRule`; batch policy endpoint; per-category `value` validation; no Delete step; `TestAccRule_Region` create-only — import tested, `id` pinned, dialect documented, digit-only import parsing, `action`/`value` prose now FIXED | §Rule |
| `pangolin_idp` | restore `IdpPost` as a **flat** request type | §IDP |
| `pangolin_role` | the hardcoded delete body `{"roleId": "2"}` breaks any org without Member at id 2 | §Role |
| `pangolin_role` (data source) | resolve the `pangolin_role` TypeName collision experimentally | §Role data source |
| `pangolin_site` | `nice_id` regex is `"^[a-z0-9-]$"` — missing `+`, multi-char ids fail | §Site |
| `pangolin_site_resource` | no `UpgradeState`/state-compat test; create drops `enabled` — the stale `site_id = 123` docs row is FIXED | §Site resource |
| `pangolin_site` (data source) | the name scan is undocumented; only the numeric id is exposed | §Site data source |
| all | tfplugindocs renders no defaults/validators/modifiers — carry them in prose | §Systemic |

## Before acting on a row

- Re-read the anchor (`grep` the title, flag, or field) — anchors age; a row whose line no longer matches is stale, not fixed.
- Mark status in the ledger: `confirmed` (reproduced), `open-question` (needs a real plan), `fixed`, `wontfix`.
- One task per commit; Conventional Commits, `semantic.yml` gates the branch. After a code change, rerun `make docs` and `make test-acc`; after a docs change, regenerate rather than hand-edit `docs/`.
- When a new object skill is written, append its holes to this ledger in the same row shape — the ledger is the queue, the object references stay the detail.

## References

- `reference/defects.md` — the full ledger: every row with class, `path:line` evidence, task, and status; sections per object plus a §Systemic one. Read it to act; read an object's own reference for mechanics.

## See also

- The object skills (`pangolin_resource`, `pangolin_target`, `pangolin_rule`, `pangolin_idp`, `pangolin_role`, `pangolin_role-data-source`, `pangolin_site`, `pangolin-site-resource`, `pangolin-site-data-source`) — behavior and schema for each row.
