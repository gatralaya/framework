---
title: Frontend
description: SSR, hydration React, lokalisasi, dan build frontend.
section: Panduan
order: 3
---

## Halaman manajemen SPA

Halaman CRUD/manajemen yang memerlukan autentikasi adalah SPA yang dirender di
klien. Shell dokumennya memuat React; daftar, form, filter, pagination, dan
mutasi memakai JSON API modul tanpa navigasi full-page. Data dan izin tetap
dimiliki server: otorisasi setiap permintaan API dan jangan serialisasikan
rekaman privat ke HTML. Dukung pemuatan langsung dan refresh pada URL manajemen;
simpan state yang dapat dibagikan pada URL jika sesuai.

Gunakan primitif UI bersama dari `internal/components/` jika cocok dengan fitur.
Tampilkan state loading, error, dan kosong yang dapat diakses saat data API
diambil.

## Halaman publik yang dirender server

Gunakan template HTML Go pada `view/pages/` secara selektif untuk URL
view/detail publik yang membutuhkan crawlability, pratinjau tautan, atau
metadata SEO. SSR harus menyertakan konten dan metadata bermakna halaman publik,
bukan hanya mount point React kosong atau skeleton loading. Jangan pernah
menempatkan data privat pada HTML yang dirender. Jika React memperkaya konten
SSR, pertahankan render pertamanya agar konsisten dengan output server.

## Bundling

`bun run build` pada root membangun CSS bersama dan frontend inti, lalu
memanggil `scripts/build-modules.mjs`. Modul yang mendeklarasikan skrip `build`
di `package.json` ditemukan oleh `scripts/modules.mjs` lalu dibangun terpisah.
Outputnya disajikan dari `static/js/`.

Gaya menggunakan Tailwind melalui pipeline build proyek. Utamakan pola utility
dan shared component class yang sudah ada daripada memperkenalkan gaya global.

## Lokalisasi

`locales/id.json` dan `locales/en.json` adalah katalog pesan bersama untuk
template Go dan React. Tambahkan string yang dilihat pengguna ke kedua katalog,
bukan menulis teks langsung di komponen atau template. Bahasa pilihan disimpan
dengan cookie `gatra_lang`.
