---
title: Modules
description: How modules are registered and wired.
section: Guides
order: 1
---

## Registration

Each module registers itself with `init()` and `framework.RegisterModule(Register)`. The main program imports modules with blank imports so registration happens automatically.

The import order in `cmd/gatra/main.go` determines route priority.

## Routes

Routes are declared in `routes.go` and return `[]framework.Route`. Use `AccessPublic` for public pages and `AccessPrivate` for endpoints that require a session.

Page routes typically render an SSR shell, while `/api/...` routes return JSON.

## Conventions

Keep module code colocated, keep user-facing text in locale files, and make sure SSR skeleton geometry matches the hydrated UI. Write tests and run the quality gate before finishing.
