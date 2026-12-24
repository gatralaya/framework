---
title: Perbandingan dengan Next.js (Dukungan Go)
description: Perbandingan singkat Gatra Framework dengan Next.js 16.5 yang menambahkan dukungan Go eksperimental lewat route.go dan proxy.go.
section: Perbandingan
order: 3
---

## Ruang lingkup

Halaman ini membandingkan Gatra Framework di repo ini dengan
[Next.js 16.5](https://nextjs.org/blog/next-16-5), khususnya fitur
[dukungan bahasa native (Go)](https://nextjs.org/blog/native-languages-in-nextjs)
yang diperkenalkan pada 2 Desember 2026: konvensi `route.go` dan `proxy.go`,
serta fase pertama penulisan ulang server `next start` dalam Go. Fakta Next.js
diringkas dari [referensi API `route.go`](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
(diakses 2026-12-23).

Fitur Go di Next.js masih **eksperimental** dan tidak disarankan untuk produksi.
React, TypeScript, dan Node.js tetap menjadi inti Next.js; Go dipakai untuk
jalur backend tertentu di dalam aplikasi yang sama, bukan menggantikan seluruh
runtime. Gatra Framework adalah modular monolith yang sejak awal berbasis Go.

Perbandingan ini bukan klaim kesetaraan fitur penuh; untuk detail Next.js selalu
rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repo ini) | Next.js 16.5 (dukungan Go) |
|---|---|---|
| Posisi Go | Go-first: seluruh backend, routing, dan proses aplikasi berjalan di satu binary Go. | Eksperimental (`experimental.goRoutes: true`), tidak disarankan untuk produksi; React/TypeScript/Node.js tetap inti aplikasi. |
| Bentuk aplikasi | Modular monolith: modul di-compose lewat import dan `framework.RegisterModule` di `cmd/gatra`, satu proses/binary. | Aplikasi App Router di Node.js; direktori `route.go` dikompilasi Turbopack menjadi satu executable Go bersama yang melayani semua route Go. |
| Fondasi HTTP | Handler Go standar (`net/http`) lewat router/framework internal dalam satu proses. | `route.go` memakai `net/http` (`GET(w, r)`, `r.PathValue`, `ParamValues`); `next start --experimental-new-server` memanggil route Go langsung tanpa melewati Node.js, sementara rendering React dan route TS/JS tetap di Node.js. |
| Struktur fitur | **Kolokasi** per modul di `internal/modules/<nama>/`: route, handler, service, repository, model, UI React, i18n, dan tes. | Konvensi file-system `app/` (route Go berdampingan dengan `page.tsx`/`route.ts`); `proxy.go` di sebelah `app/` atau di `src/`. Tidak ada registrasi modul aplikasi. |
| Frontend | React + TypeScript dibundle dengan Bun + esbuild (`static/js/*.js`); CRUD/manage privat berupa SPA di atas JSON API. | React/TypeScript dengan App Router (RSC, Server Actions, SSR/ISR/SSG) dan Turbopack; `page.go` dan `layout.go` tidak didukung. |
| SSR & rendering | Template `.gohtml` dipakai selektif untuk halaman publik/view detail yang butuh crawlability atau SEO; SSR memuat konten utama dan metadata. | Rendering React di Node.js; route Go selalu dinamis dan tidak mendukung ISR, `generateStaticParams`, `output: 'export'`, atau Server Actions. |
| Database & migrasi | SQLite sebagai database bersama dan file terpisah per tenant; migrasi SQL dijalankan oleh modul (`RunMigrations`). | Tidak ada database bawaan untuk `route.go`; pilihan driver/DB dan migrasi sepenuhnya dikelola aplikasi Go. |
| Fitur bawaan | Routing, auth/session (kode sekali pakai email), workspaces, tasks, docs, job/scheduler/mailer opsional, i18n id/en, komponen UI bersama. | Fitur Next.js (routing, caching, rendering React); SDK `nextjs.org/go/proxy` untuk `proxy.go`, tanpa auth, database, atau antrean job bawaan bagi handler Go. |
| Toolchain & build | Go 1.27.1+, Bun 1.4.5, Make, Air; `make dev`, `make test`, `make lint`, `make build`. | Go 1.24+ di `PATH` untuk `next dev`/`next build`, Turbopack wajib (Webpack tidak didukung), `go.mod` dengan `go 1.21+`, build tanpa CGO; produksi tidak butuh toolchain Go. |
| Testing | `go test` + `vitest`/tes frontend per modul; quality gate `make lint`/`make test`. | `go run`/`go test` langsung tidak menyuntik wrapper dan helper `ParamValues`; integrasi route diuji lewat Next.js, dan error kompilasi pada satu route menggagalkan build semua route Go. |
| Deploy | Script deploy ke VM GCE existing via Cloudflare (`scripts/deploy-gce.sh`), systemd, satu binary + file SQLite. | `next start` / `output: 'standalone'` menyalin executable Go bersama; adapter harus mendukung `runtime: 'go'`; build menargetkan OS dan arsitektur host build. |

## Kapan memilih yang mana

- **Pilih Gatra Framework** bila Anda menginginkan aplikasi Go-first yang
  ringan dan eksplisit, dengan kolokasi backend/frontend/i18n per modul, SQLite
  tanpa server database terpisah, fitur bawaan (auth, workspaces, jobs), serta
  deploy langsung ke VM tanpa runtime Node.js.
- **Pilih Next.js dengan `route.go`** bila tim sudah berbasis ekosistem Next.js/
  React (RSC, ISR, adapter hosting) dan ingin memindahkan jalur backend tertentu
  yang sensitif CPU atau throughput ke Go tanpa membangun layanan dan deploy
  terpisah, serta bersifat eksperimental dan dapat menerima keterbatasannya.

## Baca juga: Kolokasi

Jika Anda berasal dari Next.js, baca halaman [Kolokasi](colocation) sebelum
menilai perbandingan ini. Halaman tersebut menjelaskan bagaimana Gatra
Framework menyimpan backend Go, UI React, i18n, rute, dan tes setiap fitur
menjadi satu modul di `internal/modules/<name>/`. Ini berbeda dari tata letak
Next.js yang lazim, di mana rute, komponen, dan handler API dipisah di
direktori `app/`. Halaman kolokasi menunjukkan bagaimana satu fitur dibangun,
diuji, dan dirilis sebagai satu unit, yang merupakan perbedaan praktis utama
yang akan Anda rasakan saat berpindah dari konvensi Next.js.

## Catatan akurasi

Fakta Next.js di halaman ini diringkas dari pengumuman Next.js 16.5 dan referensi
API `route.go` resmi. Karena dukungan Go masih eksperimental, konvensi, batasan,
dan dukungan deploy dapat berubah; selalu rujuk dokumentasi resmi Next.js untuk
informasi terbaru. Lihat juga [Perbandingan dengan Laravel Go](comparison-laravel-go).
