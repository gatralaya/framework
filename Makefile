.PHONY: dev build test lint tidy run deploy

dev:
	GATRA_DEV=1 air

build:
	bun run build
	go build -o gatra ./cmd/gatra

test:
	go test -race ./... -count=1
	bun run vitest run

lint:
	gofmt -l .
	go vet ./...
	golangci-lint run ./...
	bun run tsc --noEmit
	bun run eslint 'internal/modules/**/*.{ts,tsx}'

tidy:
	go mod tidy
	bun install

module:
	@if [ -z "$(name)" ]; then echo "Usage: make module name=<snake_case_name>"; exit 1; fi
	bun scripts/new-module.mjs $(name)
	gofmt -w internal/modules/$(name) internal/framework/builtins/modules.go

run: build
	./gatra

deploy: test
	./scripts/deploy-gce.sh
