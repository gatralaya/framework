# Enkripsi payload database per user — Specification

**Status:** Draft
**Owner/approver:** pengguna
**Updated:** 2026-12-25
**Related:** `internal/framework/collectionstore`, `internal/framework/core/tenant_database.go`, `docs/specs/collection-storage/collection-storage-proposal.md`

## 1. Masalah dan konteks

Setiap pengguna memiliki satu file SQLite terpisah melalui `TenantDatabaseResolver`. Isolasi file ini mencegah pengguna melihat data pengguna lain pada operasi normal. Namun, file database pengguna tetap dapat dibaca jika bocor melalui backup, salinan file, atau akses filesystem. Payload koleksi saat ini disimpan sebagai BLOB plaintext.

Enkripsi payload yang baru ditambahkan pada `collectionstore` melindungi payload saat disimpan. Untuk database per user, kunci harus unik per pengguna agar file pengguna A tidak dapat dibaca dengan konteks pengguna B.

Referensi industri: WhatsApp menyimpan database lokal SQLite terenkripsi AES-GCM-256 dan menyimpan kunci di penyimpanan privat aplikasi. Backup terenkripsi ujung-ke-ujung WhatsApp dapat menggunakan kata sandi pengguna atau kunci acak yang disimpan di vault berbasis HSM. Desain ini memilih perlindungan at-rest dengan kunci yang dipegang server, bukan enkripsi ujung-ke-ujung.

## 2. Tujuan dan ukuran keberhasilan

- Payload koleksi yang dipilih pada database per user disimpan terenkripsi.
- Setiap pengguna memiliki kunci enkripsi unik.
- Server tetap dapat membaca payload untuk fitur server-side.
- File database pengguna A tidak dapat didekripsi dengan kunci pengguna B.
- Operasi CRUD, search, dan transaksi collectionstore tetap transparan.

Ukuran keberhasilan:
- Tes integrasi membuktikan payload terenkripsi di disk dan dapat dibaca kembali oleh pengguna yang sama.
- Tes membuktikan kunci pengguna B tidak dapat mendekripsi payload pengguna A.

## 3. Scope dan non-goal

Scope:
- Integrasi `collectionstore` encryption dengan `TenantDatabaseResolver`.
- Penyimpanan dan pembuatan kunci per user di database kontrol.
- Perlindungan kunci per user dengan master key server.
- Migrasi data plaintext yang sudah ada pada koleksi terpilih.
- Dokumentasi penggunaan.

Non-goal:
- Enkripsi ujung-ke-ujung: server tetap dapat membaca payload.
- Enkripsi metadata kolom atau nama tabel.
- Enkripsi seluruh file SQLite dengan SQLCipher.
- Isolasi baris dalam database bersama.
- Rotasi kunci otomatis.

## 4. Aktor dan alur

Aktor:
- Pengguna.
- Runtime server.
- `TenantDatabaseResolver`.
- `collectionstore.Store`.
- Database kontrol.

Alur buka database:
1. Runtime meminta handle database pengguna.
2. Resolver membuka atau membuat file SQLite pengguna.
3. Resolver mengambil atau membuat kunci enkripsi pengguna dari database kontrol.
4. Resolver membuat `collectionstore.Store` dengan kunci tersebut.
5. Store dipakai repository untuk koleksi terpilih.

Alur baca/tulis:
1. Repository memanggil operasi Store.
2. Store mengenkripsi payload sebelum tulis.
3. Store mendekripsi payload setelah baca.
4. Pengguna lain tidak memiliki kunci, sehingga tidak dapat membaca file tersebut.

## 5. Requirements

### FR-01 [Must]
`TenantDatabaseResolver` harus dapat menyediakan `collectionstore.Store` yang memakai kunci enkripsi unik pengguna untuk setiap handle database pengguna.

### FR-02 [Must]
Database kontrol harus menyimpan satu kunci enkripsi unik per pengguna untuk koleksi terenkripsi.

### FR-03 [Must]
Kunci per pengguna harus dibuat secara acak dengan panjang 32 byte jika belum ada.

### FR-04 [Must]
Kunci per pengguna yang disimpan di database kontrol harus dienkripsi dengan master key server sebelum disimpan.

### FR-05 [Must]
Master key server harus dimuat dari environment variable `GATRA_USER_DB_MASTER_KEY` dan berupa 32 byte (base64).

### FR-06 [Must]
Jika master key tidak tersedia atau tidak valid, resolver harus menolak membuka database pengguna yang memerlukan enkripsi.

### FR-07 [Must]
Koleksi pada database per user yang berisi payload privat pengguna harus dideklarasikan dengan `Encrypted: true`.

### FR-07A [Must]
Hanya kolom `payload` yang dienkripsi. Semua kolom metadata (`meta_*`) tetap plaintext dan tetap dapat dipakai untuk filter, sort, dan indeks.

### FR-08 [Must]
Store yang dibuat resolver harus meneruskan kunci pengguna ke `collectionstore.New` atau `WithEncryptionKey`.

### FR-09 [Must]
Jika kunci pengguna tidak tersedia saat operasi pada koleksi terenkripsi, Store harus mengembalikan `ErrEncryptionKeyMissing`.

### FR-10 [Must]
Jika payload tidak dapat didekripsi, Store harus mengembalikan `ErrPayloadDecryption`.

### FR-11 [Should]
Harus tersedia utilitas migrasi yang mengenkripsi payload plaintext pada koleksi terpilih untuk satu atau semua database pengguna.

### FR-12 [Could]
Runtime dapat memilih koleksi mana yang terenkripsi melalui konfigurasi atau deklarasi modul.

## 6. Batasan data dan integrasi

- Schema tabel tidak berubah; enkripsi hanya pada kolom `payload`.
- Kunci disimpan di database kontrol, bukan di file database pengguna.
- Satu Store tetap terikat pada satu `*sql.DB`.
- Transaksi tetap berlaku dalam satu file database.
- Metadata tidak dienkripsi; jangan simpan data sensitif di metadata.

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

Keputusan:
- Server tetap dapat membaca payload.
- Kunci per user disimpan di database kontrol dengan envelope encryption master key.
- At-rest encryption, bukan enkripsi ujung-ke-ujung.

Asumsi:
- Master key server dikelola oleh operator melalui environment variable.
- Backup database kontrol dan master key dikelola bersama.
- Koleksi terenkripsi dideklarasikan oleh modul.

Risiko:
- Jika master key bocor, semua kunci pengguna bocor.
- Jika kunci per user hilang, payload pengguna tidak dapat dibaca.
- Metadata tetap plaintext.
- Migrasi data lama memerlukan downtime atau proses batch.

Pertanyaan terbuka:
- Nama koleksi mana yang wajib terenkripsi pada rilis pertama?
- Apakah migrasi dilakukan saat startup atau sebagai perintah terpisah?
- Apakah perlu audit akses kunci per user?

## 8. Acceptance criteria

- AC-01 (covers FR-01, FR-08): Given resolver membuka DB pengguna, When repository membuat Store, Then Store memakai kunci pengguna tersebut.
- AC-02 (covers FR-02, FR-03): Given pengguna baru, When DB pengguna pertama kali dibuka, Then database kontrol berisi kunci acak 32 byte untuk pengguna itu.
- AC-03 (covers FR-04, FR-05): Given kunci per user tersimpan, When dibaca dari database kontrol, Then nilai tersimpan terenkripsi dengan master key dan tidak sama dengan kunci asli.
- AC-04 (covers FR-06): Given master key tidak valid, When resolver diminta membuka DB pengguna terenkripsi, Then resolver mengembalikan error dan tidak membuat Store.
- AC-05 (covers FR-07, FR-09): Given koleksi terenkripsi tanpa kunci, When Insert dipanggil, Then operasi mengembalikan `ErrEncryptionKeyMissing`.
- AC-05A (covers FR-07A): Given koleksi terenkripsi, When Search memakai filter metadata, Then filter bekerja pada nilai plaintext metadata dan payload tetap terenkripsi di disk.
- AC-06 (covers FR-10): Given payload terenkripsi dengan kunci A, When dibaca dengan kunci B, Then operasi mengembalikan `ErrPayloadDecryption`.
- AC-07 (covers FR-01): Given dua pengguna, When payload pengguna A dibaca melalui Store pengguna B, Then pembacaan gagal dengan `ErrPayloadDecryption`.
- AC-08 (covers FR-11): Given koleksi plaintext lama, When migrasi dijalankan, Then semua payload terenkripsi dan dapat dibaca dengan kunci pengguna.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Tambah penyimpanan kunci per user di database kontrol | — | AC-02, AC-03 |
| T2 | Tambah envelope encryption dengan master key | T1 | AC-03, AC-04 |
| T3 | Integrasi resolver dengan collectionstore.Store | T1, T2 | AC-01, AC-05 |
| T4 | Deklarasi koleksi terenkripsi pada modul terpilih | T3 | AC-05 |
| T5 | Utilitas migrasi payload plaintext | T3 | AC-08 |
| T6 | Tes isolasi dua pengguna | T3 | AC-06, AC-07 |
| T7 | Dokumentasi penggunaan dan operasi | T3 | AC-01 |

## 10. Validasi, rollout, dan operasi

- Jalankan `go test ./internal/framework/collectionstore/...`.
- Jalankan tes tenant database dan modul yang memakai koleksi terenkripsi.
- Backup database kontrol dan master key harus diuji pada staging.
- Rollout dapat dimulai dari koleksi baru; migrasi data lama dilakukan per modul.
- Rotasi master key kini didukung melalui spec terpisah: `docs/specs/master-key-rotation/spec.md` dan perintah `cmd/rotate-master-key`.
- Rotasi key per user kini didukung melalui spec terpisah: `docs/specs/user-key-rotation/spec.md` dan perintah `cmd/rotate-user-key`.