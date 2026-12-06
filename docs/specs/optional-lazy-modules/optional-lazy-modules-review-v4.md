# Review Implementasi: Modul Opsional & Lazy (Revisi 4)

- **Tanggal review:** 2026-12-06
- **Baseline commit:** `20f8918` (`main`) + perubahan working tree
- **Spek acuan:** [`docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md)
- **Review sebelumnya:** [`docs/specs/optional-lazy-modules/optional-lazy-modules-review-v3.md`](./optional-lazy-modules-review-v3.md)
- **Dokumentasi fitur:** [`internal/modules/docs/content/job-scheduler-mailer.md`](../internal/modules/docs/content/job-scheduler-mailer.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `cmd/gatra/main.go`,
  `internal/modules/{jobs,scheduler,mailer}`, perubahan `tasks`/`index`, beserta tes.

## Ringkasan

Seluruh temuan v3 sudah ditangani, termasuk isu shutdown ganda yang sebelumnya
berstatus tinggi. Jalur shutdown kini memakai `sync.Once` dan `Serve` menunggu
cleanup selesai, sehingga `StopModules`/`db.Close` tidak lagi berjalan dua kali.

Quality gate hijau:

- `make lint` → **exit 0** (0 error; 9 warning `any` lama di view React)
- `make test` → **exit 0** (Go semua paket OK, Vitest 41 tes OK)
- `go test -race ./internal/framework ./internal/modules/{jobs,scheduler,mailer,tasks}` → **OK**

Tidak ada regresi fungsional yang saya temukan. Sisa masalah bersifat lebih
sempit: **urutan anggaran waktu shutdown** (satu-satunya yang berpotensi menyentuh
DB saat worker masih hidup), plus beberapa kerapian registry/config/tes.
Status keseluruhan: **layak dipakai**, dengan satu perbaikan shutdown yang
disarankan sebelum dianggap benar-benar tuntas.

---

## Temuan v3 yang sudah diperbaiki

| Temuan v3 | Status | Bukti |
|---|---|---|
| #1 Shutdown ganda dan saling balapan | ✅ Selesai | `app.go:138-164` memakai `sync.Once`; `Serve` menunggu `shutdownDone` (`app.go:126-129`). Tes `TestShutdownRunsCleanupOnce` dan `TestServeWaitsForSingleShutdownCleanup` |
| #2 `SCHEDULER_LOCK_TTL` config mati | ✅ Selesai | Dihapus dari `Config`, `Default()`, `.env.example`, spek, dan docs. `grep` hanya menyisakan catatan review lama |
| #3 Timeout start menutup DB saat goroutine `Start` hidup | ✅ Selesai | `bootstrap.go:37-40,52-58` memakai `startCtx` yang bisa dibatalkan dan menunggu `<-startDone` sebelum `StopModules`/`db.Close` |
| #4 Scheduler enqueue ganda saat `recordRun` gagal | ✅ Sebagian besar | `scheduler/module.go:172-178` menambahkan `DedupeKey: schedule:<name>:<window>` |
| #5 Rate limit mailer menghabiskan attempt | ✅ Selesai | Handler mengembalikan `jobs.ErrRetryLater`; `queue.go` mengembalikan attempt (`TestRetryLaterDoesNotIncrementAttempts`) |
| #6 Nama modul legacy bentrok di health | ⚠️ Sebagian | `RegisterModule` memberi `legacy-N` + tes, tetapi `status.Name` masih kosong (lihat temuan #3 di bawah) |

Perbaikan tambahan: modul `index` terdaftar bernama, test lifecycle start/stop
berurutan terbalik, dan test health privat sudah ada.

---

## Temuan saat ini

### 1. [Sedang] Anggaran waktu stop modul habis sebelum worker selesai, lalu DB tetap ditutup

**Lokasi:** `internal/framework/app.go:105-109,138-164,175-180`

`moduleCtx` dibuat **sebelum** `server.Shutdown`, sehingga jamnya berjalan
bersamaan dengan penantian koneksi HTTP:

```go
serverCtx, _ := context.WithTimeout(..., 10*time.Second)
moduleCtx, _ := context.WithTimeout(..., a.moduleStopTimeout()) // mulai sekarang
a.beginShutdown(serverCtx, moduleCtx)
```

Dengan default `JOBS_DEFAULT_TIMEOUT=30s`, `moduleStopTimeout` = 35 detik.
Jika `server.Shutdown` menghabiskan 10 detik untuk request yang masih aktif,
`StopModules` hanya punya sisa ±25 detik, sedangkan handler job bisa berjalan
hingga 30 detik. `jobs.Stop` lalu mengembalikan `ctx.Err()`, tetapi
`beginShutdown` tetap melanjutkan `a.db.Close()` (`app.go:150-152`). Worker yang
belum selesai bisa memakai koneksi DB yang sudah ditutup.

`Shutdown(ctx)` publik (`app.go:133-135`) memakai context yang sama untuk server
dan modul, jadi context pendek dari pemanggil bisa langsung melewati graceful
stop modul dan menutup DB.

**Saran:**

- Buat `moduleCtx` **setelah** `server.Shutdown` selesai, atau tambahkan durasi
  drain server ke `moduleStopTimeout` (mis. `10s + JobsDefaultTimeout + 5s`).
- Untuk `Shutdown(ctx)`, turunkan context modul sendiri dari deadline pemanggil
  (mis. `context.WithTimeout(ctx, moduleStopTimeout)`), bukan memakai `ctx` yang
  mungkin sudah kedaluwarsa.
- Jika `StopModules` timeout, jangan langsung `db.Close()` selama worker masih
  hidup; setidaknya catat status gagal dan biarkan proses keluar setelah worker
  benar-benar berhenti.
- Tambahkan tes: job lambat (mendekati `JOBS_DEFAULT_TIMEOUT`) + request lambat,
  kirim shutdown, pastikan DB baru ditutup setelah worker selesai.

Catatan: `TestServeWaitsForSingleShutdownCleanup` menguji replika alur `Serve`,
bukan `App.Start` + SIGTERM, jadi skenario di atas belum tercakup.

### 2. [Rendah] Timeout start bisa menggantung selamanya

**Lokasi:** `internal/framework/bootstrap.go:52-58`

Setelah 10 detik, bootstrap memanggil `startCancel()` lalu `<-startDone`.
Jika ada modul yang `Start`-nya mengabaikan context dan tidak pernah kembali,
bootstrap menggantung tanpa batas — timeout 10 detik menjadi tidak efektif.
Ini lebih aman daripada v3 (DB tidak ditutup di bawah goroutine yang hidup),
tetapi kontraknya perlu dipertegas.

**Saran:** setelah `startCancel()`, tunggu dengan batas kedua (mis. 5 detik);
jika tetap belum selesai, return error tanpa menutup DB (biarkan proses keluar),
atau dokumentasikan bahwa `Start` wajib menghormati context dan tidak boleh
blocking.

### 3. [Rendah] Status modul legacy tetap tanpa nama, dan penamaan bisa bentrok

**Lokasi:** `internal/framework/registry.go:76-92`

`RegisterModule` mengisi `moduleRegistration.name` dengan `legacy-N`, tetapi
`moduleRegistration.status.Name` dibiarkan kosong. Akibatnya `ModuleStatuses()`
mengembalikan entri dengan `name: ""`, sehingga health endpoint menampilkan modul
tanpa nama. Selain itu, penghitungan `legacyCount` berbasis prefix dapat
menghasilkan duplikat jika ada modul bernama `legacy-2` yang didaftarkan lewat
`RegisterModuleNamed`.

**Saran:** isi `status.Name` di `RegisterModule`, gunakan counter monoton
(atau cek konflik nama), dan validasi nama duplikat di `RegisterModuleNamed`.

### 4. [Rendah] `.env.example` masih tidak konsisten untuk sesi

**Lokasi:** `.env.example:4`

`SESSION_TTL_HOURS=168` masih dicantumkan, tetapi tidak dibaca di mana pun
(`auth.NewService` memakai `tokenTTL` hardcoded 24 jam). Sebaliknya
`SESSION_SECRET` — yang benar-benar dipakai `config.go` dan `auth/service.go` —
tidak ada di `.env.example`. Ini bukan bagian inti modul opsional, tetapi
berhubungan langsung dengan kerapian konfigurasi yang jadi temuan v2/v3.

**Saran:** hapus `SESSION_TTL_HOURS` (atau sambungkan ke service), dan tambahkan
`SESSION_SECRET` dengan nilai contoh yang jelas bukan produksi.

### 5. [Rendah/Info] Dedupe scheduler belum menutup semua celah

**Lokasi:** `internal/modules/scheduler/module.go:172-179`

`DedupeKey` per jendela waktu sudah memperbaiki kasus utama. Namun kunci dedupe
dilepas saat job `done`/`dead` (`queue.go`). Jika `recordRun` gagal terus dan job
selesai lebih cepat dari interval, tick berikutnya masih bisa memasukkan job
baru pada jendela yang sama. Dampaknya kecil karena `recordRun` normalnya cepat.

**Saran opsional:** catat `last_run_at` dalam transaksi yang sama dengan enqueue,
atau pertahankan dedupe sampai `recordRun` berhasil.

### 6. [Info] Dua kriteria penerimaan §13 masih terbuka

`docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md:276,281` masih menandai `[ ]` untuk:

- default OFF benar-benar tanpa goroutine/query polling, dan
- graceful shutdown tanpa leak.

Ini jujur dan konsisten dengan temuan #1. Setelah perbaikan shutdown dan
penambahan tes yang sesuai, keduanya bisa dicentang.

---

## Kualitas tes

Tes baru yang relevan dan sudah baik:

- `TestShutdownRunsCleanupOnce` — memastikan `StopModules` hanya sekali walau
  `beginShutdown` dipanggil bersamaan.
- `TestServeWaitsForSingleShutdownCleanup` — memastikan jalur `Serve` menunggu
  cleanup selesai.
- `TestModuleLifecycleStartStopAndReverse`, `TestDisabledModuleDoesNotStop`,
  `TestModuleStartFailureIsRecorded` — lifecycle dan urutan stop.
- `TestLegacyRegistrationsUseUniqueNames` — nama legacy unik.
- `TestRetryLaterDoesNotIncrementAttempts` — rate limit mailer tidak menghabiskan
  attempt.
- `TestFeatureConfigBounds` / `TestLazyFeatureDefaultsOff` — batas dan default
  config.

Yang masih kurang:

- **Tes integrasi `App.Start` + SIGTERM** dengan job/request yang masih berjalan
  (akan menangkap temuan #1).
- Tes bahwa `StopModules` yang timeout tidak diikuti `db.Close` saat worker hidup.
- Tes default OFF benar-benar tidak menambah goroutine/polling (bisa dengan
  `runtime.NumGoroutine` atau hitungan query).
- Tes `mailer.Send` benar-benar memasukkan `mail.send` ke queue saat
  `MAILER_ENABLED=true`, `MAILER_PROVIDER=smtp`, dan `JOBS_ENABLED=true`.
- Tes isi `state` tiap modul di `/internal/health/modules` (termasuk `index`).

---

## Status kriteria penerimaan (§13)

| Kriteria | Status | Catatan |
|---|---|---|
| Default OFF tanpa goroutine/query polling | ⚠️ | Default diuji, tetapi belum ada tes goroutine/polling |
| Jobs ON tanpa handler tidak polling agresif | ✅ | `handlerCount == 0` → disabled |
| Enqueue + proses end-to-end, retry/dead | ✅ | Tes unit lengkap |
| Schedule tepat waktu & tidak double-run | ✅ | Persistensi `last_run_at` + dedupe jendela |
| Email log/noop tanpa jaringan, SMTP lewat queue | ✅ | Rate limit & header injection teruji |
| Graceful shutdown tanpa leak | ⚠️ | Jalur ganda sudah hilang; sisa urutan anggaran waktu (temuan #1) |
| Modul existing lolos tes & rute tidak berubah | ✅ | Semua tes hijau |
| `make lint` + `make test` exit 0 | ✅ | Terverifikasi |

---

## Prioritas perbaikan

1. **Perbaiki urutan anggaran shutdown** (temuan #1): buat context modul setelah
   drain server, dan jangan tutup DB jika worker belum berhenti.
2. Tambahkan **tes integrasi shutdown** dengan job/request aktif.
3. Rapikan registry legacy: isi `status.Name`, cegah nama duplikat (temuan #3).
4. Pertegas timeout start bila `Start` mengabaikan context (temuan #2).
5. Rapikan `.env.example` (`SESSION_SECRET` vs `SESSION_TTL_HOURS`) dan tutup
   dua item checklist §13 setelah tesnya ada.
