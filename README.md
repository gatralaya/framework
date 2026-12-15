# Gatra Framework

[![CI](https://github.com/gatralaya/framework/actions/workflows/ci.yml/badge.svg)](https://github.com/gatralaya/framework/actions/workflows/ci.yml)

Gatra Framework is a full-stack framework for building modular web applications
with Go, React, and TypeScript. It uses a **modular monolith** architecture:
feature modules are colocated in the codebase and run together in one Go
process.

## Highlights

- Go backend with React and TypeScript frontends.
- Feature-oriented modules that keep routes, business logic, and UI together.
- SQLite storage, including separate tenant databases.
- Passwordless sign-in with email one-time codes.
- Built-in modules for workspaces, tasks, documentation, and background jobs.

Learn more in the [introduction](./internal/modules/docs/content/en/introduction.md)
or explore the [documentation](./internal/modules/docs/content/en/).

## Quick start

### Prerequisites

- Go 1.27.1 or later
- [Bun](https://bun.sh/) 1.4.5
- Make
- [Air](https://github.com/air-verse/air) for development reloads

### Run locally

```bash
git clone https://github.com/gatralaya/framework.git
cd framework
make setup
make dev
```

`make setup` validates the required tool versions, creates `.env` from
`.env.example` when missing, installs frontend dependencies, downloads Go
modules, installs the pinned Air binary, and generates module imports.
Existing `.env` files are not overwritten. `make dev` runs setup again before
starting the development server.

Open [http://localhost:3000](http://localhost:3000) or
[http://localhost:3000/app](http://localhost:3000/app).

See the [Quickstart guide](./internal/modules/docs/content/en/quickstart.md) for
details.

## Build

```bash
make setup # Prepare local dependencies and configuration
make test   # Run Go and frontend tests
make lint   # Run formatting, Go, TypeScript, and ESLint checks
make build  # Build frontend assets and the Go executable
```

For project architecture and module guidance, see
[Project structure](./internal/modules/docs/content/en/project-structure.md),
[Modules](./internal/modules/docs/content/en/modules.md), and
[Testing](./internal/modules/docs/content/en/testing.md).

## Contributing

Contributions are welcome. Please read the [Contributor License Agreement](./CLA.md);
a valid CLA is required before a contribution can be merged. Run `make test`
and `make lint` before submitting a pull request.

## License

Gatra Framework is dual-licensed under the
[GNU Affero General Public License v3](./LICENSE) or a separate
[commercial license](./COMMERCIAL-LICENSE.md). See the
[commercial-use guide](./internal/modules/docs/content/en/licensing-commercial-use.md)
for an overview. Contributions are subject to the
[Contributor License Agreement](./CLA.md).
