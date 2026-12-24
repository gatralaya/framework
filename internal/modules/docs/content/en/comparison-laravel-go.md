---
title: Comparison with Laravel Go
description: A brief comparison of Gatra Framework with Laravel Go based on the official Laravel Go installation documentation.
section: Comparison
order: 2
---

## Scope

This page compares Gatra Framework in this repository with
[Laravel Go](https://laravel.com/go/docs/installation) based on information
published on the Laravel Go installation page (accessed 2026-12-06).
Laravel Go is an official Laravel product for Go and is currently in
**beta** (pre-1.0 releases may include breaking API and configuration changes).
Gatra Framework is a modular monolith framework in this repository with a focus on
colocation of Go and React features.

This comparison is not a claim of complete feature parity; for Laravel Go
details, refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Laravel Go |
|---|---|---|
| Status & ecosystem | Framework for this project; conventions and tooling follow the repository. | Official Laravel framework for Go; beta and part of the Laravel ecosystem. |
| Application shape | Modular monolith: one Go process/binary, modules composed through import/register. | Full-stack Go web application; also runs as a Go binary. |
| HTTP foundation | Standard Go handlers (`net/http`) through an internal mux/framework. | Built directly on `net/http`; the application is an `http.Handler`, and requests include a standard `*http.Request`. |
| Feature structure | **Colocation** per module: Go backend + React UI in `internal/modules/<name>/`; optional SSR templates for public pages. | Laravel Go application structure (bootstrap/routes/resources/etc.) with Laravel conventions; frontend in `resources/` (Inertia). |
| Frontend | React + TypeScript, bundled with Bun + esbuild (`static/js/*.js`); private CRUD/manage pages run as SPAs over JSON APIs. | Starter includes Inertia, React, TypeScript, Tailwind, and Vite Plus; dev server through `laravel dev` (including Vite). |
| Page SSR | Go `.gohtml` templates are used selectively for public view/detail pages that need crawlability or SEO; SSR loads main content and metadata. | Uses views/Inertia; optional Inertia SSR (`INERTIA_SSR=true`, build `npm run build:ssr`). |
| Database | SQLite as the shared database (repository convention). | PostgreSQL by default; also supports SQLite, MySQL, and MariaDB. Connections use `DATABASE_URL`. |
| Migrations | SQL migrations are run by modules (`RunMigrations`/schemas in the repository). | `laravel migrate` CLI command for application tables (users, sessions, queues, etc.). |
| CLI / development tooling | `make`/Go/Bun (`go run ./cmd/gatra`, frontend builds per module). No dedicated CLI installer. | Laravel CLI: `laravel new`, `laravel dev`, `laravel migrate`, `laravel route:list`, `laravel list`, etc. |
| Built-in features | Internal modules/framework: routing, auth/session, docs, jobs/scheduler/mailer (optional), i18n id/en, shared UI components. | Includes routing, middleware, sessions, database tools, queues, testing helpers, auth, validation, mail, notifications, broadcasting, encryption, health checks. |
| Health check | Application health endpoint (for example, `/health` in Gatra Framework deployments). | Built-in `/up` health route (can be changed in `bootstrap/app.go`). |
| Deployment | Deployment script for an existing GCE VM through Cloudflare (`scripts/deploy-gce.sh`), systemd. | Build a binary (`go build -o app .`); general deployment guide; option to deploy to Laravel Cloud. |
| Testing | `go test` + `vitest`/module-specific frontend tests; quality gate `make lint`/`make test`. | Testing helpers included as part of the Laravel Go framework; test workflow follows the Laravel Go ecosystem. |

## When to choose each

- **Choose Gatra Framework** if you want a lightweight, explicit Go codebase with
  feature-oriented colocation (backend/frontend/i18n in one module), full
  control over repository conventions, and straightforward deployment to a VM.
- **Choose Laravel Go** if you want a more complete Laravel experience
  (CLI, Inertia/React/Tailwind starter, built-in full-stack features,
  ecosystem, and deployment paths such as Laravel Cloud) and are comfortable
  following Laravel conventions.

## Read also: Colocation

If you come from Laravel, read the [Colocation](colocation) page before you
judge this comparison. It explains how Gatra Framework keeps each feature's Go
backend, React UI, i18n, routes, and tests in one module under
`internal/modules/<name>/`. That is different from the usual Laravel layout,
where backend code, views, and frontend assets are split across separate
directories. The colocation page shows how a feature is built, tested, and
shipped as one unit, which is the main practical difference you will feel when
moving from Laravel conventions.

## Accuracy note

The Laravel Go facts on this page are summarized from the official Laravel Go
installation documentation. Because Laravel Go is still in beta,
API/tooling details may change; always refer to the official documentation
for the latest information.
