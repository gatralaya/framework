.PHONY: dev build test lint tidy run

dev:
	bun run build && go run ./cmd/gatra

build:
	bun run build
	go build -o gatra ./cmd/gatra

test:
	go test ./... -count=1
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

run: build
	./gatra
