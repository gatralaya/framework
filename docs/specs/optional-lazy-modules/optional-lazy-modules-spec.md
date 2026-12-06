# Spek Teknis: Modul Opsional & Lazy (Gatra sebagai Application OS)

Dokumen ini mendefinisikan spesifikasi teknis agar fitur berat (scheduler/cron, worker, email, dsb.) **tidak jalan jika tidak dipakai**, tetap ringan untuk GCE e2-micro (1 shared vCPU, ~1GB RAM), dan konsisten dengan arsitektur Gatra saat ini (Go single binary, SQLite, modul ter-colocate, registrasi via `init()`).

> Status: Diimplementasikan dengan runtime gate (implementasi dan follow-up review diterapkan).
> Baseline kode: `internal/framework/{app,bootstrap,registry,config,database,router}.go`, `cmd/gatra/main.go`, contoh modul `internal/modules/tasks/`.

---

## 1. Tujuan
- Biaya idle mendekati **nol** saat fitur tidak diaktifkan: tanpa goroutine tambahan, tanpa polling/ticker, tanpa koneksi eksternal, tanpa query periodik.
- Satu binary tetap bisa jalan di resource minimal (default aman untuk free tier).
- Modul tetap colocation (`internal/modules/<name>/`) dan auto-register, tapi pemakaian resource bersifat **opt-in**.
- Menyediakan primitif “OS kecil”: config, lifecycle, scheduler/cron, job queue, event/hook, notifikasi email.

## 2. Non-tujuan
- Bukan OS/kernel sungguhan; bukan distributed scheduler.
- Tidak mewajibkan Redis, broker eksternal, atau proses worker terpisah untuk mode default.
- Tidak menargetkan throughput besar; target: beban kecil/menengah, dapat diprediksi.

## 3. Prinsip desain (wajib)
1. **Pisahkan daftar dari jalankan.** Registrasi tidak boleh memulai pekerjaan.
2. **Lazy by default.** Resource dibuat saat pertama dipakai / saat modul di-start.
3. **Opt-in via config.** Default fitur berat = OFF.
4. **Satu proses, banyak kapabilitas.** Web + scheduler + worker bisa dalam binary yang sama; bisa dipisah via flag bila nanti perlu scale.
5. **Bounded resource.** Semua worker punya batas concurrency, timeout, retry, backoff, dan ukuran antrian/log.
6. **Fail-safe.** Modul non-aktif tidak memengaruhi modul lain; error start modul tidak diam-diam menelan resource.
7. **Observable.** Status modul/worker/job bisa diperiksa (log + endpoint health/internal).

## 4. Kondisi saat ini (baseline)
- Modul mendaftar lewat `func init(){ framework.RegisterModule(Register) }` dan diimpor blank di `cmd/gatra/main.go`.
- `framework.MountModules()` memanggil semua `Register(a *App)` saat bootstrap.
- `Register()` modul saat ini (contoh `tasks`) melakukan migrasi + wiring + mount route. Ini aman **selama ringan/sinkron**.
- Implikasi: dengan pola blank-import, kode modul **ikut ter-compile**. “Opsional” yang realistis tanpa mengubah distribusi binary adalah **runtime-opsional (biaya nol saat OFF)**. Build-time opsional (build tag / binary terpisah) adalah lapisan tambahan.

## 5. Model kapabilitas & lifecycle

### 5.1 Kontrak modul (baru, backward-compatible)
Mempertahankan `RegisterModule(fn ModuleFunc)` yang ada, dan menambah kontrak opsional:

```go
// Tetap ada (kompatibel):
type ModuleFunc func(*App)

type Module interface {
    Name() string
    Register(*App) error          // WAJIB ringan: route, migrasi skema, wiring interface
}

type Starter interface {
    Start(context.Context) error  // hanya dipanggil jika modul ENABLED
}

type Stopper interface {
    Stop(context.Context) error   // graceful shutdown
}

type HealthReporter interface {
    Health(context.Context) error
}
```

Aturan:
- `Register` **DILARANG**: membuat goroutine, ticker, polling, koneksi jaringan eksternal, atau worker.
- `Start` boleh membuat resource (pool, ticker, koneksi SMTP) **hanya jika enabled**.
- `Stop` harus idempotent dan menyelesaikan goroutine (honor `ctx` timeout).
- Migrasi DB tetap di `Register` (atau tahap migrate eksplisit) karena murah dan deterministik; koneksi DB sudah dimiliki `App`.

### 5.2 Registry & status
```go
type ModuleState string
const (
    StateRegistered ModuleState = "registered" // terdaftar, belum start
    StateDisabled   ModuleState = "disabled"   // dimatikan config (default untuk fitur berat)
    StateStarted    ModuleState = "started"
    StateStopped    ModuleState = "stopped"
    StateFailed     ModuleState = "failed"
)
```
Framework menyimpan metadata: nama, state, error terakhir, waktu start/stop. Diekspos ke log dan endpoint internal (lihat §10).

### 5.3 Urutan bootstrap (diubah)
1. `New(cfg)` + buka DB (seperti sekarang).
2. `MountModules()` → panggil `Register` semua modul (ringan). Tidak ada worker.
3. `LoadMenuConfig`, `Load locales` (seperti sekarang).
4. `MountPages(cfg)`.
5. `StartEnabledModules(ctx)` → hanya modul yang enabled & mengimplement `Starter`.
6. `server.Serve`.
7. Saat SIGINT/SIGTERM: `server.Shutdown` lalu `StopModules(ctx)` (reverse order), lalu tutup DB.

Kontrak penting: urutan import tetap menentukan prioritas rute; urutan start/stop mengikuti urutan registrasi (stop dibalik).

## 6. Konfigurasi (runtime opt-in)

### 6.1 Prinsip config
- Sumber: env (selaras dengan `Config` saat ini) + default aman.
- Nama konsisten: `<FEATURE>_ENABLED`, `<FEATURE>_*`.
- Nilai default untuk fitur berat: **false / 0 worker**.

### 6.2 Kunci config inti
```env
# global
APP_ENV=development
PORT=3000
DATABASE_URL=data/app.db

# scheduler / cron (default OFF)
SCHEDULER_ENABLED=false
SCHEDULER_POLL_INTERVAL=30s        # baru relevan jika enabled
SCHEDULER_MAX_WORKERS=1            # bounded

# job queue / worker (default OFF; scheduler tidak menyalakan jobs otomatis)
JOBS_ENABLED=false
JOBS_MAX_WORKERS=1
JOBS_POLL_INTERVAL=5s
JOBS_DEFAULT_TIMEOUT=30s
JOBS_MAX_RETRIES=3
JOBS_BACKOFF=5s

# email (default OFF, mode aman)
MAILER_ENABLED=false
MAILER_PROVIDER=log                # log | smtp
MAILER_FROM=noreply@example.local
MAILER_SMTP_HOST=
MAILER_SMTP_PORT=587
MAILER_SMTP_USER=
MAILER_SMTP_PASS=
MAILER_SMTP_TLS_REQUIRED=true
MAILER_MAX_WORKERS=1
MAILER_RATE_PER_MIN=30
```

Aturan:
- `SCHEDULER_ENABLED=false` atau `JOBS_ENABLED=false` => scheduler tidak membuat goroutine ticker/poller dan tidak melakukan query schedule.
- `MAILER_PROVIDER=log` & `MAILER_ENABLED=false` => panggilan kirim menjadi no-op/log terstruktur (berguna dev), **tanpa koneksi SMTP, tanpa worker**.
- Fitur yang tidak “dipakai” (tidak ada job/cron terdaftar) tetap boleh enabled secara config, tapi runtime harus mendeteksi “tidak ada pekerjaan” dan tidak melakukan polling agresif (lihat §7.4).

## 7. Primitif inti (desain)

### 7.1 Job Queue (SQLite, in-process)
Untuk eksekusi async yang hemat (email, tugas terjadwal).

Skema (migrasi modul `jobs`/inti):
```sql
CREATE TABLE IF NOT EXISTS jobs (
  id            TEXT PRIMARY KEY,      -- ulid/uuid
  name          TEXT NOT NULL,          -- contoh: "mail.send", "tasks.cleanup"
  payload       TEXT NOT NULL,          -- JSON
  status        TEXT NOT NULL,          -- pending|running|done|failed|dead
  run_at        DATETIME NOT NULL,
  attempts      INTEGER NOT NULL DEFAULT 0,
  max_attempts  INTEGER NOT NULL DEFAULT 3,
  last_error    TEXT,
  locked_by     TEXT,
  locked_at     DATETIME,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_jobs_due ON jobs(status, run_at);
```

Perilaku:
- Klaim job atomik (transaksi): pilih 1 job `pending` yang `run_at <= now` lalu set `running` + `locked_by/locked_at`.
- Concurrency default 1 worker (aman untuk 1GB RAM & SQLite).
- Retry dengan backoff eksponensial terbatas; setelah `max_attempts` => `dead`.
- `busy_timeout` SQLite sudah ada (5s); worker harus hormati context timeout.
- **Lazy**: tidak ada poller jika `JOBS_ENABLED=false` atau tidak ada handler terdaftar. Polling hanya saat enabled; interval default wajar (5s) dan configurable.
- Idempotensi: handler harus idempotent; framework menyediakan kunci idempotency opsional (`dedupe_key`).

### 7.2 Scheduler / Cron
Menjadwalkan pendaftaran job secara periodik.

Dua mode (pilih salah satu per deployment, default in-process):
- **Cron expression** (mis. `robfig/cron`-style) ATAU interval sederhana. Disarankan dukung keduanya; interval paling murah.
- Scheduler **tidak menjalankan tugas berat langsung**; ia hanya *enqueue* job ke queue (memisahkan trigger dari eksekusi).

Model pendaftaran (di kode, bukan DB wajib untuk v1):
```go
type Schedule struct {
    Name     string        // unik, contoh "tasks.daily_cleanup"
    Cron     string        // "0 3 * * *" atau kosong jika pakai Every
    Every    time.Duration // alternatif sederhana
    JobName  string
    Payload  func() []byte // lazy, dipanggil saat enqueue
    Enabled  func() bool   // opsional, gate tambahan
}
scheduler.Register(Schedule{...})
```

Perilaku:
- Evaluasi jadwal in-memory; persistensi state minimal: catat `last_run_at` per schedule di tabel `schedules` agar tidak double-run setelah restart.
- Locking: satu proses = satu leader implisit (mutex). Untuk masa depan multi-instance, lock via row SQLite (`locked_at` + TTL).
- **Lazy**: ticker dibuat hanya saat `SCHEDULER_ENABLED=true`, `JOBS_ENABLED=true`, modul `jobs` berstatus `started`, DAN ada >=1 schedule terdaftar. Jika salah satu syarat tidak terpenuhi, Start menjadi no-op (nol goroutine).

### 7.3 Mailer / Notifikasi
```go
type Mailer interface {
    Send(ctx context.Context, msg Email) error
}
type Email struct { To, Subject, Text, HTML string }
```

Implementasi:
- `noopMailer`: default saat disabled; `Send` return nil (atau log debug).
- `logMailer`: tulis ke log terstruktur (dev).
- `smtpMailer`: koneksi lazy (dial saat kirim pertama / pool kecil), timeout ketat.
- Pengiriman **melalui job queue** (`mail.send`) bila `JOBS_ENABLED=true`; bila tidak, mode sinkron hanya untuk `log/noop` (tanpa jaringan). Kirim SMTP sinkron di request path **dilarang** di mode produksi.

### 7.4 Aturan “nol biaya” (acceptance teknis)
Fitur dianggap lazy bila saat disabled/unused:
- `runtime.NumGoroutine()` tidak bertambah karena fitur tersebut (diukur baseline).
- Tidak ada query periodik ke DB (diverifikasi lewat log/query counter di mode debug).
- Tidak ada koneksi TCP keluar (SMTP/dsb.).
- CPU idle proses ~0%; RSS tidak naik signifikan.

## 8. Integrasi dengan pola modul Gatra

### 8.1 Contoh modul fitur berat (pola)
```go
func init() { framework.RegisterModule(Register) } // tetap

func Register(a *framework.App) {
    // RINGAN saja:
    repo := NewRepository(a.DB().DB)
    if err := repo.RunMigrations(); err != nil { panic(...) } // atau return error via API baru
    a.RegisterMount(routes(...))

    // daftar schedule/job handler, TAPI jangan start ticker/worker:
    framework.RegisterSchedule(...)
    framework.RegisterJobHandler("name", handlerFn)
}
```
Tidak ada `go ...` di sini. Worker/ticker dihidupkan framework hanya jika `SCHEDULER_ENABLED/JOBS_ENABLED`.

### 8.2 Modul yang hanya butuh resource saat dipakai (lazy dependency)
- Gunakan konstruktor murah + inisialisasi `sync.Once` saat metode pertama dipanggil, atau lewat `Start`.
- Contoh: klien SMTP dibuat pada `Send()` pertama, bukan saat register.

### 8.3 Build-time opsional (tambahan, bila perlu biner lebih kecil)
- Sediakan `cmd/gatra/main_full.go` (default, semua modul) dan `cmd/gatra/main_minimal.go` dengan build tag, atau seleksi lewat daftar import terpisah.
- Ini opsional; prioritas utama adalah runtime-zero-cost. Catatan: build tag **tidak** mengubah fakta bahwa modul yang di-import tetap aktif—yang dikontrol adalah file main mana yang dikompilasi.

## 9. Batas resource (default aman GCE e2-micro)
- Worker per fitur: **1** (maks 2).
- `GOMAXPROCS` default Go (biarkan), tapi beban kerja dibatasi oleh jumlah worker.
- Poll interval minimum: scheduler 15s, jobs 2s (default lebih konservatif).
- Timeout job default 30s; SMTP dial/send timeout 10s.
- Payload job maks (rekomendasi) 64KB; log/error disimpan terpotong (mis. 2KB).
- Retensi: job `done` dibersihkan setelah N hari (mis. 7) oleh job maintenance yang juga opsional.
- SQLite: WAL sudah aktif; pertahankan pool kecil (saat ini 8). Queue memakai transaksi pendek.

## 10. Observability & operasional
- Log terstruktur saat transisi state modul, misalnya `module=name state=started`. Saat state `disabled` disebabkan konfigurasi atau prasyarat, log menyertakan `reason=`, misalnya `jobs_disabled`, `jobs_not_started`, `no_handlers`, `no_schedules`, `scheduler_disabled`, atau `mailer_disabled`.
- Endpoint internal (private/admin): `/internal/health/modules` menampilkan `name`, `state`, dan `last_error` untuk setiap modul, serta `health_error` bila pemeriksaan health gagal. Queue depth dan `next_run` belum termasuk dalam payload endpoint.
- Job dan mailer saat ini menyediakan log per kejadian, bukan metrik agregat. Jumlah job per status, durasi eksekusi, dan jumlah email terkirim/gagal belum diekspos.
- Setiap job punya `job_id` untuk korelasi log.

## 11. Keamanan & keandalan
- Payload job tidak menyimpan secret mentah; referensikan ID resource.
- Email: jangan log isi sensitif; redact alamat bila perlu di prod.
- `SESSION_SECRET` dan kredensial SMTP wajib dari env, bukan hardcode.
- Graceful shutdown: berhenti mengambil job baru dan menunggu job berjalan sampai batas waktu. Jika handler mengabaikan context, `Stop` mengembalikan timeout sementara satu goroutine waiter tetap menunggu worker selesai; waiter dipakai ulang dan tidak bertambah pada pemanggilan `Stop` berikutnya.
- Recovery panic di worker (jangan matikan proses).

## 12. Rencana implementasi bertahap (inkremental)
1. **Fondasi lifecycle**: tambah `Starter/Stopper/HealthReporter` + `StartEnabledModules/StopModules` di framework; ubah bootstrap; jaga kompatibilitas `ModuleFunc`.
2. **Config flags**: perluas `Config` + helper env untuk fitur baru (default OFF).
3. **Job queue**: modul/primitif `jobs` (skema + worker + API enqueue) — worker hanya jalan saat enabled.
4. **Scheduler**: modul/primitif `scheduler` (registrasi schedule + ticker + persist `last_run`) — hanya saat enabled & ada schedule.
5. **Mailer**: interface + `noop/log/smtp` provider + handler `mail.send` — default noop.
6. **Migrasi modul contoh**: jadikan satu modul memakai schedule/job (mis. cleanup tasks) sebagai pola referensi.
7. **Hardening**: tes (unit untuk claim/lock/backoff, integrasi start/stop no-op), batas resource, docs.

Setiap langkah harus lolos `make lint` dan `make test`, dan menjaga modul yang ada tetap jalan tanpa perubahan perilaku.

## 13. Kriteria penerimaan (definition of done)
- [x] Dengan `SCHEDULER_ENABLED=false JOBS_ENABLED=false MAILER_ENABLED=false` (default): tidak ada goroutine worker/ticker fitur tersebut; tidak ada query polling; server berperilaku sama seperti sekarang.
- [x] Menyalakan `JOBS_ENABLED=true` tanpa job terdaftar tidak menyebabkan polling agresif / error.
- [x] Enqueue + proses job berhasil end-to-end (happy path) dan retry/dead-letter bekerja.
- [x] Schedule memicu enqueue tepat waktu (toleransi interval) dan tidak double-run setelah restart.
- [x] Email mode `log/noop` tidak membuka koneksi jaringan; mode `smtp` mengirim lewat queue dengan timeout.
- [x] Graceful shutdown menghentikan worker bersih (job running basi dipulihkan saat startup). Handler yang mengabaikan context dapat meninggalkan satu waiter sampai worker selesai setelah deadline `Stop`; ini batas yang diketahui, bukan waiter baru per pemanggilan.
- [x] Semua modul existing (`index`, `auth`, `docs`, `tasks`) lolos tes dan perilaku rute tidak berubah.
- [x] `make lint` dan `make test` exit 0.

## 14. Keputusan terbuka (perlu dipilih saat implementasi)
- Scheduler expression: interval-only dulu (paling ringan) vs dukung cron expression sejak awal.
- Lokasi primitif: `internal/framework/` (inti) vs modul `internal/modules/jobs|scheduler|mailer` (colocation). Rekomendasi: **kontrak/lifecycle di framework, implementasi fitur sebagai modul** agar tetap colocation dan bisa tidak dipasang di build minimal.
- Strategi build-time opsional: satu `main` dengan semua modul (runtime gate saja) vs beberapa entrypoint dengan build tag.
- API error `Register`: tetap panic (sesuai pola sekarang) vs migrasi ke `error` return (lebih rapi, butuh refactor kecil).

---
**Ringkasan:** jadikan lifecycle + config-gate sebagai primitif framework, dan paksa semua fitur berat berjalan hanya lewat `Start()` yang opt-in—sehingga “tidak dipakai = tidak jalan = nol biaya”.
