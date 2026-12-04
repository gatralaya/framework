# Gatra

Fullstack framework Go + React/TS dengan pola **colocation**: semua kode frontend
hidup di dalam `internal/modules/<name>/`, tidak ada folder `web/` terpisah.

## Struktur

```
internal/
  app/           # composition root: Run (bootstrap), registry modul (RegisterModule), rute inti
  config/        # muat konfigurasi dari environment
  database/      # koneksi SQLite
  router/        # pendaftaran rute HTTP
  middleware/    # sesi auth + respons JSON error
  modules/       # tiap modul: model, repository, service, handler, routes.go, page/*.gohtml (wrapper SEO + mount point), app/ (App.tsx + api.ts), components/*.tsx (UI React + entry), module.go
  static/        # aset ter-build (css + bundle js per modul)
  web/           # render SSR (Page, InitialData), PageShell, entry React
templates/       # layout.gohtml (SSR shell) + landing.gohtml (halaman /) — aset developer, di luar paket inti
locales/         # id.json + en.json: sumber tunggal semua wording (template Go & React), ganti bahasa via cookie gatra_lang
main.go         # (di cmd/gatra/) entrypoint; modul auto-daftar via init() + app.RegisterModule, cukup blank import
```

## Menjalankan

```bash
cp .env.example .env
bun install
go install github.com/air-verse/air@latest   # sekali saja, untuk auto-restart
make dev        # build assets + server: auto-restart (air) + auto-reload browser
```

Perubahan file apa pun (`.go`, `.gohtml`, `locales/*.json`, `.ts/.tsx`, `.css`)
memicu air membangun ulang aset + server lalu restart. Koneksi SSE putus dan
browser **reload sendiri** (aktif hanya saat `GATRA_DEV=1` yang disetel
`make dev`); produksi tidak terpengaruh.

Lalu buka http://localhost:3000/ (landing page) atau http://localhost:3000/app

## Modul baru

1. Buat folder `internal/modules/<name>/` dengan `model.go`, `repository.go`, `service.go`, `handler.go`, `module.go`.
2. Tambahkan `app/api.ts` + `app/App.tsx` (UI) + `components/entry.tsx` (mount), lalu `package.json` dengan script `build` (lihat modul lain) — bundle-nya otomatis ikut `bun run build` (discovery `scripts/modules.mjs`).
3. Daftarkan otomatis: tambah `func init() { app.RegisterModule(Register) }` di `module.go` lalu blank import paketnya di `main.go` (`_ "github.com/gatralaya/framework/internal/modules/<name>"`).

## Quality gate

```bash
make lint       # gofmt, go vet, golangci-lint, tsc, eslint
make test       # go test + vitest
```
