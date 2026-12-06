# Review Implementasi: Modul Opsional & Lazy (Revisi 7)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v6.md`](./optional-lazy-modules-review-v6.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes, dokumentasi.

## Ringkasan

Empat dari lima temuan v6 tuntas; temuan #1 baru tertangani sebagian. Tidak ada
blocker rilis. Sisa 6 catatan, yang paling berdampak adalah jam `moduleCtx`
yang masih berjalan selama drain HTTP sehingga anggaran stop modul bisa habis.
`make lint` dan `make test` exit 0, `-race` pada tes shutdown juga hijau.

## Status temuan v6

| v6 | Status | Bukti |
|---|---|---|
| #1 Drain memakan budget modul | **Sebagian** | `moduleCtx` tidak lagi anak `serverCtx`, tetapi dibuat di `app.go:115-118` sebelum drain — lihat temuan #1 di bawah |
| #2 Goroutine signal bocor | Beres | `serveDone` + `select` (`app.go:102-113`); goroutine keluar saat `Start` berhenti tanpa sinyal |
| #3 Dokumen TLS | Beres (halaman docs) | `job-scheduler-mailer.md:185-191` memuat `MAILER_SMTP_TLS_REQUIRED` dan kalimat TLS wajib |
| #4 Kriteria §13 + tes SIGTERM | Beres | `optional-lazy-modules-spec.md:281` dicentang; `TestStartSIGTERMStopsSlowRequestAndModule` |
| #5 Error shutdown jalur sinyal | Beres | `Start` mengembalikan `shutdown: %w` (`app.go:140-145`), diteruskan `main` via `log.Fatalf` |

## Temuan tersisa

### 1. [Sedang] Jam `moduleCtx` tetap mulai sebelum drain HTTP
**Lokasi:** `app.go:115-121,166-198`; `app.go:215-221`

Kedua context dibuat bersamaan di t0, lalu `beginShutdownWithContexts`
menjalankan `server.Shutdown(serverCtx)` lebih dulu. Jadi sisa anggaran modul =
`moduleStopTimeout() - durasi drain`, bukan durasi penuh. Contoh: `JOBS_DEFAULT_TIMEOUT=5s`
→ `moduleStopTimeout()` jatuh ke lantai 10s, sama dengan `serverCtx` 10s; jika
drain memakai seluruh 10s, `moduleCtx` sudah kedaluwarsa tepat saat `StopModules`
mulai. Bahkan default 30s job hanya menyisakan 25s setelah drain maksimum.
`TestShutdownUsesSeparateModuleBudget` tidak menangkap ini karena server tes
tidak pernah melayani koneksi sehingga `Shutdown` langsung kembali.

**Saran:** buat context modul setelah drain (mis. `beginShutdown(serverCtx, moduleTimeout)`
lalu `WithTimeout` di dalamnya), atau buat `serverCtx` selalu lebih pendek dari
anggaran modul. Tambah tes dengan request lambat ~200ms yang memastikan sisa
deadline `Stop` masih mendekati `moduleStopTimeout()`, bukan nol.

### 2. [Rendah] `JOBS_DEFAULT_TIMEOUT` tanpa batas atas memperpanjang shutdown
**Lokasi:** `config.go:66`, `app.go:215-221`

`durationMinEnv` hanya memberi batas bawah; `moduleStopTimeout()` menambah 5s
tanpa plafon. `JOBS_DEFAULT_TIMEOUT=2h` membuat jalur sinyal menunggu ~2 jam
(walu `serverCtx` hanya membatasi drain). **Saran:** beri batas atas yang wajar
(mis. ≤60s) atau pisahkan `SHUTDOWN_TIMEOUT` dari timeout job.

### 3. [Rendah] Sampel env di spek belum sinkron
**Lokasi:** `optional-lazy-modules-spec.md:112,121-129`

Blok env tidak memuat `MAILER_SMTP_TLS_REQUIRED` padahal default kini `true`
dan `.env.example` sudah memuatnya. Komentar `# bisa ikut nyala oleh scheduler`
juga menyesatkan: implementasi tidak pernah mengaktifkan jobs otomatis; scheduler
hanya mencatat peringatan `jobs_disabled`. **Saran:** samakan blok env dengan
`config.go` dan perbaiki komentar tersebut.

### 4. [Rendah] `smtpMailer.Send` tidak menghormati context setelah dial
**Lokasi:** `mailer/smtp.go:37-42,108-112`

`DialContext` menghormati context, tetapi setelah itu `conn.SetDeadline(now+10s)`
tetap dan `NewClient/StartTLS/Auth/Data/Write` tidak melihat `ctx`. Bila
`JOBS_DEFAULT_TIMEOUT` < 10s, atau shutdown berjalan, pengiriman bisa melewati
deadline handler. **Saran:** pakai deadline
`min(now+10s, ctx.Deadline())` dan uji dengan listener yang sengaja lambat.

### 5. [Info] Dua edge operasional scheduler
**Lokasi:** `scheduler/module.go:76-78,178-189,220-237`

- `last_run_at` yang gagal di-parse (`:232-235`) membuat pemanggil selalu
  `continue`, sehingga schedule berhenti permanen sampai barisnya diperbaiki.
  Lebih aman memperlakukan parse error sebagai "belum pernah jalan" agar pulih
  sendiri.
- Saat `JOBS_ENABLED=false`, scheduler tetap meng-enqueue (queue tetap
  terkonfigurasi), hanya memberi peringatan; baris `pending` menumpuk tanpa
  batas. Ini sudah diperingatkan di docs (`job-scheduler-mailer.md:213-214`),
  tetapi runtime bisa memilih untuk melewati enqueue saat jobs nonaktif.

### 6. [Info] Goroutine penunggu `Stop` bocor saat context habis
**Lokasi:** `jobs/module.go:102-112`, `scheduler/module.go:115-125`

Keduanya membuat goroutine `wg.Wait()` per pemanggilan `Stop`. Jika context
kedaluwarsa, `Stop` kembali tanpa menunggu dan goroutine tetap hidup sampai
worker selesai. Dampaknya kecil karena terjadi saat proses berhenti, tetapi
bisa dirapikan dengan channel `done` yang dipakai ulang.

## Verifikasi

- `make lint` → exit 0 (golangci 0 issue; 9 warning `any` lama).
- `make test` → exit 0 (semua paket Go OK; Vitest 41/41).
- `go test -race ./internal/framework -run 'TestStartSIGTERM|TestShutdown|TestStartListen|TestServeWaits'` → PASS.

## Urutan penanganan

#3 (dokumen) → #1 → #4 → #2 → #5/#6.

## Status tindak lanjut

Semua catatan v7 telah ditutup:

1. Context stop modul dibuat setelah drain HTTP selesai.
2. Timeout job dibatasi maksimal 60 detik dan anggaran shutdown dibatasi.
3. Blok env spek menyinkronkan `MAILER_SMTP_TLS_REQUIRED`.
4. SMTP menghormati deadline context dan membatalkan koneksi saat context selesai.
5. Scheduler memperlakukan `last_run_at` rusak sebagai belum pernah jalan dan
   melewati enqueue saat jobs dimatikan.
6. Stop jobs/scheduler memakai channel tunggu yang dapat dipakai ulang.

Verifikasi akhir: `make lint`, `make test`, dan race test lifecycle lulus.
