---
title: Perbandingan dengan Laravel Go
description: Perbandingan singkat Gatra Framework dengan Laravel Go berdasarkan dokumentasi resmi Laravel Go (installation).
section: Perbandingan
order: 2
---

## Ruang lingkup

Halaman ini membandingkan Gatra Framework di repo ini dengan
[Laravel Go](https://laravel.com/go/docs/installation) berdasarkan informasi
yang dipublikasikan di halaman instalasi Laravel Go (diakses 2026-12-06).
Laravel Go adalah produk resmi Laravel untuk Go dan saat ini berstatus
**beta** (rilis sebelum 1.0 dapat mengandung perubahan yang merusak API dan
konfigurasi). Gatra Framework adalah framework modular monolith di repo ini dengan fokus
pada kolokasi fitur Go + React.

Perbandingan ini bukan klaim fitur lengkap; untuk detail Laravel Go lihat
dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repo ini) | Laravel Go |
|---|---|---|
| Status & ekosistem | Framework proyek ini; konvensi dan tooling mengikuti repo. | Framework resmi Laravel untuk Go; beta, bagian dari ekosistem Laravel. |
| Bentuk aplikasi | Modular monolith: satu proses/binary Go, modul di-compose via import/register. | Aplikasi web full-stack berbasis Go; juga berupa binary Go yang dijalankan. |
| Fondasi HTTP | Handler Go standar (`net/http`) lewat mux/framework internal. | Dibangun langsung di atas `net/http`; aplikasi adalah `http.Handler` dan request menyertakan `*http.Request` standar. |
| Struktur fitur | **Kolokasi** per modul: backend + UI React di `internal/modules/<nama>/`; template SSR opsional untuk halaman publik. | Struktur aplikasi Laravel Go (bootstrap/routes/resources/dll.) dengan konvensi Laravel; frontend di `resources/` (Inertia). |
| Frontend | React + TypeScript, dibundle dengan Bun + esbuild (`static/js/*.js`); CRUD/manage privat berjalan sebagai SPA di atas JSON API. | Starter mencakup Inertia, React, TypeScript, Tailwind, dan Vite Plus; dev server via `laravel dev` (termasuk Vite). |
| SSR halaman | Go `.gohtml` digunakan selektif untuk view/detail publik yang butuh crawlability atau SEO; SSR memuat konten utama dan metadata. | Menggunakan view/Inertia; SSR Inertia opsional (`INERTIA_SSR=true`, build `npm run build:ssr`). |
| Database | SQLite sebagai database bersama (konvensi repo). | PostgreSQL sebagai default; juga mendukung SQLite, MySQL, MariaDB. Koneksi via `DATABASE_URL`. |
| Migrasi | Migrasi SQL dijalankan oleh modul (`RunMigrations`/skema di repo). | Perintah `laravel migrate` (CLI) untuk membuat tabel aplikasi (users, sessions, queue, dll.). |
| CLI / tooling dev | `make`/Go/Bun (`go run ./cmd/gatra`, build frontend per modul). Tidak ada installer CLI khusus. | Laravel CLI: `laravel new`, `laravel dev`, `laravel migrate`, `laravel route:list`, `laravel list`, dsb. |
| Fitur bawaan | Modul/framework internal: routing, auth/session, docs, jobs/scheduler/mailer (opsional), i18n id/en, komponen UI bersama. | Mencakup routing, middleware, sessions, database tools, queues, testing helpers, auth, validation, mail, notifications, broadcasting, encryption, health check. |
| Health check | Endpoint health aplikasi (mis. `/health` pada deploy Gatra Framework). | Route health bawaan `/up` (dapat diubah di `bootstrap/app.go`). |
| Deploy | Script deploy ke VM GCE existing via Cloudflare (`scripts/deploy-gce.sh`), systemd. | Build binary (`go build -o app .`); panduan deployment umum; opsi deploy ke Laravel Cloud. |
| Testing | `go test` + `vitest`/testing frontend sesuai modul; quality gate `make lint`/`make test`. | Menyediakan testing helpers (bagian dari framework); workflow test mengikuti ekosistem Laravel Go. |

## Kapan memilih yang mana

- **Pilih Gatra Framework** bila Anda ingin codebase Go yang ringan, eksplisit, dan
  terkolokasi per fitur (backend/frontend/i18n dalam satu modul), dengan
  kontrol penuh atas konvensi repo dan deploy sederhana ke VM.
- **Pilih Laravel Go** bila Anda ingin pengalaman Laravel yang lebih lengkap
  (CLI, starter Inertia/React/Tailwind, fitur full-stack bawaan, ekosistem dan
  jalur deploy seperti Laravel Cloud) dan nyaman mengikuti konvensi Laravel.

## Baca juga: Kolokasi

Jika Anda berasal dari Laravel, baca halaman [Kolokasi](colocation) sebelum
menilai perbandingan ini. Halaman tersebut menjelaskan bagaimana Gatra
Framework menyimpan backend Go, UI React, i18n, rute, dan tes setiap fitur
menjadi satu modul di `internal/modules/<name>/`. Ini berbeda dari tata letak
Laravel yang lazim, di mana kode backend, view, dan aset frontend dipisah ke
beberapa direktori. Halaman kolokasi menunjukkan bagaimana satu fitur dibangun,
diuji, dan dirilis sebagai satu unit, yang merupakan perbedaan praktis utama
yang akan Anda rasakan saat berpindah dari konvensi Laravel.

## Catatan akurasi

Fakta Laravel Go di halaman ini diringkas dari dokumentasi instalasi resmi
Laravel Go. Karena Laravel Go masih beta, detail API/tooling dapat berubah;
selalu rujuk dokumentasi resmi untuk informasi terbaru.
