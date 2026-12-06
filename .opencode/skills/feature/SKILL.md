---
name: feature
description: Panduan lengkap membuat fitur/modul baru pada Gatra Framework (Go + React colocation). Load skill ini ketika pengguna meminta menambah fitur, modul, fitur baru, implement, add, create feature, atau membuat halaman/CRUD baru. Mengatur lapisan Go (model, repository, service, handler, routes, module, pages), frontend React (view/), i18n (id/en), registrasi otomatis, dan quality gate.
---

# Membuat Fitur di Gatra Framework

Skill ini adalah **satu-satunya sumber prosedur** untuk menambah fitur pada repo
`gatraframework`. Ikuti langkah berurutan, jangan lompati. Kalau bertentangan
dengan dokumen lain, skill ini yang menang.

## Prinsip dasar (ingat selalu)

1. **Kolokasi penuh.** Semua kode sebuah fitur hidup di
   `internal/modules/<nama>/` — Go dan frontend di satu folder, tanpa folder
   `web/` terpisah.
2. **Modul otonom & auto-register.** Modul mendaftar sendiri lewat
   `func init() { framework.RegisterModule(Register) }`. `main.go` cukup blank import.
3. **YAGNI + DRY + stdlib-first.** Jangan buat lapisan/helper baru kalau sudah
   ada. Pakai komponen bersama (`Card`, `Button`, `Avatar`) dan utilitas `app`.
4. **Bahasa konten = id + en.** Semua teks lewat i18n (`locales/id.json` +
   `locales/en.json`), jangan hardcode string di Go/React.
5. **Manage CRUD = SPA; public detail = SSR bila perlu.** UI manage yang
   terautentikasi berjalan sebagai SPA dan memakai JSON API. Gunakan SSR hanya
   untuk halaman view/detail publik yang memang membutuhkan URL publik,
   crawlability, atau metadata SEO.

## Langkah 1 — Rencanakan modul

Tentukan:

- **Nama modul** (snake_case, tunggal, deskriptif): dipakai untuk folder, package
  Go, prefix rute, prefix key i18n, dan nama bundle JS.
- **Route API**: `GET/POST/PATCH/DELETE` untuk data CRUD; semua operasi dan
  otorisasi tetap divalidasi di server.
- **Route manage**: halaman privat yang menjadi entry point SPA; navigasi,
  state, dan interaksi CRUD dikelola di client tanpa full-page reload.
- **Route publik (opsional)**: URL view/detail yang bisa diakses publik dan
  membutuhkan SEO/crawlability. Halaman ini dirender SSR; jangan SSR halaman
  manage privat hanya untuk mengisi UI React.
- **Level akses**: `framework.AccessPublic` (tanpa login) vs `framework.AccessPrivate`
  (butuh sesi).
- **Data/skema tabel** di SQLite.

Kalau butuh keputusan desain yang tidak jelas dari permintaan, tulis dulu
ringkasan singkat ke `docs/<fitur>.md` sebelum ngoding.

## Langkah 2 — Buat struktur folder modul

Buat direktori `internal/modules/<nama>/` berisi:

```
internal/modules/<nama>/
├── module.go            # init() + Register(a *framework.App)
├── model.go             # struct data, request/response
├── repository.go        # SQL + migrasi (const Migrations, RunMigrations)
├── service.go           # logika bisnis, validasi
├── handler.go           # handler HTTP (decode → service → JSON/SSR)
├── routes.go            # func routes(h *Handler) []framework.Route
├── pages.go             # embed.FS + parsePage() untuk view/pages/*.gohtml
├── package.json         # script "build" untuk bundle frontend
├── service_test.go      # test service (Go)
└── view/
    ├── App.tsx          # komponen utama halaman
    ├── api.ts           # client fetch ke rute modul
    ├── api.test.ts      # test vitest client (bila ada)
    ├── pages/                # hanya jika ada halaman publik SSR
    └── components/
        ├── <Nama>Form.tsx / <Nama>List.tsx dst.  # sub-komponen UI
        └── entry.tsx     # entrypoint hydrasi React
```

> Buat lapisan hanya bila benar-benar diperlukan (YAGNI). Contoh minimal:
> modul `tasks` punya persis file di atas. Jangan menambah file kosong.

## Langkah 3 — Lapisan Go (backend)

Semua file Go: package diawali komentar `// Package <nama> — ...`.

### 3a. model.go
```go
// Package <nama> — <deskripsi>.
package <nama>

// <Nama> merekat satu <nama>.
type <Nama> struct {
	ID        string `json:"id"`
	OwnerID   string `json:"-"`
	<Field>   string `json:"field"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateRequest adalah body pembuatan.
type CreateRequest struct {
	Field string `json:"field"`
}

// UpdateRequest adalah body pembaruan (pointer agar partial update).
type UpdateRequest struct {
	Field *string `json:"field"`
}
```

### 3b. repository.go
```go
// Package <nama> — lapisan penyimpanan SQLite.
package <nama>

import "database/sql"

// Migrations membuat tabel <nama>.
const Migrations = `
CREATE TABLE IF NOT EXISTS <nama> (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    <field> TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_<nama>_owner_id ON <nama>(owner_id);
`

// Repository beroperasi pada database tunggal.
type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// RunMigrations menerapkan skema.
func (r *Repository) RunMigrations() error {
	_, err := r.db.Exec(Migrations)
	return err
}
// ... method CRUD memakai prepared query dengan placeholder ?.
```

- Skema dan query mengikuti pola `internal/modules/tasks/repository.go`.
- Migrasi dijalankan dari `module.go` lewat `repo.RunMigrations()`.

### 3c. service.go
- `type Service struct{ repo *Repository }`; `NewService(repo)`.
- Definisikan `var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }`
  (dapat di-override untuk tes).
- Validasi bisnis di service, kembalikan error sentinel di package, mis.
  `var ErrEmptyTitle = errors.New("judul wajib diisi")`.
- Gunakan `mustID()` untuk id acak (lihat modul `tasks`/`auth`).

### 3d. handler.go
- `type Handler struct{ service *Service; page *template.Template }`.
- `NewHandler(service)` memanggil `parsePage()` hanya jika modul punya halaman
  publik SSR.
- Gunakan helper `app`:
  - `framework.CurrentUser(r)` → `(userID string, ok bool)`.
  - `framework.Resolve(r)` → bahasa (`"id"`/`"en"`).
  - `framework.T(lang, key)` / `framework.JSON(w, status, v)` / `framework.ErrorJSON(w, status, msg)`.
- Halaman manage: kirim dokumen entry SPA tanpa merender data CRUD atau konten
  pengguna di server. Pastikan route privat mengarahkan pengguna tanpa sesi ke
  login; browser mengambil data melalui JSON API yang dilindungi sesi.
- Halaman publik SSR: render konten, title, dan metadata relevan di server.
  Sertakan hanya data publik; jangan memasukkan data privat ke HTML atau
  `InitialData`.
- Salah: gunakan `framework.ErrorJSON` dengan key i18n `err.*`.

### 3e. routes.go
```go
package <nama>

import "github.com/gatralaya/framework/internal/framework"

func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/<nama>", Handler: h.managePage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/<nama>", Handler: h.list, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/<nama>", Handler: h.create, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/<nama>/{id}", Handler: h.update, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/<nama>/{id}", Handler: h.delete, Access: framework.AccessPrivate},
		// Tambahkan route GET publik SSR bila ada detail publik yang perlu URL sendiri.
		// {Method: "GET", Path: "/<nama>/{slug}", Handler: h.publicDetail, Access: framework.AccessPublic},
	}
}
```
- Route entry manage boleh `AccessPublic` hanya jika handler sendiri memeriksa
  sesi dan redirect ke login (seperti pola `tasks`); jika router dapat
  mengembalikan redirect HTML untuk route privat, gunakan proteksi router.
  Jangan mengandalkan proteksi route client-side. API selalu memeriksa sesi dan
  hak akses pada setiap request.
- Path parameter memakai sintaks Go 1.22 `{id}`; baca dengan `r.PathValue("id")`.

### 3f. module.go
```go
package <nama>

import "github.com/gatralaya/framework/internal/framework"

func init() {
	framework.RegisterModule(Register)
}

func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("<nama> migrations: " + err.Error())
	}
	service := NewService(repo)
	handler := NewHandler(service)
	a.RegisterMount(framework.Group{Prefix: "", Routes: routes(handler)})
}
```

### 3g. pages.go (opsional, hanya untuk SSR publik)
```go
package <nama>

import (
	"embed"
	"html/template"
)

//go:embed view/pages
var pageFS embed.FS

func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "view/pages/*.gohtml"))
}
```

## Langkah 4 — Frontend React (view/)

### 4a. package.json
```json
{
  "name": "@gatra/<nama>",
  "private": true,
  "scripts": {
    "build": "esbuild view/components/entry.tsx --bundle --outfile=../../../static/js/<nama>.js --format=esm --jsx=automatic --minify --define:process.env.NODE_ENV=\\\"production\\\""
  }
}
```
> Bundle otomatis ter-deteksi oleh `scripts/modules.mjs` → ikut `bun run build`.
> Nama file output `static/js/<nama>.js` harus sama dengan yang dipanggil
> shell manage atau halaman publik SSR bila membutuhkan JavaScript enhancement.

### 4b. view/api.ts
```ts
async function request(path: string, opts: RequestInit = {}) {
  const res = await fetch(path, {
    ...opts,
    headers: { "Content-Type": "application/json", ...opts.headers },
    credentials: "include",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "permintaan gagal");
  return data;
}

export async function list<Nama>() { return request("/api/<nama>", { method: "GET" }); }
export async function create<Nama>(body: CreateRequest) {
  return request("/api/<nama>", { method: "POST", body: JSON.stringify(body) });
}
// ... update (PATCH /api/<nama>/{id}), delete (DELETE /api/<nama>/{id})
```
> Selalu sertakan `credentials: "include"` (sesi cookie). `encodeURIComponent(id)`
> untuk id di path.

### 4c. view/components/entry.tsx
```tsx
import { createRoot } from "react-dom/client";
import { <Nama>Page } from "../App";
import { SiteShell } from "../../../../modules/index/view/shell";

const rootEl = document.getElementById("app");
if (!rootEl) throw new Error("elemen #app tidak tersedia untuk hydrasi");

createRoot(rootEl).render(
  <SiteShell>
    <<Nama>Page />
  </SiteShell>
);
```
> Gunakan `SiteShell` (dari module khusus `index`: `internal/modules/index/view/shell.tsx`) untuk halaman manage mandiri (login, tasks).
> Bila halaman akan ditampilkan di dalam `/app` (workspace), komponen `<Nama>Page` harus menerima
> prop opsional (mis. `showHeader`, `onUserChange`) dan di-embed dari
> `internal/modules/index/view/app/app.tsx` — lihat bagaimana `TasksPage` dan `AuthPage` dipakai.
> Catatan: `internal/modules/index/` adalah module khusus (halaman web inti `/`, `/app`, template SSR root, runtime view) — bukan pola modul CRUD biasa.

> Untuk CRUD, komponen manage adalah SPA: seluruh interaksi (list, filter,
> pagination, form, create/update/delete) menggunakan state client dan JSON API,
> tanpa navigasi dokumen penuh. Gunakan URL browser untuk state navigasi yang
> perlu dibagikan/di-refresh (mis. filter dan halaman), dan dukung direct load
> atau refresh pada route manage. Data otoritatif, validasi, dan otorisasi tetap
> berada di server.

### 4d. view/App.tsx
- `export function <Nama>Page({ showHeader = true }: Props = {})`.
- State lokal untuk data, error, loading.
- Gunakan komponen bersama: `Card` (`internal/components/card`), `Button`
  (`internal/components/button`), `Avatar`.
- Gunakan `t("<prefix>.key")` untuk semua teks.

### 4e. `view/pages/*.gohtml` (opsional, halaman publik SSR saja)

File template ini hanya dibuat untuk view/detail publik yang membutuhkan
crawlability atau SEO. Halaman manage privat tidak memerlukan wrapper SEO atau
SSR skeleton; sajikan entry SPA, lalu tampilkan loading, error, empty, dan
loaded states di React. Pastikan state loading dapat diakses (mis.
`role="status"` dan `aria-busy="true"`) dan bentuknya sesuai dengan UI yang
sedang dimuat.

Contoh template detail SSR publik (konten utama dirender di server; React
enhancement opsional):
```html
<!DOCTYPE html>
<html lang="{{ .Lang }}">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>{{ .Item.Title }} | {{ .T "<prefix>.page.title" }}</title>
  <meta name="description" content="{{ .Item.Summary }}" />
  <link rel="stylesheet" href="/static/css/framework.min.css" />
</head>
<body>
  <main>
    <article>
      <h1>{{ .Item.Title }}</h1>
      <div>{{ .Item.Content }}</div>
    </article>
  </main>
</body>
</html>
```

## Langkah 5 — i18n (wajib)

Tambah key ke **dua file**:
- `locales/id.json`
- `locales/en.json`

Prefix key pakai nama modul (mis. `<nama>.page.title`, `<nama>.header`,
`<nama>.add`, `<nama>.empty`, `<nama>.error_load`, `<nama>.*`, dan `err.*` untuk
error umum). Jangan hardcode teks. Lihat contoh blok `"tasks.*"` di kedua file.

## Langkah 6 — Registrasi di main.go

Tambah blank import ke `cmd/gatra/main.go` (modul fitur CRUD; `index` adalah module khusus yang sudah di-import terpisah):

```go
_ "github.com/gatralaya/framework/internal/modules/<nama>"
```

**Urutan import menentukan prioritas rute.** Taruh import baru sesuai kebutuhan
(lebih dahulu = prioritas lebih tinggi).

## Langkah 7 — Tes (wajib)

Setiap fitur wajib punya tes regresi.

- **Go (service/handler):** `service_test.go` di modul. Jalankan:
  ```bash
  go test ./internal/modules/<nama>/... -count=1
  ```
- **Frontend (api/komponen):** `view/api.test.ts` dengan Vitest. Jalankan:
  ```bash
  bun run vitest run internal/modules/<nama>
  ```
- Setiap perubahan `.ts/.tsx` wajib lewat type-check:
  ```bash
  bun run tsc --noEmit
  ```
- **Change mayor** (lintas modul, mengubah data/auth, alur inti): wajib tes
  integrasi + E2E. Unit test saja tidak cukup.

## Langkah 8 — Quality gate (sebelum selesai)

```bash
make lint   # gofmt, go vet, golangci-lint, tsc, eslint
make test   # go test ./... + vitest run
```

Verifikasi hasil akhir:
- Modul jalan: `make dev`; uji direct load/refresh dan navigasi SPA pada route
  manage serta akses publik dan metadata SSR pada route detail (bila ada).
- Bundle frontend ter-build: `bun run build` menghasilkan `static/js/<nama>.js`.
- Seluruh tes lulus (exit 0), bukan sekadar ditulis.

## Checklist penyelesaian

- [ ] Semua file modul dibuat di `internal/modules/<nama>/`
- [ ] `package.json` punya script `build`
- [ ] Blank import ditambah di `cmd/gatra/main.go` (modul fitur CRUD; `index` adalah module khusus yang sudah di-import terpisah)
- [ ] Key i18n ditambahkan ke `locales/id.json` dan `locales/en.json`
- [ ] Tes Go + Vitest ditulis dan lulus
- [ ] `bun run tsc --noEmit` lulus
- [ ] `make lint` dan `make test` lulus
- [ ] Route manage berjalan sebagai SPA, termasuk direct load/refresh; route detail publik dirender SSR hanya bila dibutuhkan
