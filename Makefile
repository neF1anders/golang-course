SHELL := /bin/sh

CONTAINER_RUNTIME ?= docker
API_URL ?= http://localhost:28080

GOBIN := $(shell go env GOPATH)/bin
PROTOLINT := $(GOBIN)/protolint
GOIMPORTS := $(GOBIN)/goimports
GOLANGCI_LINT := $(GOBIN)/golangci-lint

PROTOC_GEN_GO_VERSION := v1.32.0
PROTOC_GEN_GO_GRPC_VERSION := v1.6.1
GOLANGCI_LINT_VERSION := v2.11.2

.PHONY: help up down down-volumes test run-tests rate-limit-test unit lint fix proto protolint gofmtcheck golint tools check-container-runtime

help: ## Display this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

up: check-container-runtime down ## Build and start the whole stack
	$(CONTAINER_RUNTIME) compose up --build -d

down: check-container-runtime ## Stop and remove containers
	$(CONTAINER_RUNTIME) compose down

down-volumes: check-container-runtime ## Stop and remove containers and volumes
	$(CONTAINER_RUNTIME) compose down -v

test: check-container-runtime ## Start a clean stack and run integration tests
	@$(MAKE) down-volumes
	@$(MAKE) up
	@echo "Waiting for cluster to start" \
		&& for i in $$(seq 120); do \
			curl -s -m 3 $(API_URL)/api/ping 2>/dev/null | grep -q '"status":"ok"' \
				&& curl -sf -m 10 -o /dev/null $(API_URL)/subscriptions/info && exit 0; \
			sleep 1; \
		done; echo "Error: timeout"; exit 1
	@$(MAKE) run-tests; status=$$?; $(MAKE) down-volumes; exit $$status

run-tests: ## Run integration tests against a running stack
	$(CONTAINER_RUNTIME) run --rm --network=host tests:latest

rate-limit-test: ## Burst requests at the running stack and expect 429
	./scripts/rate_limit_test.sh $(API_URL)/subscriptions/info

unit: ## Run unit tests with race detector and coverage report
	go test -race -coverprofile cover.out $$(go list ./... | grep -v '/proto/')
	go tool cover -html=cover.out -o cover.html

lint: protolint gofmtcheck golint ## Run all linters

fix: ## Apply automatic lint fixes
	$(PROTOLINT) lint -fix .
	find . -type f -name '*.go' ! -name '*.pb.go' -print0 | xargs -0 $(GOIMPORTS) -w
	$(GOLANGCI_LINT) run --fix --timeout=2m -E gocritic ./...

proto: ## Compile protobuf files
	PATH="$(GOBIN):$$PATH" protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/subscriber/subscriber.proto proto/subscribe/subscribe.proto \
		proto/collector/collector.proto proto/processor/processor.proto

protolint:
	$(PROTOLINT) .

gofmtcheck:
	find . -type f -name '*.go' ! -name '*.pb.go' -print0 | xargs -0 $(GOIMPORTS) -w
	git diff --exit-code

golint:
	$(GOLANGCI_LINT) run --timeout=2m -E gocritic ./...

tools: ## Install code generation and lint tools
	go install github.com/yoheimuta/protolint/cmd/protolint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

check-container-runtime:
ifeq (0,$(MAKELEVEL))
	@$(if $(strip $(CONTAINER_RUNTIME)),\
		$(info Using $(CONTAINER_RUNTIME) as container runtime),\
		$(error No container runtime found. Install Podman or Docker))
endif
