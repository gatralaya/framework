---
title: Comparison with Symfony
description: A brief comparison of Gatra Framework with Symfony, including hosting, tooling, and feature scope.
section: Comparison
order: 13
---

## Scope

This page compares Gatra Framework in this repository with
[Symfony](https://symfony.com) based on publicly available information as of
December 2026. Symfony is a PHP framework for web applications and APIs, built
around reusable components and an MVC-style architecture. Gatra Framework is a
Go-first modular monolith with colocation of Go backend and React frontend.

This comparison is not a claim of complete feature parity; for Symfony details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Symfony |
|---|---|---|
| Language | Go. | PHP. |
| Application shape | Modular monolith: one Go process/binary, modules composed through import/register. | Web application/API built from bundles and components, usually deployed with PHP-FPM or a web server. |
| Architecture style | Feature-oriented colocation: Go backend + React UI in one module. | MVC-style architecture with controllers, services, templates, and entities. |
| HTTP foundation | Standard Go handlers (`net/http`) through an internal mux/framework. | HTTP kernel and routing component; requests handled by controllers. |
| Frontend | React + TypeScript bundled with Bun + esbuild; private pages run as SPAs over JSON APIs. | Twig templates by default; frontend assets via Webpack Encore or AssetMapper; can integrate modern JS frameworks. |
| Database | SQLite as the shared database (repository convention). | Doctrine ORM with support for many databases (MySQL, PostgreSQL, SQLite, and others). |
| Migrations | SQL migrations run by modules (`RunMigrations`). | Doctrine Migrations bundle. |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, frontend builds per module. | Symfony Console (`bin/console`), Flex recipes, Maker bundle. |
| Built-in features | Routing, auth/session, workspaces, tasks, docs, jobs/scheduler/mailer (optional), i18n id/en, shared UI components. | Routing, security, forms, validation, mailer, messenger, cache, console, and more. |
| Testing | `go test` + `vitest`/module-specific frontend tests; quality gate `make lint`/`make test`. | PHPUnit with Symfony test helpers. |
| Deployment | Deployment script for an existing GCE VM through Cloudflare, systemd, one binary + SQLite files. | Deploy PHP application to a web server or container; needs PHP runtime and dependencies. |

## When to choose each

- **Choose Gatra Framework** if you want a lightweight, Go-first codebase with
  feature-oriented colocation, SQLite without a separate database server, and
  straightforward deployment to a VM.
- **Choose Symfony** if you want a mature PHP framework with a large ecosystem,
  reusable components, and strong tooling for complex web applications and APIs.

## Accuracy note

The Symfony facts on this page are summarized from the official Symfony
documentation. Features, versions, and tooling may change; always refer to the
official documentation for the latest information.
