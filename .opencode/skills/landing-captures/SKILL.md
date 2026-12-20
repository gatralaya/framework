---
name: landing-captures
description: Re-capture desktop/mobile screenshots used in the Gatra landing-page task previews. Load this skill when updating captured UI images or replacing outdated landing screenshots.
---

# Landing UI Captures

Gunakan skill ini untuk mengambil ulang screenshot halaman aplikasi setelah login
yang ditampilkan di landing-page carousel.

## Lokasi aset

- Script: `scripts/capture-landing-captures.mjs`
- Output: `static/images/captures/*.webp`
- Landing references: `internal/private/index/view/pages/landing.gohtml`
- Capture locale is pinned to Indonesian (`gatra_lang=id`) for deterministic previews.

## Prasyarat

1. Jalankan aplikasi di `http://127.0.0.1:3000`.
2. Pastikan `APP_ENV=development` atau `GATRA_DEV=1` agar OTP dev tersedia.
3. Pastikan Playwright dan Python Pillow tersedia.

## Perintah

```bash
bun run captures
bun run captures -- --target=tasks-board --viewport=mobile
bun run captures -- --target=tasks-backlog --target=tasks-list --viewport=desktop
```

`bun run captures` mengambil semua target desktop dan mobile dalam urutan navigasi:

- Dashboard
- Feed
- Workspaces
- Tasks: backlog, board, list, archive
- Sprints
- Plan
- Insights
- Insights: Burndown and Burnup
- Insights: Velocity
- Insights: Sprint Completion
- Usage

Untuk target `plan`, buka atau expand Sprint pertama sebelum screenshot agar
task-task dalam sprint terlihat.

Argument:

- `--viewport=desktop|mobile|all`
- `--target=dashboard|feed|workspaces|tasks-backlog|tasks-board|tasks-list|tasks-archive|sprints|plan|insights|insights-burndown|insights-burnup|insights-velocity|insights-sprint-completion|usage`
- `CAPTURE_BASE_URL` untuk override URL aplikasi
- `CAPTURE_EMAIL` untuk override akun capture

## Konversi dan verifikasi

Script mengambil PNG sementara lalu mengubahnya menjadi WebP quality 88 dan
menghapus PNG. Setelah capture:

1. Pastikan setiap target menghasilkan versi desktop dan mobile `.webp`.
2. Jalankan `file static/images/captures/*.webp` untuk memverifikasi format.
3. Jalankan `go test ./internal/modules/app -count=1` dan
   `go test ./internal/private/index -count=1` (tes urutan carousel).
4. Periksa git diff aset sebelum melaporkan hasil.

## Target referensi

Perbarui target script, carousel, locale, dan test bersamaan bila navigasi
aplikasi berubah. Hapus hanya aset gambar lama yang tidak lagi dipakai setelah
daftar referensi carousel diperbarui.
