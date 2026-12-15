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
- Air for automatic server restarts during development (installed by `make setup`)

Node.js and Playwright are additionally needed only for the optional E2E smoke
test.

## Set up the project

Run:

```bash
make setup
```

The setup is safe to rerun. It validates the required tool versions, creates
`.env` from `.env.example` only when missing, installs frontend dependencies,
downloads Go modules, installs the pinned Air binary in `.bin/`, and generates
module imports. Existing local configuration is preserved.

## Run development mode

```bash
make dev
```

Open [http://localhost:3000/](http://localhost:3000/) for the landing page or
[http://localhost:3000/app](http://localhost:3000/app) for the application.
`make dev` sets `GATRA_DEV=1`, runs the setup automatically, and starts Air.
Source changes rebuild the frontend assets and Go server; the browser reloads
when the server restarts. This development reload behavior is disabled in
production.

## Build

Build frontend assets and the Go binary with:

```bash
make build
```

To build frontend assets only, use `bun run build`. It builds CSS and the
frontend entrypoint, then runs `scripts/build-modules.mjs`. That script uses
`scripts/modules.mjs` to discover module packages with a `build` script and
builds them in order.
