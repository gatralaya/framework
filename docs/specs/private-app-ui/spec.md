# Orkestrasi UI Privat Modular di App — Specification

**Status:** Approved  
**Owner/approver:** Human approver  
**Updated:** 2026-12-16  
**Approved:** 2026-12-16 by human approver
**Related:** Permintaan konsolidasi UI privat; [integrasi modul privat](../private-module-integration/spec.md)

## 1. Problem and context

Pengguna yang login saat ini membuka halaman fitur melalui route dan frontend entry terpisah per modul. Shell bersama `AppShell` sudah berada di modul app dan dipakai oleh beberapa halaman, tetapi tiap modul masih menjalankan frontend-nya sendiri. Pengguna menginginkan satu pengalaman SPA yang diorkestrasi App, tanpa memindahkan kepemilikan halaman dari module domain.

Fakta yang sudah diperiksa:

- [shell.tsx](../../../internal/modules/app/view/shell.tsx) menyediakan `AppShell` dan `SiteShell`; halaman fitur sudah mengimpor shell tersebut.
- [tasks/module.go](../../../internal/modules/tasks/module.go) mendaftarkan menu fitur, sedangkan [tasks/routes.go](../../../internal/modules/tasks/routes.go) memasang route halaman dan API dalam module yang sama.
- [tasks/view/api.ts](../../../internal/modules/tasks/view/api.ts) menyimpan client TypeScript yang memanggil API module.
- [modules.mjs](../../../scripts/modules.mjs) dan [build-modules.mjs](../../../scripts/build-modules.mjs) saat ini menemukan dan membangun entry frontend tiap module secara terpisah.
- Source `admin` dan `usage` berada di submodule privat `internal/private`; integrasi privat bersifat opsional pada checkout host.

Source halaman, komponen domain, tes UI, dan client API TypeScript tetap berada di module pemiliknya. App menjadi pemilik shell, router, dan registry frontend: ia memilih dan menampilkan kontribusi UI module sesuai URL. Kontrak integrasi harus satu arah agar module tidak mengimpor balik router/shell App. Pengalaman CRUD disamakan melalui komponen dan konvensi UI bersama, bukan dengan memindahkan semua halaman ke App.

## 2. Goals and success measures

- Semua halaman yang mensyaratkan login berjalan di dalam satu SPA App dengan shell/navigasi yang konsisten, sementara source halaman tetap berada di module masing-masing.
- URL halaman fitur saat ini tetap sama agar tautan langsung dan referensi pengguna tetap berlaku.
- Endpoint, implementasi API backend, client API TypeScript, dan halaman frontend tetap berada di module pemilik domain.
- Halaman privat dapat dibuka langsung, di-refresh, dan dinavigasikan dengan Back/Forward tanpa kehilangan route atau state URL yang sudah ada.
- UI privat `admin`/`usage` tetap berada di module privat masing-masing dan ikut SPA yang sama bila submodule privat tersedia.

## 3. Scope and non-goals

**In scope**

- Pemusatan shell, router, dan registry frontend di `internal/modules/app/view`.
- Source halaman React, state presentasi, form CRUD, tes UI, dan client API TypeScript tetap di module domain masing-masing: `internal/modules/<module>/view` atau `internal/private/<module>/view`.
- Kontrak kontribusi frontend module yang dapat ditemukan/dimuat oleh SPA App tanpa mengubah ownership API atau UI domain.
- Penggunaan pola bersama untuk list, create/edit, dialog/form, loading/error/empty state, dan navigasi.
- Route server untuk halaman privat yang menyajikan bootstrap SPA; tiap URL fitur tetap dapat diakses langsung.
- Penyesuaian build/discovery agar App mengorkestrasi kontribusi frontend module; module dapat menghasilkan lazy chunk, tetapi tidak menjalankan shell/SPA mandiri untuk halaman privat.
- Penyesuaian halaman server yang ada agar URL lama memulai SPA App.

**Termasuk halaman yang sudah teridentifikasi:** dashboard app, tasks, workspaces, sprints, plan, insights, admin, dan usage, serta halaman lain yang secara nyata mensyaratkan sesi.

**Out of scope**

- Perubahan URL halaman atau endpoint API, kontrak request/response, otorisasi, data, dan aturan bisnis.
- Pemindahan handler, route, service, repository, atau operasi API backend dari module pemiliknya.
- Pemindahan halaman atau client API TypeScript module ke `internal/modules/app` atau `internal/private/app`.
- Halaman login/auth, landing/pricing, dan dokumentasi publik.
- Memaksa semua domain memakai field, alur kerja, atau layout form yang identik bila kebutuhan domain berbeda.
- Perubahan desain di luar pengalaman pengguna yang login.

## 4. Actors and workflows

- **Pengguna login:** membuka URL fitur yang ada, menggunakan navigasi App, melakukan CRUD, dan dapat menyalin atau membuka ulang URL tersebut.
- **Pengunjung tanpa sesi:** tetap diarahkan ke login saat membuka halaman privat; tidak menerima data privat dari bootstrap maupun API.
- **Browser SPA:** memuat bootstrap halaman, memilih fitur berdasarkan URL, menavigasi route internal tanpa full-page reload, serta menangani Back/Forward.
- **Module domain:** menyediakan API, client API TypeScript, dan kontribusi halaman frontend domainnya; module mendaftarkan metadata menu/visibilitas yang digunakan App.
- **Build host:** menggabungkan UI publik dan kontribusi UI privat yang tersedia ke entry SPA App, tanpa mewajibkan submodule privat pada build publik.

## 5. Requirements

### FR-01 [Must] Pertahankan ownership halaman pada module

Source React untuk halaman, komponen domain, state UI, tes UI, dan client API TypeScript harus tetap berada di module pemilik fitur. Module privat `admin`/`usage` tetap berada di `internal/private/admin` dan `internal/private/usage`. App tidak menyalin atau memiliki ulang implementasi halaman domain.

**Covers:** AC-01, AC-06.

### FR-02 [Must] App mengorkestrasi kontribusi UI module

App harus menyediakan satu shell, router, dan kontrak registry/manifest frontend yang menerima kontribusi route dan komponen dari module. App memilih serta merender kontribusi sesuai URL. Navigasi antarhalaman privat berlangsung dalam satu SPA dan mendukung `popstate`. Detail kontrak harus mencegah circular dependency: module boleh memakai komponen bersama yang netral, tetapi tidak boleh mengimpor router atau shell App yang mengimpor balik kontribusi module tersebut.

Module boleh memiliki entrypoint dan kode frontend sendiri serta dapat dibangun menjadi chunk terpisah/lazy-loaded. Entry tersebut tidak boleh membuat shell atau siklus aplikasi privat yang berdiri sendiri.

**Covers:** AC-02, AC-03.

### FR-03 [Must] Sajikan halaman privat sebagai SPA dan pertahankan URL

Semua URL halaman privat yang sudah ada, termasuk namespace pengguna, query, dan hash yang bermakna, harus tetap valid. Server harus merespons URL tersebut dengan HTML bootstrap App; konten UI fitur dirender oleh SPA, bukan SSR konten React. Direct load dan refresh tidak boleh menghasilkan 404 atau mengubah pengguna ke route fitur lain. Tamu tetap mengikuti perilaku redirect login yang berlaku.

**Covers:** AC-02, AC-05.

### FR-04 [Must] Pertahankan kepemilikan API backend dan client

Route, handler, service, repository, otorisasi, kontrak API backend, dan client API TypeScript tetap dimiliki module domain masing-masing. URL, metode, payload, status/error, kredensial sesi, dan pemeriksaan akses endpoint tidak berubah akibat orkestrasi frontend.

**Covers:** AC-04, AC-05.

### FR-05 [Must] Terapkan shell dan pola CRUD bersama

App harus membungkus kontribusi halaman dengan satu `AppShell` bersama—tanpa shell/sidebar/header duplikat. Pola interaksi CRUD yang sejenis harus memakai komponen bersama dari lokasi netral atau kontrak UX bersama untuk hierarki halaman, aksi, form create/edit, state loading/error/empty, serta aksesibilitas. Perbedaan khusus domain tetap diperbolehkan dan harus tetap mempertahankan fungsi yang ada.

**Covers:** AC-01, AC-07.

### FR-06 [Must] Pertahankan registrasi menu module

Module tetap dapat mendaftarkan item menu, submenu, label, dan endpoint visibilitasnya. App mengonsumsi metadata tersebut untuk navigasi bersama. Item yang dibatasi owner/permission tidak boleh tampil hanya karena UI telah dipindahkan.

**Covers:** AC-01, AC-05.

### FR-07 [Must] Pertahankan batas dan opsionalitas UI privat

Source UI, client API, dan kontribusi frontend `admin`/`usage` tetap berada di module privat masing-masing dalam `internal/private`. Saat submodule privat tersedia, App mengorkestrasi fitur tersebut ke SPA bersama dan mempertahankan visibilitas serta aksesnya. Saat submodule tidak tersedia, build publik tidak boleh gagal karena import atau file privat yang hilang.

**Covers:** AC-06, AC-08.

### NFR-01 [Must] Aman untuk halaman dan API privat

Penyajian bootstrap halaman privat harus memeriksa sesi sebelum mengirim data pengguna; setiap API tetap menjalankan autentikasi dan otorisasi server-side. Proteksi UI/client-side tidak boleh menjadi pengganti kontrol akses backend.

**Covers:** AC-05.

### NFR-02 [Must] Kompatibel dengan navigasi browser

Route privat harus mendukung direct load, refresh, URL yang dapat dibagikan, Back/Forward, dan query yang menjadi state tampilan (misalnya view/filter yang sudah ada).

**Covers:** AC-02, AC-03.

## 6. Data, interfaces, and constraints

- URL halaman dan endpoint API yang sudah ada tetap menjadi kontrak kompatibilitas.
- API module tetap mounted di namespace pengguna yang berlaku, misalnya `/{username}/api/<domain>`.
- Client API TypeScript tetap berada di module domain dan dapat dipakai halaman module tanpa dependency balik ke App.
- Kontrak frontend module (route, komponen halaman, metadata shell yang diperlukan) harus dapat dikonsumsi App tanpa memaksa module mengimpor App. Detail format registry/manifest ditentukan saat implementasi, mengikuti batas dependency satu arah.
- Route server halaman privat harus tetap berada pada dispatcher Go yang dapat menangani URL lama. Backend route yang lebih spesifik (terutama API) harus tetap menangani request API dan tidak tertangkap sebagai halaman SPA.
- Metadata menu tetap berasal dari registrasi module; sumber otorisasi tetap server.
- Entry frontend module boleh tetap ada sebagai kontribusi/chunk, tetapi bootstrap, shell, dan navigasi privat hanya dimiliki SPA App. Entry auth/login dan dokumentasi publik tetap terpisah.
- Integrasi `internal/private` harus tetap opsional sebagaimana dijelaskan dalam [spec integrasi modul privat](../private-module-integration/spec.md).

## 7. Decisions, assumptions, risks, and open questions

**Keputusan pengguna yang dicatat (2026-12-16):**

- URL halaman lama dipertahankan; halaman berperilaku seperti halaman web yang dapat dibuka langsung, tetapi UI fitur dirender oleh SPA, bukan SSR konten React.
- Scope mencakup semua UI yang memerlukan login, termasuk `admin` dan `usage`.
- Halaman, komponen domain, tes UI, dan client API TypeScript tetap berada di module pemiliknya; client API backend Go tetap di module yang sama.
- App di `internal/modules/app` menyediakan shell/router/registry dan mengorkestrasi kontribusi UI module; App tidak memiliki ulang halaman domain.
- UI privat `admin`/`usage` tetap di `internal/private/admin` dan `internal/private/usage`, bukan dipindahkan ke `internal/private/app`.
- Keputusan terakhir mengenai client API TypeScript (2026-12-16) menggantikan pilihan sebelumnya untuk memusatkannya di App.

**Asumsi:** URL halaman yang dipertahankan mencakup semua halaman privat yang terdaftar ketika inventory route dilakukan pada implementasi; query/hash yang sudah dipakai untuk state tampilan tetap didukung.

**Risiko dan mitigasi:**

- **R1 — Direct load/refresh gagal:** routing SPA baru hanya bekerja dari navigasi internal. Mitigasi: route server menyajikan bootstrap pada setiap URL lama dan tes HTTP direct-load/refresh.
- **R2 — Batas route API tertangkap sebagai halaman SPA:** mitigasi: route API yang ada harus tetap menang, diuji dengan request API nyata.
- **R3 — Kebocoran source privat:** mitigasi: semua UI/client API admin/usage tetap berada pada submodule privat, dengan build publik dan privat diuji terpisah.
- **R4 — Regresi izin/visibilitas:** mitigasi: pertahankan pemeriksaan sesi server dan metadata `RegisterMenu`/visibility endpoint; uji kasus tanpa sesi dan owner-only.
- **R5 — Konsistensi hanya kosmetik:** mitigasi: kriteria UX menguji alur create/edit dan state UI representatif, bukan hanya keberadaan shell yang sama.
- **R6 — Circular dependency App ↔ module:** mitigasi: tetapkan kontrak kontribusi satu arah dan tempatkan komponen frontend bersama pada package netral, bukan mengimpor App dari halaman module.

**Open questions:** Tidak ada keputusan produk terbuka yang menghalangi review spek. Inventory route lengkap dan pembagian file spesifik dilakukan sebagai Task T1 sebelum migrasi.

## 8. Acceptance criteria

### AC-01 (covers FR-01, FR-02, FR-05, FR-06)

**Given** kontribusi frontend suatu module terdaftar dan pengguna sudah login, **when** App membuka route fitur tersebut, **then** halaman dirender dari source module pemiliknya di dalam satu shell App tanpa sidebar/header shell ganda; item navigasi mengikuti metadata dan visibilitas module.

### AC-02 (covers FR-02, FR-03, NFR-02)

**Given** salah satu URL privat lama, termasuk URL dengan query yang dipakai sebagai state tampilan, **when** dibuka langsung atau di-refresh, **then** server mengirim bootstrap App yang valid dan SPA menampilkan fitur serta state yang sesuai pada URL tersebut.

### AC-03 (covers FR-02, NFR-02)

**Given** pengguna berpindah antarfitur privat melalui tautan internal, **when** navigasi berlangsung, **then** halaman berpindah tanpa full-page reload; tombol Back dan Forward memulihkan route dan state URL yang sesuai.

### AC-04 (covers FR-04)

**Given** halaman module melakukan operasi API, **when** operasi dijalankan, **then** client TypeScript di module yang sama memanggil endpoint backend module pemiliknya dengan kredensial sesi; URL, metode, payload, dan bentuk respons tetap sama.

### AC-05 (covers FR-03, FR-04, FR-07, NFR-01)

**Given** request halaman atau API privat tanpa sesi/otorisasi, **when** request diproses, **then** perilaku redirect/401/403 yang berlaku tetap dipertahankan; bootstrap tidak membocorkan data privat dan API tetap menolak akses yang tidak sah.

### AC-06 (covers FR-01, FR-07)

**Given** submodule privat tersedia, **when** build dijalankan, **then** source UI/client API admin dan usage tetap berasal dari module privat masing-masing dan App mengorkestrasikannya dalam SPA bersama. **Given** submodule privat tidak tersedia, **when** build publik dijalankan, **then** build tidak gagal karena dependensi privat dan route privat yang tidak terpasang tidak disajikan sebagai fitur yang tersedia.

### AC-07 (covers FR-06)

**Given** alur CRUD representatif dari sedikitnya dua domain, **when** pengguna membuat dan mengedit item, **then** aksi, hierarki form, penyajian loading/error/empty, perilaku keyboard/focus, dan cara menyimpan/membatalkan konsisten pada pola bersama; field dan aturan validasi tetap sesuai domain.

### AC-08 (covers FR-02, FR-07)

**Given** build frontend dengan submodule privat tersedia dan tidak tersedia, **when** build/test frontend dijalankan pada kedua konfigurasi, **then** App dan setiap kontribusi frontend module yang tersedia terbangun dengan satu runtime/shell SPA privat; chunk per-module boleh dihasilkan, tetapi tidak boleh menginisialisasi SPA/shell privat mandiri. Entry auth/login dan dokumentasi publik tetap berfungsi.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Inventarisasi semua halaman privat, URL, query/hash, API client, bundle, guard sesi, menu, dan status public/private; tetapkan kontrak kontribusi frontend satu arah. | — | AC-01–AC-06 |
| T2 | Buat router/entry SPA App dan bootstrap server untuk semua URL halaman privat lama; App mengonsumsi kontribusi module serta mempertahankan guard, namespace, menu, deep-link, dan Back/Forward. | T1 | AC-01–AC-03, AC-05 |
| T3 | Integrasikan UI module publik dari lokasi asalnya ke registry/contract App; pertahankan API client di module dan terapkan pola shell/CRUD bersama tanpa mengubah API backend. | T1, T2 | AC-01, AC-04, AC-07 |
| T4 | Integrasikan kontribusi UI `admin`/`usage` dari module privat masing-masing ke SPA; pertahankan build saat submodule privat absen. | T2 | AC-01, AC-04, AC-06, AC-08 |
| T5 | Hapus bootstrap/shell SPA mandiri per fitur yang tidak lagi dipakai; perbarui build discovery, route bootstrap, dan tes lintas module. | T3, T4 | AC-02–AC-08 |
| T6 | Jalankan validasi penuh termasuk tes browser/API dengan dan tanpa submodule privat; periksa semua URL dan izin hasil migrasi. | T5 | AC-01–AC-08 |

## 10. Validation, rollout, and operations

Validasi implementasi setelah persetujuan:

- Jalankan tes Go terfokus untuk app serta setiap module yang mempertahankan API, route, dan guard halaman; jalankan E2E dengan server nyata untuk direct load, refresh, redirect login, operasi API, dan akses lintas pengguna.
- Jalankan `bun run build`, `bun run tsc --noEmit`, `bun run vitest run`, dan lint frontend sesuai scripts repo.
- Jalankan build/test pada konfigurasi yang menyediakan `internal/private` dan fixture/checkout yang tidak menyediakan submodule tersebut; jangan menghapus submodule aktif dari worktree hanya untuk pengujian.
- Verifikasi semua URL lama, query, direct load, refresh, Back/Forward, state loading/error/empty, create/edit pada setidaknya dua domain, dan navigasi mobile/desktop.
- Verifikasi endpoint, metode, payload, status/error, otorisasi, serta kepemilikan Go/TypeScript API client tetap di module domain; periksa bahwa module UI terintegrasi dengan satu shell/router SPA App, bukan shell privat per-module.
- Perbarui dokumentasi langsung terkait cara menambah halaman privat baru ke app dan mendaftarkan API/menu pada module domain.

Rollout dilakukan sebagai satu perubahan yang kompatibel terhadap URL: semua route lama beralih menyajikan bootstrap SPA, API dan UI tetap dimiliki module domain, serta App mengorkestrasi kontribusi frontend yang terdaftar. Spek ini **belum merupakan persetujuan implementasi**; pekerjaan mayor baru dimulai setelah approval eksplisit atas spek ini.
