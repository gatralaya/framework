---
name: landing-captures
description: Re-capture desktop/mobile screenshots used in the Gatra landing-page task previews. Load this skill when updating captured UI images or replacing outdated landing screenshots.
---

# Landing UI Captures

Gunakan skill ini untuk mengambil ulang screenshot yang ditampilkan di landing page
dan mengganti aset lama secara konsisten.

## Lokasi aset

- Script: `scripts/capture-landing-captures.mjs`
- Output: `static/images/captures/*.webp`
- Landing references: `internal/modules/index/view/pages/landing.gohtml`

## Prasyarat

1. Jalankan aplikasi di `http://127.0.0.1:3000`.
2. Pastikan `APP_ENV=development` atau `GATRA_DEV=1` agar OTP dev tersedia.
3. Pastikan Playwright dan Python Pillow tersedia.

## Perintah

```bash
bun run captures
bun run captures -- --target=board --viewport=mobile
bun run captures -- --target=task-create --target=task-detail --viewport=desktop
```

`bun run captures` mengambil semua target desktop dan mobile:

- Board, create task, view task, edit task
- Create/view/edit subtask
- Archive
- Task list
- Workspaces
- Sprints
- Sprints create-filled form
- Plan

Untuk target `plan`, buka atau expand Sprint pertama sebelum screenshot agar
task-task dalam sprint terlihat.

Argument:

- `--viewport=desktop|mobile|all`
- `--target=board|task-create|task-detail|task-edit|subtask-create|subtask-detail|subtask-edit|archive|list|workspaces|sprints|sprints-create-filled|plan`
- `CAPTURE_BASE_URL` untuk override URL aplikasi
- `CAPTURE_EMAIL` untuk override akun capture

## Konversi dan verifikasi

Script mengambil PNG sementara lalu mengubahnya menjadi WebP quality 88 dan
menghapus PNG. Setelah capture:

1. Jalankan `file static/images/captures/*.webp` bila perlu memverifikasi format.
2. Jalankan `go test ./internal/modules/index -count=1`.
3. Periksa git diff aset sebelum melaporkan hasil.

## Target referensi

Tambahkan target baru pada script dan skill jika landing menambahkan preview
baru. Jangan menghapus aset lama yang masih dirujuk landing sampai
`landing.gohtml` dan test-nya diperbarui.
