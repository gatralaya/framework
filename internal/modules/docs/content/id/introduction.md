---
title: Pendahuluan
description: Apa itu Gatra dan cara kerja arsitektur modular monolith-nya.
section: Memulai
order: 1
---

## Apa itu Gatra?

Gatra adalah framework fullstack yang dibangun dengan Go, React, dan TypeScript.
Gatra menerapkan **kolokasi**: backend dan frontend suatu fitur hidup bersama di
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
tinggi, banyak instance aplikasi, atau kebutuhan database terdistribusi, server
database khusus mungkin lebih sesuai.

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

```text
Browser → SPA manajemen → JSON API → handler Go → service → repository → SQLite per pengguna
Auth + data kontrol aplikasi → SQLite utama
Detail publik → SSR .gohtml → browser

cmd/gatra → framework + modul terdaftar → satu proses / satu binary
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

Gunakan [Mulai cepat](quickstart) untuk menjalankan Gatra secara lokal, lalu baca
[Struktur proyek](project-structure) dan [Modul](modules) untuk mengetahui
lokasi kode dan cara modul disusun.
