# Gatra

Fullstack framework Go + React/TS dengan pola **colocation**: semua kode frontend
hidup di dalam `modules/<name>/`, tidak ada folder `web/` terpisah.

## Struktur

```
core/           # app, config, database (SQLite), router, middleware, SSR shell, static assets
modules/        # tiap modul: model, repository, service, handler, routes.go, page/*.html (wrapper SEO + mount point), components/*.tsx (UI React + entry), module.go + api.ts
main.go         # entrypoint, daftarkan modul via auth.Register(a), tasks.Register(a)
```

## Menjalankan

```bash
cp .env.example .env
bun install
make dev        # build assets + go run .
```

Lalu buka http://localhost:3000/app

## Modul baru

1. Buat folder `modules/<name>/` dengan `model.go`, `repository.go`, `service.go`, `handler.go`, `module.go`.
2. Tambahkan `api.ts` + `components/App.tsx` (UI) + `components/entry.tsx` (mount).
3. Daftarkan di `main.go`: `<name>.Register(a)`.

## Quality gate

```bash
make lint       # gofmt, go vet, golangci-lint, tsc, eslint
make test       # go test + vitest
```
