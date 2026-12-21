# Messages — Architecture and Flow

Dokumen ini merangkum cara kerja modul `messages` (`internal/modules/messages`) berdasarkan implementasi saat ini.

## 1. Komponen

| Lapisan | File | Tanggung jawab |
|---|---|---|
| Model | `model.go` | `MessageSent`, `MessageReceived`, `DeliveryStatus`, request/response |
| Repository | `repository.go` | Akses `collectionstore` per tenant DB, collections `message_sent` dan `message_received`, CRUD, pagination, unread count |
| Service | `service.go` | Logika bisnis: kirim, baca, retry, resolve penerima, enqueue job antar tenant |
| Handler | `handler.go` | HTTP endpoint, resolve user/tenant, JSON |
| Routes | `routes.go` | 8 route: 1 halaman publik + 7 API privat |
| Seed | `seed.go` | Pesan awal demo, idempoten |

## 2. Penyimpanan (multi-tenant)

- Setiap user memiliki DB tenant sendiri.
- Pesan terkirim disimpan di DB pengirim (`message_sent`).
- Pesan diterima disimpan di DB penerima (`message_received`).
- Control DB menyimpan collection `users` (email, `email_norm`) untuk pencarian penerima dan mapping user ID ke email.
- Handler membuka tenant per user melalui `TenantDatabaseResolver` (`serviceForUser`), lalu me-release handle di akhir request.

## 3. Endpoint

- `GET /messages` — halaman (publik, redirect login jika belum auth)
- `GET /api/messages/sent` — daftar terkirim (cursor)
- `GET /api/messages/received` — daftar diterima (cursor)
- `GET /api/messages/users?q=` — cari user penerima (control DB)
- `GET /api/messages/unread-count` — jumlah belum dibaca
- `POST /api/messages` — kirim (`{recipient, body}`)
- `POST /api/messages/{id}/read` — tandai dibaca
- `POST /api/messages/{id}/retry` — ulang pengiriman

## 4. Alur kirim pesan

1. Handler `send` memvalidasi body, lalu memanggil `Service.SendMessage(senderID, recipient, body)`.
2. Service memvalidasi body tidak kosong; resolve penerima lewat control store (by email atau user ID); tolak jika penerima tidak ada atau sama dengan pengirim.
3. Service membuat ULID, lalu `InsertSent` dengan status `pending` di DB pengirim.
4. Service enqueue job `messages.deliver` (payload: message ID, sender, recipient, body, email). Jika queue tidak tersedia, fallback langsung `DeliverMessage`.
5. Job `DeliverMessage`: buka DB penerima → `InsertReceived` (idempoten); buka DB pengirim → `UpdateSentDelivery` menjadi `delivered`. Jika gagal, status menjadi `failed` via retry atau fallback.

## 5. Alur baca (read receipt lintas tenant)

1. Handler `markRead` memanggil `Service.MarkRead(recipientID, messageID)`.
2. Service mengambil received di DB penerima:
   - Jika ada: tandai `read_at` (preserve jika sudah ada), enqueue `messages.read_receipt`.
   - Jika belum diterima: enqueue `messages.apply_read` agar read state diterapkan saat pesan tiba.
3. Job `SendReadReceipt`: buka DB pengirim → `UpdateSentReadAt` pada `message_sent`, sehingga pengirim melihat kapan pesan dibaca.

## 6. Retry pengiriman

`RetrySent`: ambil sent message, enqueue ulang `messages.deliver` (fallback langsung `DeliverMessage`). Tanpa tenant resolver, cukup set status `delivered`.

## 7. Job terdaftar

- `messages.deliver` → `DeliverMessage`
- `messages.apply_read` → `ApplyReceivedRead`
- `messages.read_receipt` → `SendReadReceipt`

## 8. Idempotensi

- `InsertReceived` tidak menimpa record yang sudah ada.
- `MarkReceivedRead` tidak menimpa `read_at` yang sudah terisi.
- Job retry aman karena cek record by message ID sebelum insert.

## 9. Pagination dan unread

- List sent/received memakai cursor offset (`limit + 1` untuk deteksi halaman berikutnya), default 20, maksimum 100, sort descending by waktu.
- Unread count = jumlah received dengan `read_at` kosong.

## 10. Seed

`SeedStarterMessages` membuat 8 pesan terkirim dan 8 pesan diterima (demo) dengan status campuran (sebagian sudah dibaca). Fungsi ini idempoten.

## 11. Catatan desain

- Komunikasi antar tenant DB dilakukan via job async (`jobs.Enqueue`); fallback sinkron bila queue tidak ada.
- Semua handle tenant di-release via `defer service.Release()` / `handle.Release()`.
- Log tidak memuat isi `body` pesan.

## 12. Celah yang layak dicek

1. **Crash antara `InsertSent` dan enqueue `messages.deliver`.** Mitigasi: sweeper periodik `messages.sweep_pending` (setiap 5 menit) mencari pesan `pending` yang usianya lebih dari 1 menit dan mengantre ulang `messages.deliver` dengan dedupe key per message ID. Endpoint retry manual tetap tersedia.
2. **`RetrySent` tanpa tenant resolver.** Diperbaiki: tanpa resolver, `RetrySent` sekarang mengembalikan error "tenant resolver unavailable" alih-alih menandai `delivered` palsu.
3. **Race `messages.apply_read` vs `messages.deliver`.** `ApplyReceivedRead` mengembalikan `ErrRetryLater` bila record received belum ada; queue menunda dengan backoff dan mencoba ulang tanpa menambah attempt. Perilaku ini sudah ada.
4. **Pagination offset.** Masih memakai cursor offset. Untuk volume sangat besar, keyset pagination berbasis ULID direkomendasikan; belum diimplementasikan karena di luar kebutuhan saat ini.