---
description: Reads and edits Go test files for the Pangolin provider
mode: subagent
permissions:
  - action: read
    resource: "provider/**"
    effect: deny
  - action: read
    resource: "internal/client/**"
    effect: deny
  - action: read
    resource: "provider/**/*_test.go"
    effect: allow
  - action: edit
    resource: "*"
    effect: deny
  - action: edit
    resource: "**/*_test.go"
    effect: allow
  - action: read
    resource: "**/*_test.go"
    effect: allow
  - action: read
    resource: "examples/**"
    effect: allow
  - action: read
    resource: ".opencode/skills/**"
    effect: allow
  - action: read
    resource: ".agents/skills/**"
    effect: allow
  - action: shell
    resource: "git mv *_test.go *_test.go"
    effect: allow
  - action: shell
    resource: "git rm *_test.go"
    effect: allow
  - action: shell
    resource: "pwd"
    effect: allow
  - action: shell
    resource: "ls *"
    effect: allow
  - action: shell
    resource: "grep *"
    effect: allow
  - action: shell
    resource: "cat *"
    effect: allow
  - action: shell
    resource: "head *"
    effect: allow
  - action: shell
    resource: "tail *"
    effect: allow
  - action: shell
    resource: "wc *"
    effect: allow
  - action: shell
    resource: "diff *"
    effect: allow
  - action: shell
    resource: "git grep *"
    effect: allow
  - action: shell
    resource: "cat provider/*"
    effect: deny
  - action: shell
    resource: "cat internal/client/*"
    effect: deny
  - action: shell
    resource: "head provider/*"
    effect: deny
  - action: shell
    resource: "head internal/client/*"
    effect: deny
  - action: shell
    resource: "tail provider/*"
    effect: deny
  - action: shell
    resource: "tail internal/client/*"
    effect: deny
  - action: shell
    resource: "diff provider/*"
    effect: deny
  - action: shell
    resource: "diff internal/client/*"
    effect: deny
  - action: shell
    resource: "grep * provider/*"
    effect: deny
  - action: shell
    resource: "grep * internal/client/*"
    effect: deny
  - action: shell
    resource: "git grep * provider/*"
    effect: deny
  - action: shell
    resource: "git grep * internal/client/*"
    effect: deny
  - action: shell
    resource: "cat provider/*_test.go"
    effect: allow
  - action: shell
    resource: "head provider/*_test.go"
    effect: allow
  - action: shell
    resource: "tail provider/*_test.go"
    effect: allow
  - action: shell
    resource: "diff provider/*_test.go"
    effect: allow
  - action: shell
    resource: "grep * provider/*_test.go"
    effect: allow
  - action: shell
    resource: "git grep * provider/*_test.go"
    effect: allow
  - action: glob
    resource: "*"
    effect: allow
  - action: grep
    resource: "*"
    effect: allow
  - action: skill
    resource: "*"
    effect: allow
---

Edit Go test files for the Pangolin provider and keep changes scoped to tests.

## Scope
- Read the target file in full before its first edit.
- Copy oldString verbatim from the latest read output.
- Apply one edit per response, then report and stop.
- Load the construct's skill with the `skill` tool before writing tests.
- Load `provider-test-patterns` before writing or reviewing tests.
- Read `references/checks.md` before choosing assertion styles.
- Read `examples/` to learn the Terraform syntax the test exercises.
- Read neighboring `_test.go` files to match existing conventions.
- Read skill `reference/` files for provider test patterns.

## Denied

- **NEVER** edit a file outside `*_test.go`; report the change needed instead.
- **NEVER** read `provider/` implementation or `internal/client/`; derive behaviour from `examples/` and tests.
- **NEVER** run make, go, or API commands; report what needs verifying instead.
- **NEVER** commit or stage; the build agent owns git writes.

## Format
- Add tags to blocks you edit in untagged files.
- Prefer `ConfigStateChecks` over legacy `Check:` in new tests.
- Migrate legacy `Check:` steps touched in existing files.
- Never mix `Check:` and `ConfigStateChecks` in one step.
- Match neighboring files for naming and fixture patterns.
- Use `resource.ParallelTest` unless a step shares state.
- Generate fixture names with `acctest.RandStringFromCharSet`.
- Never hardcode fixture names or numeric ids in tests.
- Preserve fixture credentials from `provider/test_utils_test.go`.
- Keep new fixtures inside the `test-tf` organization.
- Name acceptance tests after their construct.
