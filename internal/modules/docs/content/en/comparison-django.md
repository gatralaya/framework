---
title: Comparison with Django
description: A brief comparison of Gatra Framework with Django, including hosting, tooling, and feature scope.
section: Comparison
order: 15
---

## Scope

This page compares Gatra Framework in this repository with
[Django](https://www.djangoproject.com) based on publicly available information
as of December 2026. Django is a Python web framework that follows an
MVC-style architecture (often called MVT in Django terms) and ships with many
built-in features. Gatra Framework is a Go-first modular monolith with
colocation of Go backend and React frontend.

This comparison is not a claim of complete feature parity; for Django details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Django |
|---|---|---|
| Language | Go. | Python. |
| Application shape | Modular monolith: one Go process/binary, modules composed through import/register. | Web application built from apps and projects, usually deployed with WSGI/ASGI servers. |
| Architecture style | Feature-oriented colocation: Go backend + React UI in one module. | MVC-style (MVT) architecture with models, views, and templates. |
| HTTP foundation | Standard Go handlers (`net/http`) through an internal mux/framework. | Request/response handling through middleware and URL routing. |
| Frontend | React + TypeScript bundled with Bun + esbuild; private pages run as SPAs over JSON APIs. | Django templates by default; can integrate modern JS frameworks and build tools. |
| Database | SQLite as the shared database (repository convention). | Django ORM with support for many databases (PostgreSQL, MySQL, SQLite, and others). |
| Migrations | SQL migrations run by modules (`RunMigrations`). | Automatic migrations via `makemigrations` and `migrate`. |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, frontend builds per module. | `django-admin` and `manage.py` commands. |
| Built-in features | Routing, auth/session, workspaces, tasks, docs, jobs/scheduler/mailer (optional), i18n id/en, shared UI components. | Admin, auth, ORM, forms, validation, sessions, caching, i18n, and more. |
| Testing | `go test` + `vitest`/module-specific frontend tests; quality gate `make lint`/`make test`. | `unittest`/`pytest` with Django test helpers. |
| Deployment | Deployment script for an existing GCE VM through Cloudflare, systemd, one binary + SQLite files. | Deploy Python application to a web server or container; needs Python runtime and dependencies. |

## When to choose each

- **Choose Gatra Framework** if you want a lightweight, Go-first codebase with
  feature-oriented colocation, SQLite without a separate database server, and
  straightforward deployment to a VM.
- **Choose Django** if you want a mature Python framework with many built-in
  features (admin, ORM, auth) and a large ecosystem for web applications and
  APIs.

## Accuracy note

The Django facts on this page are summarized from the official Django
documentation. Features, versions, and tooling may change; always refer to the
official documentation for the latest information.
