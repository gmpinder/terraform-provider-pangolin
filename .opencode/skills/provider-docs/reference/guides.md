# Hand-written guides mechanism (tfplugindocs v0.25.0)

Citations are into the pinned `tf-plugin-docs@v0.25.0` reference unless noted.

## Guides are plain `.md`, copied verbatim

- Hand-written guides live in `templates/guides/<name>.md` — plain `.md`, not `.tmpl`. tfplugindocs copies any non-`.tmpl` file under `templates/` verbatim into the rendered docs dir (log: `copying non-template file: "guides/upgrade-guide-v2.md"`; `internal/provider/generate.go:806-810`).
- `.md.tmpl` files instead fall through to the generic `docTemplate` render (`generate.go:1038-1043` — the switch at `:826` has no `guides/` case), so a `.tmpl` guide would be template-rendered with no data.

## `docs/guides/` is managed and rebuilt every run

- `managedWebsiteSubDirectories` includes `"guides"` (`generate.go:102-111`), so `make docs` deletes the directory (`removing directory: "guides"`, `:747-753`) and re-creates it solely from `templates/guides/`.
- The template file is the source of truth and the rendered copy is a verbatim copy by construction — hand edits in `docs/guides/` are destroyed on the next run; change the template instead.

## Guide frontmatter is registry-validated

- `RegistryGuideFrontMatterOptions` (`internal/provider/validate.go:70-74`) requires `page_title` and forbids `layout` and `sidebar_current`.
- `description` is optional — `check.FrontMatterOptions` has no description ban (`internal/check/frontmatter.go:30-39`).

## CI

- The docs drift check (`.github/workflows/test.yml:35-39`: `tfplugindocs generate` then `git diff --exit-code docs/`) covers guides; the verbatim copy keeps the diff deterministic. See the SKILL.md docs-drift bullet.