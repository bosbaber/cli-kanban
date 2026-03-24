.PHONY: test lint unit-test e2e-test build clean coverage

# Default target
all: test

# Run everything: lint, unit tests, e2e tests
test: lint unit-test e2e-test
	@echo "All tests passed!"

# Lint with golangci-lint
lint:
	@echo "==> Running linter..."
	golangci-lint run ./...

# Unit tests with coverage
unit-test:
	@echo "==> Running unit tests..."
	go test -v -coverprofile=coverage.out -covermode=atomic ./internal/...
	@echo "==> Coverage report:"
	go tool cover -func=coverage.out
	@echo "==> Checking coverage threshold (75%)..."
	@COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | sed 's/%//'); \
	if [ $$(echo "$$COVERAGE < 75.0" | bc -l) -eq 1 ]; then \
		echo "FAIL: Coverage $$COVERAGE% is below 75% threshold"; \
		exit 1; \
	else \
		echo "OK: Coverage $$COVERAGE% meets 75% threshold"; \
	fi

# BDD / E2E tests using godog
e2e-test:
	@echo "==> Running BDD tests..."
	go test -v ./features/...

# Build the binary
build:
	@echo "==> Building..."
	go build -o bin/kanban .

# Generate HTML coverage report
coverage: unit-test
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Clean build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html
