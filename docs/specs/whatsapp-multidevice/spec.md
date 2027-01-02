# WhatsApp Multi-Device — Spesifikasi

**Status:** Draft
**Owner/approver:** TBD
**Diperbarui:** 2027-01-02
**Terkait:** `docs/specs/whatsapp/spec.md` (POC single-device, disetujui 2026-12-21), `internal/modules/whatsapp`, `internal/private/admin`
**Penempatan modul:** `internal/modules/whatsapp` (modul publik). `internal/private/admin` di luar scope dan tidak boleh diubah.

## 1. Masalah dan konteks

### Kondisi eksisting (terverifikasi di repo)

- Modul publik `internal/modules/whatsapp` adalah POC single-device. `Service` menyimpan satu `*whatsmeow.Client`, satu set field QR/state, dan memakai `container.GetFirstDevice()` saat startup (`service.go`).
- Endpoint pairing `GET /api/whatsapp/qr` dan `POST /api/whatsapp/logout` dibatasi `isRoot` (allowlist admin platform) di `handler.go`.
- Tidak ada halaman UI modul untuk pairing; UI pairing ada di `internal/private/admin/view/App.tsx` (setup cloud platform).
- Store adalah satu file SQLite (`whatsapp.db`) yang dipakai bersama oleh tabel session whatsmeow dan tabel app (`otp_requests`, `message_log`, `phone_users`).
- Spec `docs/specs/whatsapp/spec.md` mencantumkan "Multiple WhatsApp numbers" dan "One client only" sebagai non-goal.

### Mengapa berubah

Produk dijual sebagai software self-hosted dan cloud murah. Pelanggan perlu mem-pair nomor WhatsApp mereka sendiri. Saat ini hanya admin platform (root) yang bisa pair, jadi pelanggan tidak bisa memakai modul. Multi-device juga dibutuhkan untuk UMKM dengan lebih dari satu nomor.

### Keputusan scope yang disepakati pengguna

- Koneksi WhatsApp di `internal/private/admin` tetap tidak diubah (setup cloud platform, khusus root).
- Pekerjaan hanya pada modul publik `internal/modules/whatsapp`.

## 2. Tujuan dan ukuran keberhasilan

- Mendukung N perangkat WhatsApp yang dipairing per instalasi (N kecil; skala UMKM).
- Pengguna yang sudah login (bukan hanya root platform) dapat mem-pair, melihat daftar, dan menghapus perangkat melalui modul publik.
- Pengiriman OTP dan balasan bot dapat memakai perangkat yang dipilih (atau perangkat terhubung default).
- Tetap memakai penyimpanan SQLite dan build pure-Go.
- Tetap hemat memori dan disk pada 2 vCPU / 1 GB RAM.

Ukuran keberhasilan: semua kriteria penerimaan di bagian 8 lolos dengan minimal dua perangkat yang dipairing dan dipakai.

## 3. Scope dan non-goal

Dalam scope:

- Siklus hidup multi-device di modul publik (tambah, daftar, status, hapus).
- Instance `whatsmeow.Client` per perangkat.
- Tabel metadata perangkat di file SQLite yang sama.
- Halaman UI pairing sebagai halaman modul di `internal/modules/whatsapp/view`.
- Hapus gate `isRoot` pada endpoint pairing di modul publik; tetap `AccessPrivate`.
- Mode WAL dan busy timeout untuk store SQLite.
- Pemilihan perangkat untuk `SendOTP` dan balasan bot.

Di luar scope:

- Perubahan pada `internal/private/admin`.
- Multi-tenant routing di luar satu instalasi (setiap VM/tenant sudah punya DB sendiri).
- Grup, broadcast, media.
- Skala horizontal atau SLA produksi.
- Penyelesaian lisensi komersial untuk dependensi GPL.

## 4. Aktor dan alur kerja

Aktor:

- Pengguna (sudah login): mem-pair, melihat daftar, dan menghapus perangkat sendiri; menerima OTP/balasan bot.
- Operator: sama dengan pengguna untuk self-hosted; admin platform tetap untuk setup cloud lewat private/admin (tidak berubah).
- Sistem: mengelola client, mengirim OTP, menjalankan bot, membersihkan data.

Alur kerja:

1. Pair perangkat:
   - Pengguna membuka halaman modul dan memulai pairing.
   - Sistem membuat device whatsmeow baru, memulai loop QR, mengembalikan kode QR.
   - Pengguna memindai kode QR dengan ponsel.
   - Saat berhasil, perangkat disimpan beserta JID dan metadata-nya.
2. Daftar perangkat:
   - Pengguna melihat semua perangkat dengan status (paired/connected/last seen).
3. Hapus perangkat:
   - Pengguna menghapus perangkat; sistem logout dan menghapus store perangkat.
4. OTP:
   - Pemanggil mengirim OTP memakai perangkat (default jika tidak disebutkan).
   - Jika tidak ada perangkat terhubung, kembalikan error.
5. Bot:
   - Pesan masuk ditangani oleh client yang menerimanya; balasan memakai client yang sama.

## 5. Kebutuhan

### FR-01 [Must] Bentuk registrasi modul tidak berubah
Modul tetap terdaftar sebagai modul publik melalui `init()` dan `framework.RegisterModule`. Tidak ada perubahan kontrak registrasi.

### FR-02 [Must] Siklus hidup multi-client
Modul harus mendukung banyak client WhatsApp. Saat startup harus memulai client untuk semua perangkat yang tersimpan, melakukan reconnect dengan backoff, mengekspos health per perangkat, dan berhenti dengan rapi saat shutdown.

### FR-03 [Must] Pengelolaan perangkat
Modul harus mendukung: membuat perangkat baru (mulai pairing), mendaftar perangkat, mendapatkan status perangkat, dan menghapus perangkat (logout + hapus store).

### FR-04 [Must] Pengiriman OTP dengan pemilihan perangkat
`SendOTP(ctx, phone, code)` harus menerima device ID opsional. Jika kosong, pakai perangkat terhubung pertama. Kembalikan error jika tidak ada perangkat terhubung.

### FR-05 [Must] Penyimpanan OTP yang aman
Tidak berubah dari POC: kode di-hash, kedaluwarsa 5 menit, sekali pakai, maksimal 5 percobaan.

### FR-06 [Must] Pembatasan laju
Tidak berubah dari POC.

### FR-07 [Must] Router perintah bot per perangkat
Pesan masuk harus dirutekan ke handler memakai client yang menerima. Balasan harus memakai client yang sama.

### FR-08 [Must] Log pesan
Tidak berubah; tambahkan kolom device ID pada record baru.

### FR-09 [Must] Pembersihan
Tidak berubah; juga hapus record perangkat yang basi.

### FR-10 [Must] Endpoint status
`GET /api/whatsapp/status` harus mengembalikan status keseluruhan plus daftar perangkat dengan status per perangkat.

### FR-11 [Must] Akses pairing
Endpoint pairing pada modul publik harus tersedia untuk pengguna yang sudah login (`AccessPrivate`), bukan hanya root platform. Gate `isRoot` harus dihapus dari `qr` dan `logout` pada modul ini.

### FR-12 [Should] Label perangkat
Perangkat boleh memiliki label yang dapat dibaca manusia, diatur oleh pengguna.

### FR-13 [Could] Perangkat default
Sistem boleh menandai satu perangkat sebagai default untuk pengiriman OTP.

### NFR-01 [Must] Build pure Go
Tidak berubah: `CGO_ENABLED=0`, `modernc.org/sqlite`.

### NFR-02 [Must] Penggunaan sumber daya
Harus berjalan pada 2 vCPU / 1 GB RAM dengan jumlah perangkat kecil (target hingga 10) dan trafik teks saja.

### NFR-03 [Must] Konkurensi
Akses map client harus aman untuk permintaan bersamaan. Pengiriman harus diserialisasi per perangkat.

### NFR-04 [Must] SQLite WAL
Store harus memakai mode WAL dan busy timeout untuk mengurangi error lock dengan banyak client.

### NFR-05 [Must] Penanganan rahasia
Tidak berubah dari POC (NFR-04 POC).

### NFR-06 [Should] Kompatibilitas mundur
Instalasi single-device yang ada harus bermigrasi: perangkat yang ada (jika ada) menjadi perangkat pertama di tabel baru. Endpoint lama harus tetap bekerja bila memungkinkan.

## 6. Data, antarmuka, dan batasan

Penyimpanan (file yang sama `whatsapp.db`):

- whatsmeow tetap menyimpan tabel session-nya sendiri (kini banyak baris di `whatsmeow_device`).
- Tabel baru `whatsapp_devices`:
  - `id TEXT PRIMARY KEY`
  - `device_jid TEXT NOT NULL UNIQUE`
  - `label TEXT`
  - `is_default INTEGER NOT NULL DEFAULT 0`
  - `paired_at TEXT NOT NULL`
  - `last_seen TEXT`
  - `user_id TEXT`
- `message_log` mendapat kolom `device_id TEXT` (boleh null untuk baris lama).
- DSN menambahkan `_pragma=journal_mode(WAL)`.

Antarmuka (baru/berubah):

- `GET /api/whatsapp/devices` mengembalikan daftar perangkat.
- `POST /api/whatsapp/devices` membuat perangkat dan memulai pairing; mengembalikan ID perangkat + ketersediaan QR.
- `GET /api/whatsapp/devices/{id}/status` mengembalikan status perangkat.
- `GET /api/whatsapp/devices/{id}/qr` mengembalikan gambar QR (jika sedang pairing).
- `DELETE /api/whatsapp/devices/{id}` melakukan logout dan menghapus perangkat.
- `POST /api/whatsapp/otp/send` menerima `device_id` opsional.
- `GET /api/whatsapp/status` mengembalikan status keseluruhan + daftar perangkat.
- Internal: `SendOTP(ctx, phone, code, deviceID string) error`.

Batasan:

- Normalisasi nomor telepon tidak berubah.
- OTP TTL 5 menit, 6 digit.
- Retensi 24 jam.
- Tidak ada media.
- Target jumlah perangkat hingga 10 (batas lunak; dapat dikonfigurasi).

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

Keputusan yang disepakati pengguna:

- `internal/private/admin` tidak diubah.
- Pairing pada modul publik terbuka untuk pengguna yang sudah login.
- Tetap memakai whatsmeow + SQLite.

Pertanyaan terbuka (perlu keputusan sebelum implementasi):

- OQ-1: Siapa yang boleh menghapus perangkat yang dibuat pengguna lain? Usulan: pengguna mana pun yang sudah login untuk self-hosted; untuk cloud, hanya pembuat atau admin platform. Perlu keputusan.
- OQ-2: Pemilihan perangkat default saat beberapa terhubung: yang pertama terhubung atau yang ditandai default? Usulan: yang ditandai default, fallback ke yang pertama terhubung.
- OQ-3: Batas lunak jumlah perangkat. Usulan: 10, dapat dikonfigurasi lewat env `WHATSAPP_MAX_DEVICES`.
- OQ-4: Apakah label perangkat wajib? Usulan: opsional, default "Device N".
- OQ-5: Migrasi perangkat tunggal yang ada: impor otomatis saat run pertama? Usulan: ya.

Asumsi:

- Satu instalasi melayani satu tenant (self-hosted atau satu tenant cloud).
- Anggaran memori cukup untuk ~10 client.

Risiko:

- Memori bertambah dengan jumlah perangkat (setiap client menyimpan session di memori).
- Perubahan protokol whatsmeow.
- Dependensi GPL-3.0 tetap ada.
- Loop reconnect pada jaringan buruk.

## 8. Kriteria penerimaan

- AC-01 (FR-02, FR-03): Dua perangkat dapat dipairing dan keduanya melapor terhubung.
- AC-02 (FR-02): Setelah restart, kedua perangkat terhubung kembali tanpa kode QR baru.
- AC-03 (FR-03): Perangkat dapat dihapus; session-nya dihapus dan tidak muncul lagi.
- AC-04 (FR-04): Pengiriman OTP dengan device ID eksplisit memakai perangkat itu; dengan ID kosong memakai perangkat terhubung; tanpa perangkat terhubung mengembalikan error.
- AC-05 (FR-11): Pengguna non-root yang sudah login dapat mengakses endpoint pairing pada modul publik.
- AC-06 (FR-07): Pesan masuk pada salah satu perangkat menghasilkan balasan dari perangkat itu.
- AC-07 (FR-08): Record log pesan baru menyertakan device ID.
- AC-08 (FR-10): Endpoint status mendaftar perangkat dengan status per perangkat.
- AC-09 (NFR-01, NFR-04): Build dengan `CGO_ENABLED=0`; SQLite memakai WAL.
- AC-10 (NFR-02): Berjalan pada 2 vCPU / 1 GB RAM dengan hingga 10 perangkat (teks saja).

## 9. Backlog tugas

| ID | Hasil | Bergantung pada | Validasi |
|---|---|---|---|
| T1 | Refactor Service: map client per perangkat, GetAllDevices/NewDevice/NewClient | — | AC-01, AC-02 |
| T2 | Tambah tabel whatsapp_devices + migrasi + DSN WAL | T1 | AC-09 |
| T3 | Endpoint pengelolaan perangkat (buat/daftar/status/qr/hapus) | T1, T2 | AC-01, AC-03, AC-08 |
| T4 | Hapus gate isRoot pada qr/logout; AccessPrivate | T3 | AC-05 |
| T5 | Loop QR per perangkat dan penanganan event | T1 | AC-01, AC-06 |
| T6 | Pemilihan perangkat pada SendOTP + default | T1 | AC-04 |
| T7 | Balasan bot per client penerima | T5 | AC-06 |
| T8 | Kolom device_id pada message_log | T2 | AC-07 |
| T9 | Halaman UI modul untuk pairing/daftar perangkat | T3 | AC-01, AC-03 |
| T10 | Migrasi perangkat tunggal yang ada | T2 | AC-02 |
| T11 | Tes, typecheck, build | T1-T10 | AC-01-AC-10 |

## 10. Validasi, rollout, dan operasi

- Tes backend: `go test ./internal/modules/whatsapp/... -count=1`.
- Typecheck: `bun run tsc`.
- Build: `CGO_ENABLED=0 go build ./...`.
- Biarkan private/admin tidak berubah; verifikasi tes/build-nya tetap lolos.
- Pantau memori dan jumlah reconnect per perangkat.