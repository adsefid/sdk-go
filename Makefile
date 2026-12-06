GOLANGCI_LINT_VERSION ?= v2.15.0

.PHONY: deps fmt lint build test
deps:
	go mod download
fmt:
	gofmt -l -w .
	@command -v goimports >/dev/null || { echo "goimports not found; install it with: go install golang.org/x/tools/cmd/goimports@latest" >&2; exit 1; }
	goimports -l -w .
lint:
	go vet ./...
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run ./...
build:
	go build ./...
test:
	go test ./...
