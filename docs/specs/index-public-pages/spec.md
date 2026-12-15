# Pemindahan Halaman Publik ke Modul Index — Specification

**Status:** Approved
**Owner/approver:** Human
**Updated:** 2026-12-15
**Approved:** Human, 2026-12-15
**Related:** existing worktree rename `internal/modules/index` to `internal/modules/app`; new submodule `internal/modules/index` at `ba986f17b2074f71b62d53fee89675b59fe3efa9`

## 1. Problem and context

Perubahan sebelumnya mengalihkan seluruh isi dan nama modul lama `index` menjadi `internal/modules/app`, sehingga modul ini saat ini mencampurkan halaman publik marketing dengan dashboard privat. Modul Git baru `internal/modules/index` sudah terpasang pada commit kosong tersebut, tetapi belum berisi implementasi.

Tujuan perubahan ini adalah memisahkan tanggung jawab:

- `internal/modules/index`: halaman marketing publik dan artefak SEO terkait.
- `internal/modules/app`: dashboard dan UI yang hanya tersedia bagi pengguna login.

Fakta yang terverifikasi:

- `internal/modules/app/routes.go` memasang `/`, `/pricing`, `/robots.txt`, `/sitemap.xml`, `/health`, `/static/`, `/app`, dan `/{username}/app`.
- `/` dan `/pricing` adalah SSR publik; `/app` dan `/{username}/app` memvalidasi sesi.
- `internal/modules/auth/routes.go` memuat `/auth`, `/login`, serta API auth.
- `internal/modules/docs/routes.go` memuat halaman dokumentasi publik.
- Modul app saat ini memakai komponen bersama `internal/components/nav` dan `internal/components/user-menu`.
- Worktree masih mengandung rename/ubah isi staged dan unstaged dari pekerjaan sebelumnya; spec ini tidak mengubah atau membersihkan state tersebut.

## 2. Goals and success measures

- Inventory endpoint/artefak publik diputuskan secara eksplisit sebelum pemindahan.
- Semua aset yang memang milik landing public tersedia dari modul `index` atau tetap dirujuk sebagai aset bersama yang terdokumentasi.
- Dashboard, menu pengguna, dan route privat tetap berada di modul `app` dan tidak dapat dibuka tanpa sesi.
- URL dan perilaku publik/privat yang disetujui tidak berubah.
- Framework tetap dapat di-build tanpa akses ke submodule `index` yang private.

## 3. Scope and non-goals

### In scope

- Pemisahan route, handler, template, frontend entrypoint, tes, dan registrasi yang benar-benar milik landing public.
- Pemisahan dashboard dan route SSR React yang menjadi milik pengguna login.
- Pembagian komponen benar-benar bersama dari komponen khusus publik atau privat.
- Pemindahan `/`, `/pricing`, template marketing, SEO, `/robots.txt`, dan `/sitemap.xml` ke modul `index`.
- Pemindahan endpoint `/health` dari modul `app` ke framework sebagai endpoint operasional.
- Pemindahan pendaftaran static server dari `app` ke framework; file static bersama tetap berada di direktori root `static/`.
- Sitemap `index` tetap mengagregasi URL publik dari modul `docs`.
- Source module `index` yang sudah divalidasi dipush ke repo private submodule agar checkout parent pada clone baru mendapatkan implementasinya.
- Dukungan build ketika submodule private `index` belum tersedia, dengan fallback route yang eksplisit.

### Non-goals

- Tidak mengubah konten bisnis, copy, harga, lisensi, atau lokalization.
- Tidak mengubah proses OTP/login, schema database, API, permission, atau lifecycle modul.
- Tidak menghapus atau mengganti nama route publik/privat yang sudah disepakati.
- Tidak memindahkan halaman docs dari modul `docs` atau halaman login/auth dari modul `auth`.
- Tidak memindahkan aset bersama dari direktori root `static/` ke submodule.
- Tidak mengubah URL atau isi aset `/static/`; hanya pemilik pendaftaran static server yang berubah.

## 4. Actors and workflows

- **Pengunjung**: membuka landing, pricing, docs, dan asset public tanpa sesi.
- **Pengguna login**: membuka `/app` atau `/{username}/app` dan dashboard/menu fitur privat.
- **Crawler**: membaca `/robots.txt`, `/sitemap.xml`, dan metadata halaman public.
- **Maintainer/builder**: memasang route dan membangun bundle modul sesuai ownership yang disetujui.

## 5. Requirements

### FR-01 [Must] Inventory public tidak boleh bercampur dengan app

Landing `/`, pricing `/pricing`, template/header/footer marketing, dan SEO `robots.txt` serta `sitemap.xml` harus berada di modul `index`.

Dashboard privat tidak boleh berisi handler/template halaman marketing hanya untuk “mendukung” public route. Server static bersama tetap dikelola framework.

AC: AC-01, AC-02.

### FR-02 [Must] App hanya untuk pengguna login

Modul `app` hanya mendaftarkan halaman dashboard `/app` dan `/{username}/app`, keduanya tetap memvalidasi sesi. Pengunjung tanpa sesi yang membuka dashboard harus mempertahankan redirect ke `/login`; pengguna dengan sesi tetap dapat membuka dashboard.

AC: AC-03, AC-04.

### FR-03 [Must] Route existing tidak berubah tanpa keputusan baru

Pemindahan tidak boleh mengubah status, redirect, locale, cookie, metadata, atau URL yang sudah disetujui untuk route public dan private yang termasuk scope.

AC: AC-01, AC-03, AC-05.

### FR-04 [Must] Komponen bersama dibedakan secara eksplisit

Helper UI yang dipakai lintas modul, termasuk shell dan i18n yang saat ini diimpor dari app, tetap tersedia pada path yang ada dan tidak menambahkan route publik ke app. Komponen khusus landing berada di index; komponen khusus dashboard tetap di app.

AC: AC-06.

### FR-05 [Must] Registrasi dan build harus konsisten

Registrasi module, page mount, submodule pointer, dan route mount harus konsisten sehingga binary dapat menemukan `index` untuk public surface dan `app` untuk private surface tanpa route duplikat. Saat submodule index tidak tersedia, build generator tidak boleh menghasilkan import ke package yang hilang. Bundle React dashboard tetap dibangun melalui entrypoint app yang sudah ada; landing SSR tidak memerlukan bundle entrypoint terpisah kecuali inventory membuktikan sebaliknya.

AC: AC-07.

### FR-06 [Must] Fallback saat index private tidak tersedia

Jika submodule `index` tidak tersedia pada clone/build, guest yang membuka `/` atau `/pricing` diarahkan ke `/login`, sedangkan pengguna dengan sesi valid diarahkan ke `/app`. Dalam kondisi ini `/robots.txt` dan `/sitemap.xml` mengembalikan 404. Jika index tersedia, route public mempertahankan perilaku saat ini. Error saat validasi sesi tidak boleh disamarkan sebagai submodule yang hilang.

AC: AC-09, AC-10.

### NFR-01 [Must] Persetujuan eksplisit sebelum implementasi

Semua keputusan scope harus tercatat dan disetujui human sebelum implementasi. Status `Ready for approval` belum merupakan persetujuan.

AC: AC-08.

## 6. Data and technical constraints

- Routing Go Go 1.22+ `http.ServeMux` memakai access level yang sudah ada: public/private.
- Submodule index saat ini berisi root commit kosong pada `ba986f17b2074f71b62d53fee89675b59fe3efa9`.
- Prioritas route dan namespace `/{username}` tidak boleh berubah saat route dipindah.
- Sitemap saat ini bergantung pada catalog public module docs; pemindahan tidak boleh membuat sitemap kehilangan URL docs yang disetujui.
- Submodule index private boleh tidak di-checkout pada clone biasa; base Go build harus tetap berhasil tanpa package index.
- Perubahan ini lintas modul dan memerlukan spec approval sebelum implementasi.

## 7. Decisions and risks

### Fakta yang sudah terverifikasi

- Routing publik saat ini berpusat pada `/`, `/pricing`, `/robots.txt`, `/sitemap.xml`, dan static; semua didaftarkan melalui `mountRoutes` di modul app.
- `/app` dan `/{username}/app` adalah dashboard privat.
- Worktree sebelumnya mengubah nama module lama menjadi app dan menambahkan submodule index; evidence tersebut dipertahankan.

### Keputusan scope dari human (2026-12-15)

- `/docs` tetap dimiliki modul `docs`.
- `/login`, `/auth`, dan API autentikasi tetap dimiliki modul `auth`.
- Static server dan aset bersama tetap dikelola framework; file tetap di direktori root `static/`.
- `/health` tetap endpoint operasional framework, bukan route modul `app` atau `index`.
- Modul `index` memiliki `/sitemap.xml` dan tetap memasukkan URL docs dari catalog modul `docs`.
- Jika submodule `index` tidak tersedia, guest pada `/` dan `/pricing` dialihkan ke `/login`, pengguna dengan sesi valid dialihkan ke `/app`, sedangkan `/robots.txt` dan `/sitemap.xml` mengembalikan 404.

### Risiko

- **R1:** Pemindahan menyalin route atau meninggalkan route lama sehingga ada duplikasi/404.
- **R2:** Dashboard public leak terjadi jika route app tetap mounted sebagai public.
- **R3:** Pemindahan docs/login tanpa keputusan menggandakan atau memecah navigasi/auth.
- **R4:** Submodule index harus berisi commit yang dapat di-checkout dan gitlink parent harus menunjuk commit itu agar fresh clone dapat membangun kedua modul.
- **R5:** Fallback hanya boleh aktif saat index memang tidak terpasang; kegagalan package/module yang ada tidak boleh disalahartikan sebagai kondisi optional.
- **R6:** Route fallback dan route index tidak boleh terdaftar bersamaan sehingga menyebabkan panic duplicate pattern.

## 8. Acceptance criteria

### AC-01 (covers FR-01, FR-03)

Given scope public sudah disetujui,
When pengguna tamu membuka `/` dan `/pricing`,
Then response tetap 200/SSR public dan URL, locale, metadata, cookie, serta konten yang disetujui tetap tersedia; route tidak memerlukan sesi.

### AC-02 (covers FR-01)

Given public marketing surface telah dipindahkan,
When implementasi dimuat,
Then landing/pricing/template/header/footer/SEO hanya berasal dari source modul `index`, bukan dari dashboard app; static server tetap dimiliki framework.

### AC-03 (covers FR-02, FR-03)

Given permintaan tamu,
When tamu membuka `/app` atau `/{username}/app`,
Then request dialihkan ke `/login` seperti perilaku existing.

### AC-04 (covers FR-02)

Given pengguna login,
When membuka `/app` atau namespace `/{username}/app`,
Then dashboard app dan menu fitur tetap dapat dirender.

### AC-05 (covers FR-03)

Given public dan private routes disatukan dalam satu build,
When tes route dijalankan,
Then tidak ada 404 baru, redirect regresi, route duplikat, atau pencurian namespace `/{username}` atas route public yang sudah ada; `/health` tetap tersedia dari framework.

### AC-06 (covers FR-04)

Given komponen dipakai oleh lebih dari satu module,
When inventory dilakukan,
Then komponen tersebut diklasifikasikan sebagai shared atau dipindahkan/dicopy hanya berdasarkan keputusan eksplisit; tidak ada duplikasi helper yang secara diam-diam mengubah UI.

### AC-07 (covers FR-05)

Given build bersih,
When modul didaftarkan dan di-build,
Then `index` dan `app` terdaftar tanpa panic/duplicate name, bundle React dashboard tetap tersedia, dan halaman SSR public dapat dirender dari `index`.

### AC-08 (covers NFR-01)

Given scope decisions sudah dicatat tetapi spec belum disetujui secara eksplisit,
When implementasi hendak dimulai,
Then implementasi belum dimulai dan status spec tetap `Ready for approval`.

### AC-09 (covers FR-05, FR-06)

Given submodule `index` tidak di-checkout,
When generator module dan Go build dijalankan,
Then tidak ada import ke package `index` yang hilang, build berhasil, dan route fallback tersedia.

### AC-10 (covers FR-06)

Given submodule `index` tidak tersedia,
When guest atau pengguna dengan sesi valid membuka `/` atau `/pricing`,
Then guest dialihkan ke `/login`, pengguna dengan sesi valid dialihkan ke `/app`, dan `/robots.txt` serta `/sitemap.xml` mengembalikan 404. Ketika index tersedia, route tersebut mempertahankan respons public sebelumnya.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Implementasikan route, handler, template, SEO, dan tes landing/pricing di submodule index | — | AC-01, AC-02 |
| T2 | Pastikan app hanya mendaftarkan dashboard login; pindahkan health/static serving ke framework dan sediakan fallback saat index absen | — | AC-03, AC-04, AC-05, AC-09, AC-10 |
| T3 | Hubungkan sitemap index ke catalog docs dan jaga docs/auth tetap di modulnya | T1 | AC-05 |
| T4 | Sinkronkan registrasi, build entrypoint, shared UI boundaries; push source tervalidasi ke repo private index dan update gitlink parent | T1, T2, T3 | AC-06, AC-07 |
| T5 | Jalankan tes route, sitemap, auth redirect, frontend, build, dan smoke checks | T4 | AC-01–AC-10 |

## 10. Validation, rollout, and operations

Validasi minimal setelah approval:

- `go test ./internal/modules/index/... ./internal/modules/app/... ./internal/modules/auth/... ./internal/modules/docs/...`
- `go test ./tests/... ./internal/framework/...`
- Validasi build module/frontend yang digunakan repo (`make` atau script module/build yang relevan setelah inventory).
- Smoke: `/`, `/pricing`, `/robots.txt`, `/sitemap.xml`, `/app` tamu, `/{username}/app` tamu/login, `/login`, `/docs` bila docs tetap public.
- Uji build dan fallback pada checkout tanpa submodule index serta route public dengan index terpasang.
- Cek bundle/static 200, tidak ada route duplikat, dan submodule tidak memiliki perubahan bersih yang tak terencana.

Rollout harus mempertahankan route lama selama pemindahan; tidak ada cleanup implementasi atau staging tambahan sebelum build/review lulus.
