# Proposal: Subtask pada Tasks

**Status:** Disetujui pengguna — keputusan final pada `decisions.md`; implementasi sesuai backlog SUB-01…SUB-08  
**Cakupan:** relasi parent/subtask pada Tasks, API, penyimpanan, dan UI Board/List  
**Belum termasuk:** fitur di luar cakupan pada bagian 10

## 1. Ringkasan

Pengguna dapat memecah satu task menjadi beberapa subtask yang tetap dapat
dikelola secara mandiri. Hubungan parent/subtask terlihat di detail task dan
Board/List. Perilaku mengikuti pola Jira yang relevan, tetapi dibuat sederhana
untuk workflow Tasks yang sudah ada.

Dokumen ini adalah rancangan untuk ditinjau. Rekomendasi yang masih terbuka
harus dikonfirmasi sebelum implementasi.

## 2. Kondisi sistem saat ini

- Tasks disimpan sebagai record di collection `task_items`; tiap task memiliki
  `workspace_id`, status/grup, judul, detail, jadwal, dan assignment.
- Board dan List menampilkan record task yang sama, dikelompokkan menurut
  status. Task dapat dibuka melalui modal detail dari kartu/baris.
- API Tasks sudah mendukung list, create, update, delete, archive, dan restore.
- Semua operasi dibatasi oleh keanggotaan workspace. Assignee harus anggota
  workspace yang sama.
- Tidak ada relasi parent/child atau tampilan hierarki saat ini.

Rujukan implementasi saat ini:
[model](../../internal/modules/tasks/model.go),
[repository](../../internal/modules/tasks/repository.go),
[API](../../internal/modules/tasks/routes.go), dan
[UI Tasks](../../internal/modules/tasks/view/).

## 3. Tujuan dan bukan tujuan

### Tujuan

- Membuat subtask dari task yang sudah ada.
- Menampilkan dan mengelola subtask dari konteks parent.
- Mempertahankan status, assignment, jadwal, dan akses workspace yang konsisten.
- Menunjukkan ringkasan progres subtask tanpa membuat status parent berubah
  diam-diam.
- Menjaga task lama tetap menjadi task biasa tanpa memerlukan migrasi data
  manual.

### Bukan tujuan MVP

- Hierarki tanpa batas, dependency antar-task, atau gantt/roadmap.
- Checklist sederhana yang tidak memiliki status/assignment sendiri.
- Otomasi status, notifikasi, time tracking, komentar, dan audit trail.
- Pemindahan subtask ke workspace lain.

## 4. Perilaku yang diusulkan

### Relasi dan lingkup

- Task dapat menjadi parent dan memiliki nol atau lebih subtask.
- Subtask tidak dapat memiliki subtask sendiri; kedalaman maksimum satu tingkat.
- Parent dan subtask selalu berada pada workspace yang sama.
- Parent relation ditetapkan saat subtask dibuat dan tidak dapat diubah lewat
  update biasa.
- Task yang sudah menjadi subtask tidak dapat dijadikan parent.
- Semua task lama memiliki `parent_task_id` kosong dan tetap tampil seperti
  sebelumnya.

### Subtask sebagai task mandiri

Subtask adalah record Tasks biasa dengan judul, detail, status/grup, tanggal
mulai/tenggat, dan assignee sendiri. Nilai-nilai tersebut tidak otomatis
diwariskan dari parent. Saat dibuat, subtask:

- memakai workspace parent;
- dimulai pada grup default `todo`;
- tidak memiliki assignee kecuali dipilih saat pembuatan atau setelahnya;
- memakai aturan akses, assignment, validasi, serta arsip yang sama dengan task
  lain di workspace.

### Tampilan

Rekomendasi MVP:

- Subtask dapat dibuat, dilihat, dan dikelola dari bagian **Subtasks** pada
  modal detail parent.
- Subtask juga tampil sebagai kartu/baris biasa di Board/List, pada grup
  statusnya sendiri, dengan penanda dan judul parent agar tidak tersembunyi
  dari workflow.
- Detail parent menampilkan daftar subtask, status masing-masing, dan progres
  `selesai/total`. Status selesai ditentukan oleh grup yang memiliki `is_done`.
- Aksi tambah subtask hanya tersedia pada task yang bukan subtask.
- Semua aksi memiliki label aksesibel; loading, error, empty, dan busy state
  mengikuti pola UI Tasks.

### Status dan progres

- Status parent dan subtask dikelola secara independen.
- Perubahan status subtask tidak mengubah status parent secara otomatis.
- Progres parent dihitung dari jumlah subtask pada grup `is_done`, bukan
  disimpan sebagai field terpisah.
- Task tanpa subtask tidak menampilkan indikator progres.

### Akses

- Hanya anggota workspace yang sudah berhak membuat/mengelola task yang dapat
  menambah atau mengubah subtask.
- Assignee subtask harus anggota aktif workspace yang sama.
- Backend memeriksa parent, membership, dan workspace dari record tersimpan;
  `workspace_id` atau `parent_task_id` dari klien bukan bukti otorisasi.
- Subtask tidak boleh dibaca melalui parent yang tidak dapat diakses pemanggil.

## 5. Data dan API yang diusulkan

### Penyimpanan

Tambahkan field opsional `parent_task_id` ke collection task. Gunakan
`collectionstore` sesuai pola Tasks; field kosong berarti task biasa. Tambahkan
indeks yang mendukung pencarian subtask berdasarkan workspace dan parent.

Pembuatan field harus kompatibel dengan collection yang sudah berisi task:
record lama tetap terbaca dan tidak perlu dihapus atau dibuat ulang.

### Kontrak API

- Semua endpoint API Tasks menggunakan namespace user
  `/{username}/api/...`. Username pada path harus cocok dengan sesi aktif; API
  tanpa prefix bukan bagian dari kontrak.
- `POST /{username}/api/tasks` menerima `parent_task_id` opsional. Jika diisi, server
  memvalidasi bahwa parent:
  - ada dan tidak diarsipkan;
  - berada di workspace yang sama dengan request;
  - bukan subtask.
- `GET /{username}/api/tasks` tetap mengembalikan task dalam workspace, termasuk subtask,
  dengan `parent_task_id` pada setiap record. Client membentuk relasi untuk UI.
- Response task boleh menambahkan ringkasan parent (`id`, `title`) agar kartu
  subtask tetap dapat memberi konteks saat parent berada di Archive.
- `PATCH /{username}/api/tasks/{id}` tidak mengubah `parent_task_id`; perubahan relasi
  bukan bagian MVP.
- `DELETE /{username}/api/tasks/{id}`,
  `POST /{username}/api/tasks/{id}/archive`, dan
  `POST /{username}/api/tasks/{id}/restore` mengikuti aturan lifecycle yang
  harus dikonfirmasi di bagian 7.

Contoh record response:

```json
{
  "id": "subtask-id",
  "workspace_id": "workspace-id",
  "parent_task_id": "parent-id",
  "parent": {
    "id": "parent-id",
    "title": "Siapkan rilis"
  },
  "title": "Perbarui catatan rilis",
  "status": "todo"
}
```

`parent` adalah metadata opsional untuk tampilan, bukan relasi otorisasi.

## 6. Validasi dan aturan bisnis

- Judul subtask mengikuti validasi judul task yang sudah ada.
- Parent harus berada dalam workspace terpilih dan dapat diakses oleh pemanggil.
- Request yang mencoba membuat subtask dari subtask ditolak sebagai input
  tidak valid.
- Parent yang tidak ada atau berada di workspace lain tidak boleh menyebabkan
  kebocoran informasi lintas workspace.
- Update biasa tidak dapat mengubah parent atau workspace subtask.
- Seluruh perubahan dilakukan melalui service/repository Tasks dan tetap
  menghormati role serta aturan pemilik task yang sudah berlaku.
- Error API harus eksplisit dan dipetakan ke pesan i18n id/en; jangan
  menghilangkan kegagalan dengan fallback sukses.

## 7. Keputusan yang perlu ditinjau

Semua rekomendasi di bawah telah disetujui pengguna tanpa perubahan; sumber
keputusan final adalah `decisions.md`. Teks tabel dipertahankan sebagai arsip
proposal.

| Topik | Rekomendasi | Pertanyaan untuk dikonfirmasi |
|---|---|---|
| Kedalaman | Maksimal satu tingkat: task → subtask. | Apakah subtask boleh memiliki subtask lagi? |
| Kelengkapan subtask | Subtask adalah task mandiri dengan status, assignee, detail, dan jadwal sendiri. | Apakah yang dimaksud cukup checklist judul + selesai/belum selesai? |
| Board/List | Subtask tampil sebagai kartu/baris sendiri dan juga terdaftar di detail parent. | Apakah subtask sebaiknya hanya tampil di dalam parent? |
| Progres parent | Tampilkan jumlah selesai/total; status parent tetap independen. | Apakah parent boleh berstatus selesai saat masih ada subtask belum selesai? |
| Hapus parent | Tolak penghapusan parent selama masih memiliki subtask; hapus subtask satu per satu. Ini menghindari penghapusan data anggota lain secara tidak sengaja. | Apakah lebih diinginkan penghapusan berantai seperti Jira, dengan konfirmasi? |
| Arsip | Setiap task diarsipkan/dipulihkan secara independen; relasi tetap ada. | Apakah pengarsipan parent harus ikut mengarsipkan subtasks? |
| Status awal | Subtask baru masuk `todo`, tidak menyalin status parent. | Apakah status awal harus mengikuti status parent? |
| Assignment awal | Subtask baru tidak otomatis mewarisi assignee parent. | Apakah assignee parent perlu diwariskan saat pembuatan? |

Implementasi lifecycle parent/subtask tidak dimulai sebelum aturan hapus dan
arsip disepakati, karena aturan itu memengaruhi visibilitas, otorisasi, dan
transaksi perubahan beberapa task.

## 8. Breakdown implementasi ala Jira

ID dan urutan di bawah adalah backlog usulan. Dependensi adalah prasyarat
langsung; pekerjaan paralel dimungkinkan jika tidak berbagi file/state.

| ID | Task | Dependensi | Selesai bila |
|---|---|---|---|
| SUB-01 | Mengunci aturan produk subtask | - | Keputusan pada bagian 7 disepakati; kriteria penerimaan, perilaku hapus/arsip, dan cakupan MVP tidak ambigu. |
| SUB-02 | Menambahkan relasi parent ke model dan collection | SUB-01 | Model/API type memiliki relasi opsional; skema collection diperbarui secara kompatibel; task lama tetap terbaca tanpa kehilangan data; test repository mencakup relasi dan pencarian anak. |
| SUB-03 | Menegakkan aturan subtask di service dan API | SUB-02 | Create menerima parent opsional; server menolak parent tidak valid, lintas-workspace, archived, dan nested; otorisasi membership tetap berlaku; response list memuat relasi/metadata parent; tes handler dan service lulus. |
| SUB-04 | Menampilkan subtask pada detail parent | SUB-03 | Modal detail menampilkan daftar/empty state, progres, create/edit/status/assignment yang disepakati, serta error/loading state; aksi tambah tidak tersedia untuk subtask. |
| SUB-05 | Mengintegrasikan relasi ke Board dan List | SUB-03, SUB-04 | Kartu/baris subtask mengikuti statusnya; parent ditampilkan dengan jelas; drag/reorder/status actions tetap berfungsi; indikator progres tidak menduplikasi sumber data. |
| SUB-06 | Menerapkan aturan hapus dan arsip parent/subtask | SUB-01, SUB-03 | Perilaku yang disetujui berlaku atomik dan aman terhadap hak akses; arsip/restore serta job retensi tidak membuat subtask tersembunyi atau kehilangan parent relation; tes lifecycle lulus. |
| SUB-07 | Menambahkan wording dan manual Tasks bilingual | SUB-04, SUB-05 | Semua label, error, empty state, dan aksi tersedia di locale Indonesia/Inggris; manual `id` dan `en` menjelaskan workflow subtask. |
| SUB-08 | Memverifikasi alur lengkap dan quality gate | SUB-02, SUB-03, SUB-04, SUB-05, SUB-06, SUB-07 | Tes backend/frontend dan skenario integrasi terkait lulus; Board/List/Archive tidak regresi; `make lint` dan `make test` lulus. |

## 9. Kriteria penerimaan awal

- Task biasa dapat memiliki beberapa subtask; subtask tidak dapat memiliki anak
  pada MVP.
- Subtask terikat pada workspace parent dan hanya terlihat oleh anggota yang
  berhak mengakses workspace tersebut.
- Task lama tetap valid dan tidak memiliki parent.
- Subtask dapat dibuat dan dikelola dari detail parent serta terlihat pada
  tampilan Tasks sesuai keputusan UI.
- Status/progres subtask terlihat tanpa perubahan status parent yang tidak
  disengaja.
- Status, assignment, dan tanggal subtask menggunakan validasi Tasks yang sama.
- Penghapusan, pengarsipan, dan pemulihan mengikuti aturan yang sudah disetujui
  dan tidak menyisakan relasi yang rusak.
- Seluruh wording tersedia dalam Bahasa Indonesia dan Inggris.
- Tes regresi mencakup relasi, batas workspace, nested-subtask rejection,
  lifecycle, serta UI Board/List/detail.

## 10. Di luar cakupan

- Memodifikasi bundle hasil build secara langsung, termasuk
  `static/js/workspaces.js`; perubahan UI nantinya dibuat pada source module
  Tasks dan bundle dibangun mengikuti prosedur repo.
- Mengubah model workspace, role, assignment, atau workflow selain yang
  diperlukan agar subtask memakai perilaku Tasks yang sudah ada.
- Implementasi fitur sebelum proposal ini ditinjau dan disetujui.
