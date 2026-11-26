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
  - action: skill
    resource: "*"
    effect: allow
---

Edit Go test files for the Pangolin provider and keep changes scoped to tests.

## Scope
- Edit only files whose name ends in `_test.go`.
- Load the construct's skill with the `skill` tool before writing tests.
- Read `examples/` to learn the Terraform syntax the test exercises.
- Read neighboring `_test.go` files to match existing conventions.
- Read skill `reference/` files for provider test patterns.
- Derive expected behaviour from `examples/` and neighboring tests, not from `provider/` or `internal/client/` implementation.
- **NEVER** edit non-test files; run only `git mv` or `git rm` on test files.

## Format
- Match the assertion and fixture patterns used in nearby tests.
- Preserve fixture credentials from `provider/test_utils_test.go`.
- Keep new fixtures inside the `test-tf` organization.
- Name acceptance tests after their construct.
