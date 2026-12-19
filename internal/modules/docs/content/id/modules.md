---
title: Modul
description: Membuat, mendaftarkan, dan membangun modul fitur.
section: Panduan
order: 1
---

## Batas modul

Modul adalah paket berorientasi fitur di bawah `internal/modules/<name>/`. Sebuah
modul dapat memiliki model, repository, service, handler, route, UI React, dan
template SSR opsional untuk halaman publik. Layar CRUD/manajemen yang memerlukan
autentikasi adalah SPA yang didukung JSON API. Modul berjalan dalam proses yang
sama dan berbagi runtime framework; modul bukan layanan independen.

## Registrasi

Setiap modul mendaftarkan dirinya sendiri saat inisialisasi:

```go
func init() {
    framework.RegisterModule(Register)
}
```

Package modul mengimpor `internal/framework/core` (nama package Go-nya tetap
`framework`) untuk mendaftar dan memakai API runtime. Agar modul bawaan masuk
ke server, tambahkan blank import di
`internal/framework/builtins/modules.go`; facade `internal/framework`
mengimpor registry tersebut, sehingga `cmd/gatra/main.go` cukup mengimpor
facade. Modul mendaftar saat inisialisasi package, dan urutan registrasi dapat
memengaruhi prioritas route.

## Route

Deklarasikan route di `routes.go` dan kembalikan `[]framework.Route`. Gunakan
`framework.AccessPublic` untuk route publik dan `framework.AccessPrivate` untuk
route yang membutuhkan session. Route masuk manajemen menyajikan shell SPA;
route API mengembalikan JSON yang dilindungi. Route view/detail publik dapat
merender SSR saat dibutuhkan crawlability atau SEO.

Modul privat memakai namespace pengguna pada route halaman dan API:
`/{username}/...` dan `/{username}/api/...`. Namespace memudahkan navigasi,
bookmark, dan pemisahan URL antar akun; otorisasi tetap divalidasi oleh sesi
serta batas data workspace/tenant, bukan dari nama username saja.

## Shell aplikasi dan komposisi frontend

Dashboard privat `/app` adalah shell SPA bersama dengan sidebar, header,
workspace picker, dan panel kontrol kanan. Modul fitur tidak membuat shell
aplikasi sendiri; setiap modul menyediakan kontribusi route privat yang lazily
memuat bundle React, skeleton loading, serta panel manual bila tersedia.
Registry modul hasil build menggabungkan kontribusi tersebut ke router klien
tunggal, sehingga navigasi di antara modul tidak perlu full-page navigation.

Route halaman yang tidak memuat data privat dapat memakai `AccessPublic` agar
kode dapat menampilkan redirect atau validasi sesi. Endpoint mutasi dan pembacaan
data tetap memakai `AccessPrivate`.

## Pencarian build frontend

Simpan kode React/TypeScript dan template halaman publik opsional pada direktori
`view/` modul. Jika modul memiliki bundle frontend, tambahkan skrip `build`
pada `package.json`-nya. `bun run build` pada root akan menemukan dan membangun
modul tersebut secara otomatis.

## Manual modul bilingual

Setiap modul memiliki manual untuk pengguna atau operator dalam dua bahasa:
`internal/modules/<name>/manual/id/manual.md` dan
`internal/modules/<name>/manual/en/manual.md`. Buat keduanya saat menambahkan
modul dan jaga sinkronisasinya setiap kali perilaku, alur kerja, izin,
navigasi, atau konfigurasi yang terlihat pengguna berubah. Manual menjelaskan
cara menggunakan atau mengoperasikan modul, bukan mengulang detail implementasi.

Untuk modul yang menampilkan manual di UI, muat file Markdown sesuai bahasa
yang dipilih dan tampilkan di panel manual modul. Ikuti
`.opencode/skills/module-manual/SKILL.md` untuk alur penulisan dan sinkronisasi.

Struktur modul yang menyediakan manual UI juga dapat menyertakan:

```text
internal/modules/<name>/
├── view/
│   ├── private-app.tsx
│   └── components/<Name>Manual.tsx
└── manual/
    ├── id/manual.md
    └── en/manual.md
```

## Pekerjaan latar belakang

Beberapa fitur membutuhkan pekerjaan di luar jalur request. Gatra Framework menyediakan
modul runtime opsional untuk antrean job persisten, penjadwalan interval, dan
pengiriman email. Modul-modul itu tetap tidak aktif—tanpa goroutine atau
koneksi jaringan—hingga diaktifkan. Lihat [Job](job), [Scheduler](scheduler),
dan [Mailer](mailer) ketika fitur membutuhkan pekerjaan asynchronous atau
terjadwal. Untuk contoh end-to-end dalam modul fitur, lihat
[Contoh penggunaan di modul](module-usage).

## Konvensi

- Pertahankan kode khusus fitur di dalam modulnya; gunakan
  `internal/framework/` untuk perilaku runtime lintas-fitur dan
  `internal/components/` untuk UI bersama.
- Letakkan teks yang dilihat pengguna pada `locales/id.json` dan
  `locales/en.json`.
- Bangun layar CRUD/manajemen autentikasi sebagai SPA yang didukung JSON API
  terlindungi; gunakan SSR secara selektif untuk URL view/detail publik yang
  membutuhkan crawlability atau SEO.
- Tambahkan tes terfokus dan jalankan `make lint` serta `make test` sebelum merge.

Lihat `internal/modules/tasks/` untuk contoh backend dan UI, serta
`internal/modules/auth/` untuk route yang sadar session dan integrasi dengan
`/app`.
