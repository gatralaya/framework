# Refaktor Workflow dan Tampilan Tasks

**Status:** Implementasi selesai; browser E2E smoke belum dijalankan karena
script mengharuskan `node_modules/playwright` di root proyek dan route Tasks
membutuhkan sesi autentikasi.
**Cakupan:** model task, API, UI/UX, dan submenu navigasi modul `tasks`
**Di luar cakupan MVP:** workflow kustom, banyak board, kolaborasi, dan fitur
lanjutan pada bagian 7.

**Asumsi semua environment:** data task lama boleh dihapus satu kali saat
skema baru diterapkan. Development dan production mengikuti perilaku yang sama.

## 1. Latar belakang

Model `tasks` saat ini memakai `Done bool` (`done` di JSON dan kolom
`INTEGER` di SQLite). UI hanya dapat men-toggle selesai/belum selesai dan
menampilkan task sebagai satu daftar. Model ini tidak cukup untuk workflow
multi-status, Kanban, atau pengurutan manual. Job maintenance juga menghapus
task lama berdasarkan kolom `done`, sehingga perlu diselaraskan saat migrasi.

## 2. Tujuan

- Mendukung workflow task dengan status lebih dari selesai/belum selesai.
- Menyediakan dua representasi atas data yang sama: Kanban dan List
  berkelompok berdasarkan status.
- Menempatkan seluruh pengelolaan task dalam satu halaman SPA dengan tab
  Board/List/Archive; CRUD tidak berpindah ke halaman dokumen terpisah.
- Memungkinkan perubahan status dan pengurutan task secara konsisten.
- Mengarsipkan task Done secara otomatis setelah masa retensi per pengguna,
  dengan opsi arsip manual dan pemulihan.
- Memulai dengan skema workflow baru; data task lama tidak wajib dipertahankan.
- Menjaga akses dan validasi di server; UI tidak menjadi batas keamanan.

## 3. Rekomendasi model

Ganti boolean `done` dengan satu sumber status:

| Field | Tipe usulan | Fungsi |
|---|---|---|
| `status` | string | Status workflow task |
| `position` | integer | Urutan task di dalam status |

Status awal yang disarankan:

1. `todo` — belum dikerjakan.
2. `in_progress` — sedang dikerjakan.
3. `done` — selesai.

Status disimpan sebagai nilai stabil (`snake_case`), bukan label terjemahan.
Label dan warna status berasal dari konfigurasi UI/i18n. MVP memakai workflow
tetap; `blocked`, `cancelled`, atau status kustom dipertimbangkan kemudian,
berdasarkan kebutuhan nyata. Hindari menyimpan `done` dan `status` bersamaan.

Task tetap memiliki `owner_id`, judul, detail, dan timestamp yang ada.
`board_id`, assignee, label, due date, komentar, dan aktivitas bukan prasyarat
untuk Kanban satu pengguna dan ditunda dari MVP.

## 4. Perilaku UI/UX

### Navigasi menu

- Item menu **Tasks** menjadi parent yang dapat dibuka/tutup, dengan submenu
  **Board**, **List**, dan **Archive** sebagai pintasan ke view yang sesuai pada
  halaman manage SPA (`/tasks?view=board`, `/tasks?view=list`, dan
  `/tasks?view=archive`).
- `/tasks` adalah satu entry point SPA; server hanya menyajikan shell dokumen,
  sedangkan data task diambil melalui API setelah sesi diverifikasi.
- Parent **Tasks** berfungsi sebagai disclosure control. Parent ditandai aktif
  saat route task dibuka; submenu yang aktif mengikuti tab Board/List/Archive.
- Tambahkan dukungan submenu pada kontrak menu framework dan `SiteNav`; menu
  tetap dikirim dari registry server, bukan di-hardcode terpisah di frontend.
- Submenu harus dapat dioperasikan dengan keyboard, mengumumkan state
  expanded/collapsed ke teknologi bantu, dan berperilaku konsisten di desktop
  maupun navigasi mobile.
- Label parent dan submenu menggunakan key i18n. Board/List/Archive menjadi tab
  di halaman SPA; submenu hanya pintasan untuk memilih tab yang sama.

### Board / Kanban

- Kolom mengikuti urutan status workflow.
- Pada viewport lebar, tampilkan ketiga kolom sekaligus. Pada layar sempit,
  pertahankan bentuk Kanban dengan kolom yang dapat digeser horizontal; jangan
  memaksa kartu menjadi terlalu sempit.
- Kartu dapat dipindah antarstatus dan diurutkan ulang di kolom.
- Pemindahan dapat memakai drag-and-drop, dengan kontrol keyboard/aksesibel
  sebagai alternatif; drag-and-drop bukan satu-satunya cara mengubah status.
- Setiap kolom menampilkan judul, jumlah task, daftar kartu, dan aksi tambah.
- Kartu menampilkan informasi ringkas; detail task tetap dibuka melalui UI
  detail yang sudah ada.

### List

- Task dikelompokkan per status sesuai urutan workflow.
- Kelompok menampilkan jumlah task dan dapat dilipat.
- Gunakan baris yang lebih ringkas daripada kartu Board; kontrol tetap mudah
  dijangkau dan berpindah ke susunan bertumpuk pada viewport sempit.
- Urutan task mengikuti `position`, bukan `updated_at`, agar task tidak
  berpindah sendiri setelah diedit.
- Pencarian/filter yang ditambahkan kemudian berlaku konsisten di kedua view.

### Perpindahan view

- Sediakan tab **Board / List / Archive** dalam satu halaman Management. Board
  dan List membaca serta mengubah dataset aktif yang sama; Archive menampilkan
  task terarsip. Perpindahan tab tidak memuat ulang dokumen.
- Implementasikan pola tab yang aksesibel (label, state terpilih, dan navigasi
  keyboard). Tab mengubah view, bukan membuat route dokumen baru.
- Klik submenu Board atau List memilih tab yang sesuai tanpa full-page reload.
  Sebaliknya, memilih tab di halaman juga memperbarui submenu aktif.
- Sinkronkan tab dan submenu aktif dengan URL (`/tasks?view=board` atau
  `/tasks?view=list` atau `/tasks?view=archive`) agar refresh, back/forward,
  dan tautan langsung konsisten.
- Create, edit, pindah status, dan delete task dapat dilakukan dari halaman
  Management; form/modal/in-place editor tidak menavigasi ke halaman dokumen
  lain. Kedua tab menyediakan aksi yang relevan untuk task.
- Tombol tambah di Board dan List membuka modal composer Markdown dengan field
  judul dan detail; task dibuat langsung pada status yang dipilih, tanpa form
  inline.
- Tampilkan state loading, error, empty, dan hasil filter secara jelas.
  Update optimistik boleh dipakai untuk pemindahan kartu, tetapi harus
  mengembalikan state lama dan menampilkan error bila API gagal.

### Archive

- Sediakan tab **Archive** pada halaman SPA yang menampilkan task terarsip
  dengan yang terbaru lebih dahulu (`archived_at DESC`).
- Task Done dapat diarsipkan manual dari Board maupun List. Task dengan status
  lain tidak dapat diarsipkan manual.
- Otomatisasi arsip aktif secara default dan mengarsipkan task setelah berstatus
  Done selama masa retensi. Retensi default **7 hari**, dapat dikustomisasi
  terpisah oleh setiap pengguna melalui pilihan **7, 14, atau 28 hari** dan
  input kustom di tab Archive.
- Task yang dipulihkan kembali ke kelompok Done dan mendapat masa retensi baru
  sejak waktu pemulihan, agar tidak langsung terarsip lagi.
- Task di Archive tetap tersimpan dan dapat dihapus permanen oleh pengguna;
  job retensi tidak menghapus task.

## 5. API dan aturan bisnis

- Pertahankan endpoint list/create/update/delete yang ada.
- `PATCH /api/tasks/{id}` menerima `status` dan, bila task dipindah atau
  diurutkan, `position`.
- Validasi status yang diizinkan, kepemilikan task, dan perpindahan posisi
  dilakukan server-side.
- Pemindahan status dan posisi disimpan secara konsisten; jika perlu
  memperbarui posisi task lain, lakukan dalam satu transaksi.
- Task baru tanpa status eksplisit masuk ke `todo`; aksi tambah dari kolom
  Board/List membuat task langsung pada status kolom tersebut dan menyimpan
  judul serta detail Markdown. Semua task baru mendapat posisi deterministik di
  akhir kelompok statusnya.
- Semua operasi tetap dibatasi pada `owner_id` dari sesi terautentikasi.
- List aktif tidak mengembalikan task terarsip. Endpoint Archive mengurutkan
  berdasarkan waktu arsip terbaru.
- Simpan `completed_at` saat task pertama kali masuk status Done, dan reset
  ketika task keluar dari Done. Task Done yang sudah ada saat migrasi memakai
  `updated_at` sebagai waktu selesai awal.
- Simpan `archived_at` untuk menandai task terarsip. Arsip manual hanya menerima
  task Done; restore mengosongkan `archived_at` dan memperbarui `completed_at`.
- Pengaturan retensi disimpan per pengguna; nilai harus bilangan hari positif,
  dengan default 7 hari jika pengguna belum mengubahnya.

## 6. Reset skema

- Saat mendeteksi skema lama (`done` ada, `status` belum ada), hapus dan buat
  ulang **hanya tabel `tasks`** dengan kolom baru. Semua task lama boleh hilang;
  backfill `done` menjadi status tidak diperlukan.
- Jalankan reset yang sama di development dan production; jangan membedakan
  perilaku berdasarkan environment.
- Deteksi skema lama harus membuat reset bersifat satu kali. Pada startup
  berikutnya, task yang dibuat dengan skema baru harus tetap tersimpan.
- Jangan menghapus file database atau tabel milik modul lain, termasuk data
  pengguna/config yang tidak terkait `tasks`.
- Job maintenance harian mengarsipkan task Done yang melewati retensi
  penggunanya; jangan menghapus task tersebut. Pembersihan job terminal tetap
  mengikuti retensi yang ada.

## 7. Di luar MVP

- Workflow atau status yang dapat dikonfigurasi pengguna.
- Banyak board/proyek, kolaborator, assignee, label, prioritas, due date,
  komentar, notifikasi, dan audit/activity log.
- WIP limits, automasi, swimlanes, dan analitik.

Jika workflow kustom atau banyak board dibutuhkan, evaluasi entitas `boards`
dan `statuses` tersendiri, termasuk urutan status dan aturan transisinya.
Jangan menambahkan abstraksi tersebut sebelum ada kebutuhan produk.

## 8. Kriteria penerimaan

- Pada database berskema lama di environment mana pun, reset hanya menghapus
  tabel `tasks`; schema baru berhasil dibuat.
- Startup berulang tidak menghapus task baru, dan data tabel/modul lain tetap
  utuh.
- Item **Tasks** membuka submenu **Board**, **List**, dan **Archive**; masing-masing
  memilih tab yang sama pada halaman SPA tanpa full-page reload.
- Tab aktif, query URL, dan submenu aktif selalu sinkron, termasuk setelah
  refresh serta navigasi back/forward.
- Tab Archive menampilkan arsip terbaru di urutan paling atas, menyediakan
  pengaturan retensi otomatis per pengguna, serta aksi restore dan hapus.
- Task Done otomatis diarsipkan setelah 7 hari secara default; pengguna dapat
  mengganti durasi, dan arsip manual hanya tersedia pada task Done.
- Mengubah atau memulihkan task tidak menyebabkan task aktif terhapus oleh job
  maintenance.
- Submenu berfungsi dengan keyboard dan state aktif mengikuti view saat ini.
- Halaman Management adalah satu SPA; tab Board/List/Archive berpindah tanpa
  reload dokumen dan refresh mempertahankan tab aktif.
- Operasi CRUD tersedia di halaman Management tanpa membuka halaman dokumen
  terpisah.
- Task dapat dibuat, diedit, dihapus, dipindah antarstatus, dan diurutkan ulang.
- Board dan List menampilkan status serta urutan yang sama setelah refresh.
- Status tidak valid dan akses ke task milik pengguna lain ditolak server.
- Perpindahan gagal menampilkan error dan tidak meninggalkan UI dalam state
  optimistik yang salah.
- Kontrol pemindahan status dapat digunakan tanpa drag-and-drop.
- Retensi task selesai tetap berjalan sesuai kebijakan yang berlaku.
- Tes mencakup migrasi, validasi status, update/reorder, otorisasi, dan alur
  UI untuk kedua view.
