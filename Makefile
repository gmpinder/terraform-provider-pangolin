.PHONY: lint test-env-up test-env-down test-env-clean test-acc test-acc-one test-acc-debug test-acc-trace docs

# Acceptance-test CLI resolution: prefer OpenTofu, then Terraform from PATH.
# If neither is installed TF_CLI is empty, the environment variable is passed
# through empty, and terraform-plugin-testing falls back to downloading the
# latest Terraform — the old behavior: slow, and it races under ParallelTest,
# so install one of the two. Override per run with: make TF_CLI=/path/to/cli
TF_CLI ?= $(shell command -v tofu 2>/dev/null || command -v terraform 2>/dev/null)

# Acceptance-test provider namespace: OpenTofu rejects the legacy "-" namespace
# that terraform-plugin-testing registers by default, failing every test at
# init; hashicorp is harmless on the Terraform path. Exported so the test
# recipes inherit it; a shell export still takes precedence.
TF_ACC_PROVIDER_NAMESPACE ?= hashicorp
export TF_ACC_PROVIDER_NAMESPACE

# Extra args for the linter, e.g. make lint LINT_ARGS="--fix"
LINT_ARGS ?=

# Run the linter (requires golangci-lint on PATH)
lint:
	golangci-lint run $(LINT_ARGS) ./...

# Start the test environment for manual setup
test-env-up:
	docker compose -f tests/env/docker-compose.yml pull
	docker compose -f tests/env/docker-compose.yml up -d

# Stop the test environment
test-env-down:
	docker compose -f tests/env/docker-compose.yml down

# Clean up everything (use with caution)
test-env-clean:
	docker compose -f tests/env/docker-compose.yml down -v
	rm -rf tests/env/config/db/*.sqlite

# Save the current DB as the gold template
test-save-gold:
	cp tests/env/config/db/db.sqlite tests/fixtures/db.sqlite.gold

# Reset the active DB from the gold template
test-reset:
	docker compose -f tests/env/docker-compose.yml stop pangolin gerbil
	cp tests/fixtures/db.sqlite.gold tests/env/config/db/db.sqlite
	docker compose -f tests/env/docker-compose.yml start pangolin gerbil
	@echo "Waiting for Pangolin API to be healthy..."
	@until curl -s -f http://localhost:3000/api/v1/ > /dev/null; do sleep 1; done
	@echo "API is up."

# Run Acceptance Tests (requires gold DB and env vars)
test-acc: test-reset
	TF_ACC_TERRAFORM_PATH=$(TF_CLI) TF_ACC=1 go test -v ./provider/...

# Run one acceptance test by name, with a cache-busting re-run and an explicit
# timeout.
# Usage: make test-acc-one TEST=TestAccRule_Basic
test-acc-one: test-reset
	TF_ACC_TERRAFORM_PATH=$(TF_CLI) TF_ACC=1 TF_LOG=info go test -v -count=1 -timeout 60m -run='$(TEST)' ./provider/...

# Usage: make test-acc-debug TEST=TestAccRule_Basic
test-acc-debug: test-reset
	TF_ACC_TERRAFORM_PATH=$(TF_CLI) TF_ACC=1 TF_LOG=debug go test -v -count=1 -timeout 60m -run='$(TEST)' ./provider/...

# Usage: make test-acc-trace TEST=TestAccRule_Basic
test-acc-trace: test-reset
	TF_ACC_TERRAFORM_PATH=$(TF_CLI) TF_ACC=1 TF_LOG=trace go test -v -count=1 -timeout 60m -run='$(TEST)' ./provider/...

# Generate documentation
docs:
	ASDF_TERRAFORM_VERSION=1.10.0 go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name pangolin

