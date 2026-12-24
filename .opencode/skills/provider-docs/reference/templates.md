# Per-resource template mechanism (tfplugindocs v0.25.0)

Citations are into the pinned `tf-plugin-docs@v0.25.0` reference unless noted.

## Precedence and resolution

- Provider templates are copied into the temp templates dir before generation (`internal/provider/generate.go:297-301` — `TempTemplatesDir` is "where provider templates are copied").
- `generateMissingResourceTemplate` (`generate.go:304-338`) resolves `templates/resources/<short-name>.md.tmpl`: path format `resources/%s.md.tmpl` (`:30`), short name from `resourceShortName(resourceName, providerName)` (`:305`) — the short name of `pangolin_resource` is `resource`. If the file exists in the temp dir (i.e. the provider shipped one), it logs `resource "pangolin_resource" template exists, skipping` (`:308`) and returns — the provider template wins. Only when absent does it copy the fallback (`:312-320`), check static candidates (`:322-329`), or write `defaultResourceTemplate` (`:331-335`).
- The repo has exactly two custom templates: `templates/index.md.tmpl` (provider index) and `templates/resources/resource.md.tmpl` — the first per-resource template in the repo.

## Why the template enumerates example files explicitly

- `templates/resources/resource.md.tmpl` calls `tffile "examples/resources/pangolin_resource/<name>.tf"` for each of the 12 example files instead of `{{- range .ExampleFiles }} {{ tffile . }} {{- end }}`.
- `tffile` (`terraformCodeFile`, `internal/provider/template.go:144-153`) uses an absolute path as-is and otherwise joins it with `providerDir` — relative paths render machine-independently, which is why the template's hardcoded paths are CI-safe.
- `.ExampleFiles` entries are absolute: `providerDir` is absolutized (`generate.go:144-162`), `ProviderExamplesDir` joins it (`:287-289`), and the `resource*.tf` glob runs against that (`:858-866`). The template function set (`template.go:113-123`: codefile, lower, plainmarkdown, prefixlines, split, tffile, title, trimspace, upper) has no basename/suffix helper, so filename-keyed rewriting or injection into the default loop cannot be CI-portable — the CI drift check (`.github/workflows/test.yml:35-39`: `tfplugindocs generate` then `git diff --exit-code docs/`) would fail on machine-specific paths.
- Consequence (developer-accepted): the template is the example registry for `pangolin_resource`. A new `examples/resources/pangolin_resource/resource*.tf` file only renders once added to the template; a renamed/removed file fails generation loudly on `tffile` — a second, louder failure mode next to the default glob's silent skip (SKILL.md, render-glob bullet).

## Template structure

- Faithful copy of the default resource template except the Example Usage section: frontmatter, `{{ .Description }}`, `SchemaMarkdown`, and every Import branch are identical to the default.
- Example Usage enumerates `resource.tf` (http), then a `### Write-only authentication methods` subsection whose prose — the write-only auth contract: version triggers, create-apply, no-merge re-apply, CLI 1.11+ floor — is interleaved between the three auth examples (basic-header, passcode, pin-code), then the remaining eight examples in alphabetical order (inference, inference_models, inference_providers, proxy, rdp, ssh, udp, vnc).
- Rendered output `docs/resources/resource.md`: contract prose `:26-51`, auth blocks `:53-69`/`:71-85`/`:87-101`; the object skill re-cites the rendered anchors in `.opencode/skills/pangolin-resource/reference/internals.md` §Docs vs code.

## Trailing-newline gotcha

- The template's trailing newline passes through to the rendered page: the last action `{{- end }}` (`templates/resources/resource.md.tmpl:106`) carries no right-trim, so the newline after it is literal output.
- The `write` tool stripped the template's EOF newline once and the rendered doc lost its own EOF newline (markdownlint MD047 territory). After any template edit, regenerate and verify the rendered EOF via `git diff` before committing — the CI drift check catches it too.