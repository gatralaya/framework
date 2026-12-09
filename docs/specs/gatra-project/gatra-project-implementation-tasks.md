# Backlog Implementasi Gatra Project

Urutan disusun berdasarkan **kedalaman dependensi**: tugas tanpa prasyarat
lebih dulu, lalu tugas yang menunggu hasilnya. ID pada kolom dependensi adalah
prasyarat langsung; tugas pada tingkat yang sama dapat dikerjakan paralel bila
kapasitas tim memungkinkan.

Backlog ini mengikuti keputusan dan target dalam [ringkasan proposal](./gatra-project-proposal.md)
serta [rancangan detail](./gatra-project-detail.md), dengan kondisi awal dari
[inventaris implementasi](./gatra-project-implementation-status.md). Setiap
tugas punya kriteria selesai yang dapat diverifikasi. Ini backlog usulan,
bukan klaim bahwa implementasi sudah dimulai.

## Tingkat 0 - Belum punya dependensi

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T01 | Mencatat keputusan storage Tasks (SELESAI) | - | Keputusan user: gunakan `collectionstore`; proposal, rancangan detail, inventaris, dan backlog menyatakan pilihan yang sama. |
| T02 | Mencatat keputusan penyimpanan workspace (SELESAI) | - | Keputusan user: workspace, membership, undangan, dan task kanonis tetap di DB tenant owner; `workspace_id` memuat owner ID. Tidak ada workspace directory kanonis di control DB. |
| T03 | Mencatat keputusan route dan scope (SELESAI) | - | Keputusan user: semua halaman setelah login dan setiap API harus memakai prefix `/{username}`; username dicocokkan dengan session; operasi workspace mewajibkan `workspace_id` tanpa fallback personal. |
| T04 | Membuat fixture dua tenant (SELESAI) | - | `internal/modules/tasks/tenant_fixture_test.go` menyiapkan control DB users/auth dan dua DB tenant; `TestTenantTestFixtureSeparatesControlAndUserDatabases` memverifikasi pemisahan data dan cleanup database. |

## Tingkat 1 - Bergantung pada satu keputusan atau fixture

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T05 | Menulis test penerimaan owner/member lintas tenant (SELESAI) | T02, T04 | `TestTasksHandlerRoutesSharedWorkspaceToOwnerTenant` lulus: member dapat membaca task dari tenant owner, lalu aksesnya ditolak setelah membership dicabut. |
| T06 | Mengunci kontrak route dengan test (SELESAI) | T03, T04 | `TestTasksRouteContractRequiresMatchingUsernameAndWorkspace` dan `TestWorkspaceHandlerRequiresUsernameToMatchSession` memverifikasi username cocok/tidak cocok serta penolakan scope kosong; `TestTaskAndWorkspaceRoutesAreMountedOnlyInUserNamespace` memastikan API prefixed tersedia dan alias tanpa prefix menghasilkan 404. |
| T07 | Memverifikasi dukungan collection store yang dibutuhkan (SELESAI) | T01 | `TestCollectionStorageLimitsOptionalMetadataAndCompositeUniqueIndex` menguji batas field/filter/hasil, metadata opsional, dan indeks unik gabungan; tes yang ada menguji transaksi rollback dan `EnsureCollection` idempoten. |

Catatan T07: batas API saat ini adalah 100 field per koleksi, 20 filter per
pencarian, 100 hasil per halaman, dan payload 1 MiB. `EnsureCollection`
memastikan skema secara idempoten serta menolak schema drift; ini bukan importer
data dari tabel SQL lama. Pelanggaran indeks unik mengembalikan error constraint
dari driver SQLite, belum memiliki sentinel error khusus. Tidak ada migrasi data
SQL Tasks dalam implementasi collection-store.

## Tingkat 2 - Skema penyimpanan

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T08 | Mendefinisikan koleksi workspace per owner | T01, T02, T07 | Definisi `workspaces`, `workspace_members`, dan `workspace_invitations` di tenant owner serta `workspace_refs` non-kanonis di tenant member tervalidasi. |
| T09 | Mendefinisikan koleksi domain Tasks | T01, T07 | Definisi awal `tasks`, `task_groups`, `task_settings`, dan `task_counters` lulus validasi schema; semua punya scope `workspace_id`. Definisi sprint/comment/activity/label disiapkan sesuai rancangan detail. |

## Tingkat 3 - Repository, migrasi workspace, dan lookup owner

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T10 | Membuat repository workspace di tenant owner | T08 | Repository membaca/menulis metadata workspace dan lifecycle di database owner dengan error eksplisit. |
| T11 | Membuat repository membership dan undangan di tenant owner | T08 | Repository membaca membership kanonis, mengubah role/status, dan mengelola undangan tanpa menyimpan token mentah. |
| T12 | Memigrasikan tabel workspace lama di tenant | T10, T11, T04 | Migrasi SQL-ke-collection-store idempoten di setiap tenant; ID baru membawa owner ID, semua referensi workspace dipetakan, jumlah record diverifikasi, konflik dilaporkan tanpa dibuang. |
| T13 | Membuat resolver owner dari workspace ID | T10 | Resolver mem-parsing format ID berversi, memvalidasi owner ID terhadap users di control DB, lalu membuka tenant owner; ID tidak dipakai sebagai path file. |
| T14 | Membuat service otorisasi membership tenant owner | T11, T12 | Service memeriksa non-member, member aktif, owner, dan membership dicabut di database owner; operasi role diuji. |
| T15 | Memvalidasi username URL terhadap session | T03, T06 | Middleware/helper bersama menolak username yang tidak cocok dengan session pada seluruh user-prefixed endpoint terkait. |

## Tingkat 4 - Provisioning dan akses ter-scope

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T16 | Membuat lifecycle provisioning workspace | T09, T10, T11, T13 | Workspace, owner membership, koleksi, dan default groups/settings dibuat di tenant owner; state provisioning menjadi active hanya setelah inisialisasi berhasil. |
| T17 | Membuat factory akses DB owner yang terotorisasi | T13, T14, T15, T04 | Dari session + workspace ID, service memvalidasi owner, membuka DB owner, lalu memeriksa membership kanonis; tidak ada akses sebelum seluruh pemeriksaan lolos. |
| T18 | Mengalihkan module Workspaces ke model owner-tenant | T12, T14, T15, T16, T17 | Create/list/update/delete, membership, ownership, dan invitation memakai data kanonis tenant owner; `workspace_refs` di tenant member hanya untuk discovery dan disinkronkan idempoten. |
| T19 | Membuat adapter repository Tasks ke collection store | T09, T17 | Operasi dasar Tasks memakai collection store di DB ter-scope; filter workspace diterapkan pada setiap operasi dan error storage tidak disembunyikan. |

## Tingkat 5 - Migrasi dan pemulihan perilaku Tasks

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T20 | Memigrasikan task lama | T17, T19 | Data task dipindah/idempotent ke koleksi tenant yang benar, ID lama tetap, dan record tanpa workspace dilaporkan untuk penanganan. |
| T21 | Memigrasikan groups dan settings | T17, T19 | Task groups dan archive settings tiap workspace dipertahankan; nilai default hanya dibuat bila memang belum ada. |
| T22 | Mengarahkan handler Tasks ke DB owner | T17, T19 | Seluruh operasi Task memilih DB owner berdasarkan resolver terotorisasi, bukan otomatis DB requester. |
| T23 | Mewajibkan scope workspace pada API Tasks | T03, T15, T22 | Operasi list, create, update, delete, group, settings, archive, dan restore menolak scope kosong/tidak valid; fallback personal dihapus. |
| T24 | Memulihkan CRUD dan Board/List | T20, T21, T22, T23 | CRUD, perubahan status/posisi, groups, Board, dan List tetap berfungsi pada collection store; test regresi backend/frontend lulus. |
| T25 | Memulihkan Archive dan retensi | T20, T21, T24 | Archive, restore, setting retensi, serta job pengarsipan otomatis bekerja per workspace dan tidak menyentuh workspace lain. |
| T26 | Memindahkan validasi assignment ke membership control | T14, T22 | Assignment hanya menerima member aktif workspace; attribution terpelihara dan pencabutan anggota menghapus/menonaktifkan assignment sesuai kebijakan. |
| T27 | Menutup endpoint Workspace tanpa prefix | T15, T18 | Client memakai route `/{username}/api/...`; alias tanpa prefix dihapus atau dibatasi sesuai keputusan T03 dan tidak memutus alur undangan yang memang perlu tetap dapat diakses. |
| T28 | Meluluskan test end-to-end lintas tenant | T05, T18, T23, T24, T26, T27 | Dua user dengan dua DB terpisah mengakses task kanonis owner yang sama; akses outsider dan akses setelah revoke ditolak. |

## Tingkat 6 - Kapabilitas issue MVP

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T29 | Menambahkan issue key dan counter atomik | T09, T19, T28 | Setiap task mendapat key workspace unik; counter dan insert task atomik, termasuk saat dua create berlangsung bersamaan. |
| T30 | Menambahkan issue type, priority, dan due date | T19, T28 | Field tervalidasi di backend, tersimpan, dikembalikan API, dan tetap terisolasi oleh workspace. |
| T31 | Menambahkan labels dan relasi task-label | T19, T28 | Label unik per workspace, relasi tidak dapat lintas workspace, dan penghapusan label membersihkan link dengan aman. |
| T32 | Menambahkan model dan API sprint | T09, T19, T28 | Sprint planned/active/closed dapat dikelola; validasi satu active sprint dan keanggotaan task diuji. |
| T33 | Menambahkan comments pada task | T09, T19, T28 | Comment dapat dibuat/dibaca/diedit/dihapus oleh user berwenang dan selalu divalidasi terhadap workspace serta task induk. |
| T34 | Menambahkan activity log append-only | T19, T24, T33 | Perubahan task/comment menghasilkan activity dalam transaksi DB owner yang sama; kegagalan activity membatalkan perubahan utama. |
| T35 | Menambahkan filter terstruktur | T30, T31, T32 | API filter status, assignee, priority, issue type, label, dan sprint menghormati batas collection store dan scope workspace. |

## Tingkat 7 - UI, notifikasi, dan quality gate

| ID | Tugas kecil | Dependensi | Selesai bila |
|---|---|---|---|
| T36 | Menampilkan metadata issue, labels, dan filter | T30, T31, T35 | UI Tasks menampilkan/mengubah field dan filter; wording tersedia di locale id/en dan test komponen/API diperbarui. |
| T37 | Menambahkan tampilan backlog dan sprint | T32, T24 | User dapat melihat backlog, membuat/memulai/menutup sprint, dan memindahkan task tanpa merusak Board/List. |
| T38 | Menampilkan comments dan activity | T33, T34 | Detail task menampilkan komentar dan riwayat; operasi UI menghormati error otorisasi dan scope. |
| T39 | Mengirim notifikasi melalui outbox/job | T34 | Event relevan masuk outbox secara idempotent, job dapat retry tanpa duplikasi efek, dan data sensitif tidak masuk log. |
| T40 | Menjalankan quality gate rilis | T28, T35, T36, T37, T38, T39 | Test backend/frontend terkait, `make lint`, dan `make test` lulus; migrasi dan regresi Board/Archive diverifikasi sebelum rollout. |

## Catatan pelaksanaan

- Jangan mulai T29-T39 sebelum T28 lulus; fitur baru akan mewarisi model akses
  yang belum aman bila fondasi lintas tenant belum benar.
- T20 dan T21 memerlukan backup, dry run, hitung record sebelum/sesudah, serta
  prosedur rollback sebelum cutover.
- T01 dan T02 sudah selesai: gunakan `collectionstore`, dan simpan data
  workspace kanonis di tenant owner. `workspace_refs` pada tenant member hanya
  proyeksi discovery; keputusan akses selalu berasal dari tenant owner.
- Tiap tugas yang gagal harus berhenti dengan error/laporan yang dapat ditindak,
  bukan fallback diam-diam atau penghapusan data.

