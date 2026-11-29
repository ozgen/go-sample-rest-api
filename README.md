
# go-sample-rest-api

[![CI](https://github.com/ozgen/go-sample-rest-api/actions/workflows/tests.yml/badge.svg?branch=main)](https://github.com/ozgen/go-sample-rest-api/actions/workflows/tests.yml)
[![Codecov](https://codecov.io/gh/ozgen/go-sample-rest-api/branch/main/graph/badge.svg)](https://codecov.io/gh/ozgen/go-sample-rest-api)

GitHub Actions publishes the raw, text, and HTML coverage reports in the `coverage` artifact and submits the Go coverage profile to Codecov. Configure the repository's `CODECOV_TOKEN` Actions secret if Codecov requires an upload token.

Coverage includes the API, application packages, and providers. The root package, executable entry points, generated Swagger package, and generated mocks are excluded from the coverage totals. The full Go test suite still runs.

## Project Overview

This repository demonstrates the implementation of a RESTful API in Go with integration to Azure Blob Storage for handling image uploads and downloads. It also includes Prometheus metrics to monitor the API performance and health. The API leverages popular Go libraries for web routing, environment management, database interactions, and more, following best practices to provide a robust backend service.

## Prerequisites

- Requires [Go 1.27.4](https://go.dev/dl/) or later.
- Requires Make for the commands below and Python 3.10 or later with `venv` for the SQL targets.

## Dependencies

Here are the primary libraries and tools used:

- **[Gorilla Mux](https://github.com/gorilla/mux)** - For HTTP routing.
- **[godotenv](https://github.com/joho/godotenv)** - For environment variable management.
- **[lib/pq](https://github.com/lib/pq)** - PostgreSQL driver.
- **[Go Playground Validator](https://github.com/go-playground/validator)** - For data validation.
- **[Go JWT](https://github.com/golang-jwt/jwt)** - For authentication.
- **[golang-migrate](https://github.com/golang-migrate/migrate)** - For database migrations.
- **[Azure Storage Blob Go](https://github.com/Azure/azure-storage-blob-go)** - For managing Azure Blob Storage.
- **[Prometheus Go Client](https://github.com/prometheus/client_golang)** - For exposing custom metrics collected from the API.
- **[OpenTelemetry](https://opentelemetry.io/docs/languages/go/)** - Records HTTP server metrics and exports them to Prometheus.
- **[Logrus](https://github.com/sirupsen/logrus)** - Writes structured logs to standard output.
- **[Swag](https://github.com/swaggo/swag)** and **[http-swagger](https://github.com/swaggo/http-swagger)** - Generate the API specification and serve Swagger UI.
- **[Testify](https://github.com/stretchr/testify)** and **[sqlmock](https://github.com/DATA-DOG/go-sqlmock)** - Provide test assertions, mocks, and SQL expectations.
- **[Mockery](https://github.com/vektra/mockery)** - Generates Testify mocks in packages that mirror the source layout, such as `mocks/user/repository`.
- **[golangci-lint](https://github.com/golangci/golangci-lint)** - Runs Go linters and formats Go files with `gofumpt` and `goimports`.
- **[SQLFluff](https://github.com/sqlfluff/sqlfluff)** - Formats and lints PostgreSQL migrations.

## Installation

Download the Go module dependencies declared in `go.mod`.

```bash
go mod download
```

### Database Migration Tool

Install golang-migrate on macOS using Homebrew:

```bash
brew install golang-migrate
```

## Usage with Makefile

Common tasks can be executed using the Makefile:

```bash
make build        # Build the API binary
make test         # Run the Go test suite
make cover        # Run tests, write coverage.out, and report statement coverage
make run          # Build and run the API
make migration    # Create migration files with the migrate CLI
make migrate-up   # Apply migrations
make migrate-down # Revert migrations
make swagger      # Regenerate the Swagger specification with the swag CLI
make mocks        # Regenerate the Testify mocks
make format       # Format Go source files
make format-check # Check Go formatting and print any differences
make lint         # Run Go linters
make fmt-sql      # Format PostgreSQL migration files
make lint-sql     # Lint PostgreSQL migration files
```

The Makefile pins Mockery, golangci-lint, and SQLFluff. The relevant targets fetch the tools as needed.

## Debugging

Set up Delve for sophisticated debugging:

```bash
go install github.com/go-delve/delve/cmd/dlv@latest
make debug        # Start the application in debug mode
```

### API and Metrics Documentation

Swagger UI is accessible at:
[Swagger API Documentation](http://localhost:8080/api/v1/documentation/index.html)

Swagger is served using `swaggo/http-swagger` integrated into the Gorilla Mux setup.

Prometheus metrics are exposed at:
[Prometheus Metrics Endpoint](http://localhost:8080/metrics)

Prometheus can scrape Go runtime metrics, process metrics, and OpenTelemetry HTTP server metrics at `/metrics`. The `http_server_request_duration_seconds` histogram records API request duration by route template, method, and response status.

Set `LOG_LEVEL` to control log verbosity. The default is `info`, which also applies when the supplied level is invalid.

## Deployment Instructions

Deploy using Kubernetes and Kustomize:

1. **Create Namespace**:
    ```bash
    kubectl create namespace ozgen
    kubectl create namespace logging
    kubectl create namespace monitoring
    ```

2. **Deploy Resources**:
    ```bash
    kustomize build k8s | kubectl apply -f -
    ```

3. **Initialize Database**:
    ```bash
    kustomize build k8s/ozgen/postgres | kubectl apply -f - -n ozgen
    kubectl port-forward svc/my-postgres 5432:5432 -n ozgen
    make migrate-up
    ```

Check pod status and logs using:
```bash
kubectl get pods -n ozgen
kubectl logs <pod-name> -n ozgen
```

---
