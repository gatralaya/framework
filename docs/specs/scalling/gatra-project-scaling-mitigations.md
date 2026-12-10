# Spek Mitigasi Skalabilitas Gatra Project

**Status:** Proposal — menunggu persetujuan implementasi

Dokumen ini menetapkan mitigasi untuk beban login serentak, akses tenant
serentak, dan pertumbuhan jumlah database pada arsitektur scale-up-first Gatra.
Dokumen ini melengkapi [proposal Gatra Project](./gatra-project-proposal.md)
dan [rancangan detail](./gatra-project-detail.md); tidak mengubah batas
tenant atau meminta deployment Kubernetes.

## 1. Tujuan dan prinsip

- Mempertahankan satu SQLite database per user dan satu control database.
- Menjaga correctness ketika OTP diminta atau diverifikasi serentak.
- Membatasi resource yang dipakai resolver dan pool database tenant.
- Mendukung banyak pembaca, serta memberi backpressure yang terukur untuk
  penulis pada database yang sama.
- Memvalidasi kapasitas dengan beban terukur sebelum menyatakan dukungan
  terhadap jumlah user tertentu.

Scale-up tetap menjadi strategi utama: CPU, RAM, kapasitas, dan performa
storage ditingkatkan pada satu host. Batas tulis SQLite dan hotspot tenant
tetap harus diukur; kapasitas disk saja bukan ukuran kapasitas request.

## 2. Kondisi implementasi yang menjadi dasar

- `TenantDatabaseResolver` menyimpan handle tenant di map sampai shutdown dan
  memegang mutex saat membuat direktori serta membuka database.
- `Open` mengatur WAL, `busy_timeout`, dan pool per `*sql.DB`. Batas maksimum
  koneksi bukan jumlah koneksi yang langsung dibuat; SQLite tetap
  menserialisasi penulis pada database yang sama.
- OTP dan data user disimpan di control database. Operasi konsumsi OTP saat ini
  memisahkan pembacaan dan penghapusan.
- Verifikasi OTP untuk user baru membuat akun control, membuka database tenant,
  dan menyiapkan data tenant secara sinkron.
- JWT tidak menyimpan sesi di database, tetapi resolusi pengguna saat ini
  memeriksa keberadaan akun pada control database.
- Akses workspace bersama diarahkan ke database tenant owner; beberapa anggota
  dapat membuat tenant owner menjadi hotspot.

Referensi implementasi:
[database.go](../../../internal/framework/core/database.go),
[tenant_database.go](../../../internal/framework/core/tenant_database.go),
[auth/service.go](../../../internal/modules/auth/service.go),
[auth/repository.go](../../../internal/modules/auth/repository.go),
[auth/module.go](../../../internal/modules/auth/module.go),
[tasks/handler.go](../../../internal/modules/tasks/handler.go), dan
[workspaces/handler.go](../../../internal/modules/workspaces/handler.go).

## 3. Invarian arsitektur

1. Control database tetap menjadi sumber kanonis untuk identitas dan OTP.
2. Setiap user tetap memiliki satu database tenant; workspace tidak mendapat
   database tersendiri.
3. Data workspace bersama tetap kanonis pada database owner.
4. Operasi tulis lintas control database dan tenant tidak dianggap atomik.
   Alur lintas database harus idempoten dan dapat dipulihkan.
5. Tidak ada penutupan tenant database ketika masih ada operasi yang
   menggunakannya.
6. Error kontensi atau kegagalan provisioning harus dilaporkan; tidak boleh
   dianggap sukses atau disembunyikan oleh retry tanpa batas.

## 4. Mitigasi jalur OTP dan control database

### 4.1 Operasi OTP yang atomik

- Membuat atau mengganti OTP harus menegakkan cooldown secara atomik. Dua
  request bersamaan untuk email yang sama tidak boleh sama-sama melewati
  cooldown atau membuat kode yang saling menimpa tanpa hasil yang jelas.
- Konsumsi OTP harus berupa compare-and-consume atomik: email, hash kode, dan
  masa berlaku harus cocok, dan tepat satu request boleh berhasil.
- Increment jumlah percobaan harus atomik dan hanya berlaku untuk hash OTP
  yang sama, agar request verifikasi bersamaan tidak kehilangan increment.
- Penghapusan OTP setelah email gagal dikirim harus bersyarat pada hash kode
  yang dibuat request tersebut; jangan menghapus OTP baru yang sudah mengganti
  kode lama.
- Pembuatan user harus idempoten terhadap verifikasi atau provisioning yang
  dicoba ulang. Email ternormalisasi harus tetap unik.

Implementasi boleh memakai transaksi atau conditional SQL update/delete;
kontrak atomisitas di atas yang wajib dipenuhi. Perubahan ini tidak boleh
memperpanjang transaksi database selama pengiriman email.

### 4.2 Beban control database

- Jaga transaksi tulis OTP dan user tetap singkat.
- Pindahkan pembersihan OTP kedaluwarsa dari jalur request ke pekerjaan
  terjadwal/batch terbatas. Kegagalan pembersihan harus tercatat dan tidak
  menggagalkan penerbitan OTP yang valid.
- Ukur jumlah dan latensi lookup user untuk validasi JWT. Jangan menambah cache
  sebelum hasil beban menunjukkan kebutuhan.
- Jika cache sesi/user diperlukan, TTL dan perilaku pencabutan akun harus
  dinyatakan eksplisit. Cache tidak boleh membuat akun yang dihapus tetap
  memiliki akses melebihi kebijakan yang disetujui.
- Pertahankan SQLite control database selama kapasitasnya memenuhi SLO.
  Migrasi control database ke server database adalah opsi lanjutan bila metrik
  menunjukkan batas tulis atau latensi yang tidak dapat diatasi dengan
  scale-up dan optimasi query.

### 4.3 Provisioning user baru

- Provisioning user dan tenant harus dapat dilanjutkan setelah kegagalan
  parsial tanpa membuat akun duplikat atau tenant yang tidak terlacak.
- Status provisioning dan langkah yang sudah selesai harus dapat direkonsiliasi
  atau dijalankan ulang secara idempoten.
- Jangan menghapus user control sebagai rollback bila tenant mungkin sudah
  dibuat atau diisi; sediakan proses kompensasi/retry yang eksplisit.
- Ukur waktu pembuatan tenant, pembuatan schema, dan seed data secara terpisah
  dari waktu verifikasi OTP.

## 5. Mitigasi tenant database dan resolver

### 5.1 Pembukaan database

- Lookup tenant yang sudah terbuka harus melewati critical section singkat.
- Proses I/O untuk membuka tenant baru tidak boleh menahan mutex global.
- Request serentak untuk user yang sama harus berbagi satu proses inisialisasi;
  pembukaan tenant untuk user berbeda harus dapat berjalan paralel.
- Inisialisasi schema harus idempoten dan tidak perlu mengulang validasi schema
  penuh pada setiap request bila sudah tervalidasi untuk handle/schema version
  tersebut.

### 5.2 Lifecycle dan batas resource

- Resolver harus memiliki kebijakan batas cache/handle dan idle eviction yang
  terukur, bukan menyimpan semua handle tanpa batas sampai shutdown.
- Handle hanya boleh dievict setelah tidak ada operasi aktif. Implementasi
  harus menyediakan lease/reference atau mekanisme ekuivalen agar request
  aktif tidak memakai handle yang sudah ditutup.
- Batas pool per tenant harus dikonfigurasi berdasarkan benchmark. Batas
  `MaxOpenConns` adalah batas per database, bukan anggaran global dan bukan
  jumlah koneksi yang otomatis dialokasikan.
- Tetapkan batas resource proses untuk koneksi idle dan file descriptor;
  expired/idle connection harus dapat dilepas tanpa menunggu shutdown.
- Resolver harus mengekspos metrik jumlah handle aktif, handle idle, pembukaan
  yang sedang berlangsung, eviction, dan kegagalan membuka database.

## 6. Kontensi tulis dan hotspot tenant

- WAL digunakan untuk pembaca paralel; tidak dianggap sebagai mekanisme
  multi-writer untuk satu database SQLite.
- Transaksi tenant harus sesingkat mungkin dan hanya mencakup perubahan yang
  perlu atomik.
- Retry `SQLITE_BUSY` hanya boleh terbatas, memakai backoff, dan digunakan
  untuk operasi yang idempoten atau dapat dibuktikan belum committed.
- Bila satu tenant mengalami antrean tulis, sistem harus menerapkan
  backpressure dengan batas waktu dan error yang jelas, bukan menambah koneksi
  tanpa batas.
- Catat kontensi per kategori tenant/workspace tanpa menjadikan user ID sebagai
  label metrik ber-cardinality tinggi.
- Untuk workspace bersama, pantau beban database owner. Scale-up CPU/storage
  dan optimasi transaksi menjadi langkah pertama. Jika satu tenant tetap
  melampaui kapasitas satu SQLite writer, evaluasi backend database server
  untuk tenant tersebut sebagai keputusan arsitektur terpisah; jangan membuat
  database per workspace secara diam-diam.

## 7. Observabilitas dan pengujian

### Metrik minimum

- Latensi dan error rate request OTP, verifikasi OTP, validasi sesi, serta
  provisioning tenant.
- Jumlah transaksi tulis, waktu tunggu, `SQLITE_BUSY`, dan durasi transaksi
  untuk control DB dan tenant DB.
- Jumlah tenant handle/koneksi aktif dan idle, file descriptor, ukuran database
  dan WAL, serta penggunaan disk dan I/O.
- Persentil latensi baca/tulis per jenis operasi; agregasi tenant harus
  menghindari label user ID ber-cardinality tinggi.

### Test correctness minimum

- Dua verifikasi simultan dengan OTP yang sama menghasilkan tepat satu
  keberhasilan.
- Request OTP serentak untuk email yang sama tetap mematuhi cooldown dan
  menghasilkan status yang konsisten.
- Increment percobaan OTP serentak tidak kehilangan update atau melewati batas
  percobaan.
- Retry provisioning user tidak menghasilkan duplikasi atau tenant yatim.
- Pembukaan serentak untuk tenant yang sama menghasilkan satu handle; tenant
  berbeda dapat dibuka tanpa diserialisasi oleh I/O global.
- Eviction tidak menutup handle yang sedang digunakan.
- Banyak pembaca dan penulis pada tenant yang sama tidak menyebabkan kehilangan
  update; kontensi memberi hasil/retry yang terdefinisi.
- Beban pada tenant berbeda tidak menimbulkan lock SQLite lintas tenant.
- Workspace dengan banyak anggota diuji sebagai hotspot pada database owner.

### Uji kapasitas

Sebelum menetapkan klaim kapasitas, tetapkan profil beban yang mewakili:

- login OTP baru dan login OTP user yang sudah ada secara serentak;
- request terautentikasi yang melakukan lookup control DB;
- rasio baca/tulis dan jumlah request bersamaan untuk satu tenant;
- banyak tenant aktif bersamaan, termasuk distribusi ukuran database;
- workspace bersama dengan owner yang menerima request dari banyak anggota.

Ambang p95/p99, error rate, `SQLITE_BUSY`, dan batas resource harus berasal dari
SLO deployment yang disepakati. Hasil benchmark harus menyertakan ukuran host,
jenis storage, versi SQLite/driver, dataset, dan profil beban; hasil tidak boleh
digeneralisasi menjadi klaim “jutaan user” tanpa envelope beban yang jelas.

## 8. Urutan implementasi

1. Perbaiki atomisitas OTP, cooldown, increment attempt, dan idempotensi
   provisioning; tambahkan test konkurensi.
2. Tambahkan metrik baseline untuk control DB, tenant DB, resolver, dan disk.
3. Ubah resolver agar pembukaan tenant berbeda dapat paralel, lalu tambahkan
   lifecycle handle/connection dengan batas resource dan safe eviction.
4. Tambahkan pengujian beban pada pola login, baca/tulis tenant, serta hotspot
   workspace owner; optimalkan berdasarkan hasil.
5. Scale-up CPU/RAM/storage dan tetapkan envelope kapasitas deployment.
6. Evaluasi cache validasi sesi atau backend control/tenant DB alternatif hanya
   bila metrik menunjukkan SLO tidak dapat dipenuhi pada konfigurasi scale-up.

## 9. Di luar cakupan

- Menjalankan banyak pod, Kubernetes, atau autoscaling aplikasi.
- Membuat database per workspace.
- Migrasi seluruh tenant ke PostgreSQL sebelum ada data benchmark.
- Menjanjikan kapasitas berdasarkan jumlah akun saja tanpa profil konkurensi,
  ukuran data, dan SLO.
