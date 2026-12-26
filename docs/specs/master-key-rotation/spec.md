# Rotasi master key enkripsi payload per user — Specification

**Status:** Approved
**Approved:** 2026-12-26 by pengguna
**Owner/approver:** pengguna
**Updated:** 2026-12-26
**Related:** `docs/specs/per-user-db-payload-encryption/spec.md`, `docs/specs/user-key-rotation/spec.md`, `internal/framework/core/tenant_database.go`, `internal/framework/collectionstore`

## 1. Masalah dan konteks

Master key server (`GATRA_USER_DB_MASTER_KEY`) membuka key per user yang disimpan terbungkus di database kontrol (`user_encryption_keys`). Jika master key bocor, hilang, atau perlu diganti, saat ini tidak ada cara aman untuk menggantinya: mengganti env langsung membuat semua key per user tidak terbuka dan semua data user tidak terbaca. Key per user sendiri (payload) tidak perlu berubah; hanya pembungkusnya (envelope) yang perlu dienkripsi ulang dengan master key baru.

Referensi: envelope encryption dengan key-wrapping, pola umum KMS (AWS KMS, Google Cloud KMS) — data key tetap, key-wrapping key (master) dapat dirotasi dengan re-wrap.

## 2. Tujuan dan ukuran keberhasilan

- Operator dapat mengganti master key tanpa kehilangan akses ke data user.
- Semua record `user_encryption_keys` di-wrap ulang dari master key lama ke master key baru secara atomik.
- Key per user (dan payload user) tidak berubah.
- Proses gagal dengan aman (rollback) jika ada error; tidak ada state parsial.
- Setelah rotasi, server dengan master key baru dapat membuka DB user dan membaca payload.

Ukuran keberhasilan:
- Tes membuktikan semua record ter-wrap ulang dan dapat dibuka dengan master key baru.
- Tes membuktikan record tidak dapat dibuka dengan master key lama setelah rotasi.
- Tes membuktikan kegagalan satu record menyebabkan rollback seluruh rotasi.

## 3. Scope dan non-goal

Scope:
- Rotasi master key melalui perintah operator (CLI).
- Re-wrap semua record `user_encryption_keys` di database kontrol.
- Validasi master key lama dan baru (32 byte, base64).
- Mode dry-run (cek tanpa mengubah).
- Verifikasi pasca-rotasi.
- Dokumentasi operasi.

Non-goal:
- Rotasi key per user (payload key) kini didukung oleh spec terpisah: `docs/specs/user-key-rotation/spec.md` dan perintah `cmd/rotate-user-key`.
- Rotasi online tanpa downtime.
- Rotasi otomatis/terjadwal.
- UI admin untuk rotasi.
- Migrasi data plaintext lama (sudah ditangani spec sebelumnya).

## 4. Aktor dan alur

Aktor:
- Operator (menjalankan perintah di server).
- Perintah rotasi (CLI).
- Database kontrol.

Alur rotasi (offline, maintenance window):
1. Operator menghentikan server (atau memastikan tidak ada request aktif).
2. Operator menjalankan perintah dengan master key lama (dari env saat ini) dan master key baru (argumen atau env baru).
3. Perintah memuat master key lama, memverifikasi dapat membuka semua record.
4. Perintah memvalidasi master key baru (32 byte base64).
5. Perintah membuka transaksi pada database kontrol.
6. Untuk setiap record `user_encryption_keys`: decrypt envelope dengan master key lama → encrypt envelope dengan master key baru → update record.
7. Commit transaksi.
8. Perintah mencetak ringkasan (jumlah key dirotasi) dan instruksi: set `GATRA_USER_DB_MASTER_KEY` ke nilai baru, lalu start server.
9. Operator memperbarui env dan menyalakan server.
10. Server memverifikasi dapat membuka DB user (smoke check).

Alur dry-run:
- Sama langkah 1–4 dan 6, tetapi rollback di akhir; tidak ada perubahan. Cetak jumlah record yang akan dirotasi dan error jika ada.

## 5. Requirements

### FR-01 [Must]
Harus tersedia perintah operator untuk merotasi master key, dengan input master key lama dan master key baru.

### FR-02 [Must]
Master key lama harus dimuat dari env `GATRA_USER_DB_MASTER_KEY` yang aktif saat perintah dijalankan, atau dari argumen eksplisit.

### FR-03 [Must]
Master key baru harus dapat diberikan via argumen/flag atau dihasilkan acak 32 byte oleh perintah; jika dihasilkan, nilai baru dicetak sekali ke stdout.

### FR-04 [Must]
Kedua master key harus divalidasi 32 byte (base64) sebelum proses dimulai; key tidak valid ditolak dengan error jelas.

### FR-05 [Must]
Perintah harus memverifikasi master key lama dapat membuka semua record `user_encryption_keys` sebelum menulis.

### FR-06 [Must]
Re-wrap semua record harus dilakukan dalam satu transaksi database kontrol; jika satu record gagal, seluruh transaksi rollback.

### FR-07 [Must]
Key per user (plaintext) tidak boleh berubah; hanya envelope (ciphertext) yang di-wrap ulang.

### FR-08 [Must]
Setelah commit, perintah harus memverifikasi setiap record dapat dibuka dengan master key baru (read-back check).

### FR-09 [Must]
Perintah harus mendukung `--dry-run` yang menjalankan seluruh validasi dan re-wrap dalam transaksi yang di-rollback, tanpa mengubah data.

### FR-10 [Should]
Perintah harus mencetak ringkasan jumlah record yang dirotasi dan instruksi pasca-rotasi (update env + restart), tanpa mencetak key.

### FR-11 [Should]
Perintah harus mencegah eksekusi bersamaan (misal lock file) agar tidak ada dua rotasi paralel.

### FR-12 [Could]
Perintah dapat menerima path database kontrol via flag atau env `DATABASE_URL`/`GATRA_DATABASE_URL`.

### NFR-01 [Must]
Proses rotasi tidak boleh mencetak master key lama maupun baru ke log, kecuali nilai baru yang dihasilkan (dicetak sekali, jelas ditandai sensitif).

### NFR-02 [Must]
Jika proses gagal setelah sebagian langkah, database kontrol tetap konsisten (rollback transaksi); env belum berubah.

## 6. Batasan data dan integrasi

- Tabel `user_encryption_keys` di database kontrol: kolom `id` (user ID), `payload` (envelope), `meta_user_id`.
- Envelope format: AES-GCM dengan nonce 12 byte, key 32 byte (sama seperti `encryptEnvelope`/`decryptEnvelope`).
- Rotasi tidak menyentuh file DB per user (payload user tetap terenkripsi dengan key per user yang tidak berubah).
- Rotasi hanya mengubah kolom `payload` record `user_encryption_keys`.
- Perintah harus memakai kode yang sama (`encryptEnvelope`/`decryptEnvelope`) agar format konsisten.

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

Keputusan (dari pengguna):
- Scope: rotasi master key saja.
- Trigger: perintah operator/CLI.
- Downtime: boleh (maintenance window).

Asumsi:
- Operator dapat menghentikan server sebelum rotasi.
- Master key lama masih tersedia saat rotasi.
- Semua record `user_encryption_keys` sudah terbungkus dengan master key lama (bukan plaintext).

Risiko:
- Jika operator salah memberi master key lama, proses gagal sebelum menulis (FR-05 melindungi).
- Jika operator memperbarui env sebelum rotasi selesai, server tidak bisa membuka DB; rollback dengan mengembalikan env lama.
- Jika proses crash saat commit, SQLite transaction atomic; cek state dengan dry-run/read-back.
- Metadata tetap plaintext; rotasi tidak mengubahnya.

Keputusan:
- Lokasi perintah: binary terpisah `cmd/rotate-master-key` plus wrapper script `scripts/rotate-master-key.sh`.
- Lock file: ya, digunakan untuk mencegah eksekusi bersamaan.
- Nama flag: `--old-key`, `--new-key`, `--control-db`, `--dry-run`, `--lock-file`.

## 8. Acceptance criteria

- AC-01 (covers FR-01, FR-04): Given operator menjalankan perintah dengan master key lama dan baru yang valid, When proses selesai, Then perintah sukses dan mencetak jumlah record.
- AC-02 (covers FR-05): Given master key lama salah, When perintah dijalankan, Then perintah gagal sebelum menulis data.
- AC-03 (covers FR-06, FR-07): Given N record, When rotasi berhasil, Then setiap record dapat dibuka dengan master key baru dan key per user sama seperti sebelum.
- AC-04 (covers FR-08): Given rotasi berhasil, When read-back check dijalankan, Then semua record lulus; jika ada yang gagal, perintah melaporkan error.
- AC-05 (covers FR-09): Given `--dry-run`, When perintah dijalankan, Then tidak ada record yang berubah dan ringkasan dicetak.
- AC-06 (covers FR-03): Given tidak ada master key baru diberikan, When perintah dijalankan, Then perintah menghasilkan key acak 32 byte dan mencetaknya sekali.
- AC-07 (covers FR-11): Given dua perintah rotasi dijalankan bersamaan, When keduanya berjalan, Then salah satu ditolak oleh lock.
- AC-08 (covers NFR-02): Given kegagalan di tengah proses, When transaksi rollback, Then tidak ada record yang berubah.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Tentukan lokasi perintah dan flag (keputusan pengguna) | — | AC-01 |
| T2 | Implementasi validasi master key (load, decode, 32 byte) | T1 | AC-02, AC-04 |
| T3 | Implementasi baca semua record dan verifikasi dengan master key lama | T2 | AC-02 |
| T4 | Implementasi re-wrap dalam satu transaksi + read-back check | T3 | AC-03, AC-04, AC-08 |
| T5 | Implementasi `--dry-run` | T4 | AC-05 |
| T6 | Implementasi generasi master key baru bila tidak diberikan | T2 | AC-06 |
| T7 | Implementasi lock file (anti-konkuren) | T1 | AC-07 |
| T8 | Tes integrasi rotasi (sukses, gagal, dry-run, rollback) | T4 | AC-01..AC-08 |
| T9 | Dokumentasi operasi rotasi | T4 | AC-01 |

## 10. Validasi, rollout, dan operasi

- Jalankan tes rotasi terhadap database kontrol (copy/staging), jangan production langsung.
- Prosedur operasi: stop server → backup control DB → dry-run → rotasi → verifikasi → update env → start server.
- Backup master key lama dan baru harus disimpan aman (vault/offline) sebelum env diganti.
- Rollback: kembalikan env ke master key lama (record masih ter-wrap lama hanya jika rotasi belum commit; jika sudah commit, rotasi tidak dapat di-rollback kecuali re-rotasi dengan key baru→lama).