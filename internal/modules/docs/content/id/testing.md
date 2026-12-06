---
title: Pengujian dan quality gate
description: Jalankan pemeriksaan Go, frontend, lint, tipe, dan smoke browser.
section: Panduan
order: 4
---

## Pemeriksaan standar

Jalankan quality gate repository dengan:

```bash
make test
make lint
```

`make test` menjalankan tes Go dan Vitest. `make lint` memeriksa formatting Go,
menjalankan `go vet` dan `golangci-lint`, lalu menjalankan pemeriksaan
TypeScript dan ESLint.

## Tes smoke E2E

Tes smoke browser bersifat manual. Tes ini membutuhkan Node.js dan Playwright
pada `node_modules/playwright`. Bangun frontend dan binary server, lalu jalankan:

```bash
bun run build
go build -o /tmp/gatra-e2e ./cmd/gatra
node scripts/e2e.cjs
```

Skrip memulai binary secara lokal pada port `3210`, memeriksa `/health`,
membuka `/app` di Chromium headless, dan memverifikasi mount point React
dirender. Pastikan port `3210` tersedia.
