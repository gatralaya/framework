---
name: feature
description: Panduan lengkap membuat fitur/modul baru pada Gatra Framework (Go + React colocation). Load skill ini ketika pengguna meminta menambah fitur, modul, fitur baru, implement, add, create feature, atau membuat halaman/CRUD baru. Mengatur lapisan Go (model, repository, service, handler, routes, module, pages), frontend React (view/), i18n (id/en), registrasi otomatis, dan quality gate.
---

# Membuat Fitur di Gatra Framework

Skill ini adalah **satu-satunya sumber prosedur** untuk menambah fitur pada repo
`gatraframework`. Ikuti langkah berurutan, jangan lompati. Kalau bertentangan
dengan dokumen lain, skill ini yang menang.

## Entry kontrak orkestrasi

Perubahan fitur **mayor** harus dimulai dari `spec.md` yang disetujui manusia
melalui `.opencode/skills/feature-workflow/SKILL.md`. Eksekusi mayor dilarang
jika spec masih Draft, belum disetujui, atau tidak menyertakan acceptance
criteria dan task backlog. Gunakan triase major/minor pada
`.opencode/skills/specification/SKILL.md`.

Perubahan **minor** yang terisolasi pada fitur yang sudah ada, berisiko rendah,
jelas scope-nya, dan tidak mengubah kontrak API/data/auth/permission/arsitektur
tidak memerlukan spec atau workflow empat agen. Implementasikan langsung dari
permintaan pengguna dengan konvensi yang relevan dan tes terfokus. Jika ada
keputusan material atau dampak yang tidak jelas, klarifikasi dan nilai ulang
sebelum memilih jalurnya.

## Prinsip dasar (ingat selalu)

1. **Kolokasi penuh.** Semua kode sebuah fitur hidup di
   `internal/modules/<nama>/` — Go dan frontend di satu folder, tanpa folder
   `web/` terpisah.
2. **Modul otonom & auto-register.** Modul mendaftar sendiri lewat
   `func init() { framework.RegisterModule(Register) }`. Built-in modules diimpor
   terpusat oleh `internal/framework/builtins`; `main.go` hanya memakai facade
   `internal/framework`.
3. **YAGNI + DRY + stdlib-first.** Jangan buat lapisan/helper baru kalau sudah
   ada. Pakai komponen bersama (`Card`, `Button`, `Avatar`) dan utilitas `app`.
4. **Bahasa konten = id + en.** Semua teks lewat i18n (`locales/id.json` +
   `locales/en.json`), jangan hardcode string di Go/React.
5. **Manage CRUD = SPA; public detail = SSR bila perlu.** UI manage yang
   terautentikasi berjalan sebagai SPA dan memakai JSON API. Gunakan SSR hanya
   untuk halaman view/detail publik yang memang membutuhkan URL publik,
   crawlability, atau metadata SEO.
6. **Tasks adalah acuan UI, bukan cetakan wajib.** Gunakan pola layout, shell,
   routing SPA, state, dan komponen bersama dari `internal/modules/tasks/view/`
   untuk modul baru; sesuaikan bentuk Board/List/Archive dengan kebutuhan
   domain, jangan menyalin fitur Tasks yang tidak relevan.
7. **Manual modul selalu bilingual dan sinkron.** Saat membuat modul atau
   mengubah alur yang terlihat pengguna/operator, ikuti
   `.opencode/skills/module-manual/SKILL.md` dan perbarui pasangan manual dalam
   modul yang sama.
8. **Persistence baru memakai collection store.** Gunakan
   `internal/framework/collectionstore` secara default; jangan menulis SQL
   langsung untuk fitur baru kecuali ada pengecualian yang disetujui.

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
- **Data/skema koleksi** melalui `internal/framework/collectionstore`.
  Collection store adalah API persistence default meskipun backend fisiknya
  SQLite.

Kalau butuh keputusan desain yang tidak jelas dari permintaan, tulis dulu
ringkasan singkat ke `docs/<fitur>.md` sebelum ngoding.

## Langkah 2 — Buat struktur folder modul

Buat direktori `internal/modules/<nama>/` berisi:

```
internal/modules/<nama>/
├── module.go            # init() + Register(a *framework.App)
├── model.go             # struct data, request/response
├── repository.go        # akses data melalui collectionstore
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
// Package <nama> — lapisan penyimpanan.
package <nama>

import (
	"context"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

var <nama>Collection = collectionstore.CollectionSpec{
	Name: "<nama>",
	Fields: []collectionstore.Field{
		{Key: "owner_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "name", Type: collectionstore.FieldText, Required: true},
	},
}

type Repository struct{ store *collectionstore.Store }

func NewRepository(store *collectionstore.Store) *Repository {
	return &Repository{store: store}
}

func (r *Repository) EnsureCollections(ctx context.Context) error {
	_, err := r.store.EnsureCollection(ctx, <nama>Collection)
	return err
}
```

- Repository fitur baru memakai `collectionstore.Store`; gunakan operasi
  collection store untuk CRUD/search dan `WithTransaction` untuk perubahan
  atomik dalam satu database.
- Inisialisasi koleksi dijalankan dari `module.go` atau lifecycle tenant lewat
  `repo.EnsureCollections(ctx)`; propagasikan error secara eksplisit.
- `database/sql`/SQL langsung bukan default. Lihat
  `.opencode/skills/feature/CONVENTIONS.md` bagian
  "Persistence: collectionstore sebagai default" untuk pengecualian dan aturan
  migrasi dari tabel lama.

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

import "github.com/gatralaya/framework/internal/framework/core"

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

import (
	"context"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModule(Register)
}

func Register(a *framework.App) {
	repo := NewRepository(collectionstore.New(a.DB().DB))
	if err := repo.EnsureCollections(context.Background()); err != nil {
		panic("<nama> collections: " + err.Error())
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
> Setelah menambah atau mengubah manifest workspace, sinkronkan `bun.lock`
> dengan `bun install --lockfile-only`, lalu verifikasi memakai
> `bun run check:lockfile`. Generator modul menjalankan sinkronisasi ini otomatis.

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
import { <Nama>App } from "../App";

const rootEl = document.getElementById("app");
if (!rootEl) throw new Error("elemen #app tidak tersedia untuk hydrasi");

createRoot(rootEl).render(<<Nama>App />);
```
> Untuk halaman manage mandiri, bungkus konten dengan `SiteShell` dari
> `internal/modules/index/view/shell.tsx` dan atur `title`, `contentClassName`,
> serta `mainClassName` sesuai kebutuhan. Jangan membuat ulang sidebar,
> navigasi mobile, theme/language switch, atau header shell.
> Pisahkan komponen halaman konten dari shell/router agar bisa dipakai mandiri
> maupun di-embed di `/app`. Bila di-embed, komponen menerima props yang
> dibutuhkan dan tidak merender shell/header duplikat; lihat `TasksPage` dan
> integrasinya di `internal/modules/index/view/app/app.tsx`.
> Catatan: `internal/modules/index/` adalah module khusus (halaman web inti `/`, `/app`, template SSR root, runtime view) — bukan pola modul CRUD biasa.

> Untuk CRUD, komponen manage adalah SPA: seluruh interaksi (list, filter,
> pagination, form, create/update/delete) menggunakan state client dan JSON API,
> tanpa navigasi dokumen penuh. Gunakan URL browser untuk state navigasi yang
> perlu dibagikan/di-refresh (mis. filter dan halaman), dan dukung direct load
> atau refresh pada route manage. Data otoritatif, validasi, dan otorisasi tetap
> berada di server.

> Jadikan `internal/modules/tasks/view/App.tsx` acuan pengelolaan state dan
> route SPA: baca state awal dari URL, ubah URL dengan History API untuk
> perpindahan internal, tangani `popstate`, dan sinkronkan tab/submenu aktif.
> Route harus punya nilai default/canonical yang stabil. Hindari full-page
> reload untuk perpindahan dalam modul; navigasi ke modul atau origin lain tetap
> memakai navigasi browser normal.

### 4d. Layout, komponen, dan interaksi manage

- Mulai dari shell dan sistem komponen bersama. Gunakan `SiteShell` untuk
  halaman fitur mandiri dan konten halaman yang sama (tanpa shell ganda) untuk
  embed workspace. Atur lebar konten dan padding responsif berdasarkan
  kepadatan informasi, bukan dengan membuat layout global baru.
- Bentuk halaman dengan hierarki jelas: judul/konteks, navigasi tampilan bila
  ada, aksi utama dekat konteksnya, lalu konten. Kelompokkan data terkait dalam
  section semantik; jaga alignment kontrol dan kepadatan antarbaris konsisten.
  Gunakan token warna, border, surface, spacing, dan komponen yang telah ada.
- Pastikan layout beradaptasi ke layar kecil: jangan memaksakan kolom desktop
  sempit; gunakan grid pada ruang yang cukup dan scroll/stack yang disengaja
  pada layar kecil. Uji overflow, teks panjang, dan kontrol yang berdampingan.
- Untuk beberapa tampilan domain, tiru prinsip `TaskBoard`/`TaskList`:
  gunakan tampilan yang cocok untuk pekerjaan pengguna, tetapi pertahankan
  model data dan aksi yang konsisten antar tampilan. State pilihan yang harus
  bisa dibagikan atau dipulihkan masuk ke URL. Archive adalah tampilan opsional
  Tasks, bukan persyaratan untuk semua modul.
- Gunakan modal composer Tasks sebagai acuan untuk create/edit yang ringkas
  tetapi membutuhkan beberapa field atau konten Markdown; gunakan form halaman
  bila alurnya kompleks. Hindari inline-add untuk form multi-field/rich text.
  Pakai dropdown, modal, tombol, dan composer bersama sebelum membuat versi
  khusus modul; opsi custom dan popup dropdown harus tetap selaras dengan
  trigger serta mendukung keyboard.
- Berikan state loading, error, empty, dan loaded yang eksplisit dan sesuai
  konteks. Loading harus accessible (`role="status"`, `aria-busy="true"`),
  error diumumkan (`role="alert"`), dan transisi loading tidak mengubah layout
  secara mengejutkan.
- Kontrol interaktif harus punya label accessible, fokus terlihat, urutan
  keyboard yang masuk akal, dan status disabled/busy. Untuk tab/listbox/menu,
  ikuti pola keyboard dan ARIA sesuai role; jangan membuat elemen non-interaktif
  menjadi satu-satunya cara menjalankan aksi.
- Optimistic UI boleh dipakai untuk aksi yang mudah direkonsiliasi (mis.
  reorder Tasks), tetapi jika request gagal tampilkan error dan pulihkan state
  yang benar. Jangan menyamarkan kegagalan API.

### 4e. view/App.tsx
- `export function <Nama>Page({ showHeader = true }: Props = {})`.
- Pisahkan orkestrasi route/API/state dari komponen presentasional; turunkan data
  dan callback melalui props, jangan menaruh aturan otorisasi di client.
- Kelola state data, error, loading, dan aksi yang sedang berjalan secara eksplisit.
- Gunakan komponen bersama: `Card` (`internal/components/card`), `Button`
  (`internal/components/button`), `Avatar`.
- Gunakan `t("<prefix>.key")` untuk semua teks.

### 4f. `view/pages/*.gohtml` (opsional, halaman publik SSR saja)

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

## Langkah 6 — Registrasi built-in module

Modul mendaftarkan dirinya sendiri melalui `init()`. Agar ikut di server
bawaan, tambahkan blank import di `internal/framework/builtins/modules.go`,
bukan di `cmd/gatra/main.go`:

```go
_ "github.com/gatralaya/framework/internal/modules/<nama>"
```

Urutan registrasi modul dapat memengaruhi prioritas rute. `cmd/gatra/main.go`
hanya mengimpor facade `internal/framework`, yang memuat built-in modules.

## Manual modul

Untuk setiap modul baru, buat manual Bahasa Indonesia dan Inggris di
`internal/modules/<nama>/manual/{id,en}/manual.md`. Saat mengubah fitur,
perilaku, navigasi, permission, atau konfigurasi yang terlihat pengguna atau
operator, perbarui kedua manual agar mencerminkan implementasi terbaru.
Gunakan `.opencode/skills/module-manual/SKILL.md` untuk aturan isi, sinkronisasi,
integrasi panel manual, dan validasinya. Perubahan internal yang tidak mengubah
apa yang dapat dilakukan pengguna/operator tidak memerlukan perubahan teks
manual.

## Langkah 7 — Tes (wajib)

Setiap fitur wajib punya tes regresi.

- **Go (service/handler):** `service_test.go` di modul. Jalankan:
  ```bash
  go test ./internal/modules/<nama>/... -count=1
  ```
- **Frontend:** tes client API di `view/api.test.ts` bila ada perilaku API client;
  tes halaman/komponen diletakkan dekat komponen yang diuji. Untuk SPA, cakup
  route awal/direct load, sinkronisasi URL dan Back/Forward, aksi CRUD penting,
  serta state loading/error/empty yang relevan. Jalankan:
  ```bash
  bun run vitest run internal/modules/<nama>
  ```
- Setiap perubahan `.ts/.tsx` wajib lewat type-check:
  ```bash
  bun run tsc --noEmit
  ```
- **Change mayor** (lintas modul, mengubah data/auth, alur inti): wajib tes
  integrasi + E2E. Unit test saja tidak cukup. Jalankan `bun run e2e`
  (atau `make e2e`); cara kerja runner, kontrak rute, dan cara menambah skenario
  ada di `CONVENTIONS.md` bagian "E2E (server sungguhan, HTTP API)".

## Langkah 8 — Quality gate (sebelum selesai)

```bash
make lint   # gofmt, go vet, golangci-lint, tsc, eslint
make test   # go test ./... + vitest run
bun run e2e # wajib untuk change mayor; harus exit 0
```

E2E bukan pengganti `make test`: keduanya dijalankan. Runner memakai database
sementara dan menutup server sendiri, sehingga aman dijalankan berulang.

Verifikasi hasil akhir:
- Modul jalan: `make dev`; uji direct load/refresh dan navigasi SPA pada route
  manage serta akses publik dan metadata SSR pada route detail (bila ada).
- Bundle frontend ter-build: `bun run build` menghasilkan `static/js/<nama>.js`.
- Seluruh tes lulus (exit 0), bukan sekadar ditulis.

## Checklist penyelesaian

- [ ] Semua file modul dibuat di `internal/modules/<nama>/`
- [ ] `package.json` punya script `build`
- [ ] `bun.lock` sinkron dengan manifest workspace (`bun run check:lockfile`)
- [ ] Blank import ditambah di `internal/framework/builtins/modules.go`
- [ ] Key i18n ditambahkan ke `locales/id.json` dan `locales/en.json`
- [ ] Tes Go + Vitest ditulis dan lulus
- [ ] `bun run tsc --noEmit` lulus
- [ ] `make lint` dan `make test` lulus
- [ ] `bun run e2e` lulus bila perubahan termasuk change mayor
- [ ] Route manage berjalan sebagai SPA, termasuk direct load/refresh; route detail publik dirender SSR hanya bila dibutuhkan
