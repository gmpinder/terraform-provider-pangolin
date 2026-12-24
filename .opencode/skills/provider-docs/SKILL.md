---
name: provider-docs
description: Docs and example generation for terraform-provider-pangolin — `make docs`, tfplugindocs v0.25.0 rendering, `examples/` file layout and the `resource*.tf`/`data-source*.tf` render glob (non-matching files silently skipped), why example labels must be `#` comments inside the `.tf` files, docs drift (defaults, validators, plan modifiers never rendered), native Write-only rendering (`Write-only` marker + Terraform 1.11 banner), hand-written guides in `templates/guides/` (`docs/guides/` is wiped and rebuilt every run).
metadata:
  cross-cutting: docs generation
---

# provider-docs

`docs/` is generated, never hand-edited: regenerate with `make docs` and change the inputs — `examples/` files, schema `MarkdownDescription`s, and `templates/guides/` pages.

## Verified rendering facts (tfplugindocs v0.25.0)

- **No caption mechanism for example files.** The default template renders every example under one `## Example Usage` heading with `{{- range .ExampleFiles }} {{ tffile . }} {{- end }}` (`tf-plugin-docs@v0.25.0` `internal/provider/template.go:335-:341`); grep `caption` across the pinned repo → zero hits. Example labels must therefore live as `#` comments inside the `.tf` files themselves — `tffile` renders file contents verbatim inside the fenced block (e.g. `examples/resources/pangolin_rule/resource.tf:1`, `# Rule that DROPs requests matching a CIDR range on an HTTP resource.`).
- **Example filenames must match the render glob or they are silently skipped.** tfplugindocs globs `resource*.tf` under `examples/resources/<name>/` (`tf-plugin-docs@v0.25.0` `internal/provider/generate.go:859`, globbed at `:860`) and `data-source*.tf` under `examples/data-sources/<name>/` (`:832`, globbed at `:833`); a file matching neither pattern never renders and raises no warning — `examples/resources/pangolin_api_key/bootstrap.tf` stayed invisible in the docs until it was renamed `resource_bootstrap.tf`. Name example files accordingly; the `#`-comment labels above still apply to every rendered file.
- **No defaults, validators, or plan modifiers rendered.** `write_attribute_description.go` writes only marker annotations — Required/Sensitive/Deprecated/Read-Only and Write-only (next bullet) — so constraints must be carried in `MarkdownDescription` prose (ledger row: `provider-defects` §Systemic).
- **Write-only attributes render natively (v0.21.0+).** `WriteOnly: true` alone produces an inline `[Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)` marker in the attribute list (`tf-plugin-docs@v0.25.0` `internal/schemamd/write_attribute_description.go:61-66`; the framework nested path `write_nested_attribute_type_description.go:100-105` recurses into nested blocks) plus one per-group NOTE banner — "**NOTE**: Write-only arguments … are supported in Terraform 1.11 and later" (`render.go:442-457`, emitted once per group). No prose marker needed for write-only-ness itself; the description still carries the contract (e.g. the version-trigger no-op). Verified in practice: `docs/resources/resource.md:274` (banner), `:279` (`basic_auth_wo`); the `*_wo_version` triggers are plain `(Number)` — only the secret attributes carry the marker.
- **Hand-written guides live in `templates/guides/<name>.md` — plain `.md`, not `.tmpl`.** tfplugindocs copies any non-`.tmpl` file under `templates/` verbatim into the rendered docs dir (`copying non-template file: "guides/upgrade-guide-v2.md"`; `tf-plugin-docs@v0.25.0` `internal/provider/generate.go:806-810`); `.md.tmpl` files instead fall through to the generic `docTemplate` render (`:1038-1043` — the switch at `:826` has no `guides/` case).
- **`docs/guides/` is managed and rebuilt every run — hand edits there are destroyed.** `managedWebsiteSubDirectories` includes `"guides"` (`generate.go:102-111`), so `make docs` deletes the directory (`removing directory: "guides"`, `:747-753`) and re-creates it solely from `templates/guides/`; the template file is the source of truth and the rendered copy is a verbatim copy by construction.
- **Guide frontmatter is registry-validated.** `RegistryGuideFrontMatterOptions` (`internal/provider/validate.go:70-74`) requires `page_title` and forbids `layout` and `sidebar_current`; `description` is optional — `check.FrontMatterOptions` has no description ban (`internal/check/frontmatter.go:30-39`).
- **CI fails on guide drift.** `.github/workflows/test.yml:35-39` ("Verify Documentation") runs `tfplugindocs generate` then `git diff --exit-code docs/`, so template and rendered guide must be committed together; the verbatim copy keeps the diff deterministic.

## See also

- `provider-defects` — the §Systemic docs rows and per-object DOCS-GAP entries.
