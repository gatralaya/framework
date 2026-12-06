# Review Implementasi: Modul Opsional & Lazy (Revisi 6)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v5.md`](./optional-lazy-modules-review-v5.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes, dokumentasi.

## Ringkasan

Seluruh temuan v5 sudah ditangani dan terverifikasi. Tidak ada blocker rilis.
Sisa 5 catatan: satu perlu diperbaiki (**budget stop modul tergerus drain
HTTP**), sisanya kebocoran goroutine kecil, dokumentasi TLS yang belum sinkron,
kriteria §13, dan pelaporan error shutdown. `make lint` dan `make test` exit 0.

## Sudah diperbaiki sejak v5

| v5 | Bukti |
|---|---|
| #1 Startup gagal tidak cleanup | `app.go:93-96` memanggil `beginShutdown` saat listen gagal; `TestStartListenFailureStopsModulesAndClosesDB` |
| #2 Maintenance abaikan context | `DeleteCompletedOlderThan(ctx, cutoff)` + `ExecContext` + format `RFC3339`; `TestDeleteCompletedOlderThanHonorsCanceledContext` |
| #3 Scheduler tanpa panic guard & log | `invokeEnabled`/`invokePayload` + log enqueue/recordRun; `TestSchedulerCallbacksRecoverPanic` |
| #4 `Shutdown(ctx)` tidak pakai deadline pemanggil | `moduleCtx` diturunkan dari context pemanggil (`app.go:150`) + komentar kontrak |
| #5 `SessionSecret` tak dipakai | `NewService(repo, a.Config().SessionSecret)` + `TestSessionSecretOverrideIsUsedByService` |
| #6 SMTP tidak paksa TLS | `MAILER_SMTP_TLS_REQUIRED` default `true`; `smtp.go:74` menolak tanpa STARTTLS |
| #7 Dokumen & gap tes | Pengecualian dedupe `dead` + handler tak terdaftar didokumentasikan; tes default-off scheduler/mailer dan health sukses ditambahkan |

## Temuan tersisa

### 1. [Sedang] Drain HTTP memakan budget stop modul
**Lokasi:** `app.go:108,150`, `config.go:66`

Jalur sinyal membuat `serverCtx` 10 detik, lalu `moduleCtx` diturunkan darinya
dengan `moduleStopTimeout()` (35 detik). Karena deadline diwarisi, batas
efektifnya tetap **t0+10s**. Jika request lambat menghabiskan drain, `moduleCtx`
sudah kedaluwarsa sebelum modul dihentikan — job dengan timeout default 30 detik
tidak pernah mendapat anggaran penuh. Urutan sudah benar, tetapi deadline masih
diwarisi dari context yang dibuat sebelum drain, jadi sebagian masalah v4 #1
kembali.

**Saran:** pisahkan anggaran, mis. `beginShutdown(serverCtx, moduleCtx)`. Jalur
sinyal memberi `moduleCtx` baru berdurasi `moduleStopTimeout()`; `Shutdown(ctx)`
publik tetap memakai `ctx` pemanggil. Tes: request lambat 8–9 detik + job lambat,
pastikan `Stop` masih mendapat sisa budget penuh.

### 2. [Rendah] Goroutine signal bocor saat `Start` berhenti tanpa sinyal
**Lokasi:** `app.go:101-113`

`<-sigCh` tidak pernah selesai; `signal.Stop` hanya menghentikan pengiriman, bukan
menutup channel. Setiap `Start` yang keluar karena serve error atau `Shutdown`
programatik meninggalkan satu goroutine.
**Saran:** `signal.NotifyContext` dan `select` pada `ctx.Done()`.

### 3. [Rendah] Dokumentasi SMTP TLS belum sinkron dengan default baru
**Lokasi:** `job-scheduler-mailer.md:181-188`, `config.go:77`, `smtp.go:74`

Tabel env belum memuat `MAILER_SMTP_TLS_REQUIRED`, dan baris 188 masih menulis
"`STARTTLS` bila tersedia" padahal default-nya kini **wajib**. Akibatnya server
tanpa STARTTLS (mis. relay port 25 atau MailHog) langsung gagal tanpa petunjuk
bahwa harus set `false`. **Saran:** tambah baris tabel + contoh `.env`, perbaiki
kalimat, dan catat perubahan default ini.

### 4. [Rendah] Kriteria §13 graceful shutdown belum tertutup
**Lokasi:** `optional-lazy-modules-spec.md:281`

Item masih `[ ]`, dan belum ada tes yang benar-benar mengirim SIGTERM saat job
atau request berjalan. Tes komponen shutdown sudah bagus, tetapi integrasi
`Start` + sinyal belum ada. **Saran:** tambah satu tes integrasi dengan job
lambat, lalu centang; atau sesuaikan klaim status di header spek.

### 5. [Info] Kegagalan shutdown jalur sinyal tidak terlihat
**Lokasi:** `app.go:110-112,125-128`

Error shutdown hanya di-log; `Start` tetap mengembalikan `nil` saat
`ErrServerClosed`, sehingga proses keluar dengan status 0 meski modul gagal
berhenti. Minimal perjelas log; idealnya error diteruskan agar supervisor tahu.

## Verifikasi

- `make lint` → exit 0 (golangci 0 issue, tsc OK, 9 warning `any` lama).
- `make test` → exit 0 (Go semua paket OK, Vitest 41/41).
- `go test -race` pada framework/jobs/scheduler/mailer/tasks → OK.

## Kesimpulan

Layak dipakai. Urutan penanganan termurah: #3 (dokumen) → #2 → #1 → tambah tes
#4; #5 bisa menyusul.
