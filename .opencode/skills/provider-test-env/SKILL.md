---
name: provider-test-env
description: Repo-specific setup for `make test-acc` in a fresh worktree or checkout — the `make test-reset` failure at `cp tests/fixtures/db.sqlite.gold tests/env/config/db/db.sqlite` over the gitignored `tests/env/config/db/`, and the `tests/env/config/openapi.yaml` the Pangolin container regenerates on every bring-up. Use when acceptance tests die before running, in a fresh checkout, or when `openapi.yaml` shows an unexpected diff.
metadata:
  scope: tests/env
---

# Acceptance test environment

- **Fresh worktree or checkout: run `make test-env-up` before the first `make test-acc`.** `test-acc` runs `test-reset` first, and `test-reset` dies at `cp tests/fixtures/db.sqlite.gold tests/env/config/db/db.sqlite` because `tests/env/config/db/` is gitignored and only the container boot creates it — the `./config/` bind mount in `tests/env/docker-compose.yml` makes the containers write `db/`, `logs/`, and `traefik/` inside `tests/env/config/`.
- **The Pangolin container regenerates `tests/env/config/openapi.yaml` on every bring-up** and the default diff is timestamp-only default changes; commit the refreshed file rather than restoring it (developer ruling, 2026-12-05).
- The stack itself (ports, onboarding at the UI, `test-tf` fixtures, `make test-save-gold`) lives in `AGENTS.md`; this skill only carries the two ordering/drift gotchas learned while migrating the test suite.

## Test CLI resolution

- **The test CLI is the Makefile's `TF_CLI`**, resolved from PATH as `tofu` first, then `terraform`, and passed to `go test` as `TF_ACC_TERRAFORM_PATH`. Override per run with `make TF_CLI=/path/to/cli test-acc`; with neither CLI installed the variable goes through empty and terraform-plugin-testing falls back to downloading the latest Terraform — slow, and it races under `ParallelTest`, so install one. `make -n test-acc` echoes the recipe with the resolved CLI without running any tests.
- **On the OpenTofu path set `TF_ACC_PROVIDER_NAMESPACE=hashicorp`.** Unset, terraform-plugin-testing still registers the legacy `-` namespace (its `TF_ACC_PROVIDER_NAMESPACE`/`TF_ACC_PROVIDER_HOST` overrides live in `helper/resource/plugin.go` `getProviderAddr`); that namespace 409s against OpenTofu, so every test fails at init with `Invalid provider namespace: The legacy provider namespace "-" can be used only with hostname registry.opentofu.org`. Setting it is harmless on Terraform.
