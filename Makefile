GO ?= go
BINARY ?= technitium-cli
VERSION ?= dev

.PHONY: all fmt check test build clean
all: check build
fmt:
	$(GO)fmt -w .
check:
	test -z "$$($(GO)fmt -l .)"
	$(GO) vet ./...
	$(GO) test ./...
test:
	$(GO) test -race -cover ./...
build:
	$(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o $(BINARY) ./cmd/technitium-cli
clean:
	rm -f $(BINARY) coverage.out
