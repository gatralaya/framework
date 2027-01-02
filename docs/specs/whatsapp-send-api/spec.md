# WhatsApp Send API — Spesifikasi

**Status:** Draft
**Owner/approver:** TBD
**Updated:** 2027-01-02
**Related:** `docs/specs/whatsapp/spec.md`, `docs/specs/whatsapp-multidevice/spec.md`, `internal/modules/whatsapp`, `internal/modules/auth`

## 1. Masalah dan konteks

Saat ini modul WhatsApp dapat memasangkan perangkat dan mengirim OTP atau balasan bot sederhana. Pengguna tidak dapat mengirim pesan WhatsApp sembarang melalui API. Operator juga tidak memiliki cara yang aman per pengguna untuk membiarkan aplikasi atau otomasi mengirim pesan dalam format yang didukung oleh pustaka WhatsApp yang dipakai.

Fitur yang diminta memungkinkan pengguna yang sudah terdaftar dan sudah menyiapkan JWT key mengirim pesan WhatsApp dalam beberapa format yang didukung melalui API. Untuk bisa mengirim, pengguna harus sudah memasangkan perangkat dengan nomor WhatsApp-nya. Selama JWT masih valid, nomor masih valid, perangkat sudah paired, dan nomor WhatsApp tersebut sudah terkoneksi, pengguna dapat mengirim pesan melalui API WhatsApp.

## 2. Tujuan dan ukuran keberhasilan

- Pengguna yang sudah login dapat mengirim pesan WhatsApp melalui API dengan JWT miliknya.
- API mendukung format pesan yang didukung oleh pustaka WhatsApp yang dipakai, minimal teks terlebih dahulu, lalu media dan format lain.
- Setiap permintaan dibatasi ke pengguna yang terautentikasi dan perangkat WhatsApp miliknya.
- API menolak permintaan tanpa autentikasi, kedaluwarsa, atau lintas pengguna.
- Perilaku OTP, bot, pairing, dan pembatasan laju yang ada tetap tidak berubah kecuali spec ini menyebut lain.

Ukuran keberhasilan: semua kriteria penerimaan di bagian 8 lulus.

## 3. Scope dan non-goals

Dalam scope:

- API HTTP terautentikasi untuk mengirim pesan WhatsApp.
- Otorisasi per pengguna melalui JWT.
- Penggunaan perangkat WhatsApp milik pemanggil.
- Dukungan beberapa format pesan yang disediakan oleh pustaka WhatsApp yang dipakai.
- Validasi input dan respons error yang jelas.
- Pencatatan audit untuk pesan keluar.
- Penggunaan kembali pembatasan keamanan pengiriman yang ada bila memungkinkan.

Di luar scope:

- Mengirim atas nama pengguna lain.
- Broadcast admin ke semua pengguna.
- Pengelolaan grup atau kanal kecuali sudah didukung dan ditambahkan secara eksplisit nanti.
- Mengganti alur pairing UI web yang ada.
- Menjamin pengiriman atau tanda terbaca pada rilis pertama.
- Mendefinisikan pipeline penyimpanan media penuh kecuali diperlukan untuk format yang dipilih.

## 4. Aktor dan alur

Aktor:

- Pengguna: memiliki perangkat WhatsApp yang terpasang dan memanggil API dengan JWT.
- Aplikasi klien: mengirim permintaan HTTP dengan JWT pengguna dan payload pesan.
- Sistem: memvalidasi JWT, menyelesaikan pengguna dan perangkat, memvalidasi payload, mengirim melalui whatsmeow, dan mencatat hasilnya.

Alur:

1. Kirim teks:
   - Klien mengirim permintaan dengan JWT pengguna yang valid dan payload teks.
   - Sistem menyelesaikan perangkat terpasang milik pengguna.
   - Sistem mengirim pesan teks dan mengembalikan respons sukses.
2. Kirim media atau format kaya:
   - Klien mengirim permintaan dengan JWT valid dan payload untuk format yang didukung.
   - Sistem memvalidasi field wajib untuk format tersebut.
   - Sistem mengunggah atau mereferensikan media bila perlu, lalu mengirim pesan.
3. Kegagalan:
   - JWT tidak ada, invalid, atau kedaluwarsa mengembalikan error autentikasi.
   - Tidak ada perangkat terpasang mengembalikan error not-ready yang jelas.
   - Payload tidak didukung atau invalid mengembalikan error validasi.
   - Kegagalan kirim mengembalikan error tanpa mengaku sukses.

## 5. Kebutuhan

### FR-01 [Must] Endpoint kirim terautentikasi
Sistem harus menyediakan endpoint HTTP yang menerima permintaan kirim WhatsApp hanya jika JWT pengguna yang valid ada.

### FR-02 [Must] JWT per pengguna
Sistem harus mengidentifikasi pengguna dari JWT dan tidak boleh membiarkan token satu pengguna mengirim sebagai pengguna lain.

### FR-03 [Must] Scoping perangkat pengguna
Sistem harus mengirim melalui perangkat WhatsApp milik pengguna yang terautentikasi dan sudah paired. Jika pengguna tidak memiliki perangkat terpasang atau perangkat belum paired/terkoneksi, permintaan harus gagal.

### FR-04 [Must] Format teks
Sistem harus mendukung pengiriman pesan teks biasa.

### FR-05 [Must] Validasi
Sistem harus memvalidasi penerima dan payload pesan sebelum mengirim. Penerima boleh berupa nomor WhatsApp milik siapapun, selama nomor valid. Sistem harus mengembalikan error validasi yang jelas untuk input invalid.

### FR-06 [Should] Format tambahan yang didukung Tulir
Sistem sebaiknya mendukung format pesan tambahan yang didukung oleh pustaka WhatsApp yang dipakai, seperti gambar, video, audio, dokumen, stiker, lokasi, kartu kontak, reaksi, dan polling, bila versi pustaka yang dipilih mendukungnya.

### FR-07 [Must] Audit log
Sistem harus mencatat pengiriman API keluar dengan pengguna, perangkat, penerima, format, dan hasilnya.

### FR-08 [Should] Pembatasan laju
Sistem sebaiknya menerapkan batas dan jeda pengiriman per pengguna dan per perangkat yang konsisten dengan kontrol keamanan WhatsApp yang ada.

### FR-09 [Must] Penanganan error
Sistem harus mengembalikan kode status HTTP yang sesuai untuk kegagalan autentikasi, validasi, perangkat, pembatasan laju, dan pengiriman.

### FR-10 [Must] Broadcast serial dan antrean
Untuk kasus broadcast, pengiriman tidak boleh dilakukan serentak. Pesan harus diproses secara serial dan melalui antrean, serta mengikuti batas dan jeda pengiriman yang berlaku.

## 6. Data, antarmuka, dan batasan

Bentuk API yang mungkin, masih menunggu approval:

- `POST /api/whatsapp/send`
- Header: `Authorization: Bearer <JWT pengguna>`
- Body:
  - `to` (string, wajib): nomor telepon penerima.
  - `type` (string, wajib): format pesan.
  - `text` (string, opsional): isi teks atau caption.
  - `media_url` atau referensi media yang diunggah (opsional): sumber untuk format media.
  - `file_name`, `mime_type` (opsional): metadata media.
  - `location` (opsional): latitude dan longitude.
  - `contact` (opsional): data kartu kontak.
  - `reply_to` (opsional): ID pesan yang dikutip.

Batasan:

- Penanganan penerima dan teks harus menggunakan normalisasi nomor telepon yang ada.
- Penanganan media tidak boleh menyimpan payload tanpa batas.
- API tidak boleh melewati aturan kepemilikan perangkat dan satu perangkat per pengguna yang ada.
- Mekanisme JWT dapat menggunakan JWT sesi yang ada atau token API khusus per pengguna; ini memerlukan approval.

## 7. Keputusan, asumsi, risiko, dan pertanyaan terbuka

Keputusan:

- API menggunakan JWT key per pengguna sebagai keamanan. Selama JWT valid, nomor valid, dan nomor WhatsApp terkoneksi, pengguna dapat mengirim pesan.

Asumsi:

- Pustaka WhatsApp yang dipakai mendukung format pesan yang disebut pada versi yang terpasang.
- Seorang pengguna dapat memiliki paling banyak satu perangkat terpasang, sesuai pekerjaan multi-perangkat.
- JWT sesi yang ada memuat identitas pengguna yang cukup untuk otorisasi API.

Pertanyaan terbuka:

1. (Terjawab) API memakai JWT key per pengguna. Mekanisme penerbitan token yang dipakai mengikuti keputusan ini.
2. Format pesan apa yang harus masuk rilis pertama?
3. Bagaimana media disediakan: server mengambil dari URL, unggah multipart, atau referensi objek yang sudah diunggah?
4. Apakah pengiriman sinkron atau antrean dengan endpoint status?
5. Batas apa yang berlaku per pengguna dan per penerima?
6. (Terjawab) API boleh mengirim ke nomor WhatsApp milik siapapun, selama nomor valid.
7. Apakah status pengiriman dan ID pesan dikembalikan ke pemanggil?

Risiko:

- Pengiriman otomatis dapat memicu ban akun WhatsApp.
- Penanganan media dapat meningkatkan penggunaan memori dan disk.
- Penyalahgunaan token lintas pengguna jika scoping JWT tidak ditegakkan.
- Perubahan API pustaka dapat memengaruhi format yang didukung.

## 8. Kriteria penerimaan

- AC-01 (mencakup FR-01, FR-02): Diberikan JWT pengguna yang valid, ketika klien memanggil endpoint kirim dengan teks valid, maka sistem mengirim pesan dan mengembalikan sukses.
- AC-02 (mencakup FR-02): Diberikan JWT untuk pengguna A, ketika permintaan mencoba mengirim sebagai pengguna B atau memakai perangkat pengguna B, maka sistem menolaknya.
- AC-03 (mencakup FR-01): Diberikan tidak ada JWT atau JWT invalid, ketika klien memanggil endpoint, maka sistem mengembalikan error autentikasi.
- AC-04 (mencakup FR-03): Diberikan pengguna tanpa perangkat terpasang atau perangkat belum paired/terkoneksi, ketika klien memanggil endpoint, maka sistem mengembalikan error not-ready.
- AC-05 (mencakup FR-04, FR-05): Diberikan penerima invalid atau teks kosong, ketika klien memanggil endpoint, maka sistem mengembalikan error validasi dan tidak mengirim.
- AC-06 (mencakup FR-06): Diberikan format non-teks yang didukung dan payload valid, ketika klien memanggil endpoint, maka sistem berhasil mengirim format tersebut.
- AC-07 (mencakup FR-07): Diberikan pengiriman sukses atau gagal, maka ada entri audit log dengan pengguna, perangkat, penerima, format, dan hasil.
- AC-08 (mencakup FR-08, FR-09): Diberikan pembatasan laju atau kegagalan kirim, maka sistem mengembalikan status error yang sesuai dan tidak mengaku sukses.
- AC-09 (mencakup FR-10): Diberikan permintaan broadcast, maka sistem memproses penerima secara serial melalui antrean dan tidak mengirim serentak.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Konfirmasi format yang didukung dan pendekatan JWT | — | AC-01, AC-06 |
| T2 | Tambah route dan handler kirim terautentikasi | T1 | AC-01, AC-03 |
| T3 | Selesaikan perangkat pengguna dan tegakkan kepemilikan | T1 | AC-02, AC-04 |
| T4 | Implementasi kirim teks | T2, T3 | AC-01, AC-05 |
| T5 | Implementasi format tambahan yang didukung | T4 | AC-06 |
| T6 | Tambah validasi, audit log, dan pembatasan laju | T4 | AC-05, AC-07, AC-08 |
| T7 | Tambah tes dan perbarui docs | T4, T5, T6 | AC-01 sampai AC-08 |

## 10. Validasi, rollout, dan operasi

- Validasi dengan tes Go untuk modul WhatsApp dan auth.
- Validasi penanganan JWT dan penolakan lintas pengguna.
- Uji minimal kirim teks dan satu format non-teks di lingkungan integrasi.
- Pantau kegagalan kirim, hit pembatasan laju, dan indikator risiko ban setelah rollout.
- Jaga fitur tetap dinonaktifkan atau dibatasi sampai pertanyaan terbuka terselesaikan.