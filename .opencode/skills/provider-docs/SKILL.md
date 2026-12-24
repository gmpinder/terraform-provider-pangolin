---
name: provider-docs
description: Docs and example generation for terraform-provider-pangolin — `make docs`, tfplugindocs v0.25.0 rendering, `examples/` file layout and the `resource*.tf`/`data-source*.tf` render glob (non-matching files silently skipped), per-resource templates (`templates/resources/<short-name>.md.tmpl` override the default — `pangolin_resource`'s is its example registry), why example labels must be `#` comments inside the `.tf` files, docs drift (defaults, validators, plan modifiers never rendered), native Write-only rendering (`Write-only` marker + Terraform 1.11 banner), hand-written guides in `templates/guides/` (`docs/guides/` is wiped and rebuilt every run).
metadata:
  cross-cutting: docs generation
---

# provider-docs

`docs/` is generated, never hand-edited: regenerate with `make docs` and change the inputs — `examples/` files, schema `MarkdownDescription`s, `templates/resources/` per-resource templates, and `templates/guides/` pages.

## Verified rendering facts (tfplugindocs v0.25.0)

- **No caption mechanism for example files.** The default template renders every example under one `## Example Usage` heading with `{{- range .ExampleFiles }} {{ tffile . }} {{- end }}` (`tf-plugin-docs@v0.25.0` `internal/provider/template.go:335-:341`); grep `caption` across the pinned repo → zero hits. Example labels must therefore live as `#` comments inside the `.tf` files themselves — `tffile` renders file contents verbatim inside the fenced block (e.g. `examples/resources/pangolin_rule/resource.tf:1`, `# Rule that DROPs requests matching a CIDR range on an HTTP resource.`).
- **Example filenames must match the render glob or they are silently skipped.** tfplugindocs globs `resource*.tf` under `examples/resources/<name>/` (`tf-plugin-docs@v0.25.0` `internal/provider/generate.go:859`, globbed at `:860`) and `data-source*.tf` under `examples/data-sources/<name>/` (`:832`, globbed at `:833`); a file matching neither pattern never renders and raises no warning — `examples/resources/pangolin_api_key/bootstrap.tf` stayed invisible in the docs until it was renamed `resource_bootstrap.tf`. Name example files accordingly; the `#`-comment labels above still apply to every rendered file.
- **Per-resource templates override the default and become the example registry.** `templates/resources/<short-name>.md.tmpl` wins over the generated default (the run logs `resource "pangolin_resource" template exists, skipping`). `pangolin_resource` has one: it interleaves the write-only auth contract prose between the auth examples, enumerates the 12 example files explicitly with relative `tffile` paths, and its trailing newline passes through to the rendered page. New example files must be added to the template to render; renamed/removed ones fail generation loudly; verify the rendered EOF via `git diff` after any template edit. Mechanism, registry trade-off, and citations: `reference/templates.md`.
- **No defaults, validators, or plan modifiers rendered.** `write_attribute_description.go` writes only marker annotations — Required/Sensitive/Deprecated/Read-Only and Write-only (next bullet) — so constraints must be carried in `MarkdownDescription` prose (ledger row: `provider-defects` §Systemic); contract prose too wide for a one-line description can live in the per-resource template instead (previous bullet).
- **Write-only attributes render natively (v0.21.0+).** `WriteOnly: true` alone produces an inline `[Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)` marker in the attribute list (`tf-plugin-docs@v0.25.0` `internal/schemamd/write_attribute_description.go:61-66`; the framework nested path `write_nested_attribute_type_description.go:100-105` recurses into nested blocks) plus one per-group NOTE banner — "**NOTE**: Write-only arguments … are supported in Terraform 1.11 and later" (`render.go:442-457`, emitted once per group). No prose marker needed for write-only-ness itself; the version-trigger contract renders from `templates/resources/resource.md.tmpl` prose, not the (one-line) descriptions. Verified in practice: `docs/resources/resource.md:290` (banner), `:295` (`basic_auth_wo`); the `*_wo_version` triggers are plain `(Number)` — only the secret attributes carry the marker.
- **Hand-written guides live in `templates/guides/<name>.md` (plain `.md`, not `.tmpl`) — the source of truth.** `docs/guides/` is wiped and rebuilt from them every run, so hand edits there are destroyed; guide frontmatter is registry-validated. Mechanism and citations: `reference/guides.md`.
- **CI fails on docs drift.** `.github/workflows/test.yml:35-39` ("Verify Documentation") runs `tfplugindocs generate` then `git diff --exit-code docs/`, so templates (guides and per-resource) and rendered docs must be committed together; the verbatim copy keeps the diff deterministic.

## References

- `reference/templates.md` — per-resource template mechanism (precedence, path rationale, registry trade-off, EOF-newline gotcha). Read before editing any `templates/` file.
- `reference/guides.md` — hand-written guides mechanism (verbatim `.md` copy, `docs/guides/` rebuild, frontmatter validation). Read before editing `templates/guides/`.

## See also

- `provider-defects` — the §Systemic docs rows and per-object DOCS-GAP entries.
- `provider-schema-descriptions` — the description format behind the `MarkdownDescription` inputs this skill renders (intro paragraphs, property constraints, closing docs link).
- `pangolin-resource` — the object whose docs prose lives in `templates/resources/resource.md.tmpl`.
