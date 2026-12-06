# Review Implementasi: Modul Opsional & Lazy (Revisi 12)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v11.md`](./optional-lazy-modules-review-v11.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes, dan dokumentasi.

## Ringkasan

Kedua catatan v11 sudah diterapkan: jalur `disabled` yang sebelumnya generik kini
punya token `reason`, dan dokumentasi menyebut daftar token tersebut. `make test`
juga menjalankan `go test -race ./...`. Tindak lanjut v12 menambahkan alasan
untuk scheduler dan mailer yang dimatikan oleh flag masing-masing, serta meratakan
asersi log scheduler. Tidak ada blocker rilis.

## Status tindak lanjut v11

| v11 | Status | Bukti |
|---|---|---|
| #1 Dua jalur `disabled` hanya menghasilkan log generik | Beres untuk dua jalur yang disebut | Jobs mencatat `reason=jobs_disabled` sebelum `SetModuleState` (`internal/modules/jobs/module.go:81-84`). Scheduler mencatat `reason=no_schedules` pada cabang nol schedule (`internal/modules/scheduler/module.go:84-88`). Log jobs diuji di `TestDisabledJobsModuleCreatesNoWorker` (`internal/modules/jobs/queue_test.go:365-405`); log scheduler diuji di `TestSchedulerLogsDisabledReasonWhenNoSchedules` (`internal/modules/scheduler/scheduler_test.go:287-335`). |
| #2 Dokumentasi belum mencantumkan token `reason` | Beres | Bagian Operasional dan §10 spek mencantumkan token alasan, termasuk `scheduler_disabled` dan `mailer_disabled`. |

## Temuan baru dan tindak lanjut

### 1. [Rendah] Klaim dokumentasi tentang `reason` lebih luas daripada implementasi

**Lokasi:** `internal/modules/scheduler/module.go:67-70`, `internal/modules/mailer/module.go:92-95`, `internal/modules/docs/content/job-scheduler-mailer.md:238-241`, `docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md:253`

Dokumentasi menyatakan bahwa saat modul `disabled` karena konfigurasi atau
prasyarat, log menyertakan `reason=`. Kenyataannya dua jalur konfigurasi masih
hanya menghasilkan log registry generik:

- scheduler saat `SCHEDULER_ENABLED=false`;
- mailer saat `MAILER_ENABLED=false`.

Keduanya adalah kondisi default, sehingga operator yang menjalankan konfigurasi
bawaan hanya melihat `module=scheduler state=disabled` dan
`module=mailer state=disabled` tanpa alasan, berbeda dari jobs yang kini menulis
`reason=jobs_disabled`. Ini bukan bug fungsional, tetapi kontrak observability di
dokumentasi belum terpenuhi.

**Status: Selesai.** Ditambahkan `reason=scheduler_disabled` dan
`reason=mailer_disabled` sebelum perubahan state pada kedua jalur konfigurasi.
Token baru didokumentasikan di panduan operasional dan §10 spek. Tes regresi
memastikan log masing-masing alasan.

### 2. [Info] Satu transisi `disabled` dengan `reason` menghasilkan dua baris log

**Lokasi:** `internal/framework/registry.go:194`, `internal/modules/jobs/module.go:81-91`, `internal/modules/scheduler/module.go:71-87`

Modul menulis baris `module=<nama> state=disabled reason=<alasan>`, lalu
`SetModuleState` menulis baris generik `module=<nama> state=<state>`. Hasilnya
setiap transisi dengan alasan tercatat dua kali. Tidak mengganggu fungsi dan
masih mudah dibaca, tetapi jika kelak ingin satu baris per transisi, `reason`
dapat menjadi parameter `SetModuleState` sehingga log registry dan payload status
memakai sumber yang sama. Catatan ini opsional dan tidak perlu dikerjakan untuk
rilis. **Status: Ditunda sebagai optimasi opsional**; perubahan ini tidak
diperlukan untuk memenuhi kontrak log dan berisiko memperluas API registry.

### 3. [Info] Asersi log antar jalur `disabled` belum merata

**Lokasi:** `internal/modules/scheduler/scheduler_test.go:227-285`

Tes untuk scheduler saat `JOBS_ENABLED=false` dan saat modul `jobs` belum
`started` hanya memeriksa state dan tidak adanya ticker; keduanya belum
mengasersi `reason=jobs_disabled` / `reason=jobs_not_started`. Sebaliknya
`no_schedules` dan kedua alasan di modul jobs sudah diuji eksplisit.
**Status: Selesai.** Asersi `reason=jobs_disabled` dan
`reason=jobs_not_started` ditambahkan; jalur `scheduler_disabled` juga kini
diuji bersama disabled mailer.

## Verifikasi

- `go test -race ./internal/modules/scheduler ./internal/modules/mailer -count=1` → PASS.
- `make test` → PASS. Seluruh paket Go lulus di bawah race detector; Vitest 11 file / 41 tes lulus.
- `make lint` → exit 0; Go checks dan TypeScript typecheck lulus. ESLint melaporkan 9 warning `any`, tanpa error.
- `git diff --check` → PASS.

## Prioritas

Tidak ada blocker rilis. Temuan #1 dan #3 sudah ditangani dengan implementasi,
dokumentasi, dan tes. Temuan #2 tetap opsional sebagaimana rekomendasi review.
