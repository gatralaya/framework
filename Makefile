.PHONY: setup dev build test e2e lint tidy lockfile run deploy major minor patch generate-module-imports

DEPLOY_BUMP ?= patch
BUMP_GOAL := $(firstword $(filter major minor patch,$(MAKECMDGOALS)))
DEPLOY_BUMP_VALUE := $(if $(BUMP_GOAL),$(BUMP_GOAL),$(if $(filter major minor patch,$(DEPLOY_BUMP)),$(DEPLOY_BUMP),patch))

generate-module-imports:
	bash scripts/generate-module-imports.sh

setup:
	bash scripts/setup-local.sh

dev: setup
	set -a; if [ -f .env ]; then . ./.env; fi; set +a; GATRA_DEV=1 ./.bin/air

build: generate-module-imports
	bun run build
	go build -o gatra ./cmd/gatra

test: generate-module-imports
	bash scripts/test-module-imports.sh
	gofmt -l .
	go vet ./...
	go test -race ./... -count=1
	golangci-lint run ./...
	bun run tsc --noEmit
	bun run eslint 'internal/modules/**/*.{ts,tsx}'
	bun run vitest run
	bash scripts/test-prod-env.sh
	bash scripts/test-version-bump.sh

e2e: generate-module-imports
	bun run e2e

lint: generate-module-imports
	gofmt -l .
	go vet ./...
	golangci-lint run ./...
	bun run tsc --noEmit
	bun run eslint 'internal/modules/**/*.{ts,tsx}'

tidy:
	go mod tidy
	bun install

lockfile:
	bun run check:lockfile

module:
	@if [ -z "$(name)" ]; then echo "Usage: make module name=<snake_case_name>"; exit 1; fi
	bun scripts/new-module.mjs $(name)
	gofmt -w internal/modules/$(name) internal/framework/builtins/modules.go

run: build
	./gatra

deploy:
	./scripts/deploy-gce.sh --bump $(DEPLOY_BUMP_VALUE)

# Allow `make deploy major`, `make deploy minor`, and `make deploy patch`.
major minor patch:
	@:
