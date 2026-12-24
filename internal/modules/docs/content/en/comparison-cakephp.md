---
title: Comparison with CakePHP
description: A brief comparison of Gatra Framework with CakePHP, including hosting, tooling, and feature scope.
section: Comparison
order: 14
---

## Scope

This page compares Gatra Framework in this repository with
[CakePHP](https://cakephp.org) based on publicly available information as of
December 2026. CakePHP is a PHP framework for web applications, built around
convention over configuration and an MVC-style architecture. Gatra Framework is
a Go-first modular monolith with colocation of Go backend and React frontend.

This comparison is not a claim of complete feature parity; for CakePHP details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | CakePHP |
|---|---|---|
| Language | Go. | PHP. |
| Application shape | Modular monolith: one Go process/binary, modules composed through import/register. | Web application built from plugins and components, usually deployed with PHP-FPM or a web server. |
| Architecture style | Feature-oriented colocation: Go backend + React UI in one module. | MVC-style architecture with controllers, models, views, and components. |
| HTTP foundation | Standard Go handlers (`net/http`) through an internal mux/framework. | HTTP dispatcher and routing; requests handled by controllers. |
| Frontend | React + TypeScript bundled with Bun + esbuild; private pages run as SPAs over JSON APIs. | PHP templates by default; can integrate modern JS frameworks and build tools. |
| Database | SQLite as the shared database (repository convention). | CakePHP ORM with support for many databases (MySQL, PostgreSQL, SQLite, and others). |
| Migrations | SQL migrations run by modules (`RunMigrations`). | Migrations via the Migrations plugin. |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, frontend builds per module. | `bin/cake` console, bake code generator. |
| Built-in features | Routing, auth/session, workspaces, tasks, docs, jobs/scheduler/mailer (optional), i18n id/en, shared UI components. | Routing, ORM, validation, authentication, authorization, caching, mail, and more. |
| Testing | `go test` + `vitest`/module-specific frontend tests; quality gate `make lint`/`make test`. | PHPUnit with CakePHP test helpers. |
| Deployment | Deployment script for an existing GCE VM through Cloudflare, systemd, one binary + SQLite files. | Deploy PHP application to a web server or container; needs PHP runtime and dependencies. |

## When to choose each

- **Choose Gatra Framework** if you want a lightweight, Go-first codebase with
  feature-oriented colocation, SQLite without a separate database server, and
  straightforward deployment to a VM.
- **Choose CakePHP** if you want a PHP framework with convention over
  configuration, built-in code generation, and a mature ecosystem for web
  applications.

## Accuracy note

The CakePHP facts on this page are summarized from the official CakePHP
documentation. Features, versions, and tooling may change; always refer to the
official documentation for the latest information.
