GOLANGCI_LINT ?= golangci-lint

.PHONY: check lint test

## check: everything CI checks
check: lint test

lint:
	$(GOLANGCI_LINT) run ./...

test:
	go test ./...
