---
title: Struktur proyek
description: Lokasi kode aplikasi, framework, dan fitur.
section: Memulai
order: 3
---

## Direktori tingkat atas

```text
.
├── cmd/
│   └── gatra/
│       └── main.go
├── internal/
│   ├── components/
│   ├── framework/
│   └── modules/
├── locales/
│   ├── en.json
│   └── id.json
└── static/
```

`cmd/gatra/main.go` menjalankan facade `internal/framework/`. Facade ini
mengimpor registry modul bawaan di `internal/framework/builtins/`, sedangkan
implementasi runtime bersama berada di `internal/framework/core/`; modul fitur
bergantung pada package core tersebut untuk menghindari siklus import.
`internal/components/` berisi primitif UI React/TypeScript yang dapat dipakai
ulang, dan `internal/modules/` berisi modul fitur beserta view-nya. Hasilnya
adalah satu proses Go dan satu binary yang dapat di-deploy.

## Tata letak modul fitur

```text
internal/modules/<name>/
├── handler.go
├── model.go
├── module.go
├── repository.go
├── routes.go
├── service.go
├── package.json
└── view/
    ├── App.tsx
    ├── api.ts
    ├── components/
    │   └── *.tsx
    ├── entry.tsx
    └── pages/
        └── *.gohtml
```

Tidak semua modul membutuhkan setiap berkas. Konvensi ini menjaga kode backend,
wrapper halaman SSR, dan UI interaktif tetap dekat dengan fitur yang
diimplementasikan.

## Alur request

Permintaan API melewati handler modul menuju service dan repository, yang
menggunakan database SQLite bersama. Permintaan halaman merender template HTML
Go untuk respons awal; React melakukan hydration pada halaman untuk menambah
interaksi sisi klien.

Gunakan `internal/framework/` untuk perilaku runtime bersama dan
`internal/components/` untuk primitif UI yang dipakai lintas modul. Pertahankan
perilaku khusus fitur pada modul pemiliknya daripada menambahkan abstraksi
bersama terlalu dini.

## Penyimpanan SQLite

Database dibuka oleh `internal/framework/core/database.go`. Konfigurasi
`busy_timeout`, foreign-key, dan transaction lock disematkan pada DSN sehingga
tetap aktif pada setiap koneksi yang dibuat oleh pool. Database `:memory:`
tetap memakai satu koneksi.

Modul fitur menggunakan `internal/framework/collectionstore/` untuk skema dan
data koleksi. Penambahan atau penghapusan field bersifat atomik bersama indeks
yang terkait. Pembacaan schema selalu mengambil definisi aktual dari SQLite,
sehingga perubahan DDL dari Store atau pool lain dalam proses yang sama tidak
dipertahankan sebagai cache lama.
