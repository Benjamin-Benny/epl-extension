.DEFAULT_GOAL := help

EXT := extension
OUT := $(CURDIR)/out
E2E_OUT := $(OUT)/test-run

# Load secrets and settings from .env when present (CI sets them as env vars instead).
-include .env
export FOOTBALL_DATA_TOKEN FOOTBALL_DATA_BASE_URL INGEST_INTERVAL WXT_DATA_BASE_URL

.PHONY: help dev serve-data ingest-once test contracts lint fmt build install

help: ## List targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

# Reinstall extension deps whenever the lockfile or package.json changes.
$(EXT)/node_modules/.modules.yaml: $(EXT)/package.json $(EXT)/pnpm-lock.yaml
	pnpm -C $(EXT) install --frozen-lockfile
	@touch $@

install: $(EXT)/node_modules/.modules.yaml ## Install extension dependencies

dev: ingest-once ## Ingest once into ./out, then serve it and start the extension dev server
	@trap 'kill 0' EXIT; $(MAKE) --no-print-directory serve-data & pnpm -C $(EXT) dev

serve-data: install ## Serve ./out on :8787 with CORS, no caching (what the dev extension reads)
	pnpm -C $(EXT) exec http-server $(OUT) -p 8787 --cors -c-1 -s

ingest-once: install ## Fetch real data into ./out/v1/epl and validate it against the schemas
	cd backend && go run ./cmd/ingest --once --out $(OUT)
	pnpm -C $(EXT) contracts $(OUT)/v1/epl

test: contracts ## Go tests + extension tests + contract validation
	cd backend && go test ./...
	pnpm -C $(EXT) test

contracts: install ## Validate golden files and a fake-provider ingest run against the schemas
	pnpm -C $(EXT) contracts
	rm -rf $(E2E_OUT)
	cd backend && INGEST_E2E_OUT=$(E2E_OUT) go test -count=1 -run '^TestOnceOutput$$' ./cmd/ingest
	pnpm -C $(EXT) contracts $(E2E_OUT)/v1/epl

lint: install ## golangci-lint + eslint + prettier check + type check
	cd backend && golangci-lint run
	pnpm -C $(EXT) lint

fmt: install ## Format Go and extension code
	cd backend && golangci-lint fmt
	pnpm -C $(EXT) format

build: install ## Ingest binary + store zip (needs WXT_DATA_BASE_URL=<public R2 URL>/v1)
	@case "$(WXT_DATA_BASE_URL)" in \
	  https://*) ;; \
	  *) echo "make build: set WXT_DATA_BASE_URL to the public https data URL, e.g." >&2; \
	     echo "  make build WXT_DATA_BASE_URL=https://pub-xxxx.r2.dev/v1" >&2; exit 1 ;; \
	esac
	cd backend && go build -o bin/ingest ./cmd/ingest
	pnpm -C $(EXT) zip
