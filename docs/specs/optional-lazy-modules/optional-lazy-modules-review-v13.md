# Review Implementasi: Modul Opsional & Lazy (Revisi 13)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v12.md`](./optional-lazy-modules-review-v12.md)
- **Cakupan:** perubahan sejak v12 pada `internal/modules/{scheduler,mailer}`, tesnya, serta dokumentasi operasional.

## Ringkasan

Tindak lanjut v12 sudah diterapkan. Scheduler dan mailer kini menulis `reason=`
pada jalur `disabled` yang dipicu flag masing-masing, sehingga seluruh jalur
`disabled` di ketiga modul konsisten dengan dokumentasi. Asersi log scheduler
juga sudah merata. Tidak ada blocker rilis. Temuan #2 v12 (dua baris log per
transisi) tetap ditunda sebagai optimasi opsional, dan satu catatan baru bersifat
kebersihan tes.

## Status tindak lanjut v12

| v12 | Status | Bukti |
|---|---|---|
| #1 Klaim dokumentasi `reason` lebih luas daripada implementasi | Selesai | Scheduler mencatat `reason=scheduler_disabled` (`internal/modules/scheduler/module.go:67-70`); mailer mencatat `reason=mailer_disabled` (`internal/modules/mailer/module.go:92-95`). Dokumentasi memuat keenam token (`internal/modules/docs/content/job-scheduler-mailer.md:238-241`, `docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md:253`). |
| #2 Satu transisi `disabled` menghasilkan dua baris log | Masih ditunda | `SetModuleState` tetap menulis log generik (`internal/framework/registry.go:194`), sehingga setiap baris `reason=...` diikuti baris `module=<nama> state=disabled`. Tidak memengaruhi fungsi; sentralisasi `reason` ke registry tetap opsional. |
| #3 Asersi log scheduler belum merata | Selesai | Keempat alasan scheduler kini diuji: `scheduler_disabled` (`scheduler_test.go:204-233`), `jobs_disabled` (`:235-271`), `jobs_not_started` (`:273-309`), `no_schedules` (`:311-359`). Mailer menguji `mailer_disabled` (`mailer_test.go:178-208`). |

## Temuan baru

### 1. [Info] Beberapa tes scheduler meninggalkan state global `schedules`

**Lokasi:** `internal/modules/scheduler/scheduler_test.go:173-202`, `:235-271`, `:311-359`

`TestDisabledJobsSchedulerSkipsEnqueue` dan
`TestSchedulerDisabledWhenJobsAreDisabled` mengganti map global `schedules`
tanpa `t.Cleanup` untuk mengembalikannya. Tes terakhir
(`TestSchedulerLogsDisabledReasonWhenNoSchedules`) menyimpan nilai saat itu
sebagai "previous" lalu memulihkannya, sehingga residu schedule tetap tertinggal
setelah paket selesai. Saat ini tidak menimbulkan kegagalan karena urutan tes
kebetulan aman; `go test ./internal/modules/scheduler -shuffle=on -count=5` juga
lulus. Namun tes baru yang ditempatkan setelahnya dan mengharapkan map kosong
bisa menjadi flaky.

**Saran:** bungkus penggantian `schedules` dengan pola yang sudah dipakai tes
`no_schedules`, yaitu simpan map lama dan pulihkan lewat `t.Cleanup`. Tidak perlu
dikerjakan untuk rilis.

**Status: Selesai.** Semua tes scheduler yang mengganti map global kini
memulihkan map sebelumnya melalui helper `setSchedules` dan `t.Cleanup`,
termasuk tes `no_schedules`. Dengan demikian tidak ada residu schedules yang
bergantung pada urutan tes.

## Verifikasi

- `make lint` → exit 0; 0 error, 9 warning `any` lama di `internal/modules/tasks/view/App.tsx`.
- `make test` → exit 0; seluruh paket Go lulus dengan `-race`, Vitest 11 file / 41 tes lulus.
- `go test -race ./internal/modules/scheduler -shuffle=on -count=5` → PASS setelah tindak lanjut.
- `git diff --check` → PASS.

## Prioritas

Tidak ada blocker rilis. Seluruh temuan fungsional dan dokumentasi dari v12 sudah
beres; #2 v12 tetap opsional, dan temuan #1 di atas hanya relevan saat menambah
tes scheduler baru.
