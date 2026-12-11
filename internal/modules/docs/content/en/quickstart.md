---
title: Quickstart
description: Install dependencies and run Gatra Framework locally.
section: Getting started
order: 2
---

## Prerequisites

- Go, using the version declared in `go.mod`
- Bun
- Make
- Air for automatic server restarts during development

Node.js and Playwright are additionally needed only for the optional E2E smoke
test.

## Set up the project

```bash
cp .env.example .env
bun install
go install github.com/air-verse/air@latest
```

Ensure `GOPATH/bin` is on your `PATH` so the `air` command can be found.

## Run development mode

```bash
make dev
```

Open [http://localhost:3000/](http://localhost:3000/) for the landing page or
[http://localhost:3000/app](http://localhost:3000/app) for the application.
`make dev` sets `GATRA_DEV=1` and runs Air. Source changes rebuild the frontend
assets and Go server; the browser reloads when the server restarts. This
development reload behavior is disabled in production.

## Build

Build frontend assets and the Go binary with:

```bash
make build
```

To build frontend assets only, use `bun run build`. It builds CSS and the
frontend entrypoint, then runs `scripts/build-modules.mjs`. That script uses
`scripts/modules.mjs` to discover module packages with a `build` script and
builds them in order.
