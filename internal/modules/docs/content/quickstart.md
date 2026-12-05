---
title: Quickstart
description: Run Gatra locally in a few minutes.
section: Getting started
order: 2
---

## Prerequisites

You need Go, Bun, and a C toolchain available for SQLite support through the configured driver. The project also uses Tailwind and esbuild through the Bun toolchain.

## Run dev

Install dependencies and start the development server:

```bash
bun install
make dev
```

The server runs locally and serves the landing page, app workspace, auth, tasks, and docs.

## Build

To build production assets and the server binary:

```bash
make build
```

This compiles CSS, bundles module frontends, and builds the Go binary.
