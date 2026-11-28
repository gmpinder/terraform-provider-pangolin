---
name: provider-defects
description: Maintenance ledger of every recorded hole across the provider — `IdpPost`, `Error reading site`, `no replacement role found` delete guard, `responseHeaders` unmodeled, objects with no test file.
metadata:
  ledger: all pangolin_* objects
---

# Provider defect ledger

Every hole recorded while writing the object skills, as a maintenance queue: one row per defect, each naming an action. Detail lives in each object's `reference/internals.md`; this ledger points at it and adds the task.

## Work the ledger in this order

1. **SEMANTIC (reclassified from BLOCKS-BUILD)** — `IdpPost` (`internal/client/idp.go:30-:33`) declares its two members with no `json:` key, so Create/Update marshal an empty body; the package **compiles**, so the defect is semantic, not a build break. Mirroring `IdpGet` (`:35-:38`) is wrong — both bodies forbid extra properties (`openapi.yaml:7557`, `:7643`); restore it as a **flat** request type. Full adjudication in `reference/defects.md` §IDP. Treat as still open, not fixed.
2. **CRASHES** — nil-pointer paths, not diagnostics: `pangolin_idp` Read dereferences `idp.IdpOidcConfig.*` (`provider/resource_idp.go:239-:246`) on a row the left-join left null; the `pangolin_rule` `GetRule` nil-deref is now FIXED with a guard at `internal/client/rule.go:98`.
3. **FAILS-RUN** — systemic 404 hole: **FIXED** — `doRequest` returns `NotFoundError` on HTTP 404 (`internal/client/client.go:89-:91`) with `IsNotFound` (`:55-:58`) as the typed signal, shared by client-side scan misses (`internal/client/rule.go:102`, `internal/client/site_resource.go:101`); all seven resources branch on it — Read removes state with a `tflog.Warn`, Delete returns quietly, and `TestAcc*_Disappears` covers destroy everywhere.
4. **SILENT-DRIFT** — the plan never converges: no-op validators, nil-pointer `omitempty` fields the update drops so server values persist and Read restores them, discarded Update responses, rebuild guards that keep planned values.
5. **SPEC-DRIFT** — the API has knobs no attribute exposes: `responseHeaders` (the provider now models `mode` and `requestHeaders`, but not `responseHeaders`), `tags`, `sessionRevalidation`, `skipToIdpId`, the granular add/remove endpoints, searchable data sources.
6. **DOCS-GAP / TEST-GAP** — generated docs drop every default, validator, and plan modifier; every resource now has a test file (`pangolin_site`'s first one at `provider/resource_site_test.go`); only the role and site data sources still lack one.

## Ledger coverage

| Object | Top open task | Ledger section |
|---|---|---|
| `pangolin_resource` | model `responseHeaders` (SPEC-DRIFT); add an `UpgradeState` test (TEST-GAP) — the `ConflictsWith()` args are FIXED | §Resource |
| `pangolin_target` | rebuild writes `Enabled` from the wrong row — health-check flag lost | §Target |
| `pangolin_rule` | batch policy endpoint; per-category `value` validation — `ListRules` paging and `GetRule` nil-deref now FIXED (`internal/client/rule.go:52-:89` loops `?limit=&offset=` pages at exported `RULE_PAGE_SIZE` 100 (`:21`), offset advancing by items returned (`:85`), terminating only on an empty page `:77-:79` with a duplicate-page guard `:64-:69`, nil-guarded compare `:98`, per `openapi.yaml:5279-:5288` limit/offset query params); Delete/destroy covered by `TestAccRule_Disappears`, import tested, `id` pinned, dialect documented, digit-only import parsing, `action`/`value` prose now FIXED | §Rule |
| `pangolin_idp` | restore `IdpPost` as a **flat** request type | §IDP |
| `pangolin_role` | delete replacement now resolved per-org — FIXED (`internal/client/role.go:52-:110`: `ListRoles` at `:57` with failure wrapped `role lookup failed: %s` `:62`, prefers `Member` then `Guest` by name `:71-:85`, falls back to lowest roleId excluding `Owner` and `Admin` `:86-:97`, fails loudly if none `:99`, body sends integer `roleId` `:106`) | §Role |
| `pangolin_role` (data source) | resolve the `pangolin_role` TypeName collision experimentally | §Role data source |
| `pangolin_site` | `nice_id` regex is `"^[a-z0-9-]$"` — missing `+`, multi-char ids fail | §Site |
| `pangolin_site_resource` | no `UpgradeState`/state-compat test; create drops `enabled` — the stale `site_id = 123` docs row is FIXED | §Site resource |
| `pangolin_site` (data source) | the name scan is undocumented; only the numeric id is exposed | §Site data source |
| all | tfplugindocs renders no defaults/validators/modifiers — carry them in prose | §Systemic |

## Before acting on a row

- Re-read the anchor (`grep` the title, flag, or field) — anchors age; a row whose line no longer matches is stale, not fixed.
- Mark status in the ledger: `confirmed` (reproduced), `open-question` (needs a real plan), `fixed`, `wontfix`.
- One task per commit; Conventional Commits, `semantic.yml` gates the branch. After a code change, rerun `make docs` and `make test-acc` (`make test-acc-one TEST=<regex>` runs one case; `test-acc-debug`/`test-acc-trace` add Go tracing, `Makefile:37`, `:41`, `:45`); after a docs change, regenerate rather than hand-edit `docs/`.
- When a new object skill is written, append its holes to this ledger in the same row shape — the ledger is the queue, the object references stay the detail.

## References

- `reference/defects.md` — the full ledger: every row with class, `path:line` evidence, task, and status; sections per object plus a §Systemic one. Read it to act; read an object's own reference for mechanics.

## See also

- The object skills (`pangolin_resource`, `pangolin_target`, `pangolin_rule`, `pangolin_idp`, `pangolin_role`, `pangolin_role-data-source`, `pangolin_site`, `pangolin-site-resource`, `pangolin-site-data-source`) — behavior and schema for each row.
- `provider-docs` — generated-docs rendering facts (example labels as `#` comments, no caption mechanism, no defaults/validators/modifiers).
