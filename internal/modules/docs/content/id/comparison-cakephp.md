---
title: Perbandingan dengan CakePHP
description: Perbandingan singkat Gatra Framework dengan CakePHP, mencakup hosting, tooling, dan ruang lingkup fitur.
section: Perbandingan
order: 14
---

## Cakupan

Halaman ini membandingkan Gatra Framework di repositori ini dengan
[CakePHP](https://cakephp.org) berdasarkan informasi publik per Desember 2026.
CakePHP adalah framework PHP untuk aplikasi web, dibangun di atas konvensi
daripada konfigurasi dan arsitektur bergaya MVC. Gatra Framework adalah
modular monolith berbasis Go dengan kolokasi backend Go dan frontend React.

Perbandingan ini bukan klaim kesetaraan fitur lengkap; untuk detail CakePHP,
selalu rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repositori ini) | CakePHP |
|---|---|---|
| Bahasa | Go. | PHP. |
| Bentuk aplikasi | Modular monolith: satu proses/biner Go, modul disusun lewat import/register. | Aplikasi web yang dibangun dari plugin dan komponen, biasanya dideploy dengan PHP-FPM atau web server. |
| Gaya arsitektur | Kolokasi berbasis fitur: backend Go + UI React dalam satu modul. | Arsitektur bergaya MVC dengan controller, model, view, dan komponen. |
| Fondasi HTTP | Handler Go standar (`net/http`) melalui mux/framework internal. | Dispatcher HTTP dan routing; request ditangani controller. |
| Frontend | React + TypeScript dibundel dengan Bun + esbuild; halaman privat berjalan sebagai SPA di atas JSON API. | Templat PHP secara bawaan; dapat mengintegrasikan framework JS modern dan build tool. |
| Basis data | SQLite sebagai basis data bersama (konvensi repositori). | ORM CakePHP dengan dukungan banyak basis data (MySQL, PostgreSQL, SQLite, dan lainnya). |
| Migrasi | Migrasi SQL dijalankan modul (`RunMigrations`). | Migrasi via plugin Migrations. |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, build frontend per modul. | Konsol `bin/cake`, generator kode bake. |
| Fitur bawaan | Routing, auth/session, workspace, tasks, docs, job/scheduler/mailer (opsional), i18n id/en, komponen UI bersama. | Routing, ORM, validasi, autentikasi, otorisasi, cache, mail, dan lainnya. |
| Pengujian | `go test` + `vitest`/tes frontend per modul; quality gate `make lint`/`make test`. | PHPUnit dengan helper tes CakePHP. |
| Deploy | Skrip deploy ke VM GCE yang sudah ada melalui Cloudflare, systemd, satu biner + file SQLite. | Deploy aplikasi PHP ke web server atau kontainer; membutuhkan runtime PHP dan dependensi. |

## Kapan memilih masing-masing

- **Pilih Gatra Framework** jika Anda menginginkan codebase Go yang ringan
  dengan kolokasi berbasis fitur, SQLite tanpa server basis data terpisah, dan
  deploy sederhana ke VM.
- **Pilih CakePHP** jika Anda menginginkan framework PHP dengan konvensi
  daripada konfigurasi, generator kode bawaan, dan ekosistem yang matang untuk
  aplikasi web.

## Catatan akurasi

Fakta CakePHP pada halaman ini diringkas dari dokumentasi resmi CakePHP. Fitur,
versi, dan tooling dapat berubah; selalu rujuk dokumentasi resmi untuk informasi
terbaru.
