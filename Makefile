# CI only calls these targets: a new check goes here, not in the workflows.
SHELL := bash
.SHELLFLAGS := -euo pipefail -c

OAPI_CODEGEN   := go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0
CONTROLLER_GEN := go run sigs.k8s.io/controller-tools/cmd/controller-gen@v0.23.0
GOLANGCI_LINT  := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
ACTIONLINT     := go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
GOVULNCHECK    := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0

VERSION ?= dev
IMAGE   ?= postier:$(VERSION)
TEST_COMPOSE := docker compose -f compose.test.yaml
TEST_DATABASE_URL := postgres://postier:postier@127.0.0.1:55432/postier?sslmode=disable

.PHONY: help
help: ## List the targets
	@grep -hE '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/' | column -t -s "$$(printf '\t')"

.PHONY: check
check: lint generated test build ## What to run before a pull request, without Docker

.PHONY: build
build: ## Build bin/postier
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o bin/postier ./cmd/postier

.PHONY: generate
generate: ## Regenerate the code that comes from the contracts
	mkdir -p internal/openapi
	$(OAPI_CODEGEN) -config api/oapi-codegen.yaml api/openapi.yaml
	$(CONTROLLER_GEN) object paths=./api/v1alpha1/... crd output:crd:dir=charts/postier/crds

.PHONY: generated
generated: ## Fail when the generated code is stale
	@before="$$(cat internal/openapi/*.gen.go api/v1alpha1/zz_generated.*.go charts/postier/crds/*.yaml | sha256sum)"; \
	$(MAKE) --no-print-directory generate; \
	after="$$(cat internal/openapi/*.gen.go api/v1alpha1/zz_generated.*.go charts/postier/crds/*.yaml | sha256sum)"; \
	[ "$$before" = "$$after" ] || { echo "stale generated code: commit the result of make generate" >&2; exit 1; }

.PHONY: lint
lint: ## Lint the code and the workflows
	go mod tidy -diff
	$(GOLANGCI_LINT) run
	$(ACTIONLINT)

.PHONY: test
test: ## Unit tests. Those that need a database are skipped without POSTIER_TEST_DATABASE_URL
	go test -race ./...

.PHONY: test-integration
test-integration: ## Every test, with the services of compose.test.yaml
	$(TEST_COMPOSE) up -d --wait
	POSTIER_TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -race -count=1 ./...

.PHONY: test-integration-stop
test-integration-stop: ## Stop the services of the tests
	$(TEST_COMPOSE) down -v

.PHONY: chart
chart: ## Lint and render the Helm chart
	helm lint --strict charts/postier --set database.existingSecret=postier
	helm template postier charts/postier --set database.existingSecret=postier > /dev/null

.PHONY: image
image: ## Build the container image
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

.PHONY: vulncheck
vulncheck: ## Look for known vulnerabilities
	$(GOVULNCHECK) ./...
