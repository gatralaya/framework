---
title: Pendahuluan
description: Apa itu Gatra Framework dan cara kerja arsitektur modular monolith-nya.
section: Memulai
order: 1
---

## Apa itu Gatra Framework?

Gatra Framework adalah framework fullstack yang dibangun dengan Go, React, dan TypeScript.
Gatra Framework menerapkan **kolokasi**: backend dan frontend suatu fitur hidup bersama di
`internal/modules/<name>/`.

Aplikasi ini adalah **modular monolith**. Semua modul digabungkan ke satu proses
Go dan satu binary. Database utama menyimpan akun dan data kontrol aplikasi,
sedangkan data tenant tiap pengguna disimpan dalam file database SQLite
tersendiri. Modul memberi batas logis pada codebase; modul bukan layanan yang
dideploy terpisah.

## Masalah yang diselesaikan

Pada MVC tradisional, kode dipisah berdasarkan lapisan teknis global seperti `controllers/`, `models/`, `views/`, `routes/`, dan `services/`. Menambah satu fitur seperti *invoices* berarti membuka dan mengubah banyak folder sekaligus. Saat fitur masih sedikit, pola ini masih bisa diikuti. Saat fitur bertambah menjadi puluhan atau ratusan, konteks satu fitur tersebar, perubahan sulit dilacak, dan risiko melewatkan bagian terkait ikut meningkat.

Gatra Framework menyelesaikan masalah ini dengan kolokasi berbasis modul: route, handler, akses data, UI, dan aset fitur yang sama ditempatkan dalam satu direktori modul.

| Saat menambah fitur | MVC tradisional | Gatra (kolokasi modul) |
| --- | --- | --- |
| Lokasi kode | Tersebar di banyak folder lapisan teknis | Terkumpul di `internal/modules/<fitur>/` |
| 1 fitur | Masih mudah diikuti | Mudah diikuti |
| Ratusan fitur | Konteks fitur sulit ditemukan dan diubah | Batas fitur tetap jelas per modul |
| Dampak perubahan | Perlu melompat antar lapisan global | Perubahan terfokus di modul terkait |

## Mengapa SQLite?

SQLite dipilih agar aplikasi mudah dipasang dan dioperasikan: tidak perlu
menyiapkan atau menjalankan server database terpisah. Aplikasi dapat dijalankan
sebagai satu binary, dengan database utama untuk data kontrol dan file SQLite
terpisah untuk data tenant setiap pengguna. Ini mengurangi komponen yang perlu
dikonfigurasi, dipantau, dan dipelihara, serta membuat deployment dan pemindahan
data lebih sederhana.

SQLite juga ringan, sudah matang, dan mendukung transaksi, sehingga cocok untuk
aplikasi yang berjalan sebagai satu instance dengan kebutuhan tulis yang wajar.
Pilihan ini bukan berarti data tertanam di binary: database utama dan semua file
database pengguna tetap perlu dipertahankan dan dicadangkan. Untuk beban tulis
tinggi, gunakan sumber daya instance secara proporsional dan pantau kapasitas
disk serta antrian transaksi. Pemisahan database per pengguna membatasi pertumbuhan
data dan beban tulis antar-tenant.

## Mengapa kolokasi?

Kolokasi berarti kode yang berubah karena alasan yang sama diletakkan berdekatan. Dalam Gatra Framework, satu modul fitur menjadi unit kerja utama, bukan lapisan teknis global.

Isi tipikal satu modul fitur ada di `internal/modules/<fitur>/`:

- `routes.go` — mendaftarkan endpoint HTTP/JSON fitur.
- `handler.go` / `service.go` — menangani request dan aturan bisnis fitur.
- `repository.go` / `model.go` — akses data dan bentuk data fitur.
- `pages.go` dan template SSR (opsional) — halaman publik/view detail yang butuh crawlability atau SEO.
- `view/` — UI React/TypeScript untuk layar manajemen (SPA).
- `*_test.go` — pengujian perilaku fitur di dekat implementasinya.

Contoh nyata: modul `internal/modules/tasks/` berisi route, handler, service, repository, model, attachment/comment, proyeksi status/burndown, view React, dan tesnya dalam satu direktori modul. Saat perilaku tasks berubah, developer mencari konteksnya dari modul ini, bukan berpindah ke folder `controllers/`, `services/`, atau `views/` global.

Kolokasi ini **bukan** berarti semua kode aplikasi masuk ke modul fitur. Batasnya tetap ada:

- `internal/framework/` untuk runtime/lintas-modul (router, auth, config, database, rendering, registry).
- `internal/components/` untuk primitif UI yang dapat dipakai ulang lintas modul.
- `cmd/gatra` untuk komposisi aplikasi dan import modul yang diregistrasikan.

Layar CRUD/manajemen yang memerlukan autentikasi tetap berupa SPA yang didukung JSON API. Halaman publik yang perlu crawlability/SEO dapat memakai SSR `.gohtml` di modul yang sama. Dengan begitu, batas fitur jelas, tetapi pilihan delivery (SPA atau SSR) tetap sesuai kebutuhan halaman.

## Gambaran arsitektur

```mermaid
flowchart TD
    Browser["Browser"] --> Manage["SPA manajemen"]
    Browser --> Public["Detail publik"]

    subgraph Runtime["Gatra Framework"]
        Manage --> API["JSON API"]
        API --> Core["Handler + Service"]
        Core --> Repository["Repository"]
        Public --> SSR["SSR .gohtml"]
    end

    Repository --> Tenant[("SQLite per pengguna")]
    Auth["Data kontrol"] --> Main[("SQLite utama")]
    Modules["Modul terdaftar"] -.-> Runtime
    SSR --> Browser
```

Modul melakukan registrasi melalui `framework.RegisterModule` dan di-import oleh
`cmd/gatra`. Urutan import modul juga menentukan prioritas route. Pendekatan ini
menjaga deployment tetap sederhana sambil mempertahankan batas kode berorientasi
fitur; pendekatan ini tidak menjadikan modul sebagai layanan yang dapat diskalakan
secara independen.

## Trade-off

Kolokasi menjaga pekerjaan fitur sehari-hari tetap terfokus, tetapi modul yang
sangat besar tetap dapat membutuhkan organisasi internal yang sengaja dirancang.
Build frontend memakai Bun dan esbuild, jadi kontributor membutuhkan Bun selain
Go.

## Langkah berikutnya

Gunakan [Mulai cepat](quickstart) untuk menjalankan Gatra Framework secara lokal, lalu baca
[Struktur proyek](project-structure) dan [Modul](modules) untuk mengetahui
lokasi kode dan cara modul disusun.
