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
5. **Semua UI manage setelah login memakai satu SPA App.** Untuk CRUD dan
   halaman manage terautentikasi, App di `internal/modules/app` memiliki shell,
   router, dan registry. Modul tetap memiliki halaman React, client API,
   komponen, dan tesnya; daftarkan halaman lewat `view/private-app.tsx`.
   Pertahankan URL halaman dan API backend milik modul. Jangan membuat shell,
   router, atau entry SPA privat terpisah per modul.
6. **Konsistensi visual FE wajib.** Gunakan pola layout, warna, border, spacing,
   dan komponen yang sudah ada (lihat CONVENTIONS.md "Konsistensi visual FE").
   Jangan memakai standar visual provider lain.
7. **Tasks adalah acuan UI, bukan cetakan wajib.** Gunakan pola layout,
   state/API domain, dan komponen bersama dari `internal/modules/tasks/view/`;
   gunakan kontribusi `private-app.tsx` untuk memasang UI ke App. Sesuaikan
   bentuk Board/List/Archive dengan kebutuhan domain, jangan menyalin fitur
   Tasks yang tidak relevan.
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
  Go, prefix rute, dan prefix key i18n.
- **Route API**: `GET/POST/PATCH/DELETE` untuk data CRUD; semua operasi dan
  otorisasi tetap divalidasi di server.
- **Route manage**: pertahankan URL halaman lama dan handler/route di modul
  pemiliknya, tetapi sajikan bootstrap SPA bersama App. Kontribusikan halaman
  ke registry App melalui `view/private-app.tsx`; shell dan navigasi dimiliki
  App. Navigasi, state, dan interaksi CRUD berjalan di client tanpa
  full-page reload.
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
- Halaman manage: route HTTP modul tetap menyajikan URL lama, tetapi respons
  mem-bootstrap entry bersama `/app` (`entry.js`), bukan entry/bundle SPA modul.
  Jangan merender data CRUD atau konten pengguna di server. Pastikan handler
  mengarahkan pengguna tanpa sesi ke login; browser mengambil data melalui
  JSON API modul yang dilindungi sesi.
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
  "private": true
}
```
> Metadata ini diperlukan oleh `scripts/modules.mjs` untuk menemukan kontribusi
> `view/private-app.tsx`. UI manage menjadi lazy contribution registry App dan
> tidak menghasilkan `static/js/<nama>.js`. Tambahkan script build mandiri hanya
> bila modul memang memiliki entry terpisah yang sesuai scope (mis. auth/login
> atau docs publik). Jika manifest/dependency berubah, sinkronkan `bun.lock`
> dan verifikasi dengan `bun run check:lockfile`.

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
> membungkusnya dengan `AppShell`. Komponen modul hanya merender konten domain;
> jangan menambahkan `SiteShell`, `AppShell`, header, sidebar, atau entry
> `createRoot` sendiri. Contoh aktif: `internal/modules/tasks/view/private-app.tsx`.

> Untuk CRUD, komponen manage adalah SPA: seluruh interaksi (list, filter,
> pagination, form, create/update/delete) menggunakan state client dan JSON API,
> tanpa navigasi dokumen penuh. Gunakan URL browser untuk state navigasi yang
> perlu dibagikan/di-refresh (mis. filter dan halaman). App mempertahankan URL
> lama, direct load, refresh, dan Back/Forward; konten dan client API tetap di
> modul pemiliknya. Data otoritatif, validasi, dan otorisasi tetap berada di
> server.

> Jadikan `internal/modules/tasks/view/App.tsx` acuan pengelolaan state dan
> route SPA: baca state awal dari URL, ubah URL dengan History API untuk
> perpindahan internal, tangani `popstate`, dan sinkronkan tab/submenu aktif.
> Route harus punya nilai default/canonical yang stabil. Hindari full-page
> reload untuk perpindahan dalam modul; navigasi ke modul atau origin lain tetap
> memakai navigasi browser normal.

### 4d. Layout, komponen, dan interaksi manage

- Halaman manage terautentikasi dirender di dalam `AppShell` milik App; modul
  hanya menyumbang konten halaman. Gunakan `SiteShell` hanya untuk halaman
  mandiri yang memang bukan bagian dari area manage `/app` (mis. auth/login atau
  halaman publik). Atur lebar konten dan padding responsif tanpa membuat shell
  global baru.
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
- Skeleton adalah representasi sementara dari halaman loaded, bukan layout
  alternatif. Cocokkan struktur route/view yang aktif, toolbar dan kontrol,
  grouping/collapse, wrapper kartu/baris, lebar kolom, spacing, serta ukuran
  elemen agar konten tidak meloncat saat data masuk. Ganti isi visual dengan
  placeholder di dalam footprint yang sama; jangan menghilangkan seluruh baris
  atau kontrol yang terlihat pada state awal loaded. Bila jumlah data belum
  diketahui, gunakan jumlah representatif yang wajar tanpa membuka grup yang
  memang default-nya tertutup.
- Jika skeleton dan halaman aktif punya beberapa jalur render (mis. route
  fallback dan loading data di dalam halaman), gunakan struktur/komponen yang
  sama bila memungkinkan agar keduanya tidak menyimpang. Periksa setiap varian
  route yang berbeda bentuknya, bukan hanya satu skeleton generik.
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

#### Diagnosis dan perubahan performa/loading

- Untuk keluhan lambat pada halaman privat, ukur route lokal dengan sesi login
  yang valid dan tunggu sampai konten utama benar-benar tampil. HTML awal yang
  redirect ke login atau shell/skeleton saja bukan pengukuran halaman yang
  dimaksud. Jika halaman lokal tidak bisa diakses atau autentikasi gagal,
  nyatakan batasan itu dan pisahkan dugaan berbasis kode dari hasil ukur.
- Catat baseline pada route, akun/data, dan kondisi cache yang sama sebelum
  perubahan. Gunakan panel Network/Performance browser untuk melihat urutan
  request pada critical path, status, waktu mulai/selesai, TTFB, ukuran transfer,
  serta chunk JavaScript dan long task yang relevan. Bedakan cold load dari
  warm-cache reload; jangan membandingkan keduanya seolah kondisi setara.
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
  Tambahkan tes regresi terarah untuk perilaku yang diubah (mis. satu fetch sesi,
  tidak ada fetch data duplikat, atau request data utama dimulai sebelum panel
  opsional). Jangan mengklaim peningkatan angka yang tidak diukur.

### 4f. `view/pages/*.gohtml` (opsional: bootstrap manage atau public SSR)

Template manage boleh dipakai untuk menyajikan bootstrap App pada URL lama,
tetapi harus memakai entry bersama `/static/js/entry.js`, bukan bundle/entry
privat modul. Jangan merender data CRUD privat di HTML. Loading, error, empty,
dan loaded states ditampilkan React; skeleton bootstrap harus mencerminkan
struktur dan footprint UI yang sedang dimuat, termasuk toolbar serta konten
view yang dipilih. Buat konten SSR selain bootstrap hanya untuk view/detail
publik yang membutuhkan crawlability atau SEO.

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
Untuk navigasi modul, daftarkan menu dari modul pemiliknya dan gunakan
`ParentKey` untuk menyatakan submenu; lihat `CONVENTIONS.md` bagian
"Menu navigasi modul".

## Manual modul

Untuk setiap modul baru, buat manual Bahasa Indonesia dan Inggris di
`internal/modules/<nama>/manual/{id,en}/manual.md`. Saat mengubah fitur,
perilaku, navigasi, permission, atau konfigurasi yang terlihat pengguna atau
operator, perbarui kedua manual agar mencerminkan implementasi terbaru.
Gunakan `.opencode/skills/module-manual/SKILL.md` untuk aturan isi, sinkronisasi,
integrasi panel manual, dan validasinya. Perubahan internal yang tidak mengubah
apa yang dapat dilakukan pengguna/operator tidak memerlukan perubahan teks
manual.

## Shell perintah

- Jalankan semua perintah terminal melalui `zsh`, mengikuti shell lingkungan
  pengguna. Jika tool hanya menyediakan Bash dan `zsh` tersedia, jalankan
  perintah sebagai `zsh -lc '<perintah>'`.
- Pastikan perintah yang dijalankan di dalam wrapper tersebut tetap di-quote
  dengan benar. Jika `zsh` tidak tersedia, jelaskan keterbatasannya dan minta
  persetujuan sebelum beralih ke shell lain.

## Langkah 7 — Tes (wajib)

Setiap fitur wajib punya tes regresi.

- **Go (service/handler):** `service_test.go` di modul. Jalankan:
  ```zsh
  go test ./internal/modules/<nama>/... -count=1
  ```
- **Frontend:** tes client API di `view/api.test.ts` bila ada perilaku API client;
  tes halaman/komponen diletakkan dekat komponen yang diuji. Untuk SPA, cakup
  route awal/direct load, sinkronisasi URL dan Back/Forward, aksi CRUD penting,
  serta state loading/error/empty yang relevan. Untuk skeleton, uji varian
  route/view dan struktur utama yang terlihat (mis. grup/kartu representatif
  serta toolbar yang sesuai), bukan hanya keberadaan placeholder. Jalankan:
  ```zsh
  bun run vitest run internal/modules/<nama>
  ```
- Setiap perubahan `.ts/.tsx` wajib lewat type-check:
  ```zsh
  bun run tsc --noEmit
  ```
- Untuk bug layout shift skeleton, validasi transisi loading → loaded pada route,
  akun/data, dan viewport yang sama dengan request diperlambat. Bandingkan
  screenshot atau bounding box region utama (toolbar, awal konten, grup, kartu)
  pada breakpoint sempit dan lebar; pastikan tidak ada pergeseran kasar atau
  overflow horizontal yang hanya muncul pada salah satu state. Bila halaman
  lokal/sesi tidak dapat diakses, nyatakan batas validasi dan verifikasi
  struktur serta kelas layout kedua state melalui kode dan tes.
- **Change mayor** (lintas modul, mengubah data/auth, alur inti): wajib tes
  integrasi + E2E. Unit test saja tidak cukup. Jalankan `bun run e2e`
  (atau `make e2e`); cara kerja runner, kontrak rute, dan cara menambah skenario
  ada di `CONVENTIONS.md` bagian "E2E (server sungguhan, HTTP API)".

## Langkah 8 — Quality gate (sebelum selesai)

```zsh
make lint   # gofmt, go vet, golangci-lint, tsc, eslint
make test   # go test ./... + vitest run
bun run e2e # wajib untuk change mayor; harus exit 0
```

E2E bukan pengganti `make test`: keduanya dijalankan. Runner memakai database
sementara dan menutup server sendiri, sehingga aman dijalankan berulang.

Verifikasi hasil akhir:
- Modul jalan: `make dev`; uji direct load/refresh dan navigasi SPA pada route
  manage serta akses publik dan metadata SSR pada route detail (bila ada).
- Bundle frontend ter-build: `bun run build` menghasilkan entry bersama
  `static/js/entry.js` dan lazy chunks untuk kontribusi UI yang tersedia.
- Seluruh tes lulus (exit 0), bukan sekadar ditulis.

## Checklist penyelesaian

- [ ] Semua file modul dibuat di `internal/modules/<nama>/`
- [ ] Route UI manage terdaftar lewat `view/private-app.tsx`; tidak ada shell atau entry SPA privat per modul
- [ ] `bun.lock` sinkron dengan manifest workspace (`bun run check:lockfile`)
- [ ] Blank import ditambah di `internal/framework/builtins/modules.go`
- [ ] Key i18n ditambahkan ke `locales/id.json` dan `locales/en.json`
- [ ] Tes Go + Vitest ditulis dan lulus
- [ ] `bun run tsc --noEmit` lulus
- [ ] `make lint` dan `make test` lulus
- [ ] `bun run e2e` lulus bila perubahan termasuk change mayor
- [ ] Route manage berjalan sebagai SPA, termasuk direct load/refresh; route detail publik dirender SSR hanya bila dibutuhkan
