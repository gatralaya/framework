# Review Implementasi: Modul Opsional & Lazy (Revisi 3)

- **Tanggal review:** 2026-12-06
- **Baseline commit:** `20f8918` (`main`) + perubahan working tree
- **Spek acuan:** [`docs/specs/optional-lazy-modules/optional-lazy-modules-spec.md`](./optional-lazy-modules-spec.md)
- **Review sebelumnya:** [`docs/specs/optional-lazy-modules/optional-lazy-modules-review-v2.md`](./optional-lazy-modules-review-v2.md)
- **Dokumentasi fitur:** [`internal/modules/docs/content/job-scheduler-mailer.md`](../internal/modules/docs/content/job-scheduler-mailer.md)
- **Cakupan:** `internal/framework/{app,bootstrap,config,registry}.go`, `cmd/gatra/main.go`, `internal/modules/{jobs,scheduler,mailer}`, perubahan `tasks`/`index`, beserta tes.

## Ringkasan

Semua temuan **kritis dan tinggi** dari review v2 sudah diperbaiki, dan masing-masing
kini punya tes regresi. Quality gate hijau:

- `make lint` → **exit 0** (0 error; 9 warning `any` lama di view React)
- `make test` → **exit 0** (Go semua paket OK, Vitest 41 tes OK)
- `go test -race ./internal/framework ./internal/modules/{jobs,scheduler,mailer,tasks}` → **OK**

Sisa masalah bersifat lebih kecil, dengan **satu catatan penting di jalur shutdown**
yang belum tercakup tes. Status keseluruhan: **siap dipakai setelah satu perbaikan
shutdown**, bukan lagi blocked oleh bug fungsional.

---

## Temuan yang sudah diperbaiki

| Temuan v2 | Status | Bukti |
|---|---|---|
| #1 Worker berhenti ±10 dtk karena context startup dipakai sebagai parent | ✅ Selesai | `bootstrap.go:36-50` memakai `WithoutCancel(Background)`; timeout hanya membungkus penantian `Start`. Tes `TestWorkerLifetimeOutlivesStartupContext` |
| #2 Recovery job `running` basi hanya sekali + TTL 5 mnt | ✅ Selesai | `queue.go:155` memanggil `recoverRunning(..., 0)`. Tes `TestQueueRecoversRecentRunningAtStartupWithTTLZero` |
| #3 `SCHEDULER_LOCK_TTL` menimpa `Every` | ✅ Selesai (logika) | Pengecekan TTL dihapus dari `scheduler/module.go`. Tes `TestProcessDueUsesEveryInsteadOfLockTTL` |
| #4 Rate limit mailer menggagalkan job | ✅ Selesai | Handler memakai `mailerWait(ctx)` (tunggu token), bukan error. Tes `TestMailerWaitEventuallyAcquiresToken` |
| #5 Timeout shutdown 10 dtk < timeout job 30 dtk | ⚠️ Sebagian | `moduleStopTimeout = JobsDefaultTimeout + 5s` dipakai; tetapi jalur shutdown ganda (lihat temuan #1 di bawah) |
| #6 Health endpoint menahan lock saat ping DB | ✅ Selesai | Snapshot modul + lock dilepas sebelum `Health` (`registry.go:251-277`) |
| #7 Hardening SMTP (CRLF injection, Date/Message-ID) | ✅ Selesai | `hasHeaderInjection` menolak `\r`/`\n`; `Date` & `Message-ID` diisi. Tes `TestSMTPRejectsHeaderInjection` |
| #8 `.env.example` pakai `APP_PORT`/`DB_PATH` | ✅ Selesai | Kini `PORT` dan `DATABASE_URL`, konsisten dengan `config.go` |
| #9 Checklist spek dicentang terlalu dini | ✅ Membaik | Item default-OFF dan graceful shutdown dikembalikan ke `[ ]` |

Perbaikan tambahan yang belum diminta: modul `index` kini terdaftar bernama
(`index/routes.go`), sehingga muncul di health endpoint.

---

## Temuan saat ini

### 1. [Tinggi] Jalur shutdown ganda dan saling balapan

**Lokasi:** `internal/framework/app.go:89-124`

Sebelumnya `Start()` menunggu channel `idleConnsClosed` yang ditutup setelah
`Shutdown` selesai. Perubahan terbaru menghapus penantian itu, sehingga ada dua
jalur shutdown yang berjalan bersamaan:

- goroutine signal: `server.Shutdown(10s)` → `StopModules(moduleStopTimeout)` → `db.Close()`
- jalur `Serve` yang kembali `http.ErrServerClosed`: `StopModules(...)` → `db.Close()`

`http.Server.Shutdown` menutup listener **lebih dulu**, lalu menunggu koneksi aktif.
Begitu listener ditutup, `Serve(ln)` langsung mengembalikan `ErrServerClosed`,
sehingga jalur utama berjalan **sebelum** `Shutdown` selesai menunggu request aktif.
Akibatnya:

- `StopModules` bisa dipanggil dua kali bersamaan untuk modul yang sama (mis.
  `jobs.Stop`/`scheduler.Stop` menulis field `m.cancel` tanpa lock → **data race**).
- `db.Close()` bisa menutup database saat masih ada request HTTP aktif yang sedang
  menulis, atau saat handler job masih berjalan.
- `main()` bisa selesai dan proses keluar sebelum shutdown benar-benar tuntas.

Ini tidak terdeteksi `go test -race` karena tidak ada tes yang menjalankan
`Start()` + SIGTERM dengan request/handler yang masih aktif.

**Saran:**

- Kembalikan pola satu jalur: buat `done := make(chan struct{})` yang ditutup
  setelah cleanup di goroutine signal, lalu `<-done` di jalur utama; **atau**
  pindahkan `StopModules` + `db.Close` hanya ke satu tempat (mis. helper
  `shutdown()` yang dilindungi `sync.Once`).
- Pastikan `db.Close()` hanya dipanggil setelah `Shutdown` selesai dan seluruh
  handler modul berhenti.
- Tambahkan tes integrasi: start server, kirim SIGTERM saat request lambat /
  job lambat berjalan, pastikan proses menunggu dan tidak ada race.

### 2. [Sedang] `SCHEDULER_LOCK_TTL` kini menjadi konfigurasi mati

**Lokasi:** `internal/framework/config.go:24,60`, `.env.example:9`

Pengecekan TTL sudah dihapus (perbaikan #3), tetapi field `SchedulerLockTTL`
masih dibaca dari env dan masih ada di `.env.example`. Nilainya tidak dipakai
di mana pun. Ini menyesatkan: pengguna mengira bisa mengatur jarak minimum
schedule lewat variabel ini.

**Saran:** hapus `SchedulerLockTTL` dari `Config`, `Default()`, dan `.env.example`.
Kalau ingin dipertahankan untuk masa depan, beri komentar jelas bahwa nilainya
belum dipakai.

Dokumentasi `job-scheduler-mailer.md` sudah saya perbarui: baris
`SCHEDULER_LOCK_TTL` dan kalimat "interval efektif dibatasi TTL" dihapus, diganti
penjelasan bahwa interval sepenuhnya ditentukan `Every`.

### 3. [Rendah] Timeout start bisa meninggalkan goroutine `Start` yang masih berjalan

**Lokasi:** `internal/framework/bootstrap.go:36-56`

Jika `StartEnabledModules` melewati 10 detik, `bootstrap` memanggil `StopModules`
dan `db.Close()` lalu return, sementara goroutine `StartEnabledModules` masih
berjalan dan bisa memakai koneksi DB yang sudah ditutup serta menulis state modul.
Saat ini semua `Start` modul cepat, jadi kemungkinannya kecil, tetapi kontraknya
belum aman. Sebaiknya `Start` menerima context yang bisa dibatalkan saat timeout,
dan bootstrap menunggu goroutine benar-benar selesai sebelum menutup DB.

### 4. [Rendah] Scheduler bisa enqueue ganda jika `recordRun` gagal

**Lokasi:** `internal/modules/scheduler/module.go:172-179`

Urutannya: `jobs.Enqueue` berhasil → `recordRun` gagal (diabaikan). Karena
`last_run_at` tidak tersimpan, tick berikutnya akan memasukkan job yang sama lagi.
Tidak ada `DedupeKey` pada enqueue scheduler.

**Saran:** simpan `last_run_at` sebelum/bersamaan dengan enqueue dalam transaksi,
atau pakai `DedupeKey` deterministik per schedule + jendela waktu.

### 5. [Rendah] Rate limit mailer masih bisa menghabiskan attempt pada laju sangat rendah

**Lokasi:** `internal/modules/mailer/module.go:171-185`, `jobs/queue.go:200-215`

`mailerWait` sekarang menunggu token (perbaikan besar), tetapi tetap dibatasi
`JOBS_DEFAULT_TIMEOUT` (default 30s). Jika `MAILER_RATE_PER_MIN` sangat rendah
(mis. 1–2) atau ada backlog besar dengan banyak worker, sebagian job bisa
timeout, dihitung sebagai kegagalan, lalu `dead` setelah `JOBS_MAX_RETRIES`.
Untuk penggunaan normal (30/menit) ini aman.

**Saran:** klasifikasikan timeout akibat rate limit sebagai "coba lagi nanti"
(tanpa menambah attempt), atau batasi jumlah email yang di-enqueue per jendela.

### 6. [Rendah] Penamaan modul legacy masih berpotensi duplikat di health

**Lokasi:** `internal/framework/registry.go:75-84`, `registry.go:251-277`

`RegisterModule` lama memberi nama `"legacy"`. Jika ada dua modul yang memakainya,
`healthByName` dan `SetModuleState` akan menabrak nama yang sama. Modul bawaan
sudah memakai `RegisterModuleNamed`, jadi ini hanya risiko untuk modul pihak
ketiga. Modul `index` juga tidak punya `Start`, sehingga state-nya tetap
`registered` di health — bukan bug, tetapi bisa membingungkan.

**Saran:** buat `RegisterModule` memberi nama unik berbasis urutan, atau
deprecate dan arahkan ke `RegisterModuleNamed`.

---

## Kualitas tes

Sudah jauh lebih baik. Tes baru yang relevan:

- `TestWorkerLifetimeOutlivesStartupContext` — mengunci regresi worker mati after startup.
- `TestQueueRecoversRecentRunningAtStartupWithTTLZero` — recovery job `running` baru.
- `TestProcessDueUsesEveryInsteadOfLockTTL` — interval tidak lagi ditimpa TTL.
- `TestMailerWaitEventuallyAcquiresToken` — rate limit menunggu, bukan gagal.
- `TestSMTPRejectsHeaderInjection` — validasi header.
- `TestNamedRegistrationAndPrivateModuleHealth` — health butuh auth dan memakai nama modul.
- `config_test.go` — default OFF dan batas nilai config.

Yang masih kurang:

- **Tes shutdown end-to-end** (start server + SIGTERM + request/handler aktif) —
  akan menangkap temuan #1.
- Tes `mailer.Send` benar-benar memasukkan `mail.send` ke queue saat SMTP aktif.
- Tes bahwa modul disabled tidak menambah goroutine/query polling.
- Tes isi `state` tiap modul di `/internal/health/modules` (termasuk `index`).

---

## Status kriteria penerimaan (§13)

| Kriteria | Status | Catatan |
|---|---|---|
| Default OFF tanpa goroutine/query polling | ✅ | Default config diuji; belum ada tes goroutine |
| Jobs ON tanpa handler tidak polling agresif | ✅ | `handlerCount == 0` → disabled |
| Enqueue + proses end-to-end, retry/dead | ✅ | Tes unit lengkap |
| Schedule tepat waktu & tidak double-run | ✅ | TTL dihapus; persistensi `last_run_at` diuji |
| Email log/noop tanpa jaringan, SMTP lewat queue | ✅ | Rate limit & HTML teruji sebagian |
| Graceful shutdown tanpa leak | ⚠️ | Timeout selaras, tetapi jalur shutdown ganda (temuan #1) |
| Modul existing lolos tes & rute tidak berubah | ✅ | Semua tes hijau |
| `make lint` + `make test` exit 0 | ✅ | Terverifikasi |

---

## Prioritas perbaikan

1. **Rapikan shutdown menjadi satu jalur** (temuan #1) — ini satu-satunya isu
   yang berpotensi menyebabkan data race dan kehilangan pekerjaan saat deploy.
2. Hapus `SCHEDULER_LOCK_TTL` dari config dan `.env.example` (temuan #2).
3. Amankan timeout start agar tidak menutup DB selama goroutine `Start` berjalan.
4. Pertimbangkan dedupe pada enqueue scheduler dan klasifikasi rate limit mailer.
5. Tambahkan tes shutdown integrasi, lalu perbarui checklist §13.
