# Review Implementasi: Modul Opsional & Lazy (Revisi 10)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v9.md`](./optional-lazy-modules-review-v9.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes, dan dokumentasi.

## Ringkasan

Tiga dari empat temuan v9 selesai penuh. Temuan #3 selesai pada bagian
handshake status, tetapi alasan modul `jobs` berhenti karena tidak ada handler
masih belum dicatat eksplisit. Tidak ada blocker rilis; sisa catatan bersifat
observability dan konsistensi dokumentasi. Semua gate lulus.

## Status tindak lanjut v9

| v9 | Status | Verifikasi |
|---|---|---|
| #1 Klaim metrik §10 | Beres | §10 kini menyatakan job/mailer hanya menghasilkan log per kejadian; jumlah per status, durasi, dan counter email dinyatakan belum diekspos (`optional-lazy-modules-spec.md:253-256`) |
| #2 `QueueDepth` kode mati | Beres | Helper dan pemanggilnya sudah dihapus; `grep -rn "QueueDepth"` tidak menemukan referensi tersisa |
| #3 Scheduler melihat flag, bukan status jobs | Sebagian | Gate baru `jobsModuleStarted()` (`scheduler/module.go:76-80,118-125`), log `reason=jobs_not_started`, dan tes khusus (`scheduler_test.go:255-283`). Namun jobs yang disabled karena nol handler tetap tanpa alasan eksplisit |
| #4 Assert state `disabled` | Beres | `assertModuleState` ditambahkan dan dipakai di kedua tes gating (`scheduler_test.go:252,282,294-300`) |

## Status tindak lanjut v10

| Temuan | Status | Tindak lanjut |
|---|---|---|
| #1 Jobs disabled karena nol handler tidak menjelaskan alasannya | Beres | `jobs.Start` mencatat `reason=no_handlers`; tes memastikan log muncul dan worker tidak dibuat. |
| #2 Panduan scheduler tidak menyebut syarat jobs `started` | Beres | Tabel tanggung jawab dan bagian konfigurasi menjelaskan bahwa jobs perlu minimal satu handler. |
| #3 Dua gate jobs pada scheduler berpotensi menyimpang | Beres | Gate config dipertahankan sebagai pagar defensif untuk pemanggilan `processDue` langsung; komentar membedakannya dari gate status lifecycle saat startup. |

### 1. [Rendah] Jobs disabled karena nol handler hanya menghasilkan log generik — beres

`jobs.Start` kini menulis `module=jobs state=disabled reason=no_handlers`
sebelum memperbarui state modul. Tes `TestJobsModuleLogsDisabledReasonWhenNoHandlers`
memverifikasi alasan tersebut dan memastikan worker tidak dibuat.

### 2. [Info] Dokumentasi scheduler belum menyebut syarat “jobs started” — beres

Tabel dan bagian konfigurasi di `internal/modules/docs/content/job-scheduler-mailer.md`
kini menjelaskan bahwa `jobs` hanya berstatus `started` jika setidaknya satu
handler terdaftar. Scheduler mensyaratkan status tersebut sebelum membuat ticker.

### 3. [Info] Dua sumber gate di scheduler berpotensi menyimpang — beres

Gate status lifecycle pada `Start` menentukan apakah scheduler boleh mulai.
Gate konfigurasi di `processDuePartition` melindungi pemanggilan langsung agar
tidak enqueue saat jobs dinonaktifkan. Komentar di fungsi tersebut menjelaskan
pembedaan peran ini; tidak ada perubahan perilaku scheduler.

## Verifikasi

- `make lint` → exit 0 (golangci 0 issue; 9 warning `any` lama).
- `make test` → exit 0 (semua paket Go OK; Vitest 11 file / 41 tes lulus).
- `go test -race ./internal/framework ./internal/modules/jobs ./internal/modules/scheduler ./internal/modules/mailer` → PASS.

## Verifikasi tindak lanjut

- `go test ./internal/modules/jobs ./internal/modules/scheduler -count=1` → PASS.
- `go test -race ./internal/modules/jobs ./internal/modules/scheduler -count=1` → PASS.
- `make lint` → exit 0; Go checks pass, TypeScript lint has 9 existing `any` warnings and no errors.
- `make test` → PASS; seluruh tes Go dan 41 tes Vitest pada 11 file lulus.
- `git diff --check` → PASS.

Tidak ada perubahan pada perilaku scheduler saat startup: ia tetap memerlukan
jobs berstatus `started` dan setidaknya satu schedule.
