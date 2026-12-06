# Review Implementasi: Modul Opsional & Lazy (Revisi 8)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v7.md`](./optional-lazy-modules-review-v7.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes, dan dokumentasi.

## Ringkasan

Semua temuan v7 sudah diimplementasikan; lima tuntas penuh dan satu tuntas sesuai
saran. Tidak ada blocker rilis. Sisa 4 catatan kecil: dokumentasi scheduler yang
kini tidak sesuai perilaku, divergensi endpoint health terhadap spek, error claim
job yang tidak terlog, dan kriteria shutdown di spek yang berubah cakupannya.
`make lint`, `make test`, dan tes `-race` pada lifecycle modul semuanya lulus.

## Status tindak lanjut v7

| v7 | Status | Verifikasi |
|---|---|---|
| #1 Drain memakan budget modul | Beres | `moduleCtx` dibuat setelah `server.Shutdown` (`app.go:158-178`); `TestServeWaitsForSingleShutdownCleanup` memastikan sisa deadline `Stop` ≥700ms setelah drain 100ms |
| #2 Timeout job tanpa batas atas | Beres | `durationRangeEnv` membatasi `JOBS_DEFAULT_TIMEOUT` ke 1–60s (`config.go:66`); `moduleStopTimeout()` dibatasi 65s (`app.go:219-227`) |
| #3 Sampel env spek | Beres | `optional-lazy-modules-spec.md:128` memuat `MAILER_SMTP_TLS_REQUIRED`; komentar scheduler sudah dikoreksi |
| #4 SMTP tidak menghormati context | Beres | Deadline memakai `min(now+10s, ctx.Deadline())` + `context.AfterFunc` (`mailer/smtp.go:38-50`); diuji `TestSMTPHonorsCanceledContext` |
| #5 Edge scheduler | Beres | `last_run_at` rusak pulih sebagai "belum pernah jalan" (`scheduler/module.go:230-239`); enqueue dilewati saat jobs off (`:175-177`); ada tesnya |
| #6 Goroutine penunggu `Stop` | Beres (sesuai saran) | `stopOnce` + channel `stopDone` dipakai ulang (`jobs/module.go:104-114`, `scheduler/module.go:117-127`); tidak lagi membuat goroutine baru per pemanggilan |

## Temuan tersisa

### 1. [Rendah] Dokumentasi scheduler bertolak belakang dengan perilaku jobs-off
**Lokasi:** `internal/modules/docs/content/job-scheduler-mailer.md:213-214`, `scheduler/module.go:79,167,175-177`

Runtime sekarang **tidak** meng-enqueue saat `JOBS_ENABLED=false`, tetapi halaman
docs masih menyatakan bahwa schedule "hanya akan menumpuk sebagai `pending`".
Kalimat itu perlu diganti menjadi "scheduler melewati enqueue dan mencatat
`skipped=jobs_disabled`".

Selain itu, scheduler tetap membuat ticker dan berstatus `started` saat jobs
dimatikan. Setiap putaran ia tetap menjalankan query `last_run_at` per schedule
lalu menulis log skip, sehingga pada default 30s log bisa terisi berulang tanpa
kegunaan. Pertimbangkan `Start` menandai modul `disabled` bila jobs off (config
bersifat statis), atau menulis log skip hanya sekali per schedule.

### 2. [Rendah] Endpoint health belum sesuai spek observability
**Lokasi:** `docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md:254`, `internal/framework/registry.go:282-305`, `internal/modules/jobs/queue.go:348`

Spek menyebut `/internal/health/modules` menampilkan state, `last_error`,
**queue depth**, dan **next run**. Implementasi hanya mengirim `name`, `state`,
`last_error`, dan `health_error`. Helper `QueueDepth` sudah ada tetapi tidak
dipakai di mana pun, dan `next_run` belum dihitung. Pilih salah satu: lengkapi
endpoint atau turunkan klaim di spek agar tidak menyesatkan operator.

### 3. [Info] Error `claim` job ditelan tanpa log
**Lokasi:** `internal/modules/jobs/queue.go:185-190`

`processDue` mengembalikan `false` untuk semua error `claim` tanpa mencatat
apa pun:

```go
job, ok, err := q.claim(ctx, workerID)
if err != nil || !ok {
    return false
}
```

Jika SQLite mengalami `busy`/error yang persisten, worker tampak diam tanpa
jejak di log. Scheduler sudah mencatat error query-nya; jobs sebaiknya melakukan
hal yang sama (setidaknya sekali per beberapa detik agar tidak membanjiri log).

### 4. [Info] Kriteria shutdown §13 berubah cakupan; goroutine penunggu tetap bisa melewati `Stop`
**Lokasi:** `docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md:282`, `jobs/module.go:99-115`, `scheduler/module.go:112-128`

Butir §13 sebelumnya menuntut "tanpa goroutine leak terdeteksi di tes", kini
diganti menjadi "job running basi dipulihkan saat startup". Perbaikan v7 hanya
membatasi jumlah goroutine penunggu menjadi satu; bila context `Stop` habis,
goroutine `wg.Wait()` masih hidup sampai worker benar-benar selesai. Dampaknya
kecil karena terjadi tepat saat proses berhenti, tetapi kriteria asli tidak lagi
diuji. Sebaiknya pertahankan kriteria tersebut dengan tes eksplisit, atau tulis
pengecualiannya secara jujur di spek.

## Verifikasi

- `make lint` → exit 0 (golangci 0 issue; 9 warning `any` lama).
- `make test` → exit 0 (semua paket Go OK; Vitest 11 file / 41 tes lulus).
- `go test -race ./internal/framework -run 'TestSIGTERM|TestShutdown|TestStartListen|TestServeWaits'` → PASS.
- `go test -race ./internal/modules/{jobs,scheduler,mailer}` → PASS.

## Prioritas

Perbarui docs scheduler (#1) → putuskan endpoint health (#2) → tambah log error
claim (#3) → rapikan kriteria §13 (#4).

## Status tindak lanjut

Semua temuan ditutup:

1. Docs menjelaskan bahwa scheduler hanya hidup jika jobs aktif. Saat
   `JOBS_ENABLED=false`, `Start` menandai scheduler `disabled` tanpa ticker,
   query jadwal, atau log berulang.
2. Klaim endpoint health di spek diselaraskan dengan payload saat ini:
   `name`, `state`, `last_error`, dan `health_error` bila pemeriksaan gagal.
   Queue depth dan `next_run` dicatat sebagai belum tersedia, bukan dijanjikan.
3. Error claim job kini dicatat paling sering sekali per 10 detik per queue;
   pembatalan context saat shutdown tidak dicatat sebagai error claim.
4. Spek menjelaskan bahwa handler yang mengabaikan context dapat membuat satu
   waiter tetap hidup setelah deadline Stop, sampai worker kembali. Channel
   waiter yang reusable mencegah waiter bertambah untuk pemanggilan berikutnya.

Tes terarah untuk scheduler jobs-off dan rate-limit log claim ditambahkan.
Verifikasi akhir:

- `make lint` → exit 0; golangci 0 issue, 9 warning TypeScript `any` yang sudah ada.
- `make test` → exit 0; seluruh tes Go dan 41 tes Vitest lulus.
- `go test -race ./internal/framework ./internal/modules/jobs ./internal/modules/scheduler` → PASS.
