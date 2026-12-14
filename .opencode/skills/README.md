# Local skills

One skill per Terraform object implemented by terraform-provider-pangolin, plus cross-cutting skills (`provider-defects`, `provider-docs`, `provider-test-env`, `provider-test-migration`). Each object SKILL.md summarizes the object for practitioners; `reference/internals.md` carries the cited schema, endpoints, error strings, and code discrepancies. Descriptions stay terse and name a single trigger; every trigger token a skill answers to lives in the table below.

| Skill | Object | Trigger |
|---|---|---|
| `pangolin-site` | `resource "pangolin_site"` | managing a site; `resource_site.go`; `nice_id` validation (`^[a-z0-9-]+$`); `Error reading site` |
| `pangolin-site-data-source` | `data "pangolin_site"` | resolving a site id by name; `data_source_site.go`; `Site not found` |
| `pangolin-site-resource` | `resource "pangolin_site_resource"` | managing a site resource; `site_ids`; `resource_site_resource.go`; `Failed to get roles for site resource` |
| `pangolin-target` | `resource "pangolin_target"` | managing a target; `resource_target.go`; `health_check`; `PUT /resource/{id}/target` |
| `pangolin-resource` | `resource "pangolin_resource"` | managing an org resource; required `mode` (http/ssh/rdp/vnc/tcp/udp/inference); `resource_resource.go`; `checkConflicts`/`rawMode`; admin-role plan validator; three-state update clearing; server-side residue clearing (ungated roles/users lists, W2 whitelist gate, headers `[]` clear-form); subdomain re-addressing; `PUT /org/{org}/resource`; `GET /resource/{id}` |
| `pangolin-rule` | `resource "pangolin_rule"` | managing a resource rule; `resource_rule.go`; `action`/`match` enums; per-category `value` shapes (`Invalid region ID provided`); `Failed to get rule`; `PUT /resource/{id}/rule` |
| `pangolin-role` | `resource "pangolin_role"` | managing an org role; `resource_role.go`; `Error reading role`; `org_id/role_id` import; delete replacement resolution (`no replacement role found…`) |
| `pangolin-role-data-source` | `data "pangolin_role"` | resolving a role by exact name; `data_source_role.go`; `Role not found`; `GET /org/{org}/roles`; case-sensitive match |
| `pangolin-idp` | `resource "pangolin_idp"` | managing a global OIDC IdP; `resource_idp.go`; the embedded `IdpPost` flat body; `email_path`/`name_path` Optional+Computed settle; `Error updating Idp`; `Error reading IdP`; `PUT /idp/oidc` |
| `pangolin-ai-provider` | `resource "pangolin_ai_provider"` | managing an org AI provider; `resource_ai_provider.go`; api_key config-ownership; `Error updating AI provider`; `upstreamUrl is required`; `headers = []` clears |
| `pangolin-ai-provider-data-source` | `data "pangolin_ai_provider"` | resolving a provider by nice_id; `data_source_ai_provider.go`; `AI provider not found`; `api_key` never exposed — `api_key_last_chars` is the display field |
| `pangolin-ai-model` | `resource "pangolin_ai_model"` | managing a model allow/block entry; `resource_ai_model.go`; `Model with key ... already exists for this provider` (409); `list_type` allow/block; `model_key` moves in place |
| `pangolin-ai-budget` | `resource "pangolin_ai_budget"` | managing a spend budget; `resource_ai_budget.go`; "At most one scope attribute"; (scope,unit,period) 409; Nullable scope clearing; one-POST scope switch |
| `pangolin-virtual-api-key` | `resource "pangolin_virtual_api_key"` | managing an AI-gateway key; `resource_virtual_api_key.go`; emails never returned by GET (import ignores `"emails"`); `Select at least one public inference resource`; `all_resources` mutual exclusion |
| `provider-defects` | (cross-cutting) | maintenance ledger of recorded holes; `IdpPost`; unmodeled `responseHeaders`; `no replacement role found` delete guard; `nice_id` regex; `UpgradeState` test gap; server-side residue testing lessons; objects with no test file |
| `provider-docs` | (cross-cutting) | docs and examples generation; `make docs`; tfplugindocs; example captions; `#` labels in `examples/` `.tf` files; rendered-docs drift |
| `provider-test-env` | (cross-cutting) | running `make test-acc` in a fresh worktree; `make test-reset` fails at `cp tests/fixtures/db.sqlite.gold`; gitignored, container-lagged `tests/env/config/db/`; `make test-env-up` creates `db/`, `logs/`, `traefik/`; `openapi.yaml` regenerated on bring-up; `TestFixtureGrantAiActions` probe 400; Makefile-defaulted `TF_ACC_PROVIDER_NAMESPACE` |
| `provider-test-migration` | (cross-cutting) | migrating `Check:` to `ConfigStateChecks`; `TestCheckResourceAttr`; `TestCheckTypeSetElemAttr`; `knownvalue.SetPartial` consumes elements; `json.Number` digits; `listContains`; out-of-band delete in `TestAcc*_Disappears` |
