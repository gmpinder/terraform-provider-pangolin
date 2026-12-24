# Description format mechanics

Citations are workspace-relative or into the pinned references as labelled. The mapping and the token numbers were verified 2026-12-24.

## The Pangolin docs link mapping

Every resource-level description ends with a final paragraph of the form:

    See [<page title>](<url>) in the Pangolin documentation.

The current set, verified against the live docs index on 2026-12-24 via the docs MCP:

| Construct | Page title | URL |
|---|---|---|
| `pangolin_resource` | Understanding Resources | https://docs.pangolin.net/manage/resources/understanding-resources |
| `pangolin_site` | Understanding Sites | https://docs.pangolin.net/manage/sites/understanding-sites |
| `pangolin_site_resource` | Understanding Resources | https://docs.pangolin.net/manage/resources/understanding-resources |
| `pangolin_target` | Targets | https://docs.pangolin.net/manage/resources/public/targets |
| `pangolin_role` | Users and Roles | https://docs.pangolin.net/manage/access-control/create-user |
| `pangolin_rule` | Rules | https://docs.pangolin.net/manage/access-control/rules |
| `pangolin_resource_policy_rules` | Resource Policies | https://docs.pangolin.net/manage/resources/public/resource-policies |
| `pangolin_api_key` | Integration API | https://docs.pangolin.net/manage/integration-api |
| `pangolin_virtual_api_key` | Virtual API Keys | https://docs.pangolin.net/manage/ai/virtual-api-keys |
| `pangolin_ai_provider` | AI Providers | https://docs.pangolin.net/manage/ai/providers/overview |
| `pangolin_ai_provider_target` | Provider Configuration | https://docs.pangolin.net/manage/ai/providers/configuration |
| `pangolin_ai_model` | Model Routing | https://docs.pangolin.net/manage/ai/providers/model-routing |
| `pangolin_ai_budget` | Budgets | https://docs.pangolin.net/manage/ai/budgets |
| `pangolin_idp` | OAuth2/OIDC | https://docs.pangolin.net/manage/identity-providers/openid-connect |

Rules:

- New constructs link their most-specific companion page — verify the page exists in the live docs (docs MCP `search_docs`/`list_pages`), never guess a URL.
- Trap: `pangolin_ai_model` links **Model Routing** (`/manage/ai/providers/model-routing` — allow/block lists, inherit vs select), NOT **Model Catalog** (`/manage/ai/model-catalog` — Pangolin's external pricing catalog of known models; a different thing).
- Constructs may share a page (`pangolin_resource` and `pangolin_site_resource` both link Understanding Resources): the link follows the product concept, not the Terraform type.
- The link paragraph adds ~12-18 tokens; the 300-500 band already accounts for it.

## Go source mechanics

- Paragraph breaks are `\n\n` escapes inside double-quoted Go strings (`"para one.\n\npara two."`); raw string literals (backticks) cannot carry the backtick code spans the description text uses.
- The render pipeline is verbatim: the default resource template and this repo's per-resource template both render `{{ .Description | trimspace }}` under the H1 (`tf-plugin-docs@v0.25.0` `internal/provider/template.go:333`; `templates/resources/resource.md.tmpl:11`), so the escapes become real markdown paragraphs. The frontmatter runs the same text through `plainmarkdown | trimspace | prefixlines "  "` (`template.go:328`; `templates/resources/resource.md.tmpl:6`), which strips markdown formatting — paragraph-safe either way (both functions registered at `template.go:116`/`:121`).
- Only the V1 schema description renders; the V0 schemas are frozen and never surface (e.g. `resourceSchemaV0` at `provider/resource_resource.go:163`).

## Token-measurement provenance

- Tool: `uvx ttok '<text>'` (gpt-5 tokenizer), allow-listed as `uvx ttok *` in `.opencode/opencode.jsonc:45`; `uvx ttok -i <path>` counts a whole file directly (shell command substitution is deny-listed here).
- Measured at the 2026-12-24 description pass, in the single-block form that predates the paragraph split and link paragraphs (both add only a few tokens): `pangolin_resource` 341, `pangolin_role` 309, `pangolin_ai_model` 315. Re-measure after any edit; the band is 300-500.
