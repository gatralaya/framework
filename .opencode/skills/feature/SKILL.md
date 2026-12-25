---
name: feature
description: Panduan lengkap membuat fitur/modul baru pada Gatra Framework (Go + React colocation), sekaligus referensi UI/UX dan standar visual berbasis modul Tasks. Load skill ini ketika pengguna meminta menambah fitur, modul, fitur baru, implement, add, create feature, membuat halaman/CRUD baru, atau memakai UI/UX modul Tasks sebagai acuan. Mengatur lapisan Go (model, repository, service, handler, routes, module, pages), frontend React (view/), i18n (id/en), registrasi otomatis, dan quality gate.
---

# Membuat Fitur di Gatra Framework

Skill ini adalah **satu-satunya sumber prosedur** untuk menambah fitur pada repo
`gatraframework`. Ikuti langkah berurutan, jangan lompati. Standar UI/UX,
referensi konkret modul Tasks, konvensi Go/TS, persistence, dan quality gate
ada di [`CONVENTIONS.md`](CONVENTIONS.md); baca bagian yang dirujuk pada setiap
langkah, jangan mengulang atau menafsirkan ulang aturannya di sini.

## Entry kontrak orkestrasi

Klasifikasi mayor/minor mengikuti triase pada
`.opencode/skills/specification/SKILL.md`. Perubahan **mayor** wajib dimulai dari
`spec.md` yang disetujui manusia lewat
`.opencode/skills/feature-workflow/SKILL.md`; eksekusi dilarang bila spec masih
Draft, belum disetujui, atau tanpa acceptance criteria dan task backlog.
Perubahan **minor** yang terisolasi, berisiko rendah, dan tidak mengubah kontrak
API/data/auth/permission/arsitektur bisa langsung diimplementasikan dari
permintaan pengguna dengan konvensi relevan dan tes terfokus; klarifikasi dan
nilai ulang jika ada keputusan material atau dampak yang tidak jelas.

## Prinsip inti

1. **Kolokasi penuh.** Semua kode fitur hidup di `internal/modules/<nama>/` —
   Go dan frontend di satu folder, tanpa folder `web/` terpisah.
2. **Modul otonom & auto-register.** `func init() { framework.RegisterModule(Register) }`;
   built-in modules diimpor terpusat oleh `internal/framework/builtins`,
   `main.go` hanya memakai facade `internal/framework`.
3. **YAGNI + DRY + stdlib-first.** Jangan buat lapisan/helper baru kalau sudah
   ada; pakai komponen bersama (`Card`, `Button`, `Avatar`, `Dropdown`,
   `Modal`, composer) dan utilitas `app`.
4. **Bahasa konten = id + en.** Semua teks lewat i18n (`locales/id.json` +
   `locales/en.json`), jangan hardcode string di Go/React.
5. **Arsitektur UI, standar visual, dan referensi Tasks.** Terapkan
   `CONVENTIONS.md` bagian "SPA manage vs SSR publik", "Standar UI/UX dan
   konsistensi visual", dan "Referensi UI/UX: modul Tasks". Tasks adalah acuan
   pola yang sudah berjalan, bukan cetakan wajib setiap fitur.
6. **Manual modul bilingual dan sinkron.** Ikuti
   `.opencode/skills/module-manual/SKILL.md` saat membuat modul atau mengubah
   alur yang terlihat pengguna/operator.
7. **Persistence baru memakai collectionstore.** Gunakan
   `internal/framework/collectionstore` secara default; lihat `CONVENTIONS.md`
   bagian "Persistence: `collectionstore` sebagai default". Untuk data privat per
   user yang perlu enkripsi at rest, aktifkan `CollectionSpec.Encrypted` dan
   gunakan `TenantHandle.Store` pada database per user.

## Langkah 1 — Rencanakan modul

Tentukan:

- **Nama modul** (snake_case, tunggal, deskriptif): dipakai untuk folder, package
  Go, prefix rute, dan prefix key i18n.
- **Route API**: `GET/POST/PATCH/DELETE` untuk data CRUD; semua operasi dan
  otorisasi tetap divalidasi di server.
- **Route manage**: pertahankan URL halaman lama dan handler/route di modul
  pemiliknya, tetapi sajikan bootstrap SPA bersama App dan kontribusikan halaman
  lewat `view/private-app.tsx` (lihat `CONVENTIONS.md` "SPA manage vs SSR publik").
- **Route publik (opsional)**: URL view/detail publik yang butuh SEO/crawlability
  dirender SSR; jangan SSR halaman manage privat hanya untuk mengisi UI React.
- **Level akses**: `framework.AccessPublic` (tanpa login) vs `framework.AccessPrivate`
  (butuh sesi).
- **Skema data** melalui `collectionstore`.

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
├── handler.go           # handler HTTP (decode → service → JSON/bootstrap)
├── routes.go            # func routes(h *Handler) []framework.Route
├── pages.go             # opsional: parse template bootstrap atau public SSR
├── package.json         # metadata modul frontend; tanpa build mandiri untuk manage
├── service_test.go      # test service (Go)
└── view/
    ├── App.tsx          # UI manage milik domain
    ├── api.ts           # client fetch ke rute modul
    ├── private-app.tsx  # kontribusi route lazy ke SPA App
    ├── api.test.ts      # test vitest client (bila ada)
    ├── pages/            # bootstrap manage dan/atau halaman public SSR
    └── components/
        └── <Nama>Form.tsx / <Nama>List.tsx dst.  # sub-komponen UI
```

`package.json` diperlukan agar kontribusi frontend ditemukan; jangan
menambahkan script build/entry mandiri untuk UI manage. `pages.go` dan
`view/pages/` diperlukan bila URL manage memerlukan template bootstrap atau
modul memiliki halaman publik SSR.

## Langkah 3 — Lapisan Go (backend)

Semua file Go: package diawali komentar `// Package <nama> — ...`. Aturan Go,
error sentinel, `mustID()`, dan `collectionstore` ada di `CONVENTIONS.md`
bagian "Go", "Frontend / TypeScript", dan "Persistence".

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

- Repository memakai `collectionstore.Store` untuk CRUD/search dan
  `WithTransaction` untuk perubahan atomik; inisialisasi koleksi dijalankan
  dari `module.go` atau lifecycle tenant lewat `repo.EnsureCollections(ctx)`.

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
- Halaman manage tetap menyajikan URL lama tetapi mem-bootstrap entry bersama
  `/app` (`entry.js`); jangan merender data CRUD atau konten pengguna di
  server, dan pastikan pengguna tanpa sesi diarahkan ke login.
- Halaman publik SSR: render konten, title, dan metadata relevan di server
  dengan hanya data publik. Jangan memakai `framework.ErrorJSON` dengan key
  i18n `err.*`.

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
  sesi dan redirect ke login (seperti pola `tasks`); bila router dapat
  mengembalikan redirect HTML untuk route privat, gunakan proteksi router.
  Jangan mengandalkan proteksi route client-side; API selalu memeriksa sesi dan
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
  "private": true
}
```
> Metadata ini diperlukan oleh `scripts/modules.mjs` untuk menemukan kontribusi
> `view/private-app.tsx`. UI manage menjadi lazy contribution registry App dan
> tidak menghasilkan `static/js/<nama>.js`. Tambahkan script build mandiri hanya
> bila modul punya entry terpisah yang sesuai scope (mis. auth/login atau docs
> publik). Jika manifest/dependency berubah, sinkronkan `bun.lock` dan
> verifikasi dengan `bun run check:lockfile`.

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
> Selalu sertakan `credentials: "include"` (sesi cookie) dan
> `encodeURIComponent(id)` untuk id di path.

### 4c. view/private-app.tsx
```tsx
import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";

export const privateAppContribution: PrivateAppContribution = {
  routes: [{
    path: "/<nama>",
    mount: "user",
    menuKey: "<nama>",
    load: async () => {
      const { FeatureApp } = await import("./App");
      return {
        default: (props: PrivatePageProps) => (
          <FeatureApp onNavigate={props.navigate} />
        ),
      };
    },
  }],
};
```
> App menemukan kontribusi ini saat build, me-load halaman secara lazy, dan
> membungkusnya dengan `AppShell`. Sediakan `loadingFallback` yang mencerminkan
> struktur view aktif dan `loadPanel` yang dimuat setelah halaman utama siap
> bila modul punya panel manual. Contoh aktif:
> `internal/modules/tasks/view/private-app.tsx` (lihat `CONVENTIONS.md`
> "Referensi UI/UX: modul Tasks").

### 4d. Layout, komponen, dan interaksi manage

Sebelum menulis UI, baca file referensi pada `CONVENTIONS.md` bagian
"Referensi UI/UX: modul Tasks" dan terapkan "Standar UI/UX dan konsistensi
visual". Orkestrasi route/API/state dipisahkan dari komponen presentasional;
turunkan data dan callback lewat props, jangan menaruh aturan otorisasi di
client. Semua teks memakai `t("<prefix>.key")`.

### 4e. Diagnosis dan perubahan performa/loading

Prosedur pengukuran ini berlaku saat menangani keluhan lambat atau improving
critical path pada halaman privat:

- Ukur route lokal dengan sesi login yang valid dan tunggu sampai konten utama
  benar-benar tampil. HTML awal yang redirect ke login atau shell/skeleton saja
  bukan pengukuran halaman yang dimaksud. Bila halaman lokal tidak bisa
  diakses atau autentikasi gagal, nyatakan batasan itu dan pisahkan dugaan
  berbasis kode dari hasil ukur.
- Catat baseline pada route, akun/data, dan kondisi cache yang sama sebelum
  perubahan. Gunakan panel Network/Performance browser untuk melihat urutan
  request pada critical path, status, waktu mulai/selesai, TTFB, ukuran
  transfer, serta chunk JavaScript dan long task yang relevan. Bedakan cold
  load dari warm-cache reload; jangan membandingkan keduanya seolah kondisi
  setara.
- Telusuri alur lengkap dari sesi → pemilihan resource/workspace → request data
  utama → render konten. Periksa pemanggilan `useCurrentUser` berulang antara
  App, route shell, dan halaman; teruskan sesi yang sudah diverifikasi daripada
  membuat fetch sesi baru di setiap lapisan. Periksa juga request berantai yang
  sebenarnya bisa paralel, endpoint terpisah untuk data yang sudah dibaca
  backend, dan pembacaan/pengayaan record berulang.
- `lazy()` atau dynamic import tidak otomatis menunda kerja: komponen panel
  bantuan/manual yang langsung di-mount tetap dapat mengunduh dan mengevaluasi
  dependency berat (mis. Markdown) saat halaman utama mulai. Ukur chunk dan
  urutan render; bila panel bukan prasyarat konten utama, mulai muat setelah
  halaman/data utama mulai berjalan, tanpa menghilangkan panel atau error.
- Setelah perubahan, ulangi pengukuran pada route lokal yang sama dan pastikan
  konten utama tetap tampil dengan benar. Verifikasi request count **dan**
  waktu/urutan critical path; jumlah request yang turun saja tidak membuktikan
  loading lebih cepat jika request data atau render utama masih tertahan.
  Tambahkan tes regresi terarah untuk perilaku yang diubah (mis. satu fetch
  sesi, tidak ada fetch data duplikat, atau request data utama dimulai sebelum
  panel opsional). Jangan mengklaim peningkatan angka yang tidak diukur.

### 4f. `view/pages/*.gohtml` (opsional: bootstrap manage atau public SSR)

Template manage boleh dipakai untuk menyajikan bootstrap App pada URL lama,
tetapi harus memakai entry bersama `/static/js/entry.js`, bukan bundle/entry
privat modul, dan tidak merender data CRUD privat di HTML. Skeleton bootstrap
harus mencerminkan struktur dan footprint UI yang sedang dimuat, termasuk
toolbar serta konten view yang dipilih. Buat konten SSR selain bootstrap hanya
untuk view/detail publik yang membutuhkan crawlability atau SEO.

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

Tambah key ke **dua file**: `locales/id.json` dan `locales/en.json`. Prefix key
pakai nama modul (mis. `<nama>.page.title`, `<nama>.header`, `<nama>.add`,
`<nama>.empty`, `<nama>.error_load`, `<nama>.*`, dan `err.*` untuk error umum).
Aturan penamaan dan sumber wording ada di `CONVENTIONS.md` bagian "i18n"; lihat
blok `"tasks.*"` di kedua file sebagai contoh.

## Langkah 6 — Registrasi built-in module

Modul mendaftarkan dirinya sendiri melalui `init()`. Agar ikut di server
bawaan, tambahkan blank import di `internal/framework/builtins/modules.go`,
bukan di `cmd/gatra/main.go`:

```go
_ "github.com/gatralaya/framework/internal/modules/<nama>"
```

Urutan registrasi modul dapat memengaruhi prioritas rute. `cmd/gatra/main.go`
hanya mengimpor facade `internal/framework`, yang memuat built-in modules.
Untuk navigasi modul, daftarkan menu dari modul pemiliknya dan gunakan
`ParentKey`/`AfterKey`/`Children` sesuai `CONVENTIONS.md` bagian
"Registrasi & rute".

## Manual modul

Buat manual Bahasa Indonesia dan Inggris di
`internal/modules/<nama>/manual/{id,en}/manual.md` untuk setiap modul baru, dan
perbarui keduanya saat mengubah fitur, perilaku, navigasi, permission, atau
konfigurasi yang terlihat pengguna/operator. Ikuti
`.opencode/skills/module-manual/SKILL.md` untuk aturan isi, integrasi panel
manual, dan validasinya.

## Shell perintah

- Jalankan semua perintah terminal melalui `zsh`, mengikuti shell lingkungan
  pengguna. Jika tool hanya menyediakan Bash dan `zsh` tersedia, jalankan
  perintah sebagai `zsh -lc '<perintah>'`.
- Pastikan perintah yang dijalankan di dalam wrapper tersebut tetap di-quote
  dengan benar. Jika `zsh` tidak tersedia, jelaskan keterbatasannya dan minta
  persetujuan sebelum beralih ke shell lain.

## Langkah 7 — Tes (wajib)

Setiap fitur wajib punya tes regresi yang ditulis **dan dijalankan** (exit 0).
Tes Go diletakkan di modul (`service_test.go` bila ada logika service), tes
client/UI di `view/` dekat komponen yang diuji. Daftar perintah, cakupan SPA
dan skeleton, serta quality gate (`make lint`, `make test`, `bun run e2e` untuk
change mayor) ada di `CONVENTIONS.md` bagian "Tes & quality gate" dan "E2E
(server sungguhan, HTTP API)".

## Langkah 8 — Quality gate (sebelum selesai)

Jalankan seluruh perintah pada `CONVENTIONS.md` bagian "Tes & quality gate"
dan verifikasi hasil akhir: modul jalan di `make dev` (uji direct load/refresh
dan navigasi SPA pada route manage, serta akses publik dan metadata SSR bila
ada), bundle frontend ter-build (`bun run build` menghasilkan entry bersama
`static/js/entry.js` dan lazy chunks), dan seluruh tes lulus (exit 0).

## Checklist penyelesaian

- [ ] Semua file modul dibuat di `internal/modules/<nama>/`
- [ ] Route UI manage terdaftar lewat `view/private-app.tsx`; tidak ada shell atau entry SPA privat per modul
- [ ] UI mengikuti `CONVENTIONS.md` "Standar UI/UX dan konsistensi visual" dengan pola dari "Referensi UI/UX: modul Tasks"
- [ ] `bun.lock` sinkron dengan manifest workspace (`bun run check:lockfile`)
- [ ] Blank import ditambah di `internal/framework/builtins/modules.go`
- [ ] Key i18n ditambahkan ke `locales/id.json` dan `locales/en.json`
- [ ] Manual bilingual dibuat/disinkronkan sesuai `.opencode/skills/module-manual/SKILL.md`
- [ ] Tes Go + Vitest ditulis dan lulus; `bun run tsc --noEmit` lulus
- [ ] `make lint`, `make test`, dan `bun run build` lulus; `bun run e2e` lulus bila perubahan termasuk change mayor
