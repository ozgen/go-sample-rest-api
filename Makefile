MOCKERY_VERSION := v3.8.1
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)/golangci-lint
SQLFLUFF_VERSION := 4.5.0
SQLFLUFF := bin/sqlfluff-$(SQLFLUFF_VERSION)/bin/sqlfluff
MIGRATIONS_DIR := cmd/migrate/migrations
COVER_EXCLUDES := '^go-sample-rest-api($$|/cmd$$|/(cmd/migrate|docs|mocks)(/|$$))'

build:
	@go build -o bin/app cmd/main.go

test:
	@go test -v ./...

.PHONY: cover
cover:
	@packages=$$(go list ./...) && \
		coverage_packages=$$(printf '%s\n' "$$packages" | grep -Ev $(COVER_EXCLUDES) | paste -sd, -) && \
		test -n "$$coverage_packages" && \
		go test -coverpkg="$$coverage_packages" -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

run: build
	@./bin/app

debug:
	@dlv debug --headless --listen=:2345 --log --api-version=2 ./cmd/main.go


migration:
	@migrate create -ext sql -dir cmd/migrate/migrations $(filter-out $@,$(MAKECMDGOALS))

migrate-up:
	@go run cmd/migrate/main.go up

migrate-down:
	@go run cmd/migrate/main.go down

swagger:
	swag init -d ./internal/user/controller,./internal/user/dto,./internal/user/model,./internal/camerametadata/controller,./internal/camerametadata/dto,./internal/common/dto --generalInfo user_controller.go --output docs/

.PHONY: mocks
mocks:
	@GOTOOLCHAIN=$$(go env GOVERSION) go run github.com/vektra/mockery/v3@$(MOCKERY_VERSION) --config .mockery.yaml

$(GOLANGCI_LINT):
	@GOTOOLCHAIN=$$(go env GOVERSION) GOBIN="$(abspath $(@D))" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

$(SQLFLUFF):
	@python3 -m venv "$(abspath $(@D)/..)"
	@"$(@D)/python" -m pip install "sqlfluff==$(SQLFLUFF_VERSION)"

.PHONY: format format-check lint fmt-sql lint-sql
format: $(GOLANGCI_LINT)
	@$(GOLANGCI_LINT) fmt

format-check: $(GOLANGCI_LINT)
	@$(GOLANGCI_LINT) fmt --diff

lint: $(GOLANGCI_LINT)
	@$(GOLANGCI_LINT) run --timeout=5m

fmt-sql: $(SQLFLUFF)
	@$(SQLFLUFF) format $(MIGRATIONS_DIR)

lint-sql: $(SQLFLUFF)
	@$(SQLFLUFF) lint $(MIGRATIONS_DIR)
