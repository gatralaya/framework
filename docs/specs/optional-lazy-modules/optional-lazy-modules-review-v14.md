# Review Implementasi: Modul Opsional & Lazy (Revisi 14)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v13.md`](./optional-lazy-modules-review-v13.md)
- **Cakupan:** perubahan sejak v13 pada `internal/modules/scheduler/scheduler_test.go`, serta verifikasi ulang modul `jobs`, `scheduler`, `mailer`, dan dokumentasinya.

## Ringkasan

Satu-satunya temuan v13 sudah diperbaiki di working tree. Tes scheduler kini
mengganti map global `schedules` lewat helper yang memulihkannya dengan
`t.Cleanup`, sehingga residu schedule tidak lagi tertinggal antar tes. Dua tes
yang mengubah state modul `jobs` juga memulihkan state sebelumnya. Tidak ada
temuan baru dan tidak ada blocker rilis. Item optimasi lama berupa dua baris
log pada transisi `disabled` juga sudah diselesaikan.

## Status tindak lanjut v13

| v13 | Status | Bukti |
|---|---|---|
| #1 Beberapa tes scheduler meninggalkan state global `schedules` | Selesai | Helper `setSchedules` menyimpan map lama dan memulihkannya via `t.Cleanup` (`internal/modules/scheduler/scheduler_test.go:362-374`). Seluruh tes yang mengganti map memakai helper ini (`:43`, `:111`, `:185`, `:249`, `:326`), dan tidak ada lagi assignment langsung ke `schedules` di luar helper. Sebagai bonus, dua tes yang mengubah state modul `jobs` kini memulihkan state sebelumnya (`:278-284`, `:318-324`). |

## Catatan

- Item #2 v12/v13 (satu transisi `disabled` menghasilkan dua baris log) selesai.
  Modul kini memberikan alasan lewat `SetModuleStateWithReason`; registry
  mencatat state dan alasan dalam satu baris, tanpa log tambahan dari modul.
  `SetModuleState` lama tetap tersedia untuk transisi tanpa alasan. Tes registry
  memastikan satu transisi beralasan hanya menghasilkan satu baris.
- Dengan helper baru, tes scheduler tidak lagi bergantung pada urutan eksekusi.
  Stress run dengan `-shuffle=on` tidak menemukan kegagalan.

## Verifikasi

- `make lint` → exit 0; 0 error, 9 warning `any` lama.
- `make test` → exit 0; seluruh paket Go lulus dengan `-race`, Vitest 11 file / 41 tes lulus.
- `go test -race ./internal/framework ./internal/modules/jobs ./internal/modules/scheduler ./internal/modules/mailer -count=1` → PASS.
- `go test -race ./internal/modules/scheduler -shuffle=on -count=10` → PASS.
- `go test -race ./internal/modules/jobs ./internal/modules/mailer -shuffle=on -count=3` → PASS.
- `git diff --check` → PASS.

## Prioritas

Tidak ada blocker rilis atau item tindak lanjut yang tersisa. Temuan fungsional,
dokumentasi, kebersihan tes, dan duplikasi log `disabled` sudah diselesaikan.
