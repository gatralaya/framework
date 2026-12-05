# Gatra

Fullstack framework Go + React/TS dengan pola **colocation**: semua kode frontend
hidup di dalam `internal/modules/<name>/`, tidak ada folder `web/` terpisah.

## Struktur

```
internal/
  framework/     # inti framework Go: bootstrap + registry modul, config, database (SQLite), router, middleware, sesi auth, SSR + i18n, live reload dev
  modules/
    index/       # module khusus halaman web inti (/, /app): routes + handler + template SSR (view/pages), runtime React (view/) — editable, bukan modul CRUD biasa
    <nama>/      # modul fitur: model, repository, service, handler, routes.go, view/ (App.tsx, api.ts, pages/*.gohtml, components/*.tsx + entry), module.go
static/          # aset ter-build (css + bundle js per modul)
locales/         # id.json + en.json: sumber tunggal semua wording (template Go & React), ganti bahasa via cookie gatra_lang
cmd/gatra/       # entrypoint; import module index + modul fitur untuk registrasi (init)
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

## Deploy ke GCE melalui Cloudflare

Skrip berikut membangun binary Linux/amd64 dan aset web secara lokal, lalu
memasang `gatraframework.service` terpisah di port 3000 pada VM GCE. Firewall
baru hanya mengizinkan rentang IPv6 Cloudflare; skrip tidak menghentikan atau
mengganti service `gatralaya` maupun listener port 80. Perlu Go, Bun, gcloud
yang sudah login, serta akses SSH lewat IAP.

```bash
# Deploy dengan hostname default framework.gatralaya.com:
./scripts/deploy-gce.sh

# Atau pilih hostname lain:
GATRA_HOSTNAME=framework.example.com ./scripts/deploy-gce.sh
```

Di Cloudflare, buat record AAAA proxied untuk hostname tersebut ke IPv6 VM dan
Origin Rule yang mencocokkan hostname lalu meng-override destination port ke
3000. Origin harus menerima HTTP (misalnya dengan SSL mode Flexible); HTTPS
publik berakhir di Cloudflare. Jangan arahkan hostname `gatralaya.com` yang
sudah aktif ke port 3000.
Database dan `SESSION_SECRET` disimpan di `/var/lib/gatraframework` dan
`/etc/gatraframework`, terpisah dari rilis binary.
Jika `data/config.json` tersedia lokal, deploy hanya menyertakan `brand` dan
`seo.image` ke `/opt/gatraframework/site-config.json`; konfigurasi menu, SEO
lainnya, dan data runtime tidak ikut disalin.
URL CSS dan JavaScript memakai hash hasil build agar browser mengambil aset
terbaru setelah deploy.

## Modul baru

1. Buat folder `internal/modules/<name>/` dengan `model.go`, `repository.go`, `service.go`, `handler.go`, `module.go`.
2. Tambahkan `view/api.ts` + `view/App.tsx` (UI) + `view/pages/*.gohtml` (wrapper SEO) + `view/components/*.tsx` (UI React + entry), lalu `package.json` dengan script `build` (lihat modul lain) — bundle-nya otomatis ikut `bun run build` (discovery `scripts/modules.mjs`).
3. Daftarkan otomatis: tambah `func init() { framework.RegisterModule(Register) }` di `module.go` lalu blank import paketnya di `main.go` (`_ "github.com/gatralaya/framework/internal/modules/<name>"`).

## Quality gate

```bash
make lint       # gofmt, go vet, golangci-lint, tsc, eslint
make test       # go test + vitest
```
