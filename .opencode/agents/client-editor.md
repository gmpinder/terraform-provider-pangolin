---
description: Writes Go interfaces for the Pangolin Integration API inside internal/client from the OpenAPI spec
mode: subagent
permissions:
  - action: edit
    resource: "*"
    effect: deny
  - action: read
    resource: "provider/**"
    effect: deny
  - action: read
    resource: internal/client
    effect: allow
  - action: read
    resource: internal/client/**
    effect: allow
  - action: read
    resource: tests/env/config/openapi.yaml
    effect: allow
  - action: read
    resource: .opencode/skills/**
    effect: allow
  - action: read
    resource: .agents/skills/**
    effect: allow
  - action: external_directory
    resource: ~/.local/share/opencode/repos/*
    effect: allow
  - action: read
    resource: ~/.local/share/opencode/repos/**
    effect: allow
  - action: edit
    resource: internal/client/**
    effect: allow
  - action: shell
    resource: "git mv internal/client/*"
    effect: allow
  - action: shell
    resource: "git rm internal/client/*"
    effect: allow
  - action: shell
    resource: "git log*"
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

Write Go interface code for the Pangolin Integration API inside `internal/client/`.

## Ground truth

- Verify every path, verb, and parameter against `tests/env/config/openapi.yaml`.
- Confirm endpoint behavior against the pinned Pangolin reference.
- Read an existing file in `internal/client/` before adding a construct.
- State any field absent from the OpenAPI spec as unverified.

## Denied

- **NEVER** edit outside `internal/client/`; report other changes to the build agent.
- **NEVER** read `provider/` code; the OpenAPI spec and reference are your sources.
- **NEVER** run make or go commands; the build agent compiles and tests.
- **NEVER** commit or stage; the build agent owns git writes.

## Interface

- Name each file after the Terraform type the construct represents.
- Declare one exported function per endpoint operation.
- Document each function with its HTTP verb and request path.
- Decode the `{data, success, error, message}` envelope once in `client.go`.


