.DEFAULT_GOAL := help

EXT := extension
OUT := $(CURDIR)/out

.PHONY: help dev test lint fmt build install

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-8s %s\n", $$1, $$2}'

# Reinstall extension deps whenever the lockfile or package.json changes.
$(EXT)/node_modules/.modules.yaml: $(EXT)/package.json $(EXT)/pnpm-lock.yaml
	pnpm -C $(EXT) install --frozen-lockfile
	@touch $@

install: $(EXT)/node_modules/.modules.yaml ## Install extension dependencies

dev: install ## Run ingest once into ./out, then start the extension dev server
	cd backend && go run ./cmd/ingest --once --out $(OUT)
	pnpm -C $(EXT) dev

test: install ## Go tests + extension tests
	cd backend && go test ./...
	pnpm -C $(EXT) test

lint: install ## golangci-lint + eslint + prettier check + type check
	cd backend && golangci-lint run
	pnpm -C $(EXT) lint

fmt: install ## Format Go and extension code
	cd backend && golangci-lint fmt
	pnpm -C $(EXT) format

build: install ## Ingest binary + production extension zip
	cd backend && go build -o bin/ingest ./cmd/ingest
	pnpm -C $(EXT) zip
