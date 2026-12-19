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

Satu modul fitur memiliki route, handler, akses data, UI React, dan template SSR
opsional untuk halaman publik. Layar CRUD/manajemen yang memerlukan autentikasi
adalah SPA yang didukung JSON API; halaman view/detail publik dapat memakai SSR
saat dibutuhkan crawlability atau SEO. Menyatukan bagian-bagian ini membuat fitur
lebih mudah ditemukan dan diubah tanpa menyebarkan implementasinya ke lapisan
teknis global. Kode runtime lintas-layanan ditempatkan di `internal/framework/`,
sedangkan primitif UI yang dapat dipakai ulang ditempatkan di
`internal/components/`.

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
