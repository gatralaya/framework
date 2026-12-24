---
title: Perbandingan dengan Symfony
description: Perbandingan singkat Gatra Framework dengan Symfony, mencakup hosting, tooling, dan ruang lingkup fitur.
section: Perbandingan
order: 13
---

## Cakupan

Halaman ini membandingkan Gatra Framework di repositori ini dengan
[Symfony](https://symfony.com) berdasarkan informasi publik per Desember 2026.
Symfony adalah framework PHP untuk aplikasi web dan API, dibangun di atas
komponen yang dapat digunakan ulang dan arsitektur bergaya MVC. Gatra Framework
adalah modular monolith berbasis Go dengan kolokasi backend Go dan frontend
React.

Perbandingan ini bukan klaim kesetaraan fitur lengkap; untuk detail Symfony,
selalu rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repositori ini) | Symfony |
|---|---|---|
| Bahasa | Go. | PHP. |
| Bentuk aplikasi | Modular monolith: satu proses/biner Go, modul disusun lewat import/register. | Aplikasi web/API yang dibangun dari bundle dan komponen, biasanya dideploy dengan PHP-FPM atau web server. |
| Gaya arsitektur | Kolokasi berbasis fitur: backend Go + UI React dalam satu modul. | Arsitektur bergaya MVC dengan controller, service, template, dan entity. |
| Fondasi HTTP | Handler Go standar (`net/http`) melalui mux/framework internal. | Kernel HTTP dan komponen routing; request ditangani controller. |
| Frontend | React + TypeScript dibundel dengan Bun + esbuild; halaman privat berjalan sebagai SPA di atas JSON API. | Templat Twig secara bawaan; aset frontend via Webpack Encore atau AssetMapper; dapat mengintegrasikan framework JS modern. |
| Basis data | SQLite sebagai basis data bersama (konvensi repositori). | Doctrine ORM dengan dukungan banyak basis data (MySQL, PostgreSQL, SQLite, dan lainnya). |
| Migrasi | Migrasi SQL dijalankan modul (`RunMigrations`). | Bundle Doctrine Migrations. |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, build frontend per modul. | Symfony Console (`bin/console`), resep Flex, Maker bundle. |
| Fitur bawaan | Routing, auth/session, workspace, tasks, docs, job/scheduler/mailer (opsional), i18n id/en, komponen UI bersama. | Routing, security, form, validasi, mailer, messenger, cache, console, dan lainnya. |
| Pengujian | `go test` + `vitest`/tes frontend per modul; quality gate `make lint`/`make test`. | PHPUnit dengan helper tes Symfony. |
| Deploy | Skrip deploy ke VM GCE yang sudah ada melalui Cloudflare, systemd, satu biner + file SQLite. | Deploy aplikasi PHP ke web server atau kontainer; membutuhkan runtime PHP dan dependensi. |

## Kapan memilih masing-masing

- **Pilih Gatra Framework** jika Anda menginginkan codebase Go yang ringan
  dengan kolokasi berbasis fitur, SQLite tanpa server basis data terpisah, dan
  deploy sederhana ke VM.
- **Pilih Symfony** jika Anda menginginkan framework PHP yang matang dengan
  ekosistem besar, komponen yang dapat digunakan ulang, dan tooling kuat untuk
  aplikasi web dan API yang kompleks.

## Catatan akurasi

Fakta Symfony pada halaman ini diringkas dari dokumentasi resmi Symfony. Fitur,
versi, dan tooling dapat berubah; selalu rujuk dokumentasi resmi untuk informasi
terbaru.
