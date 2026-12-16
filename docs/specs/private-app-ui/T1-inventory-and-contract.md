# T1 — Private UI inventory and contribution contract

Implements only approved task T1 from [the approved spec](./spec.md). This is
an inventory and an implementation contract for T2–T6; it does not change
routes, module code, API contracts, or the current UI.

## 1. Inventory conventions

- `{username}` is the account email path segment (normally `@name@example.test`).
  These pages are mounted by `RegisterUserMount` with prefix `/{username}`.
- Page routes below are effectively login-required even where the Go route is
  declared `AccessPublic`: the page handler checks the session and redirects
  guests to `/login`. API routes remain `AccessPrivate`.
- Query state is listed only where the current frontend reads or writes it.
  Hash is browser-only and is not sent to the server.
- API paths are module-relative route patterns; user-mounted APIs have the
  `/{username}` prefix, e.g. `/{username}/api/tasks`.

## 2. Login-required page inventory

| Page / owner | Existing URL(s) and Go registration | URL state preserved by the page | Session/access guard | Frontend, bundle and menu |
|---|---|---|---|---|
| App dashboard — `internal/modules/app` | `GET /app` and `GET /{username}/app`; `app/routes.go` | Bootstrap records `RequestURI` (path + query); no dashboard-specific query/hash state identified. | `app/handler.go:App` validates via `ResolveCurrentUser`; guest cookie is expired and guest redirects to `/login`. Route is `AccessPublic` to preserve this handler behavior. | `view/entry.tsx`; root `scripts/build-modules.mjs` entry name `entry` (also individual package discovery does not apply because app has no module build package). Server bootstrap includes menu and brand. |
| Tasks — `internal/modules/tasks` | `GET /{username}/tasks`; `tasks/routes.go` | `view` (`board`, `backlog`, `list`, `archive`), `workspace`, `q`, `sprint`; `#detail` is used in route tests and hashes are preserved in canonical task URLs. | `tasksPage` validates session and redirects guests to `/login`; APIs are `AccessPrivate`. | `view/components/entry.tsx`; `package.json` builds `static/js/tasks.js`. Go menu key `tasks`, default `/tasks?view=board`, children for backlog/board/list/archive. |
| Workspaces — `internal/modules/workspaces` | `GET /{username}/workspaces`; `workspaces/routes.go` | `workspace`; `view=manage` when a workspace is selected; invitation flow uses `invitation` + `token`. The client retains the current path/search and carries hash when canonicalizing the user namespace. | `workspacesPage` validates the session and redirects guests to `/login`; APIs are `AccessPrivate`. | `view/components/entry.tsx`; `static/js/workspaces.js`. Menu key `workspaces`, `/workspaces`. |
| Sprints — `internal/modules/sprints` | `GET /{username}/sprints`; `sprints/routes.go` | `workspace`; the client carries search through its legacy-to-user-namespace URL normalization. No semantic hash state identified. | `sprintsPage` checks the session and redirects guests to `/login`; APIs are `AccessPrivate`. | `view/components/entry.tsx`; `static/js/sprints.js`. Menu key `sprints`, `/sprints`. |
| Plan — `internal/modules/plan` | `GET /{username}/plan`; `plan/routes.go` | `workspace`; the client carries search through URL normalization. No semantic hash state identified. | `planPage` checks the session and redirects guests to `/login`. Data is fetched from the private Tasks/Sprints/Workspaces APIs. | `view/components/entry.tsx`; `static/js/plan.js`. Menu key `plan`, `/plan`, after `sprints`. |
| Insights — `internal/modules/insights` | `GET /{username}/insights`; `insights/routes.go` | `workspace`, `preset`; custom date range uses `start` and `end`. | `page` checks the session and redirects guests to `/login`; report API is `AccessPrivate`. | `view/components/entry.tsx`; `static/js/insights.js`. Menu key `insights`, `/insights`, after `plan`. |
| Usage — `internal/private/usage` | `GET /{username}/usage`; `usage/routes.go` | No module-specific query/hash state identified; bootstrap records the request path. | `usagePage` verifies a session, verifies `{username}` resolves to that same user, and validates owner usage eligibility. Guest redirects to `/login`; unauthorized owner access is denied. API handler repeats the user/owner checks. | `view/components/entry.tsx`; private package builds `static/js/usage.js`. Menu key `usage`, `/usage`, visibility endpoint `/api/usage`, at end. |
| Admin billing — `internal/private/admin` | `GET /admin/billing`; `admin/routes.go` (root mount, not user namespace) | No module-specific query/hash state identified; bootstrap records the request path. | `billingPage` redirects guests to `/login`, then requires the `PLATFORM_ADMIN_EMAILS` allowlist; non-admins receive 403. API handlers repeat the admin check. | `view/entry.tsx`; private package builds `static/js/admin.js`. Menu key `admin`, `/admin/billing`, visibility endpoint `/api/admin/visibility`, after `usage` and at end. |

`tasks`, `workspaces`, `sprints`, `plan`, and `insights` are all installed under
the user mount. Their API handler paths and any shared domain API usage are
summarized in §3. The UI currently imports `SiteShell` from App in several
modules and renders its own entry; consolidation must replace that wrapper with
content-only contributions, not move the page or API client into App.

## 3. API client inventory (ownership and unchanged contracts)

All listed module clients use cookie credentials (`credentials: "include"`).
Keep these clients and all Go API handlers in their owning modules; do not
rewrite endpoint URLs, methods, payloads, errors, or authorization as part of
the frontend registry work.

| Module client | Owned API surface used by the page |
|---|---|
| `internal/modules/tasks/view/api.ts` | `GET/POST /api/tasks`; `GET /api/tasks/archived`; `GET/PATCH /api/tasks/settings`; `POST/GET /api/tasks/attachments/{workspace_id}/{attachment_id}/{filename}`; `GET/POST /api/tasks/groups`; `PATCH/DELETE /api/tasks/groups/{id}`; `GET/POST /api/tasks/{task_id}/comments`; `PATCH/DELETE /api/tasks/{task_id}/comments/{comment_id}`; `POST /api/tasks/{id}/archive` and `/restore`; `PATCH/DELETE /api/tasks/{id}`. Workspace-scoped operations use existing `workspace_id` query/body values. |
| `internal/modules/workspaces/view/api.ts` | `GET/POST /api/workspaces`; `GET/PATCH/DELETE /api/workspaces/{id}`; member list/remove/leave; `POST /api/workspaces/{id}/transfer-ownership` with payload `{ user_id }`; invitation list/create/resend/revoke; `GET /api/workspace-invitations/{id}?token=…`; and `POST /api/workspace-invitations/{id}/accept`. |
| `internal/modules/sprints/view/api.ts` | Owns `/api/sprints` overview/create/update/delete and `/api/sprints/tasks/{task_id}` assignment. It also calls Workspaces member/list APIs and Tasks group/task APIs; those calls do not transfer their ownership. |
| `internal/modules/plan/view/api.ts` | Reads Workspaces and Sprints APIs and updates Tasks schedule, Sprints schedule, and task-to-sprint assignment using their existing clients' route contracts. |
| `internal/modules/insights/view/api.ts` | Reads `/api/insights?workspace_id=…&preset=…` (and `start`/`end` for custom range), plus Workspaces and Tasks group lists. |
| `internal/private/usage/view/api.ts` | `GET /{username}/api/usage`. |
| `internal/private/admin/view/api.ts` | Root APIs `GET/PUT /api/admin/billing/initial-grant`, `GET /api/admin/billing/accounts/{account_id}`, `POST /api/admin/billing/accounts/{account_id}/grants`; the user-mounted visibility probe is `GET /{username}/api/admin/visibility`. |

The concrete Go definitions are in each corresponding `routes.go`; Tasks,
Workspaces, Sprints and Insights routes are private APIs inside the `/{username}`
mount. Admin billing mutations and reads are root-mounted and independently
admin-guarded. Usage is user-mounted and owner-guarded.

## 4. Menu and visibility sources

Menu metadata remains owned by Go module registration and is passed in the
bootstrap (`framework.Menu()`); the frontend contribution registry must not
become a second source of labels, visibility, or authorization.

| Menu key | Registration | Href / hierarchy | Visibility |
|---|---|---|---|
| `tasks` | `internal/modules/tasks/module.go` | `/tasks?view=board`; child links for backlog, board, list and archive. | Existing server menu metadata. |
| `workspaces` | `internal/modules/workspaces/module.go` | `/workspaces` | Existing server menu metadata. |
| `sprints` | `internal/modules/sprints/module.go` | `/sprints` | Existing server menu metadata. |
| `plan` | `internal/modules/plan/module.go` | `/plan`, after `sprints` | Existing server menu metadata. |
| `insights` | `internal/modules/insights/module.go` | `/insights`, after `plan` | Existing server menu metadata. |
| `usage` | `internal/private/usage/module.go` | `/usage`, at end | `VisibilityEndpoint: /api/usage`; server owner check is authoritative. |
| `admin` | `internal/private/admin/module.go` | `/admin/billing`, after `usage`, at end | `VisibilityEndpoint: /api/admin/visibility`; server admin allowlist is authoritative. |

Auth and Docs also register public-facing menu entries; they are not private
page contributions. Dashboard menu assembly is in the existing App UI. Do not
edit its current worktree changes as part of T1.

## 5. Public/private boundary and current build behavior

### Public pages excluded from the private registry

- Auth/login: `GET /auth`, `GET /login` (`internal/modules/auth/routes.go`).
  `next` is a login query parameter. OTP request/verify APIs are public;
  logout and `/api/auth/me` are private APIs, not private page contributions.
- Docs: `/docs`, `/docs/{lang}/{slug}`, and legacy `/docs/{slug}` are public
  pages (`internal/modules/docs/routes.go`).
- `/` (landing) and `/pricing` are public SSR pages in
  `internal/private/index/routes.go`; they are not private App pages and must
  remain outside the private registry. `/robots.txt` and `/sitemap.xml` are
  public SEO artifacts, not UI contributions.

### Existing frontend build inputs

- `scripts/modules.mjs` discovers each `internal/modules/<name>` directory with
  `package.json` and a `scripts.build` command. It then discovers
  `internal/private/<name>` the same way, but treats the private root as
  optional (`ENOENT` is skipped). A duplicate module name is an error.
- `scripts/build-modules.mjs` always bundles
  `internal/modules/app/view/entry.tsx`, then each discovered module's
  `view/components/entry.tsx` (fallback: `view/entry.tsx`) as a separate entry.
  It emits `static/js/<entry>.js` and shared chunks under `static/js/chunks/`.
  Current private entries are therefore included only when their source
  submodule is present.
- Individual module package scripts still emit standalone module bundles
  (`tasks.js`, `workspaces.js`, `sprints.js`, `plan.js`, `insights.js`,
  `auth.js`, `docs.js`, `admin.js`, `usage.js`). Existing page templates/tests
  refer to those names. This is the current state, not the desired final
  single-App runtime; later tasks must converge page bootstraps on App without
  making the optional private source a public-build dependency.
- `internal/private/billing` owns private billing services, not a page or
  frontend entry. It must not be imported into public frontend code.

## 6. One-way frontend contribution contract for T2–T6

The registry is an App-owned composition boundary. The following file contract
is the target; this task creates only this inventory artifact, not these
implementation files.

1. **Neutral interface:** define runtime-free shared types at
   `internal/components/private-app/contract.ts`. This package may describe
   route metadata, `PrivatePageProps` (`username`, current `pathname` /
   `search` / `hash`, and an App-provided `navigate(href)` callback), and a
   lazy page loader. It must not import App, a domain module, Go code, or a
   domain API client.
2. **Module-owned contribution:** each eligible owner adds
   `internal/modules/<name>/view/private-app.tsx` or
   `internal/private/<name>/view/private-app.tsx`. It exports page content and
   route metadata through the neutral contract. It may import its own view,
   API client, and neutral shared components only. It must not import App's
   router, shell, generated registry, or another module's page/API client.
3. **App-owned generated registry:** App consumes
   `internal/modules/app/view/private-registry.generated.ts`, generated by
   `scripts/build-modules.mjs` from available module contributions. The
   generated registry may import contributions; modules never import the
   registry. Route records include the existing page path and mount kind
   (`user` or `root`) so `/@user/tasks` and `/admin/billing` remain distinct.
   The route record may refer to a menu key for active-navigation matching,
   but Go `RegisterMenu`/visibility endpoints remain authoritative.
4. **Route and shell ownership:** `internal/modules/app/view` owns the sole
   private shell, route matching, history updates and `popstate` handling.
   Every registered path resolves to its owner component; direct load, refresh,
   Back and Forward retain the existing pathname, query and hash. The owner
   component continues to interpret its own query/hash state. Contributions
   render page content only—no second `SiteShell`, sidebar, header, or
   independent private SPA.
5. **API ownership:** feature UI continues to call its existing module API
   client. Keep all API route definitions and session/owner/admin guards in
   Go modules; the frontend route registry is not an authorization boundary.
6. **Build availability:** public modules remain required inputs. A missing
   `internal/private` directory or missing private contribution omits only
   those private registry entries/chunks; the generated public build must not
   contain a static import of an absent private path. When present, private
   contributions are lazy-loadable chunks in the same App runtime. Preserve
   standalone public auth/login and public Docs entry behavior.

Expected initial route records:

| Owner | Mount | Route |
|---|---|---|
| app | root + user | `/app` |
| tasks | user | `/tasks` |
| workspaces | user | `/workspaces` |
| sprints | user | `/sprints` |
| plan | user | `/plan` |
| insights | user | `/insights` |
| usage | user | `/usage` |
| admin | root | `/admin/billing` |

Each route's module-owned component must keep the query/hash semantics listed
in §2. No endpoint, menu authorization, business logic, or module ownership
change is implied by these route records.

## 7. Source map

- Server route and session behavior: `internal/modules/{app,tasks,workspaces,sprints,plan,insights}/routes.go`,
  corresponding `handler.go`, and `internal/private/{admin,usage}/{routes,handler}.go`.
- Frontend URL parsing and page entry: each owner's `view/App.tsx`,
  `view/components/entry.tsx` or `view/entry.tsx`, and `view/api.ts`.
- Menu source: each listed `module.go`.
- Build discovery: `scripts/modules.mjs`, `scripts/build-modules.mjs`, root
  `package.json`, and per-module `package.json`.
- Shared shell currently used by module pages:
  `internal/modules/app/view/shell.tsx`.

## 8. Scope and validation note

Only this T1 inventory/contract artifact is in scope. No T2–T6 implementation,
API URL change, module-owned code change, or behavior change is authorized by
this task. Documentation-only deliverable: validate source references and
worktree boundaries; no build/test suite is required.
