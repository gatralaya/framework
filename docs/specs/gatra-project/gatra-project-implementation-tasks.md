# Backlog Implementasi Gatra Project

Urutan disusun berdasarkan **kedalaman dependensi**: tugas tanpa prasyarat
lebih dulu, lalu tugas yang menunggu hasilnya. ID pada kolom dependensi adalah
prasyarat langsung; tugas pada tingkat yang sama dapat dikerjakan paralel bila
kapasitas tim memungkinkan.

Backlog ini mengikuti keputusan dan target dalam [ringkasan proposal](./gatra-project-proposal.md)
serta [rancangan detail](./gatra-project-detail.md), dengan kondisi awal dari
[inventaris implementasi](./gatra-project-implementation-status.md). Status
item diverifikasi terhadap repository pada 11 Desember 2026:
**[x] selesai**, **[~] sebagian / perlu verifikasi penerimaan**, **[ ] belum
selesai**. Status selesai berarti kriteria item dapat ditemukan/diuji di kode;
tidak menyatakan semua perilaku produksi sudah diverifikasi.

## Tingkat 0 - Belum punya dependensi

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T01 **[x]** | Mencatat keputusan storage Tasks | - | Keputusan dan implementasi aktif memakai `collectionstore`; development memakai database/schema bersih dan tidak mempertahankan data SQL lama. |
| T02 **[x]** | Mencatat keputusan penyimpanan workspace | - | Workspace/task kanonis tersimpan di tenant owner; `workspace_id` memuat owner ID dan member memakai reference non-kanonis. |
| T03 **[x]** | Mencatat keputusan route dan scope | - | Halaman/API user-prefixed; username dicocokkan dengan session; operasi Tasks yang diuji menolak scope kosong. |
| T04 **[x]** | Membuat fixture dua tenant | - | Fixture dan test memisahkan control DB serta tenant owner/member. |

## Tingkat 1 - Bergantung pada satu keputusan atau fixture

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T05 **[~]** | Menulis test penerimaan owner/member lintas tenant | T02, T04 | Test membuktikan member dapat membaca task dari tenant owner dan akses ditolak setelah revoke; belum seluruh operasi/outsider. |
| T06 **[x]** | Mengunci kontrak route dengan test | T03, T04 | Test memverifikasi username cocok/tidak cocok, scope kosong, prefix route, dan 404 untuk alias tanpa prefix. |
| T07 **[x]** | Memverifikasi dukungan collection store yang dibutuhkan | T01 | Collection store menyediakan batas, metadata, transaksi dan schema idempoten; tes terkait tersedia. |

Catatan T07: batas API saat ini adalah 100 field per koleksi, 20 filter per
pencarian, 100 hasil per halaman, dan payload 1 MiB. `EnsureCollection`
memastikan skema secara idempoten serta menolak schema drift. Pelanggaran indeks
unik mengembalikan error constraint dari driver SQLite, belum memiliki sentinel
error khusus.

## Tingkat 2 - Skema penyimpanan

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T08 **[x]** | Mendefinisikan koleksi workspace per owner | T01, T02, T07 | Koleksi workspace, membership, invitation, dan reference tersedia di tenant yang sesuai; schema aktif berbeda pada beberapa nama/field dari rancangan. |
| T09 **[~]** | Mendefinisikan koleksi domain Tasks | T01, T07 | Koleksi task/groups/settings/comments aktif; task counter issue, sprint, activity, dan labels belum dibuat. |

## Tingkat 3 - Repository workspace dan lookup owner

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T10 **[x]** | Membuat repository workspace di tenant owner | T08 | Repository membaca/menulis workspace di database owner. |
| T11 **[x]** | Membuat repository membership dan undangan di tenant owner | T08 | Membership kanonis dan invitation dikelola di owner tenant; token disimpan sebagai hash. |
| T13 **[x]** | Membuat resolver owner dari workspace ID | T10 | Resolver mem-parse ID, memvalidasi owner pada control DB, lalu membuka tenant owner. |
| T14 **[x]** | Membuat service otorisasi membership tenant owner | T11 | Operasi domain memeriksa membership/role kanonis di owner tenant. |
| T15 **[x]** | Memvalidasi username URL terhadap session | T03, T06 | Handler menolak username yang tidak cocok dengan session pada jalur user-prefixed. |

## Tingkat 4 - Provisioning dan akses ter-scope

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T16 **[~]** | Membuat lifecycle provisioning workspace | T09, T10, T11, T13 | Workspace dan membership/default data dibuat di owner tenant; state provisioning/active dan atomic lifecycle seperti rancangan belum ada. |
| T17 **[x]** | Membuat factory akses DB owner yang terotorisasi | T13, T14, T15, T04 | Handler membuka owner DB; service/domain memeriksa membership kanonis sebelum operasi data. |
| T18 **[x]** | Mengalihkan module Workspaces ke model owner-tenant | T10, T11, T13, T14, T15, T17 | Workspace, membership, invitation memakai owner tenant; member references hanya untuk discovery. |
| T19 **[x]** | Membuat adapter repository Tasks ke collection store | T09, T17 | Operasi Tasks memakai collection store dan memfilter `workspace_id`. |

## Tingkat 5 - Pemulihan perilaku Tasks

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T22 **[x]** | Mengarahkan handler Tasks ke DB owner | T17, T19 | Operasi task membuka tenant owner melalui resolver workspace, bukan selalu DB requester. |
| T23 **[x]** | Mewajibkan scope workspace pada API Tasks | T03, T15, T22 | Handler menolak scope kosong; test kontrak mencakup endpoint list dan operasi utama. |
| T24 **[x]** | Memulihkan CRUD dan Board/List | T22, T23 | CRUD, status/posisi, groups, Board, dan List aktif pada collection store; test backend/frontend tersedia. |
| T25 **[x]** | Memulihkan Archive dan retensi | T24 | Archive, restore, setting retensi, dan pengarsipan terjadwal ada. |
| T26 **[x]** | Memindahkan validasi assignment ke membership control | T14, T22 | Assignment hanya ke anggota aktif workspace; atribusi dan revoke ditangani. |
| T27 **[x]** | Menutup endpoint Workspace tanpa prefix | T15, T18 | Route workspace/task dipasang hanya di namespace user; test memverifikasi alias tanpa prefix 404. |
| T28 **[~]** | Meluluskan test end-to-end lintas tenant | T05, T18, T23, T24, T26, T27 | Test membuktikan list member ke owner tenant dan revoke; outsider serta semua operasi belum dicakup. |

## Tingkat 6 - Kapabilitas issue MVP

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T29 **[ ]** | Menambahkan issue key dan counter atomik | T09, T19, T28 | Key workspace unik dan counter/insert atomik belum ada. |
| T30 **[~]** | Menambahkan issue type, priority, dan due date | T19, T28 | `due_date` sudah tersedia; issue type dan priority belum ada. |
| T31 **[ ]** | Menambahkan labels dan relasi task-label | T19, T28 | Label, relasi, dan isolasi label belum ada. |
| T32 **[ ]** | Menambahkan model dan API sprint | T09, T19, T28 | Model, endpoint, lifecycle, dan batas satu active sprint belum ada. |
| T33 **[x]** | Menambahkan comments pada task | T09, T19, T23 | Komentar/reply CRUD, role checks, workspace/task validation, dan UI sudah ada. |
| T34 **[ ]** | Menambahkan activity log append-only | T19, T24, T33 | Activity transaksional untuk mutasi task/comment belum ada. |
| T35 **[ ]** | Menambahkan filter terstruktur dan pencarian | T30, T31, T32 | Filter issue type, priority, label, sprint, due date, pencarian teks dasar, dan filter tersimpan tersedia dengan scope workspace. |

## Tingkat 7 - UI, notifikasi, dan quality gate

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T36 **[ ]** | Menampilkan metadata issue, labels, dan filter | T30, T31, T35 | Issue type/key/priority, labels, serta filter belum ada di UI. |
| T37 **[ ]** | Menambahkan tampilan backlog dan sprint | T32, T24 | Backlog dan UI sprint belum ada. |
| T38 **[~]** | Menampilkan comments dan activity | T33, T34 | UI komentar sudah ada; UI riwayat activity belum ada. |
| T39 **[ ]** | Mengirim notifikasi melalui outbox/job | T34 | Notifikasi assignment, mention, komentar/reply, dan status punya preferensi pengguna serta pemrosesan idempotent. |
| T40 **[ ]** | Menjalankan quality gate rilis | T28, T35, T36, T37, T38, T39 | Test fitur, inisialisasi schema bersih, dan quality gate rilis diverifikasi. |

## Tingkat 8 - Kapabilitas lanjutan setelah MVP

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T41 **[ ]** | Menambahkan aturan transisi workflow | T09, T30 | Status dapat dikonfigurasi dengan transisi/validator yang disepakati; aturan diuji per role dan issue type. |
| T42 **[ ]** | Menambahkan hierarki dan relasi antar-issue | T29, T28 | Relasi Epic/Story serta blocks, is blocked by, dan relates to tervalidasi dalam workspace yang sama dan ditampilkan pada detail issue. |
| T43 **[ ]** | Menambahkan dashboard dan laporan sprint | T32, T34, T37 | Metrik burndown/burnup serta throughput didefinisikan dan dihitung dari event/data yang tervalidasi. |
| T44 **[ ]** | Menambahkan roadmap dan timeline | T30, T37 | Epic dan target tanggal dapat ditampilkan/diurutkan pada timeline per workspace. |
| T45 **[ ]** | Menambahkan lampiran issue | T19, T28 | Upload, akses, batas ukuran/tipe, dan penghapusan lampiran mengikuti otorisasi workspace. |
| T46 **[ ]** | Menambahkan watchers issue | T14, T28 | Member dapat mengikuti/berhenti mengikuti issue; watcher dipakai sebagai penerima notifikasi dengan kontrol akses. |
| T47 **[ ]** | Menambahkan operasi bulk dan impor/ekspor | T35, T28 | Bulk edit dan impor/ekspor tervalidasi, ter-scope workspace, serta melaporkan record gagal tanpa kehilangan data. |
| T48 **[ ]** | Menambahkan template issue | T30, T31 | Template workspace menyimpan field/labels awal dan dapat diterapkan tanpa menyalin ID atau data tenant lain. |
| T49 **[ ]** | Menambahkan automation rules | T34, T35, T39 | Rule memiliki trigger/action yang dibatasi, dieksekusi idempotent, dan tercatat pada audit trail. |
| T50 **[ ]** | Mengintegrasikan Git dan CI | T29, T34, T39 | Commit/branch/PR dapat dirujuk ke issue dan status relevan tersinkron tanpa membuka akses lintas workspace. |
| T51 **[ ]** | Mengevaluasi query bahasa khusus | T35 | Kebutuhan di atas filter tersimpan dievaluasi; jika query language dibuat, parser memiliki batas kompleksitas dan tetap membatasi scope workspace. |

## Catatan pelaksanaan

- T05/T28 memerlukan perluasan test outsider dan operasi lain sebelum seluruh
  alur lintas tenant diklaim terverifikasi. Fondasi owner-tenant sudah ada.
- Karena masih development, data lama tidak dipertahankan: gunakan database
  development bersih saat schema berubah. Jangan menambah importer atau prosedur
  cutover/rollback data historis ke scope ini.
- T01 dan T02 selesai: implementasi aktif memakai `collectionstore`, dan menyimpan data
  workspace kanonis di tenant owner. `workspace_refs` pada tenant member hanya
  proyeksi discovery; keputusan akses selalu berasal dari tenant owner.
- Tiap tugas yang gagal harus berhenti dengan error/laporan yang dapat ditindak,
  bukan fallback diam-diam atau penghapusan data.

