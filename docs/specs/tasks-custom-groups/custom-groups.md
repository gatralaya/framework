# Proposal: Grup Tugas Kustom untuk Tasks

**Status:** Proposal — menunggu keputusan implementasi
**Cakupan:** workflow tugas milik pengguna, Board, List, status task, dan API Tasks
**Di luar cakupan MVP:** board bersama, kolaborasi, role, banyak workspace, aturan transisi otomatis, label, WIP limit, dan audit log

## 1. Ringkasan

Pengguna dapat menambah, mengganti nama, mengurutkan, dan menghapus grup status pada halaman Tasks.
Grup bersifat milik satu pengguna; grup milik satu pengguna tidak terlihat atau dapat diubah oleh pengguna lain.

Sebelum fitur ini, tabel dan API Tasks mengunci status pada `todo`, `in_progress`, dan `done`.
Proposal ini mempertahankan ketiga grup tersebut sebagai grup bawaan tetapi memperlakukan status sebagai data yang dapat dikonfigurasi.

## 2. Tujuan

- User dapat membuat grup baru, misalnya `Review`, `Blocked`, atau `Waiting`.
- Group baru tersedia sebagai kolom Board, group List, dan pilihan pemindahan task.
- Urutan grup dan urutan task dapat dipertahankan setelah refresh.
- Grup selesai tetap memiliki perilaku semantik yang diperlukan untuk Arsip.
- Semua perubahan divalidasi oleh backend dan dibatasi pada owner sesi.

## 3. Model data

Tambahkan tabel per pengguna:

| Kolom | Tipe | Fungsi |
|---|---|---|
| `id` | TEXT PRIMARY KEY | ID stabil grup |
| `owner_id` | TEXT NOT NULL | Pemilik grup |
| `name` | TEXT NOT NULL | Nama yang ditampilkan pengguna |
| `position` | INTEGER NOT NULL | Urutan tampil |
| `is_done` | INTEGER NOT NULL DEFAULT 0 | Menandai grup terminal/selesai |
| `is_default` | INTEGER NOT NULL DEFAULT 0 | Melindungi grup bawaan dari penghapusan |
| `created_at` | TEXT NOT NULL | Waktu dibuat |
| `updated_at` | TEXT NOT NULL | Waktu diperbarui |

Tambahkan indeks:

- `(owner_id, position)`
- `(owner_id, id)`

Pada tabel `tasks`, ganti `status TEXT CHECK (...)` menjadi referensi ke ID grup.
Nilai `todo`, `in_progress`, dan `done` tetap dipakai sebagai ID grup bawaan agar API lama dan task lama dapat dipulihkan.
Kolom `status` tetap bernama `status` agar kode dan contract API saat ini tidak perlu berganti nama.

## 4. Grup bawaan

Setiap pengguna mendapatkan tiga grup bawaan saat migrasi atau pertama kali membuka Tasks:

| ID | Nama default | `is_done` | `is_default` |
|---|---|---|---|
| `todo` | Todo | 0 | 1 |
| `in_progress` | In Progress | 0 | 1 |
| `done` | Done | 1 | 1 |

Nama default berasal dari i18n dan dapat dipakai sebagai label bawaan.
Grup bawaan dapat diganti namanya, tetapi tidak dapat dihapus dan tidak dapat mengubah `is_done`.

## 5. Aturan grup

- Nama wajib diisi setelah `strings.TrimSpace`.
- Nama dibatasi maksimum 40 karakter.
- Nama harus unik per pengguna dengan case-insensitive comparison.
- Jumlah grup dibatasi 12 per pengguna untuk MVP.
- `position` dimulai dari 0 dan mengikuti urutan dalam daftar.
- Hanya satu atau lebih grup yang dapat ditandai selesai? Rekomendasi MVP: hanya satu grup dengan `is_done = 1`, yaitu grup `done`.
- Duplikasi nama case-insensitive ditolak.
- Pengguna tidak dapat menghapus grup bawaan.
- Penghapusan grup yang masih memiliki task aktif ditolak.
- Penghapusan grup kosong menggeser `position` grup setelahnya.
- Mengganti urutan dilakukan dalam satu transaksi.

Keputusan terbuka untuk hasil review: apakah `is_done` boleh ditambah/dipindahkan ke grup kustom.
Untuk MVP, satu-satunya grup selesai adalah `done`; grup kustom selalu non-terminal.

## 6. Perilaku UI

### Board

- Kolom Board dibuat dari daftar grup milik pengguna, bukan array status frontend tetap.
- Setiap kolom menampilkan nama, jumlah task, tombol tambah, dan menu aksi grup.
- Sediakan aksi `Tambah grup` sebagai tombol utama dengan dialog singkat berisi nama.
- Task dapat dipindah ke grup mana pun; drop antar-kolom memperbarui status dan posisi.
- Pada viewport sempit, kolom tetap dapat digeser horizontal.
- Lebar kolom desktop mengikuti jumlah grup dan tetap responsif tanpa memaksa kartu menyempit.

### List

- List menampilkan group yang sama dengan Board dengan urutan yang sama.
- Group dapat dilipat dengan state UI lokal.
- Aksi tambah dan pemindahan task tersedia pada semua group.

### Pengelolaan grup

Tambahkan menu konteks pada header group:

- Ubah nama.
- Geser ke kiri.
- Geser ke kanan.
- Hapus, bila grup kosong dan bukan default.

Gunakan modal sederhana untuk tambah/ubah nama.
Gunakan dialog konfirmasi untuk hapus.
Teks semua berbasis i18n; nama custom disimpan apa adanya dan tidak diterjemahkan.

## 7. Kontrak API

Daftar endpoint baru:

| Method | Path | Fungsi |
|---|---|---|
| `GET` | `/api/tasks/groups` | Ambil grup milik sesi |
| `POST` | `/api/tasks/groups` | Tambah grup |
| `PATCH` | `/api/tasks/groups/{id}` | Ubah nama/posisi |
| `DELETE` | `/api/tasks/groups/{id}` | Hapus grup |

Payload create:

```json
{ "name": "Review" }
```

Payload update:

```json
{ "name": "In Review", "position": 2 }
```

Tambahan response list task:

```json
{
  "tasks": [],
  "groups": [
    { "id": "todo", "name": "Todo", "position": 0, "is_done": false, "is_default": true },
    { "id": "in_progress", "name": "In Progress", "position": 1, "is_done": false, "is_default": true },
    { "id": "done", "name": "Done", "position": 2, "is_done": true, "is_default": true }
  ]
}
```

Endpoint `/api/tasks` dapat tetap mengembalikan `groups` agar satu respons pertama menyederhanakan loading Board/List.
Endpoint groups terpisah tetap disediakan untuk operasi CRUD grup.

## 8. Aturan backend

- Semua endpoint API membutuhkan sesi dan memakai `owner_id` dari sesi.
- Owner selalu divalidasi pada setiap query task maupun group.
- `TaskStatus.Valid()` diganti menjadi validasi grup milik owner melalui repository/service.
- Task baru default ke grup `todo` milik owner.
- Task dapat dipindah ke ID group milik owner.
- Position clamped ke rentang valid dalam group tujuan.
- Pemindahan antargrup dan pembaruan position dilakukan dalam satu transaksi.
- Fungsi arsip manual hanya menerima task pada grup `done`.
- Job otomatis mengarsipkan task berdasarkan `is_done`, bukan string literal `done`.
- Restore mengembalikan task ke group `done`.
- Penghapusan permanen task tidak memengaruhi daftar group.

## 9. Migrasi SQLite

Migrasi wajib idempoten dan tidak menghapus task:

1. Buat tabel `task_groups` jika belum ada.
2. Seed `todo`, `in_progress`, dan `done` untuk setiap owner yang memiliki task.
3. Jika tabel baru belum memiliki nama custom, tambahkan `name`, `position`, `is_done`, dan `is_default`.
4. Pastikan seluruh nilai `tasks.status` ada pada `task_groups` milik owner.
5. Hapus constraint lama `CHECK(status IN ('todo', 'in_progress', 'done'))` dengan rebuild tabel hanya bila diperlukan.
6. Rebuild menyalin seluruh task serta timestamp, owner, position, completed_at, dan archived_at.
7. Jalankan migration dalam satu transaksi dan rollback jika ada kegagalan.

Data grup bawaan dapat disimpan dalam nama stabil atau label i18n.
Karena nama dapat diubah oleh pengguna, label yang ditampilkan tidak boleh diturunkan ulang dari i18n saat nilai custom disimpan.

## 10. Frontend dan i18n

- Ganti `TaskStatus = "todo" | "in_progress" | "done"` menjadi tipe string/dynamic group.
- Ganti `TASK_STATUSES` menjadi data `groups` hasil API.
- Ganti mapping warna tetap menjadi accent fallback berbasis urutan atau one palette konsisten.
- Gunakan warna fallback, bukan satu mapping i18n/hardcoded per nama.
- Semua label UI ditambah ke `locales/id.json` dan `locales/en.json`.
- Nama group custom tidak memerlukan key i18n.
- State loading/error/empty dan action busy harus jelas dan accessible.

## 11. Pengujian

### Backend

- Migrasi seed tiga grup untuk user lama dan task lama tetap utuh.
- Create, rename, reorder, dan delete grup milik owner.
- Tolak nama kosong, duplikat, terlalu panjang, dan jumlah >12.
- Tolak penghapusan grup bawaan atau grup yang masih berisi task.
- Tolak akses group milik user lain.
- Task dapat dipindah ke group custom milik owner.
- Position diperbarui secara atomik saat task pindah.
- Arsip manual hanya berlaku pada group `is_done`.
- Job maintenance memakai relasi group, bukan string `done`.

### Frontend

- Board dan List sama-sama mengikuti urutan group API.
- Tambah, rename, reorder, dan hapus group memperbarui UI setelah API sukses.
- Gagal request menampilkan error dan mengembalikan state lama.
- Direct refresh dan back/forward tetap sinkron pada view Board/List/Archive.
- Task dapat dipindah lewat menu status tanpa drag-and-drop.
- Semua kontrol group mendukung keyboard dan label aksesibel.

## 12. Kriteria penerimaan

- Tiga grup bawaan selalu tersedia untuk setiap user.
- User dapat menambah hingga 12 grup unik.
- Grup baru tampil di Board, List, dan menu pemindahan task.
- Urutan grup dan task konsisten setelah refresh.
- Nama custom tidak memakai string hardcoded atau key i18n dinamis.
- Task dapat dibuat, dipindah, dan diurutkan dalam grup custom.
- Group bawaan tidak dapat dihapus.
- Group kosong dapat dihapus; task aktif mencegah penghapusan.
- Penghapusan atau rename tidak mengubah kepemilikan task.
- Arsip dan restore tetap berjalan untuk satu grup selesai.
- Migrasi tidak menghapus task lama dan startup berulang tetap aman.
- `make lint` dan `make test` lulus.

## 13. Keputusan yang perlu dikunci sebelum implementasi

1. Grup terminal selesai terbatas pada `done`, atau grup custom dapat ditandai selesai.
2. Nama maksimal 40 karakter, dan maksimal 12 grup per pengguna.
3. Pengguna dapat menghapus group yang berisi task dengan pemindahan otomatis ke `todo`, atau penghapusan group harus ditolak.
4. Urutan pengelolaan group berada pada menu header Board/List atau pada pengaturan khusus Tasks.
