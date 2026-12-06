GOLANGCI_LINT_VERSION ?= v2.15.0
FUZZTIME ?= 20s

.PHONY: deps fmt lint build test fuzz
deps:
	go mod download
fmt:
	gofmt -l -w .
	goimports -l -w . 2>/dev/null || true
lint:
	go vet ./...
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run ./...
build:
	go build ./...
test:
	go test ./...
fuzz:
	go test -run '^$$' -fuzz '^FuzzDecodeResponse$$' -fuzztime=$(FUZZTIME) .
	go test -run '^$$' -fuzz '^FuzzParseTime$$' -fuzztime=$(FUZZTIME) .
	go test -run '^$$' -fuzz '^FuzzWebhookVerify$$' -fuzztime=$(FUZZTIME) ./webhooks
