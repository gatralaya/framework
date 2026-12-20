---
title: Gatra Framework architecture review
description: A comprehensive review of Gatra Framework's colocation, modular monolith, module lifecycle, optional background work, frontend, documentation, developer experience, and deployment.
section: Guides
order: 9
---

This review summarizes Gatra Framework as a full-stack framework that combines Go for the
server with React and TypeScript for the interface. Gatra Framework chooses
**colocation**: code that makes up a feature lives together in
`internal/modules/<name>/`, rather than being scattered across global directories
by technical type.

On that foundation, Gatra Framework now has an explicit module lifecycle and three
optional background-work modules: a job queue, interval scheduler, and mailer.
Together they expand application capabilities without changing the deployment
shape: it remains one process and one binary.

This structural choice gives Gatra Framework a clear identity: a single application that
is simple to run, while feature code is organized into modules with distinct
responsibilities. The following describes the architecture, strengths, and
considerations that arise as the application grows.

## Colocation: one feature, one home

In a traditional layer-based structure, all handlers, models, templates, and UI
components are usually grouped in separate places. That pattern can work well,
but changing one feature requires developers to jump among several directories.
Gatra Framework reverses that perspective: the feature becomes the primary unit, and its
technical layers live inside the feature's home.

```text
internal/modules/
├── index/        # core web page and assets
├── auth/
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   └── view/
│       ├── App.tsx
│       ├── components/
│       └── pages/
├── tasks/
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   └── view/
├── docs/
│   ├── content/
│   │   ├── id/
│   │   └── en/
│   ├── handler.go
│   └── view/
├── jobs/         # optional: queue and worker
├── scheduler/    # optional: interval scheduler
└── mailer/       # optional: email delivery
```

Not every module needs every layer. A module that does not store data, for
example, does not need to create a repository. Runtime modules such as `jobs`,
`scheduler`, and `mailer` also do not have React views. The main principle is
to keep feature-specific code close by, while cross-feature capabilities stay
together in places such as `internal/framework/` or `internal/components/`.

| Aspect | Layer-based structure | Gatra Framework colocation |
|---|---|---|
| Primary grouping | Technical type, such as `handlers/` or `models/` | Feature, such as `auth/` or `tasks/` |
| Changing one feature | May involve several global directories | Usually starts in one module directory |
| Shared components | May mix with feature code | Separated in `internal/components/` |
| Risk as the application grows | Global layers can accumulate many features | Modules can become too large if not maintained |

Colocation reduces the context that must be remembered while working on a
feature, but it does not automatically guarantee that the architecture stays
clean. Large modules still need internal organization with clear boundaries.

## Is Gatra Framework a modular monolith?

Yes. Gatra Framework has the primary **monolith** characteristics in how the application
is built and run: modules are compiled together into one Go application,
execute in one process, and are released as one unit. Modules use a shared
runtime and connection to the application's SQLite database. Their separation
is logical within the codebase, not a process or service separation.

```mermaid
flowchart TB
    Main["cmd/gatra/main.go"] --> Facade["internal/framework<br/>app facade"]
    Facade --> Builtins["internal/framework/builtins<br/>blank imports"]
    Builtins --> Registry["Module registry<br/>init()"]
    Registry --> Runtime["One Go process<br/>router and modules"]
    Runtime --> Modules["auth · tasks · docs · index"]
    Runtime --> Optional["jobs · scheduler · mailer<br/>optional"]
    Modules --> Database[("Shared SQLite")]
    Optional --> Database
```

Module registration runs while packages are initialized. Regular feature
modules use `framework.RegisterModule` or `RegisterModuleNamed`, while modules
that need lifecycle handling use `RegisterModuleInstance` and implement
`Start`, `Stop`, and `Health` when relevant. Built-in modules are blank-imported
by `internal/framework/builtins/modules.go`; the `internal/framework` facade
loads that registry, and modules depend on `internal/framework/core` to avoid an
import cycle. This pattern keeps application composition simple, but it is not
a plugin system that allows modules to be installed and removed independently
after the application is built.

| Characteristic | Traditional monolith | Gatra Framework modular monolith | Microservices |
|---|---|---|---|
| Deployment unit | One application | One application | Many services |
| Process unit | Usually one process | One Go process | Separate process per service |
| Code boundaries | Often grouped by layer | Grouped by feature/module | Grouped by service |
| Internal communication | Function calls | Function calls within the application | Usually over the network |
| Database | Often shared | Shared application SQLite runtime | Per-service ownership is more common |
| Operations | Simple at first | Still relatively simple | More components to operate |
| Independent scalability | No | No | Possible if designed and operated accordingly |

Gatra Framework's modularity provides a more organized foundation than a monolith with
no clear boundaries. However, those boundaries are maintained primarily by
team structure and conventions; they are not as strong as isolation between
separate processes or services. If a module later needs to become an
independent service, the module boundary helps planning, but extraction still
requires work on API contracts, data ownership, authentication, deployment,
and observability. Moving to microservices does not automatically become easy
just because folders are already separate.

## Module lifecycle and background work

Registration attaches a module. New runtime resources are created during the
start phase, and only for modules that implement `Start` and satisfy their
prerequisites. Module state is recorded as `registered`, `disabled`, `started`,
`stopped`, or `failed`.

The startup sequence is:

1. Each module's `init()` registers without creating workers.
2. `MountModules` calls `Register` for migrations and routes.
3. After locales and core pages are mounted, `StartEnabledModules` runs module
   `Start`.
4. The server begins serving requests.

A `Start` failure stops startup so the application does not run with partially
ready resources. During shutdown, HTTP is drained first, then modules are
stopped in reverse order with a timeout, and the database closes after the
server and modules stop. Every state transition is logged as one
`module=<name> state=<state>` line; when a module is disabled by configuration
or prerequisites, the log adds `reason=`.

Status can be checked through `GET /internal/health/modules`. This endpoint is
private and reports state, `last_error`, and `health_error` if the module has
a health check. Status is in-process; it helps with basic operations but is
not a replacement for centralized metrics or tracing.

Three optional modules use this lifecycle to delay resources until they are
actually needed:

| Module | Responsibility | Active only if | When disabled |
|---|---|---|---|
| `jobs` | Persistent SQLite job queue and in-process worker | `JOBS_ENABLED=true` and at least one handler is registered | No worker or polling; logs use `jobs_disabled` or `no_handlers` |
| `scheduler` | Enqueues jobs at intervals | `SCHEDULER_ENABLED=true`, `JOBS_ENABLED=true`, `jobs` is `started`, and at least one schedule exists | No ticker or schedule queries; logs use `scheduler_disabled`, `jobs_disabled`, `jobs_not_started`, or `no_schedules` |
| `mailer` | Sends email through `noop`, `log`, or SMTP providers | `MAILER_ENABLED=true` | `noop` provider with no connections; logs use `mailer_disabled`. SMTP also requires `jobs` |

```mermaid
flowchart TD
    App["Handler or service"] -->|Enqueue| Jobs[("Jobs queue<br/>SQLite")]
    Scheduler["Interval scheduler"] -->|Enqueue| Jobs
    Jobs --> Worker["Job worker"]
    Worker --> Handler["Job handler"]
    Handler --> Mailer["Mailer<br/>log, noop, or SMTP"]
```

This approach keeps defaults lightweight: without configuration, no additional
goroutines, polling, or network connections are created. However, the queue
runs in the same process and SQLite database, so it is not a replacement for
a distributed queue. The scheduler supports intervals only, not cron
expressions, and mailer sends to one recipient per message. With the SMTP
provider, `mailer.Send` enqueues a `mail.send` job in the same queue so an
HTTP request is not held up by an SMTP connection. Behavior and configuration
details are in [Job](job), [Scheduler](scheduler), [Mailer](mailer), and
[Module usage example](module-usage).

## Request flow and component responsibilities

For APIs that access data, separating handlers, services, and repositories makes
the responsibility flow easier to read. A handler deals with HTTP, a service
holds business rules, and a repository handles database access. This is an
available pattern for modules that need it, not a requirement that every module
must have all layers.

```mermaid
flowchart TD
    Browser["Browser"] --> Router["Go router"]
    Router --> Handler["Handler"]
    Handler --> Service["Service"]
    Service --> Repository["Repository"]
    Repository --> SQLite[("SQLite")]
```

| Component | General responsibility |
|---|---|
| Model/request | Domain data shape and payloads received or sent |
| Repository | Data queries and storage |
| Service | Validation and business rules |
| Handler | Translates HTTP requests into application calls and responses |
| Route | Maps method/path to handler and access rules |
| View | Feature-owned page templates and React interface |

Because these layers remain in one process, communication among components is
still function calls rather than network requests. Separation helps maintenance
and testing, but it is not a mechanism for data or security isolation across
modules. API responses return through the same layers to the browser. Work that
does not need to finish within a request can move to the job queue, but the
synchronous path remains the default for ordinary operations.

## SSR, React, and page experience

Pages that use React have a `.gohtml` template that sends the initial document,
metadata, initial data, and page skeleton. After the frontend bundle runs,
React performs hydration and installs interactivity. This way, the browser
receives initial HTML before the interactive interface is ready.

```mermaid
flowchart TB
    Browser["Browser requests page"] --> Handler["Go handler"]
    Handler --> Template[".gohtml template<br/>metadata and initial data"]
    Template --> HTML["Initial HTML and page skeleton"]
    HTML --> Bundle["Browser loads React bundle"]
    Bundle --> Hydration["Hydration at mount point"]
```

This pattern combines the initial server-served document with React
interactivity. However, using server templates does not mean the entire React
page is rendered on the server or that all content is automatically available
to search engines. SEO quality still depends on the HTML actually delivered,
and the transition experience depends on alignment between the server skeleton
and the view after hydration.

| Advantage | Consideration |
|---|---|
| The initial document, metadata, and skeleton can be sent before React starts | The skeleton and hydrated UI must preserve element order and size |
| Interactivity can be built with React components | Content that appears only after JavaScript runs is not automatically SSR |
| Initial page data can be prepared by the handler | Initial-data shape changes must remain consistent with the frontend |

## Frontend and build system

The frontend is written with React and TypeScript. TypeScript helps catch some
errors at compile time, while shared components such as Button, Card, Avatar,
and icons maintain interface consistency. Because TypeScript does not
automatically validate every value received at runtime, request and response
validation remains important at the API boundary.

Bun runs frontend scripts and esbuild bundles each module entrypoint. The root
build discovers modules with build scripts and runs them. Bundle separation
helps assets stay organized by feature, but does not itself implement lazy
loading; loading behavior still depends on how each page invokes the bundle.

| Part | Role |
|---|---|
| React | Builds the interface and interactions |
| TypeScript | Type checking during development/build |
| Bun | Runs scripts and installs frontend dependencies |
| esbuild | Creates JavaScript bundles per entrypoint |
| `internal/components/` | Provides UI primitives used across modules |
| `scripts/build-modules.mjs` | Finds and builds registered frontend modules |

## Documentation as a module

Documentation is not a separate site. The `docs` module has Markdown content at
`internal/modules/docs/content/id/` and `internal/modules/docs/content/en/`,
a page template, and its own React UI.
Frontmatter determines title, description, section, and order; content is embedded
into the binary at build time and rendered with GFM support and syntax
highlighting.

Mermaid diagrams are rendered on the client after hydration, so diagrams are
not part of the initial HTML. Navigation, the table of contents, and prev/next
links are built from the same catalog, and the canonical
`/api/docs/id/{slug}` endpoint provides Indonesian page data (use
`/api/docs/en/{slug}` for English). The legacy `/api/docs/{slug}` URL remains
supported for compatibility.

As a result, updating documentation requires rebuilding the binary rather than
editing content in production. Conversely, documentation always remains aligned
with the application version shipped and does not add an external service.

## Developer experience and quality

Gatra Framework provides several working habits that help the development cycle. When
development mode is active, live reload refreshes the browser after application
changes. UI text is managed in `locales/id.json` and `locales/en.json`, so Go
templates and React can use the same translation sources.

`make module name=<snake_case>` runs a generator that creates a complete
colocation module skeleton: handler, service, repository, routes, React page,
i18n keys, test examples, and registration in
`internal/framework/builtins/modules.go`. The generator speeds up the starting
point, but scaffold output still needs adjustment because it does not
automatically choose a domain schema or access rules.

Agent-assisted development guidance is also available in the repository:
`AGENTS.md`, the feature skill, conventions, and the `feature-builder`
definition. These bring procedures together for developers and coding agents.
Like the generator, they are development aids, not application binary
components or autopilot replacements for human decisions.

The quality gate combines backend and frontend checks. `make lint` runs format
and analysis checks for Go, TypeScript, and ESLint. `make test` runs Go and
Vitest tests. This provides one standard path for checking changes before
merge.

| Facility | Benefit | Note |
|---|---|---|
| Live reload | Speeds feedback during development | Active in development mode, not a production runtime feature |
| Indonesian and English locales | Reduces scattered, hardcoded UI text | Keys and translations must be maintained in pairs |
| Module generator | Prepares Go, React, i18n, and test modules in one command | Scaffold output must still be reviewed and adjusted |
| Agentic guide | Keeps feature procedures consistent across developers and agents | Does not enforce rules at compile time and does not replace review |
| TypeScript | Helps catch type errors before runtime | Does not replace network data validation |
| Go tests and Vitest | Checks backend and frontend logic | Tests must cover relevant important flows |
| `make lint` and `make test` | Provides repeatable quality-gate commands | Results depend on checks being actually run |

One practical consequence is that frontend contributors need Bun in addition
to the Go toolchain. Teams that have not used Bun may need an adaptation period,
although a consistent toolchain also makes builds easier to reproduce.

## Deployment and asset cache

The deployment flow currently targets an existing GCE VM with Cloudflare as a
proxy. The script builds a Linux/amd64 binary and assets, uploads the release
through SSH over IAP, and installs a separate `gatraframework` systemd service
without replacing other application services on the VM.

```mermaid
flowchart TB
    Source["Source code"] --> Build["Build binary and assets"]
    Build --> Package["Release package"]
    Package --> Upload["Upload over IAP"]
    Upload --> Install["Install and restart systemd"]
    Install --> Firewall["Cloudflare IPv6 rule"]
    Firewall --> Purge["Purge Cloudflare cache"]
```

The firewall rule allows the configured application port from the configured
Cloudflare IPv6 ranges. After installation, the script requests a Cloudflare
cache purge. Asset versions are derived from CSS and JavaScript contents and
added to URLs as cache-busting versions; this does not mean every file name
uses a hash.

The `scheduler` and `mailer` modules are disabled by default. `jobs` is enabled
by default to support the global feed queue.
Consequently, standard deployment does not add workers, polling, or network
connections. Enabling those modules changes the runtime profile within the same
process, not the deployment topology; for SMTP, `jobs` must also be active.
Module runtime configuration is stored in
`/etc/gatraframework/gatraframework.env` on the VM and is preserved by the
installer across redeployments; it is not included in the release package.

| Deployment part | Action | Scope limit |
|---|---|---|
| Release build | Produces a Linux/amd64 binary and web assets | Not a multi-architecture build |
| Upload | Uses SSH through IAP to the target VM | VM must already exist and be accessible |
| Service | Installs a separate systemd service | Does not create a VM or reset other services |
| Firewall | Opens the application port to Cloudflare IPv6 ranges | Ranges and network policy remain managed |
| Cache | Requests purge after installation | Requires a suitable Cloudflare token and zone |
| Optional runtime | Job worker, scheduler, and mailer run in the application process | Does not add services; still requires environment configuration |

Therefore, this deployment is a specific, documented operational flow, not a
deployment abstraction that fits every cloud or platform immediately.

## Strengths and trade-offs

| Strength | Trade-off or consideration |
|---|---|
| Feature backend and UI code is easy to find together | Large modules still need internal structure |
| One binary and process simplify initial deployment | Modules are released and scaled together with the application |
| Module registration simplifies application composition | Module boundaries depend on conventions, not process isolation |
| Lifecycle, health endpoint, and ordered shutdown clarify operations | Status is in-process; queues and schedulers still run in the process and share SQLite |
| Background work is available without additional services | Not a replacement for distributed queues; scheduler interval-only and mailer one recipient per message |
| SSR shells and React combine initial HTML with interactivity | SSR geometry and UI must align to prevent layout shift |
| Per-module bundles organize assets | Separate bundles do not automatically mean lazy loading |
| Documentation, generator, and agent guides live in the same repository | Documentation requires rebuild; scaffold results and agent suggestions require review |
| Toolchain and quality gates are documented | Frontend requires Bun and runtime checks remain necessary |
| Feature boundaries direct changes | Splitting modules into microservices still requires design and additional work |

Gatra Framework is best suited to teams that want to develop Go and React applications as
a cohesive whole but still want feature-oriented structure. For internal or
SaaS applications that do not need per-service deployment and scaling, this
approach can avoid network complexity between services. As scale or
organizational needs change, the decision to split services should be based on
real needs, not merely because modules already have separate directories.

## Conclusion

Gatra Framework is a **feature-oriented modular monolith**: one Go application with
modules that group backend and frontend code by feature. Colocation, module
composition, an explicit lifecycle, optional background work, SSR shells,
frontend toolchain, and quality gates create a focused experience without
requiring distributed-service infrastructure from the outset.

Its primary value is not that every module is isolated like a microservice,
but that one application retains responsibility boundaries that are easier to
understand. Those boundaries must be maintained through conventions,
documentation, and tests, especially as the codebase and contributor count grow.
