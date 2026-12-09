# Status Implementasi Gatra Project

**Diperiksa:** 8 Desember 2026  
**Cakupan:** kondisi repository saat ini dibandingkan dengan
[ringkasan proposal](./gatra-project-proposal.md) dan
[rancangan detail](./gatra-project-detail.md).
Tugas implementasi terurut tersedia di
[backlog implementasi](./gatra-project-implementation-tasks.md).

Dokumen ini adalah inventaris kode yang ada, bukan klaim bahwa seluruh alur
produksi telah diverifikasi end-to-end. Status “ada” berarti ada implementasi
yang dapat ditemukan pada module terkait; itu tidak otomatis berarti sudah
sesuai seluruh arsitektur proposal.

## Ringkasan

- **Sudah ada:** Tasks module dengan Board/List/Archive, task groups,
  assignment dasar, pengarsipan otomatis, workspace personal/shared, undangan
  anggota, dan database tenant per user.
- **Sebagian:** isolasi task per workspace, otorisasi membership, route prefix
  username, dan collection store. Komponen dasarnya ada tetapi masih berbeda
  dari kontrak di proposal.
- **Belum ada di module Tasks:** issue key/type/priority, backlog dan sprint,
  labels, comments, activity log, notifikasi, serta filter lanjutan.
- **Gap arsitektur utama:** akses task memilih database milik user yang sedang
  request; kode yang diperiksa belum me-resolve owner dari `workspace_id`.
  Jadi model “shared workspace memakai satu database owner dan semua anggota
  membaca data yang sama” belum terbukti terimplementasi.

## 1. Yang sudah ada

| Area | Implementasi yang ditemukan |
|---|---|
| Database per user | `TenantDatabaseResolver` membuka SQLite tenant berdasarkan user ID. Database control dipakai terpisah. |
| Tasks module | Module `tasks` terdaftar dan menyediakan halaman React/SPA dengan Board, List, dan Archive. |
| Task dasar | Task memiliki title, details, status/group, posisi, pembuat, assignment, timestamp selesai, dan timestamp archive. |
| Workflow | Task groups dapat dibuat, diubah urutan/nama, dan dihapus dengan validasi terhadap task yang menggunakannya. |
| Archive | Arsip manual, restore, penghapusan, pengaturan retensi per workspace, dan pemeliharaan terjadwal tersedia. |
| Workspace | Tipe personal/shared, daftar, pembuatan, rename, delete shared workspace, anggota, role `owner`/`member`, undangan email, penerimaan/revoke/resend, keluar, dan transfer ownership tersedia. |
| Assignment | Task dapat di-assign ke anggota workspace; data attribution assignment juga disimpan. Ada validasi membership dan pembersihan assignment saat anggota dikeluarkan. |
| Migrasi lama | Tasks memiliki migrasi/backfill workspace, status, archive dan groups/settings; test idempotency/backfill tersedia. |
| Collection store | Library umum sudah menyediakan definisi koleksi, CRUD/search, transaksi, metadata terindeks, dan batas ukuran. Koleksi global mencakup users, auth OTP, jobs, dan schedules. |
| Pengujian | Ada test Go untuk CRUD task, workflow, archive, workspace membership/invitation, migrasi, serta test React/API pada module terkait. |

### Perilaku data saat ini

- Tabel SQL `tasks`, `task_groups`, dan `task_settings` berada di database
  tenant yang dibuka oleh Tasks handler.
- Tabel SQL `workspaces`, `workspace_members`, dan
  `workspace_invitations` juga dibuat oleh repository Workspaces. Pada request
  tenant, handler membuka database tenant user yang sedang masuk.
- Repository Tasks menggunakan query SQL dengan `workspace_id` untuk daftar,
  perubahan, archive, restore, dan group task.
- Collection store belum menjadi storage Tasks atau Workspaces; pemakaiannya
  pada jalur terkait terbatas, misalnya lookup data user/email.

## 2. Yang sebagian ada atau belum sesuai rancangan

### Isolasi dan akses workspace

**Ada:** model task menyimpan `workspace_id`; query utama Task memfilter
workspace; service memeriksa membership sebelum operasi domain; test menguji
akses, assignment, dan isolasi dasar.

**Belum sesuai penuh:** kolom `tasks.workspace_id` masih nullable pada skema
SQL untuk mendukung migrasi, dan handler dapat memilih personal workspace jika
request tidak mengirim `workspace_id`. Dengan demikian scope belum diwajibkan
secara konsisten oleh API/skema seperti yang diminta rancangan detail.

### Shared workspace lintas database

**Ada:** workspace bersama, membership, undangan, dan role sudah dimodelkan
dalam module `workspaces`.

**Belum terverifikasi/sesuai target:** user-prefixed handler Tasks membuka
database tenant milik user yang melakukan request. Repository Workspaces pada
jalur tenant juga dibuat dari database user tersebut. Kode yang diperiksa belum
memecahkan owner user ID dari `workspace_id` dan membuka database owner.
Karena itu belum ada bukti bahwa anggota pada tenant berbeda melihat satu
salinan task kanonis milik owner sebagaimana disyaratkan proposal. Test
workspace yang ada beroperasi pada database test yang sama; tambahkan test
lintas dua tenant sebelum menandai perilaku ini selesai.

**Target yang telah dipilih:** workspace ID memuat owner user ID agar server
dapat menemukan tenant owner; tenant member boleh menyimpan `workspace_refs`
non-kanonis untuk menemukan workspace. Otorisasi tetap membaca membership dari
database owner.

### Prefix username

**Ada:** Tasks dan Workspaces mendaftarkan route dalam mount `/{username}`.
Tasks client membentuk URL API dengan prefix username.

**Belum konsisten:** module Workspaces juga mendaftarkan route tanpa prefix
melalui `RegisterMount`, selain mount `/{username}`. Jadi API tanpa prefix
masih tersedia. Handler Workspaces mengambil user dari session dan jalur
`serviceForUser`; jangan menganggap keberadaan route prefixed saja sudah
membuktikan bahwa path username tervalidasi terhadap session pada semua
endpoint.

### Collection store

**Ada:** collection store umum telah tersedia dan memiliki batas payload
1 MiB, 100 field metadata, 20 filter, dan 100 hasil pencarian.

**Keputusan:** Tasks dan koleksi workspace pada rancangan ini akan memakai
`collectionstore`; tabel SQL saat ini menjadi sumber migrasi.

**Belum diimplementasikan:** definisi koleksi `tasks`, `task_groups`,
`task_sprints`, dan koleksi tambahan dalam rancangan detail belum ditemukan.
Implementasi Tasks/Workspaces masih memakai tabel dan migrasi SQL langsung.

## 3. Belum ditemukan di module Tasks

| Kemampuan dalam proposal | Status repository |
|---|---|
| Workspace-specific issue key dan counter atomik | Belum ada field `issue_key`/`issue_number` atau koleksi counter pada model dan repository Tasks. |
| Issue type (`task`, `story`, `bug`, `epic`) | Belum ada di model/API/UI Tasks. |
| Priority dan due date | Belum ada di model/API/UI Tasks. |
| Labels dan relasi task-label | Belum ada. |
| Backlog khusus dan sprint lifecycle | Belum ada endpoint, model, persistence, atau UI sprint. |
| Komentar task | Belum ada endpoint atau koleksi/tabel comments pada Tasks. |
| Activity/audit log perubahan | Belum ada append-only activity store atau UI riwayat task. |
| Notifikasi dan outbox idempotent | Belum ditemukan untuk fitur Gatra Project. |
| Filter lanjutan dan full-text search | Belum ada API pencarian/filter Tasks yang tercermin pada client API saat ini; full-text search juga ditunda oleh proposal. |
| Link/dependency antar-issue, roadmap, automation, integrasi Git | Di luar implementasi dan bukan MVP yang disepakati. |

Task groups yang dapat dikustomisasi sudah menyediakan workflow dasar, tetapi
belum sama dengan konfigurasi issue type, priority, sprint, atau audit history.

## 4. Bukti kode dan test yang diperiksa

- Database tenant per user: [tenant_database.go](../../../internal/framework/tenant_database.go)
- Tasks model, schema, dan repository: [model.go](../../../internal/modules/tasks/model.go),
  [repository.go](../../../internal/modules/tasks/repository.go)
- Tasks handler, routes, dan client API: [handler.go](../../../internal/modules/tasks/handler.go),
  [routes.go](../../../internal/modules/tasks/routes.go),
  [api.ts](../../../internal/modules/tasks/view/api.ts)
- Workspace model, schema, handler, dan mounts: [model.go](../../../internal/modules/workspaces/model.go),
  [repository.go](../../../internal/modules/workspaces/repository.go),
  [handler.go](../../../internal/modules/workspaces/handler.go),
  [module.go](../../../internal/modules/workspaces/module.go)
- Collection store dan global specs: [collection.go](../../../internal/framework/collectionstore/collection.go),
  [global.go](../../../internal/framework/collectionstore/global.go)
- Test coverage: [workspace_test.go](../../../internal/modules/tasks/workspace_test.go),
  [service_test.go](../../../internal/modules/tasks/service_test.go),
  [service_test.go](../../../internal/modules/workspaces/service_test.go),
  [App.test.tsx](../../../internal/modules/tasks/view/App.test.tsx)

## 5. Prioritas agar implementasi sesuai proposal

1. **Pastikan model shared workspace lintas tenant:** parse owner ID dari
   `workspace_id`, buka database tenant owner, dan verifikasi membership
   kanonis di sana; jangan otomatis membuka database requester.
2. **Tegakkan kontrak route dan scope:** hapus atau batasi alias Workspaces
   tanpa prefix sesuai keputusan produk; validasi username terhadap session;
   wajibkan `workspace_id` pada operasi Tasks tanpa fallback tersembunyi.
3. **Migrasikan storage workspace:** workspace, membership, dan undangan tetap
   kanonis di tenant owner, tetapi berpindah dari tabel SQL ke collection store.
   Migrasikan ID workspace ke format yang membawa owner ID dan perbarui semua
   referensi task secara idempotent.
4. **Terapkan collection store pada domain Tasks** sesuai keputusan; migrasikan
   tabel SQL lama secara idempoten dan jangan menambah jalur persistence SQL
   baru untuk fitur ini.
5. Setelah fondasi akses dan storage stabil, tambahkan issue metadata/key,
   label/filter, sprint/backlog, comments/activity, lalu notifikasi/outbox.
6. Tambahkan test dua user dengan dua database berbeda yang membuktikan owner
   dan member mengakses record kanonis yang sama, serta member yang dicabut
   langsung kehilangan akses.

Sebelum implementasi dinyatakan selesai, jalankan quality gate repository:
test backend/frontend yang relevan, `make lint`, dan `make test`.
