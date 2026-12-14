# SQLite Persistence Hardening — Specification

**Status:** Approved
**Owner/approver:** Human approver
**Approved:** 2026-12-14
**Updated:** 2026-12-14
**Related evidence:** `internal/framework/core/database.go`, `internal/framework/core/database_test.go`, `internal/framework/collectionstore/collection.go`, `internal/framework/collectionstore/collection_test.go`

## Implementation status

Perubahan R1-R4 telah diimplementasikan.

- R1: foreign-key dan busy timeout disematkan pada DSN SQLite.
- R2: `AddField` menambahkan kolom dan indeks dalam satu transaksi.
- R3: `DropField` menghapus indeks dependensi, membangun ulang indeks komposit yang tersisa, lalu drop kolom dalam satu transaksi.
- R4: schema cache pointer-`*sql.DB` dihilangkan sehingga pembacaan schema selalu berasal dari database aktual.

Paket core dan collection store, paket auth/jobs/scheduler, serta lint sudah lulus. `make test` juga lulus pada saat implementasi spek ini, termasuk suite Go race, TypeScript, dan Vitest.

## 1. Problem and context

Lapisan penyimpanan Gatra memakai SQLite modernc di seluruh database kontrol dan tenant.
Dua risiko konkret perlu ditangankan:

- Konfigurasi foreign-key saat ini dieksekusi sebagai `PRAGMA foreign_keys = ON` pada koneksi pool pertama. PRAGMA ini bersifat per-koneksi, sementara `DB.SetConnMaxLifetime(time.Hour)` dapat mengganti koneksi lama. Belum ada jaminan bahwa koneksi pengganti juga mengaktifkan foreign-key.
- `Store.AddField` menjalankan `ALTER TABLE ... ADD COLUMN` di luar transaksi, kemudian membuat indeks dalam transaksi terpisah. Jika pembuatan indeks gagal, kolom telah tertulis dan operasi tidak dapat membatalkan perubahan tersebut.

Perubahan ini tidak mengubah API HTTP, kontrak payload koleksi, atau format penyimpanan dokumen.

## 2. Goals and success measures

- Setiap koneksi pool SQLite membuka database dengan `busy_timeout` dan foreign-key enforcement yang konsisten.
- Penambahan field optional beserta indeks tunggalnya dianggap sebagai satu perubahan skema atomik.
- Perilaku yang sudah ada untuk field tanpa indeks, koleksi baru, dan pembacaan schema tetap dipertahankan.

Keberhasilan dapat diamati melalui tes Go yang memaksa koneksi baru dibuat atau menggunakan koneksi terisolasi dan tes rollback `AddField`.

## 3. Scope and non-goals

### In scope

- Penambahan `_pragma=foreign_keys(1)` pada DSN yang dibuka melalui `framework.Open`.
- Pemastian pengaturan `busy_timeout` tetap berlaku pada koneksi pool.
- Pengujian bahwa foreign-key tetap aktif pada koneksi SQLite pengganti.
- Penyatuan `ALTER TABLE ... ADD COLUMN` dan `CREATE INDEX` untuk field indexed dalam satu transaksi `AddField`.
- Tes rollback yang membuktikan kolom tidak tertinggal bila pembuatan indeks gagal.
- Penanganan indeks dan constraint yang terhubung dengan kolom pada `DropField`.
- Pencegahan schema cache menjadi stale ketika skema diubah melalui Store atau koneksi lain dalam proses yang sama.

### Out of scope

- Penambahan `email_norm` pada `OTPCollection`.
- Perubahan mekanisme cleanup OTP atau cleanup job terminal.
- Perubahan kontrak public API, format document payload, atau collection metadata.
- Perubahan skema lintas proses atau sinkronisasi DDL antar-proses SQLite yang berbeda.

## 4. Actors and workflows

### Aktor

- Framework pada saat membuka database.
- Store koleksi pada saat mengubah schema.
- Pengembang atau proses startup yang menjalankan migrasi collection.
- Suite tes Go yang memverifikasi persistence.

### Alur utama

1. Framework menerima DSN SQLite.
2. Framework memastikan parameter pool-safe sudah tercantum pada DSN.
3. `sql.DB` membuat koneksi pertama atau koneksi pengganti sesuai kebutuhan pool.
4. Koneksi baru memperoleh konfigurasi busy timeout dan foreign-key dari DSN.
5. `Store.AddField` memulai transaksi.
6. Transaksi menambahkan kolom dan, bila diminta, indeks.
7. Transaksi commit jika seluruh operasi berhasil; jika salah satu gagal, seluruh perubahan dibatalkan.

## 5. Requirements

### FR-01 [Must] Foreign-key enforcement tersedia per koneksi

`framework.Open` harus menyematkan `_pragma=foreign_keys(1)` pada DSN SQLite berbasis file dan in-memory jika parameter tersebut belum ada.

`framework.Open` tidak boleh menduplikasi parameter `_pragma=foreign_keys(1)` pada DSN yang sudah menyediakannya.

### FR-02 [Must] Busy timeout tetap tersedia untuk setiap koneksi

Konfigurasi busy timeout harus tetap dibawa sebagai `_pragma=busy_timeout(5000)` pada DSN untuk database berbasis file dan tidak boleh hanya bergantung pada eksekusi PRAGMA sekali pada pool.

Eksekusi PRAGMA tambahan untuk kompatibilitas diperbolehkan, tetapi bukan satu-satunya mekanisme aktivasi.

### FR-03 [Must] AddField atomik

Untuk field baru yang optional:

- Kolom metadata harus ditambahkan melalui transaksi.
- Indeks tunggal field, bila field bertipe `Indexed=true`, harus dibuat dalam transaksi yang sama.
- Commit gagal harus mengembalikan transaksi dan tidak boleh meninggalkan kolom baru.
- Index creation gagal harus mengembalikan transaksi dan tidak boleh meninggalkan kolom baru.
- Schema hanya boleh dibaca sebagai baru setelah seluruh operasi berhasil; implementasi dapat menghilangkan cache atau menginvalidasi cache.

### FR-04 [Must] Backward compatibility

Perubahan tidak boleh mengubah:

- Nama atau tipe kolom metadata.
- Format payload atau content type dokumen.
- Aturan validasi nama collection dan field.
- Perilaku field non-indexed.
- Perilaku cache Store untuk operasi skema yang berhasil.

### FR-05 [Must] DropField menangani dependensi skema

Saat `DropField` menghapus field metadata:

- Semua indeks tunggal atau indeks komposit yang mereferensikan kolom tersebut harus didrop sebelum `ALTER TABLE ... DROP COLUMN`.
- Operasi yang melibatkan kolom dan indeks terkait harus dijalankan dalam satu transaksi.
- Indeks komposit yang tetap dapat dipertahankan tanpa kolom yang dihapus harus dibangun ulang dengan urutan dan unique constraint yang sama.
- Jika operasi gagal, schema dan indeks sebelumnya harus tetap utuh.
- Schema hanya boleh dianggap berubah setelah commit berhasil.

Pelaksanaan `DROP COLUMN` pada SQLite yang tidak mendukung operasi tersebut tidak boleh dibungkus sebagai keberhasilan; error asli atau error implementasi yang eksplisit harus dikembalikan.

### FR-06 [Must] Schema tidak boleh stale setelah DDL Store

Setelah operasi Store yang mengubah schema berhasil atau gagal:

- `CreateCollection`, `DropCollection`, `AddField`, `RenameField`, `SetFieldIndexed`, dan `DropField` harus memperbarui atau menetralkan cache schema.
- Operasi berhasil pada satu Store yang terhubung ke `*sql.DB` yang sama harus terlihat oleh Store lain yang memakai pool itu.
- Operasi schema yang dilakukan dari Store lain atau dari koneksi SQL lain dalam proses yang sama harus tidak membuat pembacaan schema berikutnya tetap stale.
- Implementasi boleh memakai cache lengkap, invalidasi berbasis verifikasi schema, atau pembacaan schema langsung, selama kondisi operasional di atas terbukti.
- Sinkronisasi lintas proses tidak masuk scope; spec ini tidak menjanjikan DDL konsisten yang dilakukan melalui dua proses aplikasi bersamaan.

### NFR-01 [Must] Reliability

Perubahan tidak boleh bergantung pada hidupnya koneksi pertama untuk memastikan foreign-key aktif pada koneksi berikutnya.

### NFR-02 [Must] Testability

Foreign-key harus dapat diuji tanpa bergantung pada timing `ConnMaxLifetime(time.Hour)`.
Tes dapat memaksa pool membuka koneksi baru atau menggunakan helper `sql.DB` terisolasi dengan lifetime pendek.

### NFR-04 [Should] Schema evolution observability

Kegagalan DDL pada `DropField` atau cache refresh harus kembali sebagai error Go yang dapat dibaca, bukan diam-diam dianggap sukses.

### NFR-03 [No change] Security and i18n

Tidak ada API, permission, authentication, localization, atau user-facing text yang berubah.

## 6. Data and technical constraints

- `Open` menggunakan `modernc.org/sqlite` dan `database/sql`.
- SQLite PRAGMA seperti foreign-key dan busy timeout bersifat per-koneksi.
- `DB.SetConnMaxLifetime(time.Hour)` dapat menyebabkan koneksi lama dibuang dan koneksi baru dibuka.
- `:memory:` harus tetap menggunakan satu koneksi terbuka.
- `_txlock=immediate` tetap dipertahankan untuk operasi transaksi write.
- Semua identifier SQLite dan nama field tetap melalui validasi serta quoting yang sudah ada.
- Tidak ada perubahan schema collection global yang diperlukan.

## 7. Decisions, assumptions, risks, and open questions

### Keputusan

- Scope yang disetujui mencakup R1, R2, R3, dan R4.
- Penambahan `email_norm` pada OTP merupakan non-goal pada spesifikasi ini.
- Foreign-key harus dikonfigurasi melalui DSN sehingga berlaku pada koneksi pertama dan koneksi pengganti.
- Evolusi skema harus menjaga atomicity indeks dan kolom yang berubah.
- Sinkronisasi cache lintas proses tidak dijanjikan.

### Asumsi

- Foreign-key enforcement adalah pengaman yang harus aktif untuk semua database Gatra, bukan hanya pengaturan ad hoc pada satu tabel.
- Atomicitas `AddField` diuji pada operasi lokal SQLite; kegagalan indeks dapat disimulasikan secara deterministik.
- Kolom metadata yang dihapus dapat terlibat dalam indeks tunggal maupun indeks komposit, sehingga daftar indeks harus dibaca dari SQLite sebelum drop.
- Penamaan dan struktur index yang dibaca oleh `readIndexes` dapat digunakan untuk membangun kembali indeks komposit yang masih valid.

### Risiko

- **R1:** Parameter DSN yang sudah ada dapat memakai format berbeda atau duplikasi `_pragma`.
  Mitigasi: lakukan deteksi per parameter yang tepat dan pertahankan `_txlock` serta busy timeout yang sudah ada.
- **R2:** Kegagalan transaksi atau context dapat meninggalkan defer rollback tanpa invalidasi schema.
  Mitigasi: gunakan pola existing `BeginTx`, `defer tx.Rollback`, commit tunggal, lalu invalidate cache.
- **R1 test:** Tes berdasarkan recycle waktu dapat flakiness.
  Mitigasi: utamakan pemeriksaan koneksi baru terisolasi atau gunakan beberapa pembukaan pool yang deterministik.
- **R3:** SQLite dapat menolak `DROP COLUMN` setelah batas perubahan schema atau karena constraint, generated column, atau indeks tertentu.
  Mitigasi: lakukan preflight index/constraint dan kembalikan error asli atau error implementasi yang jelas.
- **R4:** Cache schema per pointer `*sql.DB` tidak dapat mendeteksi DDL dari pool lain terhadap file SQLite yang sama.
  Mitigasi: gunakan invalidasi Store bersama, verifikasi schema, atau hilangkan cache; sinkronisasi lintas proses tetap out of scope.

### Open questions

- Tidak ada open question yang mengubah scope R1-R4.

## 8. Acceptance criteria

### AC-01 (covers FR-01, NFR-01)

Given sebuah database SQLite dibuka melalui `framework.Open`,
When pool membuka koneksi pertama atau koneksi pengganti,
Then query `PRAGMA foreign_keys` pada koneksi tersebut mengembalikan `1`,
dan insert yang melanggar foreign-key ditolak.

### AC-02 (covers FR-02)

Given DSN SQLite berbasis file yang tidak memiliki parameter busy timeout,
When `framework.Open` membangun DSN,
Then DSN akhir harus memuat `_pragma=busy_timeout(5000)` dan setiap koneksi pool menolak menunggu lebih lama dari timeout yang dikonfigurasi.

### AC-03 (covers FR-01)

Given DSN yang sudah memuat `_pragma=foreign_keys(1)`,
When `framework.Open` dipanggil,
Then parameter tersebut tidak diduplikasi pada DSN akhir.

### AC-04 (covers FR-03)

Given sebuah koleksi telah dibuat dan field baru belum ada,
When `AddField` menambahkan field optional tanpa indeks,
Then kolom baru tersedia dan pembacaan schema berikutnya mencerminkan kolom tersebut setelah commit.

### AC-05 (covers FR-03)

Given sebuah koleksi telah dibuat dan field baru bertipe optional serta `Indexed=true`,
When `AddField` berhasil,
Then kolom metadata dan indeks tunggalnya tersedia setelah satu commit transaksi.

### AC-06 (covers FR-03)

Given pembuatan indeks pada `AddField` gagal,
When operasi mengembalikan error,
Then transaksi dibatalkan dan kolom baru tidak ditemukan pada table schema.

### AC-07 (covers FR-04)

Given field atau koleksi yang sudah ada sebelum perubahan,
When operasi AddField/Get/Search/Update/EnsureCollection dijalankan,
Then kontrak dan hasil yang sebelumnya tersedia tetap tidak berubah.

### AC-08 (covers FR-05)

Given sebuah field metadata menjadi bagian dari indeks tunggal,
When `DropField` dipanggil,
Then operasi menghapus indeks yang terkait dan kolom dalam satu transaksi, lalu commit meninggalkan field dan indeks tunggal tersebut tidak tersedia.

### AC-09 (covers FR-05)

Given sebuah field metadata menjadi bagian dari indeks komposit yang juga mencakup field lain,
When `DropField` dipanggil,
Then indeks lama yang mereferensikan field dihapus dan indeks komposit yang tersisa dibangun ulang dengan field, urutan, dan unique constraint yang sama tanpa field yang dihapus.

### AC-10 (covers FR-05)

Given `DropField` gagal saat drop index, drop column, atau rebuild index,
When operasi mengembalikan error,
Then schema dan seluruh indeks sebelumnya tetap utuh dan pembacaan schema berikutnya tidak memperlihatkan perubahan yang belum commit.

### AC-11 (covers FR-06)

Given dua Store memakai `*sql.DB` yang sama,
When satu Store berhasil atau menggagalkan perubahan skema,
Then Store lain mendapatkan schema terbaru setelah operasi berhasil dan tidak menerima schema stale setelah operasi gagal.

### AC-12 (covers FR-06)

Given dua `*sql.DB` berbeda dalam satu proses membuka file SQLite yang sama,
When satu DB mengubah skema melalui collection store,
Then Store pada DB lain tidak boleh mempertahankan hasil schema lama secara permanen setelah perubahan selesai.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Perbarui `framework.Open` agar foreign-key dan busy timeout selalu tersedia pada DSN, tanpa duplikasi parameter. | — | AC-01–AC-03 |
| T2 | Tambahkan tes foreign-key pada koneksi pool pertama dan koneksi pengganti tanpa bergantung pada lifetime satu jam. | T1 | AC-01, AC-02 |
| T3 | Refactor `Store.AddField` agar penambahan kolom dan indeks dijalankan dalam satu transaksi. Pembacaan schema kembali membaca definisi aktual setelah commit. | — | AC-04–AC-05 |
| T4 | Tambahkan tes kegagalan indeks yang membuktikan rollback kolom dalam `AddField`. | T3 | AC-06 |
| T5 | Refactor `Store.DropField` agar membaca dependensi indeks, menghapus indeks terlibat, menjalankan drop/rebuild, dan commit dalam satu transaksi. | — | AC-08–AC-10 |
| T6 | Tambahkan tes `DropField` untuk indeks tunggal, indeks komposit, dan rollback kegagalan. | T5 | AC-08–AC-10 |
| T7 | Hilangkan atau sinkronkan cache schema agar Store lain pada pool atau proses yang sama tidak mempertahankan schema lama setelah DDL berhasil atau gagal. | T3, T5 | AC-11–AC-12 |
| T8 | Tambahkan tes konsistensi lintas Store dan lintas pool SQLite yang membuka file yang sama. | T7 | AC-11–AC-12 |
| T9 | Jalankan test target serta regresi store/core untuk memastikan perilaku lama tetap dipertahankan. | T1–T8 | AC-07 |

## 10. Validation, rollout, and operations

### Validasi terarah

- `go test ./internal/framework/core`
- `go test ./internal/framework/collectionstore`
- `go test ./internal/modules/auth ./internal/modules/jobs`

### Quality gate

- `make lint`
- `make test`

### Rollout

Tidak ada migrasi data atau perubahan API. Perubahan dapat dirilis sebagai hardening internal.

### Rollback

- R1 dapat dibatalkan dengan menghapus parameter foreign-key dari DSN, tetapi PRAGMA per-koneksi lama tidak akan lagi dijamin pada koneksi baru.
- R2 dapat dibatalkan ke pola terpisah hanya jika kebutuhan backward compatibility terukur menuntutnya; tidak ada migrasi data yang diperlukan.
- R3 dapat dibatalkan ke drop column langsung hanya bila evolusi skema tidak lagi mendukung field pada indeks komposit; hal ini berisiko meninggalkan kegagalan SQL yang sudah ada.
- R4 dapat dibatalkan ke cache lama, tetapi perubahan DDL melalui pool lain terhadap file yang sama kembali berisiko stale.

### Monitoring

Tidak ada metrik baru yang diwajibkan. Error dari index creation atau foreign-key violation tetap harus terlihat pada error SQL/log yang sudah ada.
