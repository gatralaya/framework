---
title: Perbandingan dengan Django
description: Perbandingan singkat Gatra Framework dengan Django, mencakup hosting, tooling, dan ruang lingkup fitur.
section: Perbandingan
order: 15
---

## Cakupan

Halaman ini membandingkan Gatra Framework di repositori ini dengan
[Django](https://www.djangoproject.com) berdasarkan informasi publik per
Desember 2026. Django adalah framework web Python yang mengikuti arsitektur
bergaya MVC (sering disebut MVT pada Django) dan menyediakan banyak fitur
bawaan. Gatra Framework adalah modular monolith berbasis Go dengan kolokasi
backend Go dan frontend React.

Perbandingan ini bukan klaim kesetaraan fitur lengkap; untuk detail Django,
selalu rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repositori ini) | Django |
|---|---|---|
| Bahasa | Go. | Python. |
| Bentuk aplikasi | Modular monolith: satu proses/biner Go, modul disusun lewat import/register. | Aplikasi web yang dibangun dari app dan project, biasanya dideploy dengan server WSGI/ASGI. |
| Gaya arsitektur | Kolokasi berbasis fitur: backend Go + UI React dalam satu modul. | Arsitektur bergaya MVC (MVT) dengan model, view, dan templat. |
| Fondasi HTTP | Handler Go standar (`net/http`) melalui mux/framework internal. | Penanganan request/response melalui middleware dan routing URL. |
| Frontend | React + TypeScript dibundel dengan Bun + esbuild; halaman privat berjalan sebagai SPA di atas JSON API. | Templat Django secara bawaan; dapat mengintegrasikan framework JS modern dan build tool. |
| Basis data | SQLite sebagai basis data bersama (konvensi repositori). | ORM Django dengan dukungan banyak basis data (PostgreSQL, MySQL, SQLite, dan lainnya). |
| Migrasi | Migrasi SQL dijalankan modul (`RunMigrations`). | Migrasi otomatis via `makemigrations` dan `migrate`. |
| CLI / tooling | `make`, Go, Bun; `go run ./cmd/gatra`, build frontend per modul. | Perintah `django-admin` dan `manage.py`. |
| Fitur bawaan | Routing, auth/session, workspace, tasks, docs, job/scheduler/mailer (opsional), i18n id/en, komponen UI bersama. | Admin, auth, ORM, form, validasi, sesi, cache, i18n, dan lainnya. |
| Pengujian | `go test` + `vitest`/tes frontend per modul; quality gate `make lint`/`make test`. | `unittest`/`pytest` dengan helper tes Django. |
| Deploy | Skrip deploy ke VM GCE yang sudah ada melalui Cloudflare, systemd, satu biner + file SQLite. | Deploy aplikasi Python ke web server atau kontainer; membutuhkan runtime Python dan dependensi. |

## Kapan memilih masing-masing

- **Pilih Gatra Framework** jika Anda menginginkan codebase Go yang ringan
  dengan kolokasi berbasis fitur, SQLite tanpa server basis data terpisah, dan
  deploy sederhana ke VM.
- **Pilih Django** jika Anda menginginkan framework Python yang matang dengan
  banyak fitur bawaan (admin, ORM, auth) dan ekosistem besar untuk aplikasi web
  dan API.

## Catatan akurasi

Fakta Django pada halaman ini diringkas dari dokumentasi resmi Django. Fitur,
versi, dan tooling dapat berubah; selalu rujuk dokumentasi resmi untuk informasi
terbaru.
