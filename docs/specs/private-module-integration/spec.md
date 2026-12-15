# Private Module Integration — Specification

**Status:** Approved
**Owner/approver:** Human approver  
**Updated:** 2026-12-15
**Approved:** 2026-12-15 by human approver
**Related evidence:** `.gitmodules`, `internal/modules/{admin,billing,index,usage}`, `internal/private`, `scripts/generate-module-imports.sh`, `scripts/test-module-imports.sh`, `scripts/modules.mjs`, `scripts/build-modules.mjs`, `package.json`, `internal/framework/builtins/modules.go`, `internal/framework/core/pages_mount.go`

## 1. Problem and context

The host currently stores `admin`, `billing`, `index`, and `usage` as four independent submodules under `internal/modules`. The host already adds one `internal/private` submodule at commit `a7669b14ee41f1d87c709ed8bb6631c4ed558d49`, but that repository is empty. The existing module source remains in the four old submodules.

The migration must move those module snapshots into the private repository and make the host discover, import, and build them from `internal/private/<name>` without changing current public-module behavior. It must also remain usable when private modules are absent.

## 2. Goals and success measures

- `internal/private` has exactly the top-level module directories `admin/`, `billing/`, `index/`, and `usage/`, containing snapshots of the existing module source.
- Host Go and frontend integration discovers the private modules only from `internal/private`, while public modules continue to be discovered from `internal/modules`.
- Private modules are optional; a host checkout without them still builds and tests successfully.
- Routes, menu entries, billing dependencies, and frontend behavior remain unchanged.
- The host produces the existing private frontend bundles and shared chunks.

## 3. Scope and non-goals

**In scope:** snapshot migration; `.gitmodules` and submodule-pointer cleanup; Go import generation and dependency ordering; frontend discovery, workspace resolution, and build output; focused tests and validation; rollback/operation guidance.

**Out of scope:** changing module behavior or APIs; preserving history from the four old repositories; adding new private modules; changing public module locations or public-module source; redesigning module registration or frontend architecture.

**Locked decisions:** the private repository layout is exactly `admin/`, `billing/`, `index/`, `usage/` at its root; migration is a snapshot migration without preserving old submodule history. Public modules remain under `internal/modules`; private modules are not copied or duplicated in public module paths after migration.

## 4. Actors and workflows

- **Maintainer:** creates the private snapshot, updates host submodule metadata/pointers, and validates both present/absent configurations.
- **Developer/CI:** checks out the host, optionally checks out private modules, generates Go imports, installs frontend workspaces, builds, and runs tests.
- **Runtime:** registers private modules through Go initialization and mounts their existing routes/pages/menu entries.

The migration workflow is: snapshot each old module into the corresponding private root; update the private submodule pointer; remove all four old submodule pointers and entries; update host discovery/build integration; validate with private modules present and absent.

## 5. Requirements

### FR-01 [Must] Snapshot private modules

The private repository must contain the complete tracked source snapshot for `admin`, `billing`, `index`, and `usage` at its root directories. The snapshot must not preserve or merge history from the old repositories. The private repository must not contain copies of those modules under `internal/modules`.

**Covers:** AC-01, AC-06.

### FR-02 [Must] Remove old host submodule integration

The host must remove the `admin`, `billing`, `index`, and `usage` submodule entries from `.gitmodules` and remove their four gitlinks from the host index. `.gitmodules` must retain only the `private` submodule entry at `internal/private`, and the host must point `internal/private` at the migrated private snapshot commit.

**Covers:** AC-02.

### FR-03 [Must] Discover private Go modules

`scripts/generate-module-imports.sh` must discover only `internal/private/<name>/module.go` candidates, generate blank imports using `github.com/gatralaya/framework/internal/private/<name>`, and keep the existing public-module import set unchanged. With no private modules, it must remove stale generated imports and succeed with the public module set only.

**Covers:** AC-03, AC-04.

### FR-04 [Must] Preserve dependency ordering

Generated private imports and registration order must be `index`, `billing`, `admin`, `usage`, ensuring `billing` initializes before `admin` and `usage`. `admin` and `usage` must import `github.com/gatralaya/framework/internal/private/billing`; any partial checkout containing either dependent without `billing/module.go` must fail generation with an actionable error. A private checkout containing only `index` or `billing` is valid.

**Covers:** AC-03, AC-04.

### FR-05 [Must] Preserve Go internal-package validity

All private module packages must remain within the host module's `internal` boundary and may import host `internal/framework/core` packages. No private package may use a public `internal/modules/{admin,billing,index,usage}` import path after migration.

**Covers:** AC-03, AC-04.

### FR-06 [Must] Discover public and private frontend modules

Frontend discovery must scan both `internal/modules` and `internal/private`, include a directory only when it has a `package.json` with a build script, and tolerate an absent `internal/private` directory. Discovery must reject duplicate module names across the two roots. Existing public frontend modules and their build behavior remain unchanged.

**Covers:** AC-05, AC-07.

### FR-07 [Must] Resolve private frontend workspaces

Root package workspaces must include both public and private module roots and must no longer exclude `internal/modules/admin` or `internal/modules/usage`. The lockfile must resolve private package names and paths correctly. An absent private root must not make workspace installation fail.

**Covers:** AC-05, AC-07.

### FR-08 [Must] Preserve frontend build output

The frontend build must continue to bundle the host entry and all discovered module entries, including `admin` and `usage` from `internal/private`, into `static/js/admin.js`, `static/js/usage.js`, and shared chunks under `static/js/chunks`. The build must remain successful when private modules are absent.

**Covers:** AC-05, AC-07.

### FR-09 [Must] Preserve module behavior

The migrated modules must retain existing routes, handlers, billing semantics, pages, SEO, menu entries, and frontend UI behavior. The private location must not alter observable behavior.

**Covers:** AC-08.

### FR-10 [Must] Keep migration testable

The existing module-import generator test and focused module/frontend tests must be updated or extended to cover private paths, optional absence, dependency ordering, workspace/build resolution, and stale generated-output cleanup. Existing public-module tests remain part of validation.

**Covers:** AC-03 through AC-08.

### NFR-01 [Must] Reproducible and deterministic integration

Repeated generation and frontend discovery/builds must be deterministic. Generated Go imports and lockfile resolution must be reproducible from the checked-out repository state.

**Covers:** AC-03, AC-05.

### NFR-02 [Must] No public duplication

After migration, the host's public module tree must contain no `admin`, `billing`, `index`, or `usage` module source or package manifests. Private module source may exist only under `internal/private/<name>`.

**Covers:** AC-01, AC-02, AC-06.

### NFR-03 [Must] Backward-compatible public checkout

Public module builds, tests, lint, and runtime behavior must not depend on a populated private submodule. Private absence must produce the existing public-only behavior, including the optional index fallback.

**Covers:** AC-04, AC-07, AC-08.

## 6. Data, interfaces, and constraints

- Go import paths change from `github.com/gatralaya/framework/internal/modules/<name>` to `github.com/gatralaya/framework/internal/private/<name>` for the four migrated modules.
- `admin` and `usage` retain their dependency on the `billing` service but use the private billing import path.
- `scripts/generate-module-imports.sh` remains the source of generated private imports; `internal/framework/builtins/private_modules_gen.go` remains generated and ignored.
- Frontend package names remain `@gatra/admin` and `@gatra/usage`; only their workspace source paths change.
- The private submodule is optional at host build time. The host must not require a private checkout to compile public modules.
- Public modules continue to use `internal/modules/*`; no new public-to-private import is introduced solely for module discovery.

## 7. Decisions, assumptions, risks, and open questions

**Approved decisions:** private layout and snapshot-only migration are fixed as stated above. No open decisions remain.

**Assumption:** the private repository's migrated commit can be created from the existing working-tree snapshots and then pinned by the host; no old repository history is copied.

**Risk:** stale generated imports or frontend artifacts could mask a missing private checkout. Mitigation: generation removes stale output, and validation uses clean checkouts or explicit removal of private modules.

**Risk:** private module initialization could run before billing. Mitigation: fixed import order and an explicit dependency check.

**Risk:** workspace glob behavior could exclude private manifests or retain old lockfile entries. Mitigation: frozen-lockfile verification and direct workspace resolution checks.

## 8. Acceptance criteria

### AC-01 (covers FR-01, NFR-02)

**Given** the migrated private submodule is checked out, **when** its root is inspected, **then** it contains only the top-level module directories `admin`, `billing`, `index`, and `usage` (excluding Git metadata), and each directory's tracked files and bytes match the corresponding pre-migration old-submodule snapshot.

### AC-02 (covers FR-02, NFR-02)

**Given** the host migration commit, **when** `.gitmodules` and the host git index are inspected, **then** `.gitmodules` contains only the `internal/private` submodule entry, no old four gitlinks are tracked, and `internal/private` points to the migrated private snapshot commit.

### AC-03 (covers FR-03, FR-04, FR-05, FR-10, NFR-01)

**Given** all four private modules are present, **when** the import generator runs twice, **then** it deterministically emits imports for `index`, `billing`, `admin`, and `usage` at `internal/private/...`, with billing before admin/usage. **Given** private modules are absent, **when** generation runs, **then** it succeeds, removes stale generated imports, and leaves the public-only build usable. **Given** admin or usage is present without billing, **when** generation runs, **then** it fails with the existing actionable billing dependency message.

### AC-04 (covers FR-03, FR-04, FR-05, NFR-03)

**Given** private modules are present, **when** `go build ./...` and `go test -race ./... -count=1` run, **then** they pass and the private modules compile through their `internal/private` paths. **Given** private modules are absent, **when** the same Go build and test commands run, **then** they pass with the public modules and optional index fallback.

### AC-05 (covers FR-06, FR-07, FR-08, NFR-01)

**Given** private modules are present, **when** `bun install --frozen-lockfile --dry-run`, `bun install --frozen-lockfile`, and `bun run build:web` run, **then** workspace resolution succeeds and the build emits `static/js/admin.js`, `static/js/usage.js`, and shared files under `static/js/chunks`.

### AC-06 (covers FR-01, NFR-02)

**Given** the migrated host, **when** paths under `internal/modules` are inspected for `admin`, `billing`, `index`, and `usage`, **then** those paths do not exist and no private module source is duplicated there.

### AC-07 (covers FR-06, FR-07, FR-08, NFR-03)

**Given** `internal/private` is absent, **when** frontend workspace installation, TypeScript checking, frontend tests, and `bun run build:web` run, **then** they pass without private module entries and without failing on missing private workspace paths.

### AC-08 (covers FR-09)

**Given** private modules are present, **when** their existing Go and frontend tests run together with host integration tests, **then** existing billing behavior, admin/usage routes and APIs, index landing/pricing/SEO routes, and admin/usage menu registration remain unchanged.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Create the private repository snapshot under `admin/`, `billing/`, `index/`, and `usage/` from the four existing submodule snapshots, without copying history or public paths. | — | AC-01, AC-06 |
| T2 | Update the host private submodule pointer and replace `.gitmodules`/gitlinks so only `internal/private` remains. | T1 | AC-02 |
| T3 | Update Go discovery/import generation for `internal/private`, fixed dependency ordering, optional absence, and stale-output cleanup; update admin/usage billing imports. | T1, T2 | AC-03, AC-04 |
| T4 | Update frontend discovery and root workspaces for public plus private module roots, preserving optional absence and lockfile resolution. | T1, T2 | AC-05, AC-07 |
| T5 | Update/add focused generator, workspace, build, module, route, menu, and behavior tests for the migrated paths and absence cases. | T3, T4 | AC-03 through AC-08 |
| T6 | Run clean present/absent validation, inspect repository layout and git metadata, and remove obsolete generated/artifact state. | T2–T5 | AC-01 through AC-08 |

## 10. Validation, rollout, and operations

**Required validation**

- Repository/layout: `git ls-files .gitmodules internal/private internal/modules/admin internal/modules/billing internal/modules/index internal/modules/usage`; inspect `git -C internal/private ls-tree -d --name-only HEAD`.
- Generator: `bash scripts/test-module-imports.sh`, with the test fixture updated for `internal/private`.
- Backend present: `bash scripts/generate-module-imports.sh && go build ./... && go test -race ./... -count=1`.
- Backend absent: remove or uncheck out `internal/private`, rerun generation, then `go build ./... && go test -race ./... -count=1`.
- Frontend present: `bun install --frozen-lockfile --dry-run`, `bun install --frozen-lockfile`, `bun run build:web`, `bun run tsc --noEmit`, `bun run vitest run`, and verify emitted bundles/chunks.
- Frontend absent: with `internal/private` unavailable, rerun workspace install/typecheck/tests/build and verify public-only success.
- Lint: `go vet ./...`, `golangci-lint run ./...`, and `bun run eslint 'internal/modules/**/*.{ts,tsx}'` plus private TypeScript paths as applicable.
- CI parity: run the repository's `go build`, `go vet`, race test, frontend build, typecheck, lint, and Vitest commands.

**Rollout**

1. Create and verify the private snapshot commit.
2. Update the host pointer and integration in one reviewable change.
3. Validate with private modules present.
4. Validate from a clean checkout with private modules absent.
5. Merge only after all acceptance criteria pass.

**Rollback**

Rollback to the pre-migration host commit restores the old four submodule pointers and `.gitmodules` entries. The private snapshot remains an independently usable repository but is not restored into public paths. Any generated import file or frontend artifacts created during validation must be discarded because they are generated/ignored.
