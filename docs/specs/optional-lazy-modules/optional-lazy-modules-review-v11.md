# Review Implementasi: Modul Opsional & Lazy (Revisi 11)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v10.md`](./optional-lazy-modules-review-v10.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes, dan dokumentasi.

## Ringkasan

Seluruh temuan v10 dan dua catatan baru v11 sudah ditindaklanjuti dan
terverifikasi. Jalur `disabled` yang dibahas kini mencatat alasan spesifik,
serta dokumentasi operasional dan spek mencantumkan token `reason`. Tidak ada
blocker yang diketahui.

## Verifikasi tindak lanjut v10

| v10 | Status | Bukti |
|---|---|---|
| #1 Jobs tanpa handler tidak menjelaskan alasan | Beres | `jobs.Start` menulis `module=jobs state=disabled reason=no_handlers` sebelum `SetModuleState` (`internal/modules/jobs/module.go:88-91`). Tes `TestJobsModuleLogsDisabledReasonWhenNoHandlers` memastikan log muncul dan worker tidak dibuat (`internal/modules/jobs/queue_test.go:399-435`). |
| #2 Dokumentasi scheduler belum menyebut syarat jobs `started` | Beres | Tabel “Kapan hidup” menyatakan scheduler butuh modul `jobs` berstatus `started` (`internal/modules/docs/content/job-scheduler-mailer.md:35-36`). Bagian konfigurasi menjelaskan `JOBS_ENABLED=true` tanpa handler tetap membuat scheduler `disabled` (`:213-217`). |
| #3 Dua gate jobs pada scheduler berpotensi menyimpang | Beres | Komentar di `processDuePartition` menjelaskan gate config sebagai pagar defensif untuk pemanggilan `processDue` langsung, sedangkan `Start` memakai status lifecycle (`internal/modules/scheduler/module.go:160-163`). Tidak ada perubahan perilaku. |

## Tindak lanjut catatan baru v11

### 1. [Info] Dua jalur `disabled` masih hanya menghasilkan log generik — beres
**Lokasi:** `internal/modules/jobs/module.go`, `internal/modules/scheduler/module.go`

Jobs yang dimatikan lewat konfigurasi kini mencatat
`module=jobs state=disabled reason=jobs_disabled`. Scheduler yang enabled
namun tidak memiliki schedule mencatat
`module=scheduler state=disabled reason=no_schedules`. Tes memastikan kedua
alasan tersebut tercatat dan worker/ticker tidak dibuat.

### 2. [Info] Dokumentasi operasional belum mencantumkan token `reason` — beres
**Lokasi:** `internal/modules/docs/content/job-scheduler-mailer.md`, `docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md`

Bagian “Operasional” dan §10 spek kini menyebut token
`jobs_disabled`, `jobs_not_started`, `no_handlers`, dan `no_schedules`, sehingga
operator dapat membedakan modul yang dinonaktifkan oleh konfigurasi atau
prasyarat yang belum terpenuhi.

## Verifikasi

- `go test -race ./internal/modules/jobs ./internal/modules/scheduler -count=1` → PASS.
- `make test` → PASS; seluruh tes Go dengan `-race` dan Vitest 11 file / 41 tes lulus.
- `make lint` → exit 0; Go checks dan TypeScript typecheck lulus, ESLint melaporkan 9 warning `any` yang sudah ada dan 0 error.
- `git diff --check` → PASS.

## Prioritas

Tidak ada blocker tersisa pada tindak lanjut ini. Perubahan menambahkan alasan
log saat jalur disabled yang ditinjau dan memperbarui dokumentasi; perilaku
eksekusi jobs maupun scheduler tidak berubah.
