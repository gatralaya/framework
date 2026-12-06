# Review Implementasi: Modul Opsional & Lazy (Revisi 5)

- **Tanggal:** 2026-12-06
- **Baseline:** `20f8918` (`main`) + working tree
- **Acuan:** [`optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md), review sebelumnya [`-v4.md`](./optional-lazy-modules-review-v4.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `internal/modules/{jobs,scheduler,mailer,tasks}`, tes lifecycle, dokumentasi.

## Ringkasan

Perbaikan inti v4 sudah masuk dan terverifikasi. Tidak ada regresi fungsional.
Sisa masalah bersifat pinggiran: cleanup saat startup gagal, satu handler bawaan
yang belum memakai context, hardening callback scheduler, dan konsistensi
dokumen/tes. **Status: layak dipakai.**

Quality gate: `make lint` exit 0 (9 warning `any` lama), `make test` exit 0
(Vitest 41 tes), `go test -race` OK pada framework/jobs/scheduler/mailer/tasks.

## Temuan v4 yang sudah diperbaiki

| v4 | Status | Bukti |
|---|---|---|
| Anggaran stop modul habis sebelum worker selesai | ✅ | `moduleCtx` dibuat setelah `server.Shutdown`; DB ditutup hanya jika server + modul berhenti (`app.go:145-158`) |
| Timeout start bisa menggantung | ✅ | `waitForStart(..., 5s)` di `bootstrap.go:52-65` |
| Status modul legacy tanpa nama / nama bentrok | ✅ | `registry.go:76-95`, panic pada duplikat |
| `.env.example` tidak konsisten sesi | ✅ | `SESSION_TTL_HOURS` dihapus, `SESSION_SECRET` ada |
| Tes integrasi `App.Start` + SIGTERM dengan job aktif | ⚠️ | Belum ada; baru tes komponen shutdown |

## Temuan saat ini

### 1. [Rendah] Startup gagal setelah modul aktif tidak membersihkan worker & DB
**Lokasi:** `app.go:84-96`, `bootstrap.go:12-33,69`

Jika `net.Listen` gagal (port dipakai) atau `Load("locales")` gagal setelah
`StartEnabledModules`, worker jobs/scheduler tetap hidup dan DB tetap terbuka.
Di `cmd/gatra/main.go` proses langsung `log.Fatalf` (OS yang bersihkan), tetapi
`Run` adalah API yang bisa di-embed.
**Saran:** cleanup terpusat — bila tahap setelah `New` gagal dan modul sudah
start, panggil `StopModules` lalu `db.Close`; tambah tes dengan port sengaja
dipakai.

### 2. [Rendah] Job maintenance bawaan tidak menghormati context
**Lokasi:** `tasks/module.go:41-57`, `tasks/repository.go:115-124`

`ctx.Err()` dicek sekali, lalu `DeleteCompletedOlderThan` memakai `db.Exec`
tanpa context. `DELETE` besar tidak bisa dibatalkan sehingga job timeout dan
`jobs.Stop` ikut tertahan. Catatan: cutoff memakai `RFC3339Nano` sedangkan
`updated_at` disimpan `RFC3339` — perbandingan teks jalan tapi bisa meleset di
bawah 1 detik.
**Saran:** `DeleteCompletedOlderThan(ctx, cutoff)` + `ExecContext`, samakan
format waktu, tes context dibatalkan.

### 3. [Rendah] Callback scheduler tanpa proteksi panic, error senyap
**Lokasi:** `scheduler/module.go:149-182`

`Enabled()`/`Payload()` milik aplikasi dipanggil langsung dari goroutine ticker;
panic mematikan proses (bandingkan `invokeHandler` + `recover` di `jobs/queue.go`).
Kegagalan `lastRun`, `Enqueue`, dan `recordRun` hanya `continue`/`_ =` tanpa log,
jadi schedule bisa tampak aktif tapi tidak pernah menghasilkan job.
**Saran:** helper yang menangkap panic + log per schedule; log setiap kegagalan
enqueue/recordRun.

### 4. [Rendah] `Shutdown(ctx)` tidak memakai deadline pemanggil untuk stop modul
**Lokasi:** `app.go:129-158`

`ctx` hanya dipakai `server.Shutdown`; stop modul selalu memakai
`context.Background()` + `moduleStopTimeout()` (default 35 detik). Kontraknya
jadi kabur, dan kegagalan stop pada jalur sinyal hanya jadi log (exit 0).
**Saran:** turunkan context modul dari `ctx` dengan
`min(deadline pemanggil, moduleStopTimeout)`, atau dokumentasikan eksplisit
bahwa `ctx` hanya mengatur drain HTTP.

### 5. [Info] `Config.SessionSecret` tidak dipakai
**Lokasi:** `config.go:14,49`, `auth/service.go:29-33`

`auth.NewService` membaca `os.Getenv("SESSION_SECRET")` sendiri dan tidak
menerima `Config`, jadi nilai dari kode tidak berpengaruh dan default ditulis di
dua tempat.
**Saran:** teruskan `cfg.SessionSecret` ke `NewService`, atau hapus field-nya.

### 6. [Info] SMTP tidak menegakkan TLS
**Lokasi:** `mailer/smtp.go:65-80`

`STARTTLS` hanya dipakai bila diiklankan server. Tanpa user/password, email bisa
terkirim plaintext (kredensial relatif aman karena `PlainAuth` menolak non-TLS).
**Saran:** opsi "wajib TLS" atau dokumentasikan konsekuensinya.

### 7. [Info] Konsistensi dokumen & tes
- `job-scheduler-mailer.md:79` bilang kunci dedupe dilepas setelah `done`/`dead`;
  untuk job scheduler, `dead` sengaja mempertahankan dedupe
  (`TestScheduleDedupeRetainedAfterDead`) — sebutkan pengecualiannya.
- Job dengan handler tak terdaftar langsung `dead` (tidak di-retry), sedangkan
  dokumen menyiratkan semua kegagalan di-retry.
- `optional-lazy-modules-spec.md:5` bilang follow-up sudah diterapkan, tapi §13
  masih punya dua item `[ ]`.

Tes yang masih kurang:
- integrasi `App.Start` + SIGTERM dengan job/request lambat aktif (gap v4);
- default OFF untuk scheduler/mailer yang membuktikan tidak ada goroutine/ticker;
- isi status sukses `/internal/health/modules` (kini hanya jalur unauthorized).

## Status kriteria §13

| Kriteria | Status |
|---|---|
| Default OFF tanpa goroutine/query polling | ⚠️ config teruji; tes goroutine scheduler/mailer belum |
| Jobs ON tanpa handler tidak polling | ✅ |
| Enqueue + proses + retry/dead end-to-end | ✅ |
| Schedule tepat waktu & tidak double-run | ✅ |
| Email log/noop tanpa jaringan, SMTP via queue | ✅ |
| Graceful shutdown tanpa leak | ⚠️ urutan sudah benar; tes SIGTERM belum |
| Modul existing lolos & rute tidak berubah | ✅ |
| `make lint` + `make test` exit 0 | ✅ |

## Prioritas

1. Cleanup saat startup gagal (#1).
2. Context pada maintenance delete (#2).
3. Hardening scheduler (#3).
4. Perjelas kontrak `Shutdown(ctx)` (#4) dan konsistenkan dokumen (#7).
5. Tambah tes SIGTERM + default-off scheduler/mailer, lalu tutup dua item §13.
