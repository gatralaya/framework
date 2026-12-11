---
title: Generator modul
description: Membuat scaffold modul fitur baru dengan generator bawaan.
section: Panduan
order: 2
---

## Gambaran umum

Gatra Framework memiliki generator yang membuat scaffold lengkap siap kolokasi pada
`internal/modules/<name>/`. Generator membuat backend Go, halaman React, key
lokalisasi, dan menghubungkan modul ke aplikasi.

## Penggunaan

```bash
make module name=<snake_case_name>
```

Perintah ini menjalankan `scripts/new-module.mjs`, lalu memformat berkas Go yang
dihasilkan dan `internal/framework/builtins/modules.go` dengan `gofmt`.

Anda juga dapat menjalankan skrip secara langsung:

```bash
bun scripts/new-module.mjs <snake_case_name>
```

Nama harus memakai `snake_case` (huruf kecil, digit, dan underscore) serta tidak
boleh menggunakan nama reserved: `index`, `framework`, `app`, `api`, `static`.
Perintah gagal jika `internal/modules/<name>/` sudah ada.

## Apa yang dihasilkan

```text
internal/modules/<name>/
  module.go              # registrasi otomatis init() + Register()
  model.go               # tipe entitas dan request
  repository.go          # migrasi dan query SQLite
  service.go             # logika bisnis
  handler.go             # handler HTTP (halaman + JSON API)
  routes.go              # deklarasi route
  pages.go               # parser template halaman SSR embedded
  service_test.go        # tes unit awal
  package.json           # skrip build frontend
  view/
    api.ts               # klien API bertipe
    App.tsx              # komponen halaman React
    components/entry.tsx # entrypoint hydration
    pages/index.gohtml   # shell SSR
```

Modul yang dihasilkan mengikuti konvensi yang sama seperti modul yang ditulis
manual:

- `func init()` memanggil `framework.RegisterModuleNamed("<name>", Register)`
  untuk registrasi otomatis dengan nama status lifecycle yang stabil.
- `Register()` menjalankan migrasi, menghubungkan repository → service →
  handler, mendaftarkan item menu, dan memasang route.
- Route halaman (`GET /<name>`) publik pada tingkat router dan redirect ke
  `/login` saat tidak ada session; route `/api/<name>` (GET/POST serta
  PATCH/DELETE menurut ID) membutuhkan session autentikasi (`AccessPrivate`).
- Shell SSR menyertakan payload initial data dan skeleton yang geometri-nya
  cocok dengan layout yang telah di-hydrate.

## Pengaitan otomatis

Generator juga memperbarui titik integrasi seluruh proyek:

- Menambahkan blank import untuk modul baru pada
  `internal/framework/builtins/modules.go`, agar `init()` berjalan. Modul yang
  dihasilkan mengimpor `internal/framework/core` untuk menghindari siklus import.
- Menambahkan key lokalisasi menu dan halaman/API pada `locales/id.json` serta
  `locales/en.json` (key yang sudah ada tidak ditimpa).

## Manual modul bilingual

Generator belum membuat dokumentasi pengguna. Setelah scaffold dibuat,
tambahkan `internal/modules/<name>/manual/id/manual.md` dan
`internal/modules/<name>/manual/en/manual.md`, lalu perbarui keduanya saat
perilaku modul yang terlihat pengguna berubah. Ikuti
`.opencode/skills/module-manual/SKILL.md`.

## Setelah generate

Pasang dependensi (diperlukan oleh `package.json` modul baru dalam workspace),
lalu jalankan quality gate:

```bash
bun install
make lint
make test
```

Kode yang dihasilkan adalah titik awal. Ganti nama field, sesuaikan tingkat
akses route, dan perluas repository/service/handler agar cocok dengan fitur,
sambil mempertahankan konvensi kolokasi dan i18n yang dijelaskan pada
[Modul](./modules).
