---
name: provider-docs
description: Docs and example generation for terraform-provider-pangolin — `make docs`, tfplugindocs v0.25.0 rendering, `examples/` file layout and the `resource*.tf`/`data-source*.tf` render glob (non-matching files silently skipped), why example labels must be `#` comments inside the `.tf` files, docs drift (defaults, validators, plan modifiers never rendered).
metadata:
  cross-cutting: docs generation
---

# provider-docs

`docs/` is generated, never hand-edited: regenerate with `make docs` and change the inputs — `examples/` files and schema `MarkdownDescription`s.

## Verified rendering facts (tfplugindocs v0.25.0)

- **No caption mechanism for example files.** The default template renders every example under one `## Example Usage` heading with `{{- range .ExampleFiles }} {{ tffile . }} {{- end }}` (`tf-plugin-docs@v0.25.0` `internal/provider/template.go:335-:341`); grep `caption` across the pinned repo → zero hits. Example labels must therefore live as `#` comments inside the `.tf` files themselves — `tffile` renders file contents verbatim inside the fenced block (e.g. `examples/resources/pangolin_rule/resource.tf:1`, `# Rule that DROPs requests matching a CIDR range on an HTTP resource.`).
- **Example filenames must match the render glob or they are silently skipped.** tfplugindocs globs `resource*.tf` under `examples/resources/<name>/` (`tf-plugin-docs@v0.25.0` `internal/provider/generate.go:859`, globbed at `:860`) and `data-source*.tf` under `examples/data-sources/<name>/` (`:832`, globbed at `:833`); a file matching neither pattern never renders and raises no warning — `examples/resources/pangolin_api_key/bootstrap.tf` stayed invisible in the docs until it was renamed `resource_bootstrap.tf`. Name example files accordingly; the `#`-comment labels above still apply to every rendered file.
- **No defaults, validators, or plan modifiers rendered.** `write_attribute_description.go` writes only Required/Sensitive/Deprecated/Read-Only markers, so constraints must be carried in `MarkdownDescription` prose (ledger row: `provider-defects` §Systemic).

## See also

- `provider-defects` — the §Systemic docs rows and per-object DOCS-GAP entries.
