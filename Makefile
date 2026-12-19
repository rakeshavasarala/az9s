.PHONY: test lint vet staticcheck build install tidy contract guidcheck

GO ?= go

test:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

staticcheck:
	staticcheck ./...

lint: vet staticcheck guidcheck
	golangci-lint run ./...
	$(GO) install github.com/rakeshavasarala/tui9s/cmd/safetylint@v0.1.0
	$(GO) vet -vettool=$$($(GO) env GOPATH)/bin/safetylint ./internal/resource

build:
	$(GO) build -o bin/az9s ./cmd/az9s

install:
	$(GO) install ./cmd/az9s

tidy:
	$(GO) mod tidy

guidcheck:
	./scripts/check-fixture-guids.sh

contract:
	@test -n "$(AZ9S_CONTRACT_CONTEXT)" || (echo "set AZ9S_CONTRACT_CONTEXT to a personal sandbox context"; exit 1)
	AZ9S_CONTRACT_CONTEXT=$(AZ9S_CONTRACT_CONTEXT) $(GO) test ./internal/client/arg ./internal/client/arm -run Contract -count=1 -v
