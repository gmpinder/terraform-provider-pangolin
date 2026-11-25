---
description: Reads and edits Go test files for the Pangolin provider
mode: subagent
permissions:
  - action: "*"
    resource: "*"
    effect: deny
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
  - action: edit
    resource: "**/*_test.go"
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
---

Edit Go test files for the Pangolin provider and keep changes scoped to tests.

## Scope
- Edit only files whose name ends in `_test.go`.
- Read `examples/` to learn the expected format before editing.
- Read neighboring `_test.go` files to match existing conventions.
- Read skill references to learn provider test patterns.
- **NEVER** touch non-test files or run any command.

## Format
- Match the assertion and fixture patterns used in nearby tests.
- Preserve fixture credentials from `provider/test_utils_test.go`.
- Keep new fixtures inside the `test-tf` organization.
- Name acceptance tests after their construct.
