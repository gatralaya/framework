# Rotasi key per user (user key) enkripsi payload — Specification

**Status:** Approved
**Approved:** 2026-12-26 by pengguna
**Owner/approver:** pengguna
**Updated:** 2026-12-26
**Related:** `docs/specs/per-user-db-payload-encryption/spec.md`, `docs/specs/master-key-rotation/spec.md`, `internal/framework/core/tenant_database.go`, `internal/framework/collectionstore`

## 1. Masalah dan konteks

Rotasi master key (`docs/specs/master-key-rotation/spec.md`) hanya mengganti pembungkus key per user di database kontrol. Key per user dan seluruh payload di database per user tidak berubah. Jika key per user itu sendiri bocor, perlu diganti, atau perlu rekeying untuk kepatuhan, saat ini tidak ada mekanisme: mengganti key per user tanpa re-enkripsi payload membuat semua payload user tidak terbaca.

Rotasi pada level user key berarti membuat key per user baru dan mengenkripsi ulang semua payload pada database per user dengan key baru. Ini menyentuh file database per user, bukan hanya database kontrol, sehingga lebih berat dan memerlukan prosedur offline.

Referensi: data key rotation pada envelope encryption — data key dapat diganti dengan decrypt lama → encrypt baru, sementara key-wrapping key (master) tetap.

## 2. Tujuan dan ukuran keberhasilan

- Operator dapat merotasi key per user untuk satu pengguna atau semua pengguna tanpa kehilangan data.
- Semua payload terenkripsi pada database per user tetap dapat dibaca dengan key baru.
- Setelah rotasi, payload tidak dapat dibaca dengan key lama.
- Re-enkripsi satu database per user bersifat atomik (rollback bila ada error).
- Key per user yang tersimpan di database kontrol diperbarui ke key baru.
- Proses mendukung dry-run, validasi, dan lock anti-konkuren.

Ukuran keberhasilan:

- Tes membuktikan semua payload pada database per user terenkripsi ulang dan dapat dibaca dengan key baru.
- Tes membuktikan payload tidak dapat dibaca dengan key lama setelah rotasi.
- Tes membuktikan kegagalan satu record menyebabkan rollback re-enkripsi database per user.
- Tes membuktikan key lama yang salah ditolak sebelum ada penulisan.

## 3. Scope dan non-goal

Scope:

- Rotasi key per user melalui perintah operator (CLI), offline (maintenance window).
- Rotasi untuk satu pengguna (`--user-id`) atau semua pengguna (`--all`).
- Re-enkripsi semua tabel collectionstore pada database per user yang ditarget.
- Pembaruan record `user_encryption_keys` di database kontrol.
- Validasi master key dan key per user (32 byte).
- Mode dry-run.
- Verifikasi pasca-rotasi.
- Lock file anti-konkuren.
- Dokumentasi operasi.

Non-goal:

- Rotasi master key (sudah ditangani spec terpisah).
- Rotasi online tanpa downtime.
- Rotasi otomatis/terjadwal.
- UI admin.
- Rotasi key per koleksi (`CollectionSpec.EncryptionKey`) — tetap memakai key per user.
- Re-enkripsi koleksi yang tidak terenkripsi.
- Jaminan crash recovery otomatis antara dua database; pemulihan mengandalkan backup.

## 4. Aktor dan alur

Aktor:

- Operator (menjalankan perintah di server).
- Perintah rotasi (CLI).
- Database kontrol.
- Database per user.
- Master key server.

Alur rotasi satu pengguna (offline, maintenance window):

1. Operator menghentikan server.
2. Operator menjalankan perintah dengan `--user-id` dan parameter database.
3. Perintah memuat dan memvalidasi master key server.
4. Perintah membuka database kontrol, mengambil record `user_encryption_keys` untuk pengguna, lalu mendekripsi key lama dengan master key.
5. Perintah membuat key per user baru (32 byte acak) atau memakai `--new-key` jika diberikan.
6. Perintah membuka database per user.
7. Perintah menemukan semua tabel collectionstore pada database per user.
8. Perintah memverifikasi key lama dapat mendekripsi semua payload (validasi awal).
9. Perintah membuka transaksi pada database per user dan mengenkripsi ulang setiap payload dari key lama ke key baru.
10. Perintah commit transaksi database per user.
11. Perintah memperbarui record `user_encryption_keys` di database kontrol ke key baru yang dibungkus master key.
12. Perintah menjalankan read-back check pada database per user dan database kontrol.
13. Perintah mencetak ringkasan (pengguna, koleksi, jumlah dokumen) dan instruksi pasca-rotasi.

Alur rotasi semua pengguna:

- Sama seperti satu pengguna, diulang untuk setiap pengguna yang memiliki record `user_encryption_keys`.
- Kegagalan satu pengguna dicatat dan proses berhenti untuk pengguna itu; pengguna lain yang sudah berhasil tetap selesai. Laporan akhir menyebut pengguna yang gagal.

Alur dry-run:

- Menjalankan langkah 3–8 dan re-enkripsi dalam transaksi yang di-rollback.
- Tidak mengubah database per user maupun database kontrol.
- Mencetak jumlah pengguna, koleksi, dan dokumen yang akan dirotasi serta error jika ada.

## 5. Requirements

### FR-01 [Must]

Harus tersedia perintah operator untuk merotasi key per user, dengan pilihan satu pengguna (`--user-id`) atau semua pengguna (`--all`).

### FR-02 [Must]

Salah satu dari `--user-id` atau `--all` harus diberikan; keduanya tidak boleh diberikan bersamaan.

### FR-03 [Must]

Master key server harus dimuat dari env `GATRA_USER_DB_MASTER_KEY` atau argumen `--master-key`, lalu divalidasi 32 byte (base64) sebelum proses dimulai.

### FR-04 [Must]

Path database kontrol harus dapat diberikan via `--control-db` atau env `DATABASE_URL`/`GATRA_DATABASE_URL`.

### FR-05 [Must]

Root direktori database per user harus dapat diberikan via `--user-db-root` atau env `USER_DATABASE_DIR`.

### FR-06 [Must]

Perintah harus mengambil key per user lama dari database kontrol dan mendekripsinya dengan master key; key lama yang tidak dapat dibuka menolak proses sebelum penulisan.

### FR-07 [Must]

Key per user baru harus 32 byte. Jika `--new-key` diberikan, nilainya divalidasi 32 byte (base64). Jika tidak diberikan, perintah membuat key acak 32 byte. `--new-key` hanya berlaku untuk rotasi satu pengguna.

### FR-08 [Must]

Perintah harus menemukan semua tabel pada database per user yang memiliki bentuk tabel collectionstore (kolom `id`, `payload`, `content_type`, `created_at`, `updated_at`) dan memperlakukannya sebagai koleksi terenkripsi.

### FR-09 [Must]

Re-enkripsi semua payload pada database per user harus dilakukan dalam satu transaksi SQLite; jika satu record atau koleksi gagal, seluruh transaksi rollback dan database per user tidak berubah.

### FR-10 [Must]

Key per user (plaintext) lama dan baru tidak boleh berubah selain transformasi encrypt/decrypt; metadata kolom (`meta_*`) dan schema tabel tidak boleh berubah.

### FR-11 [Must]

Setelah transaksi database per user berhasil commit, perintah harus memperbarui record `user_encryption_keys` di database kontrol ke key baru yang dibungkus master key.

### FR-12 [Must]

Jika pembaruan database kontrol gagal setelah re-enkripsi database per user berhasil, perintah harus mencoba mengenkripsi ulang database per user kembali ke key lama (kompensasi) dan melaporkan error dengan jelas.

### FR-13 [Must]

Setelah pembaruan berhasil, perintah harus menjalankan read-back check: setiap payload pada database per user dapat didekripsi dengan key baru, dan record `user_encryption_keys` dapat dibuka dengan master key baru.

### FR-14 [Must]

Perintah harus mendukung `--dry-run` yang menjalankan validasi dan re-enkripsi dalam transaksi yang di-rollback, tanpa mengubah database per user maupun database kontrol.

### FR-15 [Must]

Perintah harus menggunakan lock file untuk mencegah dua rotasi berjalan bersamaan.

### FR-16 [Should]

Perintah harus mencetak ringkasan jumlah pengguna, koleksi, dan dokumen yang dirotasi, serta instruksi pasca-rotasi, tanpa mencetak key per user lama maupun baru.

### FR-17 [Should]

Pengguna yang tidak memiliki record `user_encryption_keys` harus dilewati dengan peringatan, bukan dianggap gagal.

### FR-18 [Could]

Perintah dapat menerima daftar koleksi eksplisit via `--collections` untuk membatasi scope rotasi.

### NFR-01 [Must]

Proses rotasi tidak boleh mencetak key per user lama maupun baru ke log atau stdout.

### NFR-02 [Must]

Metadata kolom dan nama tabel tetap plaintext dan tidak berubah.

### NFR-03 [Must]

Jika re-enkripsi database per user gagal, database per user tetap konsisten (rollback transaksi) dan database kontrol tidak berubah.

### NFR-04 [Should]

Untuk database besar, rotasi boleh memakan waktu lama; proses harus melaporkan progres per pengguna.

## 6. Batasan data dan integrasi

- Tabel `user_encryption_keys` di database kontrol: kolom `id` (user ID), `payload` (envelope), `meta_user_id`.
- Envelope format: AES-GCM dengan nonce 12 byte, key 32 byte (sama seperti `encryptEnvelope`/`decryptEnvelope`).
- Payload collection: AES-GCM dengan derivasi SHA-256 atas key per user (sama seperti `encryptPayload`/`decryptPayload`).
- Rotasi hanya mengubah kolom `payload` pada tabel collectionstore di database per user dan kolom `payload` record `user_encryption_keys`.
- Rotasi tidak mengubah master key.
- Perintah harus memakai kode yang sama (`encryptPayload`/`decryptPayload` dan `encryptEnvelope`/`decryptEnvelope`) agar format konsisten. Jika fungsi payload belum diekspor, collectionstore harus mengekspornya atau menyediakan utilitas re-enkripsi.
- Path database per user mengikuti `TenantDatabaseResolver.databaseURL`: `<root>/<urlSafeTenantID(userID)>/main.db`.

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

Keputusan yang diusulkan (menunggu persetujuan pengguna):

- Trigger: perintah operator/CLI, offline.
- Scope: satu pengguna atau semua pengguna.
- Binary terpisah `cmd/rotate-user-key` plus wrapper `scripts/rotate-user-key.sh`.
- Lock file digunakan.
- Semua tabel collectionstore pada database per user dianggap terenkripsi.
- Key per user baru tidak dicetak; hanya disimpan di database kontrol.

Asumsi:

- Operator dapat menghentikan server sebelum rotasi.
- Master key server tersedia dan valid.
- Backup database kontrol dan database per user dibuat sebelum rotasi.
- Semua tabel collectionstore pada database per user memakai key per user yang sama (tidak ada key per koleksi).

Risiko:

- Jika ada tabel collectionstore yang sebenarnya tidak terenkripsi, re-enkripsi akan merusak payload.
- Kegagalan pembaruan database kontrol setelah re-enkripsi dapat memerlukan kompensasi; crash di tengah proses dapat membuat data tidak terbaca tanpa restore backup.
- Database besar dapat memerlukan waktu lama dan transaksi SQLite besar.
- Metadata tetap plaintext; rotasi tidak mengubahnya.

Pertanyaan terbuka:

- Apakah rotasi semua pengguna harus berhenti total saat satu pengguna gagal, atau melanjutkan ke pengguna berikutnya?
- Apakah perlu jejak audit rotasi (siapa, kapan, pengguna mana)?
- Apakah perlu dukungan resume untuk batch besar?
- Apakah rotasi user key juga harus memicu rotasi master key? (Disarankan tidak.)

## 8. Acceptance criteria

- AC-01 (covers FR-01, FR-03, FR-04, FR-05): Given operator menjalankan perintah dengan `--user-id` dan master key valid, When proses selesai, Then perintah sukses dan mencetak ringkasan.
- AC-02 (covers FR-01): Given operator menjalankan perintah dengan `--all`, When proses selesai, Then semua pengguna dengan key per user dirotasi dan ringkasan mencantumkan jumlah pengguna.
- AC-03 (covers FR-06): Given key per user lama tidak dapat dibuka dengan master key yang diberikan, When perintah dijalankan, Then perintah gagal sebelum menulis data.
- AC-04 (covers FR-09, FR-10): Given database per user berisi N dokumen pada M koleksi, When rotasi berhasil, Then semua payload dapat dibaca dengan key baru, metadata tidak berubah, dan key lama gagal mendekripsi.
- AC-05 (covers FR-11, FR-13): Given rotasi berhasil, When read-back check dijalankan, Then record `user_encryption_keys` dapat dibuka dengan master key dan nilainya adalah key baru.
- AC-06 (covers FR-14): Given `--dry-run`, When perintah dijalankan, Then tidak ada dokumen atau key yang berubah dan ringkasan dicetak.
- AC-07 (covers FR-15): Given dua perintah rotasi dijalankan bersamaan, When keduanya berjalan, Then salah satu ditolak oleh lock.
- AC-08 (covers FR-09, NFR-03): Given kegagalan re-enkripsi di tengah proses, When transaksi rollback, Then database per user tidak berubah dan database kontrol tidak berubah.
- AC-09 (covers FR-12): Given pembaruan database kontrol gagal setelah re-enkripsi, When kompensasi dijalankan, Then database per user dikembalikan ke key lama dan error dilaporkan.
- AC-10 (covers FR-07, NFR-01): Given key baru dibuat otomatis, When perintah selesai, Then key baru tidak dicetak ke stdout atau log.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Tentukan lokasi binary dan flag (keputusan pengguna) | — | AC-01 |
| T2 | Implementasi load/validasi master key dan database kontrol | T1 | AC-03 |
| T3 | Implementasi baca dan dekripsi key per user lama | T2 | AC-03 |
| T4 | Implementasi penemuan tabel collectionstore pada database per user | T1 | AC-04 |
| T5 | Implementasi re-enkripsi semua payload dalam satu transaksi | T3, T4 | AC-04, AC-08 |
| T6 | Implementasi pembaruan database kontrol + kompensasi | T5 | AC-05, AC-09 |
| T7 | Implementasi `--dry-run` | T5 | AC-06 |
| T8 | Implementasi rotasi semua pengguna + laporan | T5, T6 | AC-02 |
| T9 | Implementasi lock file anti-konkuren | T1 | AC-07 |
| T10 | Ekspor helper payload encryption/re-enkripsi pada collectionstore atau core | T5 | AC-04 |
| T11 | Tes integrasi rotasi (sukses, gagal, dry-run, rollback, kompensasi) | T5, T6 | AC-01..AC-10 |
| T12 | Dokumentasi operasi rotasi user key | T6 | AC-01 |

## 10. Validasi, rollout, dan operasi

- Jalankan tes rotasi terhadap database kontrol dan database per user (copy/staging), jangan production langsung.
- Prosedur operasi: stop server → backup control DB dan user DB root → dry-run → rotasi → verifikasi → start server.
- Backup master key dan database harus disimpan aman sebelum rotasi.
- Rollback: kembalikan database dari backup jika rotasi gagal atau crash di tengah proses. Rotasi yang sudah commit tidak dapat di-rollback otomatis kecuali re-rotasi dari key baru ke key lama.