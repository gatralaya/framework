---
title: Testing and quality gates
description: Run the Go, frontend, lint, type, and browser smoke checks.
section: Guides
order: 5
---

## Standard checks

Run the repository quality gates with:

```bash
make test
make lint
```

`make test` runs Go tests and Vitest. `make lint` checks Go formatting, runs
`go vet` and `golangci-lint`, then runs TypeScript and ESLint checks.

## E2E smoke test

The browser smoke test is manual. It requires Node.js and Playwright available
at `node_modules/playwright`. Build the frontend and server binary, then run:

```bash
bun run build
go build -o /tmp/gatra-e2e ./cmd/gatra
node scripts/e2e.cjs
```

The script starts the binary locally on port `3210`, checks `/health`, opens
`/app` in headless Chromium, and verifies that the React mount point renders.
Make sure port `3210` is available.
