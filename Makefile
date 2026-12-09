# go-ens build helpers.
#
# golangci-lint is run with `go run` at a pinned version, so it is built by
# the active Go toolchain and can always type-check that toolchain's standard
# library (a golangci-lint binary built with an older Go cannot lint under a
# newer one). v2.15.0 is the first release whose golang.org/x/tools reads
# Go 1.27 export data. Lint, generation and tests all run with whatever Go is
# installed (1.26 or later; CI covers 1.26 and stable).

GOLANGCI_VERSION ?= v2.15.0
GOLANGCI := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)

.PHONY: all build test test-live test-sepolia test-devnet lint fmt audit generate check-generated tidy

all: build test lint

build:
	go build ./...

## Hermetic tests: unit plus the in-process simulated chain.
test:
	go test -short -race -count=1 ./...

## Live tests against mainnet (GO_ENS_TEST_RPC, public fallback).
test-live:
	go test -count=1 -skip 'TestSepolia' ./...

## Live tests against Sepolia, including the write path when
## GO_ENS_TEST_SEPOLIA_KEY is set.
test-sepolia:
	go test -count=1 -run 'TestSepolia' ./...

lint:
	$(GOLANGCI) run ./...
	$(GOLANGCI) fmt --diff ./...

fmt:
	$(GOLANGCI) fmt ./...

## Fail on untested functions, weak types and layering violations in the
## hand-written code. AUDIT_STRICT=0 only reports.
audit:
	./scripts/audit.sh

## Re-vendor ABIs from the pinned contracts-v2 revision and regenerate bindings.
## Pass VENDOR_LOCAL=<contracts-v2>/contracts/deployments to work offline.
generate:
	go run ./internal/cmd/vendorabi -root . $(if $(VENDOR_LOCAL),-local $(VENDOR_LOCAL)) $(if $(VENDOR_LOCAL_V1),-local-v1 $(VENDOR_LOCAL_V1)) -bytecode
	cd internal/bindings && go generate $$(go list ./v1/... ./v2/... | grep -v 'bindings/v2$$')
	chmod 644 internal/bindings/*/*/contract.go

## Fail if the vendored ABIs or generated bindings are stale.
check-generated:
	go run ./internal/cmd/vendorabi -root . -check
	cd internal/bindings && go generate $$(go list ./v1/... ./v2/... | grep -v 'bindings/v2$$')
	chmod 644 internal/bindings/*/*/contract.go
	git diff --exit-code -- internal/bindings/

tidy:
	go mod tidy
	git diff --exit-code go.mod go.sum
