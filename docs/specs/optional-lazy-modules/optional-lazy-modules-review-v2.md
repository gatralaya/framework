# Review Implementasi: Modul Opsional & Lazy (Revisi 2)

- **Tanggal review:** 2026-12-06
- **Baseline commit:** `20f8918` (`main`) + perubahan working tree
- **Spek acuan:** [`docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md)
- **Review sebelumnya:** [`docs/specs/optional-lazy-modules/optional-lazy-modules-review.md`](./optional-lazy-modules-review.md)
- **Dokumentasi fitur:** [`internal/modules/docs/content/job-scheduler-mailer.md`](../internal/modules/docs/content/job-scheduler-mailer.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `cmd/gatra/main.go`, `internal/modules/{jobs,scheduler,mailer}`, perubahan `tasks`, beserta tes.

## Ringkasan

Perubahan terbaru memperbaiki hampir semua temuan review sebelumnya. Quality gate tetap hijau:

- `make lint` → **exit 0** (0 error; 9 warning `any` lama di view React)
- `make test` → **exit 0** (Go semua paket OK, Vitest 41 tes OK)
- `go test -race ./internal/framework ./internal/modules/{jobs,scheduler,mailer,tasks}` → **OK**

Namun ada **satu regresi kritis** yang membuat worker hanya hidup ±10 detik setelah startup, plus beberapa isu menengah. Status: **belum siap dianggap selesai** sampai regresi ini diperbaiki.

---

## Temuan lama yang sudah diperbaiki

| Temuan sebelumnya | Status | Bukti |
|---|---|---|
| Endpoint `/internal/jobs/enqueue` terbuka dan aktif saat disabled | ✅ Selesai | Rute dihapus dari `jobs/module.go`; enqueue hanya lewat API Go |
| In-flight job tertinggal `running` saat shutdown | ⚠️ Sebagian | `context.WithoutCancel` dipakai; ada `recoverRunning` (lihat temuan baru #2) |
| Throughput 1 job per poll interval | ✅ Selesai | Worker drain sampai kosong, cap 100 per putaran (`queue.go:163-170`), ada tes `TestQueueDrainsBacklogInOnePoll` |
| Health endpoint tanpa nama modul & cek sebelum auth | ✅ Sebagian | `RegisterModuleNamed`, `Private(...)` membungkus handler; detail kecil tersisa |
| Config scheduler/mailer tidak dipakai | ✅ Selesai | `SchedulerMaxWorkers`, `SchedulerLockTTL`, `MailerMaxWorkers`, `MailerRatePerMin` kini dipakai |
| Job cleanup hanya stub | ✅ Selesai | `tasks.maintenance` menghapus task selesai + job `done`/`dead` > 30 hari |
| Format waktu RFC3339Nano rawan ordering | ✅ Selesai | Layout tetap `fixedTimeLayout` (`queue.go:39-43`) |
| Dedupe key tidak bisa dipakai ulang | ✅ Selesai | `dedupe_key` dilepas saat `done`/`dead`, ada tes `TestDedupeKeyReusableAfterTerminal` |
| Mailer tanpa HTML, tanpa TLS 465, log alamat | ✅ Selesai | Multipart HTML, implicit TLS 465, log hanya subject |
| Tidak ada log eksekusi job | ✅ Selesai | `job.start`, `job.done`, `job.failed` + `job_id` |
| Boot tanpa timeout | ⚠️ Regresi | Timeout ditambahkan, tetapi dipakai sebagai parent lifetime worker (lihat temuan #1) |

---

## Temuan saat ini

### 1. [Kritis] Worker berhenti setelah ±10 detik karena context startup dipakai sebagai parent

**Lokasi:** `internal/framework/bootstrap.go:36-38`, `internal/modules/jobs/module.go:89-91`, `internal/modules/scheduler/module.go:79-80`

`Run` membuat context dengan timeout 10 detik lalu meneruskannya ke `StartEnabledModules`:

```go
startCtx, startCancel := context.WithTimeout(context.Background(), 10*time.Second)
defer startCancel()
if err := a.StartEnabledModules(startCtx); err != nil { ... }
return a.Start()
```

Modul meneruskan context itu sebagai induk worker:

```go
workerCtx, cancel := context.WithCancel(ctx) // ctx = startCtx
m.queue.Start(workerCtx, &m.wg)
```

Karena `startCtx` kedaluwarsa setelah 10 detik, `workerCtx` ikut dibatalkan. Artinya **job worker dan scheduler ticker berhenti sekitar 10 detik setelah server start**, lalu tidak ada job/schedule yang diproses lagi sampai proses restart. Ini tidak terdeteksi tes karena semuanya memakai context sendiri dan selesai < 10 detik.

**Perbaikan yang disarankan:**

- Pisahkan context inisialisasi dari context lifetime. `Start` boleh memakai deadline untuk inisialisasi, tetapi worker harus memakai context aplikasi yang hanya dibatalkan saat shutdown.
- Opsi paling sederhana: di `bootstrap.go` kirim `context.Background()`/context aplikasi, dan beri timeout hanya untuk menunggu `Start` (mis. jalankan `Start` di goroutine + `select` dengan timer).
- Di modul, gunakan `context.WithoutCancel(ctx)` untuk lifetime worker, lalu `Stop` tetap membatalkan lewat `m.cancel`.
- Tambahkan tes yang memastikan worker masih memproses job setelah melewati batas waktu startup.

### 2. [Tinggi] Recovery job `running` basi hanya sekali dan TTL-nya terlalu panjang

**Lokasi:** `internal/modules/jobs/queue.go:155`, `internal/modules/jobs/queue.go:301-313`

`recoverRunning` dipanggil sekali saat worker start dengan TTL 5 menit. Karena aplikasi berjalan single-process, saat startup sebenarnya tidak ada job lokal yang sah berstatus `running`. Dengan TTL 5 menit, job yang tertinggal dari crash beberapa saat sebelumnya **tidak dipulihkan pada startup**, dan karena recovery tidak dijalankan periodik, job itu bisa tertahan sampai proses restart berikutnya yang berjarak > 5 menit.

**Saran:** pada startup single-process pakai TTL 0 (semua `running` dianggap basi), atau jalankan sweeper periodik. Kalau multi-instance ingin didukung, gunakan heartbeat + TTL yang jelas.

### 3. [Tinggi] `SCHEDULER_LOCK_TTL` efektif menimpa interval schedule

**Lokasi:** `internal/modules/scheduler/module.go:164-169`

```go
if exists && now.Sub(lastRun) < schedule.Every { continue }
if exists && lockTTL > 0 && now.Sub(lastRun) < lockTTL { continue }
```

Karena `last_run_at` baru dicatat **setelah** enqueue (bukan lock klaim), pengecekan `lockTTL` membuat interval efektif menjadi `max(Every, LockTTL)`. Dengan default `SCHEDULER_LOCK_TTL=5m`, schedule `Every: 1m` hanya berjalan setiap 5 menit. Ini perilaku yang mengejutkan dan tidak sesuai makna "lock".

**Saran:** hapus pengecekan TTL tambahan dan andalkan `Every`, atau pisahkan mekanisme klaim (kolom `locked_until`) yang tidak menggeser jadwal yang sudah jatuh tempo.

### 4. [Sedang] Rate limit mailer menyebabkan job gagal dan bisa `dead`, bukan ditunda

**Lokasi:** `internal/modules/mailer/module.go:70-72`, `internal/modules/mailer/module.go:145-169`, `jobs/queue.go:274-299`

Saat token bucket habis, handler mengembalikan error `"mailer rate limit"`. Worker lalu melakukan retry dengan backoff yang memakan jatah `attempts`. Pada burst email di atas `MAILER_RATE_PER_MIN`, banyak job bisa mencapai `dead` meski hanya perlu ditunda beberapa detik.

**Saran:** bedakan "gagal permanen" dan "coba lagi nanti". Misalnya saat kena rate limit, jadwalkan ulang (`RunAt`) tanpa menambah `attempts`, atau tunggu token di dalam batas timeout handler.

### 5. [Sedang] Timeout shutdown lebih pendek daripada timeout job

**Lokasi:** `internal/framework/app.go:98-109`, `internal/modules/jobs/module.go:97-113`

Shutdown memberi `StopModules` batas 10 detik, sedangkan `JOBS_DEFAULT_TIMEOUT` default 30 detik. Jika handler masih berjalan saat batas shutdown habis, `Stop` mengembalikan `ctx.Err()`, lalu `db.Close()` dijalankan. Handler yang masih hidup kehilangan koneksi DB, dan update status job bisa gagal.

**Saran:** selaraskan urutan dan batas waktu: tunggu worker selesai minimal selama timeout job, atau tutup DB hanya setelah semua worker benar-benar berhenti. `Stop` sebaiknya tidak menyerah pada handler yang sedang berjalan tanpa mekanisme recovery yang andal.

### 6. [Rendah] Health endpoint belum sepenuhnya representatif

**Lokasi:** `internal/framework/registry.go:250-276`, `internal/modules/index/routes.go:11-13`

- Modul `index` memakai `RegisterPages`, bukan `RegisterModule`, sehingga tidak muncul di `/internal/health/modules`.
- Handler masih menahan `modulesMu.RLock()` saat memanggil `Health` (ping DB) dan melakukan pencarian O(n²).
- `RegisterModule` lama masih bisa menghasilkan nama kosong untuk pemanggil baru.

**Saran:** ambil snapshot modul lalu lepaskan lock sebelum memanggil `Health`, dan daftarkan modul pages ke status lifecycle bila ingin semua modul terlihat.

### 7. [Rendah] Hardening SMTP

**Lokasi:** `internal/modules/mailer/smtp.go:83-95`

Subject/To/From ditulis langsung ke header tanpa sanitasi CRLF. Jika nilai berasal dari input pengguna, ada risiko header injection. Header `Date` dan `Message-ID` juga belum diisi.

**Saran:** tolak `\r`/`\n` pada alamat dan subject, lalu tambahkan header standar.

### 8. [Rendah] `.env.example` tidak konsisten dengan config inti

`.env.example` memakai `APP_PORT` dan `DB_PATH`, sedangkan `Config` membaca `PORT` dan `DATABASE_URL` (`config.go:47-49`). Ini masalah lama, tetapi karena file tersebut kini juga mendokumentasikan fitur baru, pengguna bisa salah konfigurasi.

### 9. [Rendah] Checklist spek ditandai selesai terlalu dini

`docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md` §13 sudah menandai semua item `[x]`, termasuk graceful shutdown dan "server berperilaku sama". Dengan regresi #1, worker tidak berjalan setelah 10 detik, sehingga status implementasi belum bisa dianggap selesai. Sebaiknya kembalikan ke belum dicentang sampai regresi diperbaiki dan ada tes yang membuktikannya.

---

## Kualitas tes

Sudah membaik dan sekarang mencakup:

- drain backlog, recovery job basi, dedupe key reusable, panic handler;
- persistensi `last_run_at` scheduler;
- konfigurasi default/bound;
- health endpoint memerlukan autentikasi.

Masih kurang:

- **Tes lifetime worker setelah batas waktu startup** (akan menangkap regresi #1).
- Tes scheduler untuk interval `< SCHEDULER_LOCK_TTL` (akan menangkap #3).
- Tes rate limit mailer, concurrency semaphore, dan routing `mailer.Send` → `mail.send`.
- Tes graceful shutdown tanpa goroutine leak.
- Tes bahwa modul disabled benar-benar tidak menambah goroutine/query.
- Tes isi `name` pada `/internal/health/modules` untuk modul bernama.

---

## Status kriteria penerimaan (§13)

| Kriteria | Status | Catatan |
|---|---|---|
| Default OFF tanpa goroutine/query polling | ⚠️ | Logika ada, belum ada tes yang membuktikan |
| Jobs ON tanpa handler tidak polling agresif | ✅ | `handlerCount == 0` → disabled |
| Enqueue + proses end-to-end, retry/dead | ✅ | Tes unit lengkap |
| Schedule tepat waktu & tidak double-run | ⚠️ | Persist ada; TTL menimpa interval pendek |
| Email log/noop tanpa jaringan, SMTP lewat queue | ✅ | Ada tes dasar; rate limit belum diuji |
| Graceful shutdown tanpa leak | ❌ | Timeout 10s vs job 30s; butuh penguatan |
| Modul existing lolos tes & rute tidak berubah | ✅ | Semua tes hijau |
| `make lint` + `make test` exit 0 | ✅ | Terverifikasi |

---

## Prioritas perbaikan

1. **Perbaiki context lifetime worker** (regresi #1) — tanpa ini fitur tidak berjalan di produksi.
2. Perbaiki recovery `running` (TTL 0 / sweeper periodik).
3. Hapus atau desain ulang `SCHEDULER_LOCK_TTL` agar tidak menimpa `Every`.
4. Ubah rate limit mailer agar menunda, bukan menggagalkan job.
5. Selaraskan timeout shutdown dengan timeout job.
6. Lengkapi tes yang disebut di atas, lalu perbarui checklist spek.
