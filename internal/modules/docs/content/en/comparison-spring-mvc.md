---
title: Comparison with Spring MVC
description: A brief comparison of Gatra Framework with Spring MVC, including hosting, tooling, and feature scope.
section: Comparison
order: 16
---

## Scope

This page compares Gatra Framework in this repository with
[Spring MVC](https://spring.io/projects/spring-framework) based on publicly
available information as of December 2026. Spring MVC is a Java web framework
for building web applications and APIs with an MVC-style architecture. Gatra
Framework is a Go-first modular monolith with colocation of Go backend and
React frontend.

This comparison is not a claim of complete feature parity; for Spring details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Spring MVC |
|---|---|---|
| Language | Go. | Java (or Kotlin). |
| Application shape | Modular monolith: one Go process/binary, modules composed through import/register. | Web application deployed as a WAR/JAR, usually on a servlet container or embedded server. |
| Architecture style | Feature-oriented colocation: Go backend + React UI in one module. | MVC-style architecture with controllers, services, and views. |
| HTTP foundation | Standard Go handlers (`net/http`) through an internal mux/framework. | DispatcherServlet and handler mappings. |
| Frontend | React + TypeScript bundled with Bun + esbuild; private pages run as SPAs over JSON APIs. | JSP/Thymeleaf templates by default; can integrate modern JS frameworks. |
| Database | SQLite as the shared database (repository convention). | Spring Data JPA/Hibernate with support for many databases. |
| Migrations | SQL migrations run by modules (`RunMigrations`). | Flyway or Liquibase (common choices). |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, frontend builds per module. | Spring Boot CLI, Maven/Gradle, Spring Initializr. |
| Built-in features | Routing, auth/session, workspaces, tasks, docs, jobs/scheduler/mailer (optional), i18n id/en, shared UI components. | Security, data access, validation, caching, messaging, and more via Spring ecosystem. |
| Testing | `go test` + `vitest`/module-specific frontend tests; quality gate `make lint`/`make test`. | JUnit with Spring Test support. |
| Deployment | Deployment script for an existing GCE VM through Cloudflare, systemd, one binary + SQLite files. | Deploy JAR/WAR to a server or container; needs JVM and dependencies. |

## When to choose each

- **Choose Gatra Framework** if you want a lightweight, Go-first codebase with
  feature-oriented colocation, SQLite without a separate database server, and
  straightforward deployment to a VM.
- **Choose Spring MVC** if you want a mature Java ecosystem with strong
  tooling, dependency injection, and support for large enterprise applications.

## Accuracy note

The Spring facts on this page are summarized from the official Spring
documentation. Features, versions, and tooling may change; always refer to the
official documentation for the latest information.
