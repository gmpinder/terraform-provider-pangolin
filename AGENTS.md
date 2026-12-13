# Pangolin Terraform Provider

Go provider for the Pangolin Integration API, built on the Terraform Plugin Framework and published as `registry.terraform.io/gmpinder/pangolin`.

## Layout

- `provider/` holds one file per construct, named for its Terraform type.
- Name acceptance tests after their construct, as `resource_pangolin_test.go`.
- Keep HTTP and JSON in `internal/client/`; provider files marshal state only.
- Route API traffic through `internal/client/client.go` `doRequest`.
- It sends Bearer auth and unwraps the `{data,success,error,message}` envelope.
- Register each construct in `provider/provider.go` via `Resources()` or `DataSources()`.

## Editing Go

- Go indents with tabs; copy them verbatim into oldString.
- Expect gofmt to pad alignment with spaces after tabs.
- Include surrounding code lines to make oldString unique.
- Make surgical edits; NEVER rewrite whole files.
- Never leave empty comment lines in edited files.
- Run `gofmt -w` on every Go file you edit before finishing.

## Commands

- Lint Go code with `make lint`; pass extra flags via `LINT_ARGS`.
- Regenerate docs with `make docs`; edit `examples/` and schema descriptions.
- Run acceptance tests with `make test-acc`.
- Start the test stack with `make test-env-up`; stop with `test-env-down`.
- Reset fixtures with `make test-reset`; wipe the stack with `test-env-clean`.
- Probe live Integration API endpoints with `make api`; set `API_PATH` and `METHOD`.

## Acceptance testing

- `make test-acc` runs `test-reset` before `TF_ACC=1 go test ./provider/...`.
- Test CLI is `TF_CLI`: prefers `tofu`, else `terraform`.
- Override the CLI per run: `make TF_CLI=/path/to/cli`.
- With no CLI installed, the harness downloads Terraform: slow, and it races in parallel.
- The Makefile exports `TF_ACC_PROVIDER_NAMESPACE=hashicorp`; OpenTofu requires it.
- Tests run in parallel; randomize fixture identities via `testRandToken()`.
- Assert with `ConfigStateChecks`; keep `CheckDestroy` a `TestCheckFunc`.
- Tests hit the live Docker API at `http://localhost:3003/v1`.
- Fixture credentials live in `provider/test_utils_test.go`.
- Keep new fixtures inside the `test-tf` organization.
- Complete Pangolin onboarding in the UI at `http://localhost:3002` first.
- Snapshot the seeded state with `make test-save-gold`.
- Track only `tests/fixtures/db.sqlite.gold`; other DB files stay gitignored.

## API ground truth

- Read `tests/env/config/openapi.yaml` for the API shape.
- Provider v2 supports Pangolin v1.27.0 and later.
- Confirm endpoint availability against the README compatibility table.
- Config takes `token` and an optional `base_url`.
- Fall back to `PANGOLIN_TOKEN` and `PANGOLIN_BASE_URL` when unset.
- Default `base_url` is `https://api.pangolin.net/v1`.
- The Integration API port is `3003`.

## Commits and releases

- Write Conventional Commits; `semantic.yml` gates the branch.
- Release Please owns `CHANGELOG.md`; merge its PR to cut a release.
- A release tag triggers GoReleaser, signing with `GPG_FINGERPRINT`.
- Each release ships `terraform-registry-manifest.json`.
