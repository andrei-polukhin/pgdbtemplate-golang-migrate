.PHONY: test
test:
	go test -v ./...

.PHONY: test-race
test-race:
	go test -v -race ./...

.PHONY: test-coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

.PHONY: test-all
test-all: test test-race test-coverage

.PHONY: build
build:
	go build ./...

.PHONY: lint
lint:
	golangci-lint run

.PHONY: fmt
fmt:
	go fmt ./...
	goimports -w .

.PHONY: clean
clean:
	rm -f coverage.out coverage.html

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make test          - Run tests"
	@echo "  make test-race     - Run tests with race detector"
	@echo "  make test-coverage - Run tests with coverage report"
	@echo "  make test-all      - Run all tests (normal, race, coverage)"
	@echo "  make build         - Build the package"
	@echo "  make lint          - Run linter"
	@echo "  make fmt           - Format code"
	@echo "  make clean         - Remove generated files"
