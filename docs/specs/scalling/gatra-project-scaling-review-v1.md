# Review Mitigasi Skalabilitas Gatra Project - Revisi 1

- **Tanggal:** 10 Desember 2026
- **Baseline:** working tree pada `feat/jira` dengan diff implementasi mitigasi skalabilitas
- **Spek acuan:**
  [`gatra-project-scaling-mitigations.md`](../gatra-project-scaling-mitigations.md)
  dan [`gatra-project-scaling-capacity.md`](../gatra-project-scaling-capacity.md)
- **Status:** `PASS`
- **Cakupan:** atomisitas OTP/control DB, lifecycle resolver tenant, backpressure
  tenant, workspace shared, metrik, dan tes konkurensi/kapasitas yang terkait.

## Ringkasan

Implementasi terbaru mencakup sebagian besar mekanisme mitigasi yang disebut
speksifikasi: transaksi OTP atomik, retry terbatas untuk contention, lease
tenant handle, eviction idle, konfigurasi pool/handle, metrik, dan tes
konkurensi. Quality gate yang dijalankan lulus.

Review re-review menemukan R1 dan R2 telah ditutup dengan perubahan kode dan
tes lifecycle yang terarah. Tidak ada temuan actionable baru yang terbukti.

## Temuan

### R1 [P2] Shutdown tidak menunggu pembukaan tenant yang masih in-flight

**Lokasi:**
[`tenant_database.go`](/home/dev/project/gatraframework/internal/framework/core/tenant_database.go:322)
dan [`tenant_database.go`](/home/dev/project/gatraframework/internal/framework/core/tenant_database.go:168)

**Kriteria spek:** Invarian arsitektur nomor 5; bagian 5.1 dan 5.2 menyatakan
handle aktif tidak boleh ditutup sembarangan dan lifecycle resolver harus aman.

**Kondisi pemicu:** `Close` dipanggil ketika `openDatabase` masih membuka atau
menginisialisasi tenant.

**Perilaku aktual:** `Close` menutup hanya `r.entries` dan menunggu handle yang
memiliki `refs > 0`. Pembukaan yang tercatat di `r.opening` tidak menjadi bagian
lokasi tunggu. Jika pembukaan selesai setelah loop shutdown berakhir atau saat
context sudah habis, entry dapat ditambahkan kembali ke `r.entries` setelah
shutdown selesai.

**Dampak:** Resolver dapat kembali memiliki handle setelah `Close`, sehingga
koneksi tenant tidak tertutup dan lifecycle shutdown tidak deterministik.

**Saran tindak lanjut:** Tambahkan pembukaan in-flight sebagai kondisi
shutdown, tunggu sampai pembukaan selesai, atau kunci resolver ke keadaan
closed dan tolak pembukaan baru. Setelah pembukaan selesai, tutup handle baru
yang tidak boleh kembali dipakai.

### R2 [P2] Timeout shutdown dapat menutup handle yang masih dipinjam

**Lokasi:**
[`tenant_database.go`](/home/dev/project/gatraframework/internal/framework/core/tenant_database.go:337)

**Kriteria spek:** Invarian arsitektur nomor 5 dan bagian 5.2 menuntut eviction
tetap menunggu sampai tidak ada operasi aktif.

**Kondisi pemicu:** Context yang diberikan ke `Close` kedaluwarsa meskipun
`tenantEntry.refs > 0`.

**Perilaku aktual:** Kondisi `busy == 0 || ctx.Err() != nil` memasuki jalur
penutupan paksa dan menutup seluruh entry, termasuk entry yang masih memiliki
lease aktif.

**Dampak:** Operasi aktif dapat kehilangan `*sql.DB` selama shutdown, dan
handle aktif dapat memakai koneksi yang sudah ditutup.

**Saran tindak lanjut:** Pisahkan penutupan normal dan penutupan paksa.
Penutupan normal harus menunggu lease atau konteks terpisah sampai semua lease
dibebaskan. Kalau penutupan paksa memang keputusan operasional yang disetujui,
jadikan perilaku itu eksplisit dan ukur dampaknya; jangan mencampurnya dengan
jalur default yang bertujuan graceful shutdown.

## Checklist spek

| Kriteria | Status | Bukti |
|---|---|---|
| OTP create, consume, attempt, dan delete bersyarat atomik | Terpenuhi | [repository.go](/home/dev/project/gatraframework/internal/modules/auth/repository.go:356) |
| Retry contention terbatas | Terpenuhi | [repository.go](/home/dev/project/gatraframework/internal/modules/auth/repository.go:569) |
| Provisioning dapat dilanjutkan tanpa duplikasi | Terpenuhi | [service.go](/home/dev/project/gatraframework/internal/modules/auth/service.go:220) |
| Tenant dibuka bersama untuk user yang sama | Terpenuhi | [tenant_database.go](/home/dev/project/gatraframework/internal/framework/core/tenant_database.go:140) |
| Pembukaan tenant berbeda tidak diserialisasi | Terpenuhi | [tenant_database.go](/home/dev/project/gatraframework/internal/framework/core/tenant_database.go:140) |
| Eviction tidak menutup lease aktif | Terpenuhi untuk eviction idle | [tenant_database.go](/home/dev/project/gatraframework/internal/framework/core/tenant_database.go:257) |
| Lease dibebaskan pada handler tasks/workspaces | Terpenuhi | [handler.go](/home/dev/project/gatraframework/internal/modules/tasks/handler.go:146) dan [handler.go](/home/dev/project/gatraframework/internal/modules/workspaces/handler.go:202) |
| Backpressure handle tenant | Terpenuhi | [tenant_database.go](/home/dev/project/gatraframework/internal/framework/core/tenant_database.go:154) |
| Shutdown tanpa penutupan handle aktif/pembukaan in-flight | Terpenuhi | R1 dan R2 ditutup; tes lifecycle lulus |
| Benchmark kapasitas produksi dapat dinyatakan | Bukan cakupan hasil saat ini | Dokumen menyatakan benchmark hanya sanity check |

## Tindak lanjut

| ID | Status | Kriteria selesai |
|---|---|---|
| R1 | `FIXED` | `Close` menolak pembukaan baru dan menunggu/menutup pembukaan in-flight; `TestCloseWaitsForInflightOpen` lulus. |
| R2 | `FIXED` | Timeout tidak menutup handle ber-lease; `TestCloseTimeoutDoesNotCloseLeasedHandle` dan `TestCloseWaitsUntilLeaseReleased` lulus. |

## Verifikasi

- `make lint` → exit 0; 0 issue.
- `make test` → exit 0; race detector Go lulus dan 31 test file/157 Vitest lulus.
- `go test ./internal/modules/auth ./internal/framework/core ./internal/modules/tasks ./internal/modules/workspaces` → PASS.
- `go test ./internal/framework/core -run 'Test(CloseWaitsForInflightOpen|CloseTimeoutDoesNotCloseLeasedHandle|CloseWaitsUntilLeaseReleased|EvictionWaitsForActiveLease|ConcurrentOpenSameUserSharesDatabase)' -count=20` → PASS.
- `make lint` dan `make test` pada re-review → PASS; 31 test file dan 157 Vitest lulus.
- `go test ./internal/framework/core/ ./internal/modules/auth/ -run '^$' -bench 'BenchmarkTenant|BenchmarkDifferent|BenchmarkOTP' -benchtime=5x -count=1` → PASS sebagai smoke benchmark.
- Benchmark aktual: ~45,6 ms tenant write contention; ~1,9 ms tenant read
  parallel; ~12,9 ms cross-tenant parallel; ~6,9 ms OTP request; ~13,5 ms OTP
  verify consume pada host pengujian. Angka ini tidak disajikan sebagai klaim
  kapasitas produksi.

## Re-review (10 Desember 2026)

Keputusan re-review: `PASS`.

- Resolver kini memiliki status `closed`. `Open` setelah `Close` ditolak dengan
  `errResolverClosed`, dan pembukaan yang selesai setelah `Close` langsung
  menutup handle barunya serta mengembalikan error, sehingga tidak ada handle
  yang muncul kembali setelah shutdown.
- `Close` menunggu `r.opening` kosong **dan** semua lease dilepaskan sebelum
  menutup entry. Jika context habis, `Close` mengembalikan
  `context deadline exceeded` tanpa menutup handle ber-lease; penutupan paksa
  bukan perilaku default.
- Cleanup test yang context-nya sudah dibatalkan mendapat jendela drain
  singkat (`context.WithoutCancel` + timeout 500 ms), bukan jalur paksa.
- Tes baru: `TestCloseWaitsForInflightOpen` (R1),
  `TestCloseTimeoutDoesNotCloseLeasedHandle`, dan
  `TestCloseWaitsUntilLeaseReleased` (R2).
- Satu kebocoran lease tambahan ditemukan saat verifikasi:
  `listWorkspaces` memakai `repositoryForUser` langsung tanpa `Release`;
  sudah ditambahkan `defer repo.Release()`.
- Status temuan lama:
  - R1: `FIXED`.
  - R2: `FIXED`.
- Tidak ada temuan baru yang memenuhi kriteria actionable review.
- `make lint` dan `make test` lulus setelah perubahan; smoke benchmark masih
  berjalan normal.

## Batas review

Review ini tidak menilai performa atau kapasitas produksi, karena SLO, envelope
beban, dataset representatif, dan storage produksi belum tersedia. Review juga
tidak memperluas ruang lingkup ke arsitektur database server, Kubernetes,
multi-pod, atau cache sesi.
