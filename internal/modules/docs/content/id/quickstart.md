---
title: Mulai cepat
description: Pasang dependensi dan jalankan Gatra Framework secara lokal.
section: Memulai
order: 2
---

## Prasyarat

- Go, gunakan versi yang tertera di `go.mod`
- Bun
- Make
- Air untuk memulai ulang server secara otomatis selama pengembangan (dipasang oleh `make setup`)

Node.js dan Playwright hanya diperlukan sebagai tambahan untuk tes smoke E2E
opsional.

## Siapkan proyek

Jalankan:

```bash
make setup
```

Setup aman dijalankan berulang. Perintah ini memvalidasi versi tool yang
diperlukan, membuat `.env` dari `.env.example` hanya jika belum ada, memasang
dependensi frontend, mengunduh modul Go, memasang Air versi pin di `.bin/`, dan
membuat import modul. Konfigurasi lokal yang sudah ada tidak ditimpa.

## Jalankan mode development

```bash
make dev
```

Buka [http://localhost:3000/](http://localhost:3000/) untuk landing page atau
[http://localhost:3000/app](http://localhost:3000/app) untuk aplikasi.
`make dev` menetapkan `GATRA_DEV=1`, menjalankan setup otomatis, lalu memulai
Air. Perubahan source membangun ulang aset frontend dan server Go; browser
reload saat server restart. Perilaku reload development ini dinonaktifkan pada
production.

## Build

Bangun aset frontend dan binary Go dengan:

```bash
make build
```

Untuk membangun aset frontend saja, gunakan `bun run build`. Perintah ini
membangun CSS dan entrypoint frontend, lalu menjalankan
`scripts/build-modules.mjs`. Skrip tersebut memakai `scripts/modules.mjs`
untuk menemukan paket modul yang memiliki skrip `build`, lalu membangunnya
berurutan.
