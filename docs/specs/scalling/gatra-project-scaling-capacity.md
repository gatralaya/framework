# Envelope Kapasitas dan Profil Beban Gatra Project

Dokumen ini melengkapi [spek mitigasi skalabilitas](./gatra-project-scaling-mitigations.md).
**Status: belum ada klaim kapasitas.** Belum tersedia hasil benchmark pada host
 deployment yang disetujui, sehingga angka jumlah user tidak dapat dinyatakan.

## Profil beban minimum

Sebelum menetapkan klaim kapasitas, jalankan benchmark dengan profil berikut:

1. Login OTP user baru dan login OTP user yang sudah ada secara serentak.
2. Request terautentikasi yang melakukan lookup control DB untuk validasi JWT.
3. Rasio baca/tulis dan jumlah request bersamaan untuk satu tenant.
4. Banyak tenant aktif bersamaan, termasuk distribusi ukuran database.
5. Workspace bersama dengan owner yang menerima request dari banyak anggota.

Benchmark yang tersedia di repo:

```sh
go test ./internal/framework/core/ -run '^$' -bench 'BenchmarkTenant|BenchmarkDifferent' -benchtime=200x -count=3
go test ./internal/modules/auth/ -run '^$' -bench 'BenchmarkOTP' -benchtime=200x -count=3
go test -race ./... -count=1
```

Benchmark ini mengukur mekanisme (atomisitas, kontensi, isolasi tenant), bukan
kapasitas produksi. Jalankan pula uji beban eksternal dengan profil di atas.

### Smoke test (bukan klaim kapasitas)

 Jalankan dengan `-benchtime=5x` pada host Intel i5-12600H (16 CPU logis),
 Linux, driver `modernc.org/sqlite` v1.33.0, dataset satu dokumen per tenant:

| Benchmark | Hasil |
|---|---|
| `BenchmarkTenantWriteContention` (8 writer, 1 tenant) | ~50 ms/op |
| `BenchmarkTenantReadParallel` (1 tenant) | ~1,4 ms/op |
| `BenchmarkDifferentTenantsParallel` (4 tenant) | ~5,3 ms/op |
| `BenchmarkOTPRequest` | ~3,2 ms/op |
| `BenchmarkOTPVerifyConsume` | ~5,8 ms/op |

Angka di atas hanya sanity check bahwa mekanisme retry/atomisitas bekerja.
Jenis storage, ukuran dataset representatif, SLO, dan profil konkurensi produksi
belum ditetapkan, sehingga tidak boleh dipakai sebagai klaim kapasitas.

## Yang wajib dicatat

- Ukuran host: CPU, RAM, kernel, dan jenis storage (HDD/SSD/NVMe), termasuk IOPS.
- Versi SQLite dan driver (`modernc.org/sqlite` pada `go.mod`), ukuran dataset,
  jumlah tenant, dan distribusi ukuran file database/WAL.
- Tingkat konkurensi, rasio baca/tulis, dan durasi uji.
- p95/p99 latensi per jenis operasi, error rate, jumlah `SQLITE_BUSY`, serta
  waktu tunggu transaksi.
- Jumlah handle/koneksi aktif dan idle, file descriptor, ukuran database/WAL,
  serta penggunaan disk dan I/O.

Ambang p95/p99, error rate, dan batas resource berasal dari SLO deployment yang
disepakati. Tanpa SLO dan envelope beban, hasil benchmark tidak boleh
digeneralisasi menjadi klaim "jutaan user".

## Observabilitas

Endpoint `GET /internal/metrics` mengekspos metrik berikut:

- `gatra_auth_otp_requests_total`, `gatra_auth_otp_verifications_total`,
  `gatra_auth_session_lookups_total`, `gatra_auth_provisioning_total`
  beserta histogram latensinya.
- `gatra_tenant_handles_active`, `gatra_tenant_handles_idle`,
  `gatra_tenant_opens_in_flight`, `gatra_tenant_evictions_total`,
  `gatra_tenant_open_failures_total`, `gatra_tenant_open_duration_seconds`.
- `gatra_db_file_size_bytes` dan `gatra_db_wal_size_bytes` dengan label
  `control`/`tenant`.

Label tidak memakai user ID agar kardinalitas tetap rendah.

## Batas resource yang dapat dikonfigurasi

| Env | Default | Fungsi |
|---|---|---|
| `TENANT_MAX_HANDLES` | 64 | Banyak handle tenant yang disimpan resolver |
| `TENANT_IDLE_TTL` | 5m | Handle idle dievict setelah masa ini |
| `TENANT_MAX_OPEN_CONNS` | 8 | Batas koneksi per database tenant |
| `TENANT_MAX_IDLE_CONNS` | 8 | Batas koneksi idle per database tenant |
| `TENANT_CONN_MAX_LIFETIME` | 1h | Umur maksimal koneksi |
| `TENANT_CONN_MAX_IDLE_TIME` | 5m | Umur maksimal koneksi idle |

Nilai di atas bukan anggaran global dan bukan jumlah koneksi yang langsung
dialokasikan. Tetapkan nilainya berdasarkan hasil benchmark, bukan perkiraan.

Untuk profil operasional awal 2 vCPU, RAM 1 GB, dan disk data 20 GB, nilai
default ambang admission adalah:

| Pengaturan | Default operasional awal | Fungsi |
|---|---:|---|
| `CAPACITY_CPU_THRESHOLD_PERCENT` | 80% | Batas awal penggunaan CPU |
| `CAPACITY_MEMORY_THRESHOLD_PERCENT` | 80% | Batas awal penggunaan RAM |
| `CAPACITY_DISK_THRESHOLD_PERCENT` | 80% | Batas awal penggunaan disk data |
| `CONTROL_DB_MAX_OPEN_CONNS` | 8 | Batas koneksi terbuka control DB |
| `CONTROL_DB_MAX_IDLE_CONNS` | 8 | Batas koneksi idle control DB |

Nilai tersebut adalah titik mulai operasi untuk menghindari headroom yang tidak
memadai pada profil baseline, **bukan klaim kapasitas produksi** dan belum
memenuhi syarat sebagai kapasitas terverifikasi. Nilai operator pada
`CAPACITY_*` dan `CONTROL_DB_*` mengganti default. Pengaturan tenant yang sudah
ada pada tabel di atas tetap dipakai ulang dan tidak diganti.

## Keputusan lanjutan

- Scale-up CPU/RAM/storage tetap menjadi langkah pertama.
- Evaluasi cache validasi sesi hanya bila metrik lookup control DB menunjukkan
  SLO tidak tercapai; TTL dan pencabutan akun harus dinyatakan eksplisit.
- Evaluasi backend database server untuk control/tenant hanya bila metrik
  menunjukkan batas writer atau latensi tidak dapat diatasi scale-up dan
  optimasi transaksi. Ini keputusan arsitektur terpisah, bukan perubahan diam-diam.
