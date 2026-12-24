---
name: pangolin-resource
description: Terraform `resource "pangolin_resource"` — `provider/resource_resource.go`, the required `mode` attribute, `checkConflicts`/`rawMode`, the `ai_providers`/`ai_models` sets, the write-only auth methods (`pin_code_wo`/`passcode_wo`/`basic_auth_wo` + `*_wo_version` triggers), the V0→V1 `UpgradeState`.
metadata:
  provider-object: pangolin_resource (resource form)
---

# pangolin_resource resource

Manages a Pangolin org resource. One required `mode` attribute (seven values, `RequiresReplace`) replaces the old `http`/`protocol` pair — HTTP-family modes take ingress fields, the raw proxy modes (`tcp`,`udp`) take `proxy_port`. Registered at `provider/provider.go:92`; required attrs `org_id`, `name`, `mode`. `checkConflicts` (`:1868-1900`) gates the modes via `rawMode()` (`:1823`) against the **planned** `mode` — the AI sets and the write-only auth attributes are not checked there; the server enforces the AI mode gate. Full inventory, endpoint flows, and anchors: `reference/internals.md`.

## AI gateway attributes (`ai_providers`, `ai_models`)

Two Optional `SetNestedAttribute` sets (`provider/resource_resource.go:721`, `:751`), inference-mode only. Contract, wire keys, 400 strings, test patterns: `reference/internals.md` §AI gateway attributes.

- **Set semantics.** Order-insensitive: the server's list endpoints have no ORDER BY (observed order: ascending catalog-entity id, a join-scan artifact), so state reflects server order. One set-endpoint call replaces the whole set — no `depends_on` between entries; duplicate ids dedupe server-side last-wins.
- **Shapes and defaults.** `ai_providers` entries are `{provider_id, access_mode?, enabled?}` — omitted fields land as the server-normalized `inherit`/`true` (nested Optional+Computed defaults). `ai_models` entries are `{model_id, list_type}` — both Required; `list_type` is pinned by the model's provider-catalog entry.
- **Write order.** Attachments before models: the model-set endpoint enforces select-mode eligibility even for an empty list (`Set at least one attached AI provider to select mode before managing model lists`); `createAiGateway`/`updateAiGateway` (`:1490`/`:1556`) order the writes.
- **Removal-clears and drift.** Config null → the empty-set POST clears the server → state converges to null (the `headers` precedent). Read reflects out-of-band detaches/removals; the server prunes model rows when attachments lose select mode, so an emptied `ai_models` is normal drift.

## CRITICAL pitfall — framework set-defaults bug

The `ModifyPlan` reconstruction (`:859`) is **load-bearing** (hashicorp/terraform-plugin-framework#783/#867/#1036, open): ProposedNew copies prior-state values into config-null Optional+Computed set fields, changing set-element identity; the defaults walk's element-keyed config lookup then misses, and schema defaults re-apply OVER explicit config values — crushing `access_mode = "select"`/`enabled = false` in post-apply plans (create plans are fine: no prior state). Workaround: rebuild both sets from raw `req.Config` (`resourceAiProvidersPlan` `:1313`, `resourceAiModelsPlan` `:1375`, first-wins by provider_id/model_id). **Do not remove the reconstruction or "simplify" the nested defaults without re-running the suite.** Full chain: `reference/internals.md` §Framework set-defaults bug.

## Write-only auth methods (`pin_code_wo`, `passcode_wo`, `basic_auth_wo`)

Three `WriteOnly` attributes plus regular Optional Int64 `*_wo_version` triggers (`provider/resource_resource.go:773-831`), each backed by a POST-only endpoint that never returns the secret: `POST /resource/{id}/pincode`, `/password`, `/header-auth`. Full contract, wire bodies, diagnostics, test anchors: `reference/internals.md` §Write-only auth methods.

- **Version-trigger requirement (CLI ≥ 1.11).** The framework nulls WriteOnly values in the plan and every state it returns, so a write-only value can never diff and reaches Create/Update only via `req.Config`. Update re-applies a method only when its `*_wo_version` differs from prior state — set → POST the value, absent → POST the clear; changing the value without bumping is a documented no-op.
- **Create/Update asymmetry.** A failed Create auth POST consumes the bump (no read path reconciles), so Create diagnostics carry the recovery ("bump `*_wo_version` and re-apply"); Update failures return false before the state write — the bump survives and the next plan re-applies. Unknown values never apply silently: Create warns + skips, Update errors + stops. `extended_compatibility` null → provider sends `true`; unknown → never guessed.
- Tests assert through the resource's inline policy (`GetResource` → `GetResourcePolicy` → `PincodeID`/`PasswordID`/`HeaderAuth{ID, ExtendedCompability}`); every set is a server delete+insert, so a re-POST mints a new attachment id.

## Operations and endpoints

Create is two calls — `PUT /org/{org}/resource` (the follow-up `POST`'s failure does not abort, §Pitfalls) — plus `createAiGateway` (`:953`, attachments before models) and `createAuthMethods` (`:955`, values from the raw config fetched at `:903-904`); Read: `GET /resource/{id}` (whitelist gated, users/roles ungated) plus `readAiGateway` (`:2026`); Update: `POST /resource/{id}` (discarded) + gated whitelist + always `/roles`, `/users` plus `updateAiGateway` (`:2164` — false on failure, state untouched) and `updateAuthMethods` (`:2172` — same discipline); Delete: `DELETE /resource/{id}`. Import seeds only `id` from a bare integer id; `UpgradeState` seeds both AI sets and the six auth fields with typed nulls (`:2264-2271`). Full flows and anchors: `reference/internals.md`.

## Pitfalls

- **Server-side residue is the historic trap** (fixed 2026-12-14): state always converges (Update writes the planned model, `:2177`), so residue defects are invisible to state — assert at the API level (`resourceAPIStateCheck`). Detail: `reference/internals.md` §Read/§Update flow.
- **`roles` rejects the admin role at plan time**: `resourceNoAdminRoleValidator` (`:1832`, wired at `:684`) fails the plan on `client.ADMIN_ID` (1). Detail: `reference/internals.md` §Plan-time admin-role validator.
- **Update clears removed Optional-only attributes**: `resourceClearableString` (`:1074`) sends explicit null only when prior state held a value; proven by `TestAccResource_UpdateClearsRemovedOptionalAttribute`. Detail: `reference/internals.md` §Three-state update body.
- **Removing `subdomain` re-addresses the resource** to the domain's base address (409 when reserved or taken); keep it on the omit wire path — do not fold it into `resourceClearableString` (rationale `:2078-2089`). Full finding: `reference/internals.md` §API drift.
- **Tolerances**: 404 — `Read` removes state with a warn, `Delete` returns quietly; Create is not atomic — sub-call failures add diagnostics but never `return`, so a half-built resource lands in state (the auth sub-calls follow the same discipline, §Write-only auth methods). Anchors: `reference/internals.md` §Create flow.

## References

- `reference/internals.md` — attribute table, AI-gateway contract (schema, plan rebuild, bug chain, endpoints, 400 strings), write-only auth contract (version-trigger mechanics, POST-only endpoints, clear forms, Create/Update asymmetry, policy-based verification), Create/Read/Update flows, acceptance tests, docs/code and openapi drift.