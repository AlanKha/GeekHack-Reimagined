# Everything here runs without Docker. Needs Go, Node 22+, and k6 for `make load`.
.DEFAULT_GOAL := help
.PHONY: help install dev test lint e2e lighthouse load

STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.11.0
REDOCLY     := @redocly/cli@2.99.0
LHCI        := @lhci/cli@0.18.0

SCRIPT ?= read.js

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z0-9]+:.*## / { printf "  make %-11s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

frontend/node_modules: frontend/package-lock.json
	cd frontend && npm ci
	@touch $@

install: frontend/node_modules ## Install frontend packages

dev: install ## Site on :3000 and API on :8080 with its own Postgres
	@trap 'trap - EXIT INT TERM; kill 0' EXIT INT TERM; \
	(cd backend && go run ./cmd/dev) & \
	(cd frontend && npm run dev) & \
	wait

test: install ## Unit and integration tests
	cd backend && go test -race ./...
	cd frontend && npm test

lint: install ## Everything CI checks without running the app
	@unformatted=$$(gofmt -l backend); [ -z "$$unformatted" ] || { echo "Run gofmt on:"; echo "$$unformatted"; exit 1; }
	cd backend && go vet ./... && go run $(STATICCHECK) ./... && go run $(GOVULNCHECK) ./...
	cd frontend && npm run lint && npm run typecheck
	npx --yes $(REDOCLY) lint docs/openapi.yaml

e2e: install ## Playwright and axe against a production build
	cd frontend && npx playwright install chromium && npx playwright test

lighthouse: install ## Lighthouse budgets against a production build
	cd frontend && npx playwright install chromium && \
	CHROME_PATH="$$(node -p "require('@playwright/test').chromium.executablePath()")" npx --yes $(LHCI) autorun

load: ## k6 against `cd backend && PROXY_SECRET=load go run ./cmd/dev -bench`
	@mkdir -p loadtest/results
	PROXY_SECRET="$${PROXY_SECRET:-load}" k6 run --summary-export=loadtest/results/$(SCRIPT:.js=).json loadtest/$(SCRIPT)
