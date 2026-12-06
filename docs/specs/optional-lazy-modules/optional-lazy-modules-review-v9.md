# Review Implementasi: Modul Opsional & Lazy (Revisi 9)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v8.md`](./optional-lazy-modules-review-v8.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes, dan dokumentasi.

## Ringkasan

Semua temuan v8 sudah ditindaklanjuti dan terverifikasi. Tidak ada blocker
rilis. Sisa beberapa catatan kecil yang mayoritas bersifat kosmetik/observability:
klaim metrik pada spek §10 belum diimplementasikan, helper `QueueDepth` menjadi
kode mati, gate scheduler hanya melihat flag config (bukan status modul jobs),
dan satu tes belum menegaskan state `disabled`. `make lint`, `make test`, serta
tes `-race` pada lifecycle modul semuanya lulus.

## Status tindak lanjut v8

| v8 | Status | Verifikasi |
|---|---|---|
| #1 Docs scheduler vs perilaku jobs-off | Beres | Docs kini menyatakan scheduler `disabled`, ticker tidak dibuat, schedule tidak di-query (`job-scheduler-mailer.md:213-215`). `Start` benar-benar berhenti sebelum ticker saat `JOBS_ENABLED=false` (`scheduler/module.go:71-74`); tidak ada log skip berulang |
| #2 Endpoint health vs spek §10 | Beres (klaim diturunkan) | Spek §10 sekarang jujur menyebut payload hanya `name`/`state`/`last_error`/`health_error` (`optional-lazy-modules-spec.md:254`) |
| #3 Error `claim` job ditelan | Beres | `processDue` memanggil `logClaimError` (`jobs/queue.go:190-193`); rate-limit 10s dengan `claimLogMu` (`:225-239`); diuji `TestClaimErrorsAreLoggedWithRateLimit` |
| #4 Kriteria shutdown §13 | Beres (pengecualian didokumentasikan) | §11 dan §13 kini menyebut eksplisit satu waiter bisa bertahan sampai worker selesai, tetapi tidak bertambah per pemanggilan (`optional-lazy-modules-spec.md:262,282`) |

## Temuan tersisa

### 1. [Rendah] Spek §10 masih menjanjikan metrik yang belum ada
**Lokasi:** `docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md:255`, `internal/modules/jobs/queue.go:197-221`, `internal/modules/mailer/module.go:142`

Spek masih menulis:

> Metrik minimal (log/expvar): jumlah job pending/running/dead, durasi job, jumlah email terkirim/gagal.

Implementasi hanya menghasilkan log lifecycle `job.start`/`job.done`/`job.failed`,
`job.claim`, `job.recovery`, dan `mail.log` untuk provider log. Tidak ada expvar
maupun log jumlah per status, durasi eksekusi, atau counter email berhasil/gagal.
Contoh log transisi di spek juga memakai `enabled=true`, sedangkan
`SetModuleState` hanya menulis `module=<nama> state=<state>`
(`registry.go:194`).

Pilih salah satu: tambahkan metrik ringan (expvar/log periodik) atau turunkan
klaim §10 seperti yang sudah dilakukan untuk `queue depth`/`next_run`.

### 2. [Info] `QueueDepth` menjadi kode mati
**Lokasi:** `internal/modules/jobs/queue.go:369-393`

Setelah klaim endpoint diturunkan, `QueueDepth` tidak lagi dipanggil di mana pun
(termasuk tes). Helper ini masih berguna untuk observability, jadi sebaiknya
di-wire ke endpoint health/metrics atau dihapus agar tidak menimbulkan kesan
fitur yang sebenarnya belum terpasang.

### 3. [Info] Scheduler melihat flag config, bukan status aktual modul jobs
**Lokasi:** `internal/modules/scheduler/module.go:71`, `internal/modules/jobs/module.go:80-95`

Scheduler hanya memeriksa `cfg.JobsEnabled`. Modul jobs sendiri bisa berakhir
`disabled` walaupun flag aktif, yaitu ketika tidak ada handler terdaftar
(`jobs/module.go:84-89`). Pada kondisi itu scheduler tetap membuat ticker dan
meng-enqueue job ke queue tanpa worker. Di repo ini tidak terpicu karena
`tasks` selalu mendaftarkan `tasks.maintenance`, tetapi handshake status antar
modul akan lebih tepat daripada sekadar membaca flag.

Sekaligus, jobs yang disabled karena tanpa handler tidak menulis log apa pun,
berbeda dari scheduler yang mencatat `reason=jobs_disabled`. Satu baris log saat
transisi akan memudahkan diagnosis operator.

### 4. [Info] Tes gating scheduler belum menegaskan state `disabled`
**Lokasi:** `internal/modules/scheduler/scheduler_test.go:225-253`

`TestSchedulerDisabledWhenJobsAreDisabled` hanya memeriksa `m.cancel == nil`.
Tes belum memastikan status modul benar-benar `disabled` seperti yang diklaim
dokumentasi. Menambahkan assert pada `ModuleStatuses()` akan mengunci perilaku
gating agar tidak diam-diam berubah menjadi `started` tanpa ticker.

## Verifikasi

- `make lint` → exit 0 (golangci 0 issue; 9 warning `any` lama).
- `make test` → exit 0 (semua paket Go OK; Vitest 11 file / 41 tes lulus).
- `go test -race ./internal/framework ./internal/modules/jobs ./internal/modules/scheduler ./internal/modules/mailer` → PASS.

## Prioritas

Semua temuan non-blocking di atas telah ditindaklanjuti; tidak ada keputusan
lanjutan yang tertunda.

## Tindak lanjut

| Temuan | Penyelesaian |
|---|---|
| #1 Klaim metrik §10 belum tersedia | Klaim metrik agregat diturunkan: dokumentasi kini membedakan log per kejadian dari metrik yang belum diekspos. Format contoh transisi state disesuaikan dengan log aktual. |
| #2 `QueueDepth` tidak digunakan | Helper dihapus agar tidak menyiratkan observability yang belum terhubung. |
| #3 Scheduler hanya membaca flag config | Scheduler kini hanya berjalan bila modul `jobs` berstatus `started`; jika tidak, ia mencatat alasan dan menjadi `disabled`. |
| #4 State `disabled` belum ditegaskan | Tes scheduler kini mengassert state `disabled`, termasuk saat jobs tidak aktif atau modul jobs belum started. |

Verifikasi setelah tindak lanjut:

- `go test ./internal/modules/scheduler ./internal/modules/jobs` → PASS.
- `make lint` → PASS (golangci 0 issue; 9 warning TypeScript `any` yang sudah ada).
- `make test` → PASS (semua paket Go; Vitest 11 file / 41 tes).
- `go test -race ./internal/framework ./internal/modules/jobs ./internal/modules/scheduler ./internal/modules/mailer` → PASS.
- `git diff --check` → PASS.
