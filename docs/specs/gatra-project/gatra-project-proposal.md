# Ringkasan Proposal: Gatra Project

**Status:** Proposal — menunggu persetujuan implementasi

Fondasi Tasks yang tersedia mencakup Board, List, Archive, task groups,
workspace, assignee, jadwal, subtasks, dan komentar. Status implementasi setiap
kapabilitas hanya dicatat pada [checklist backlog](./gatra-project-implementation-tasks.md).

Rincian struktur koleksi, routing, inisialisasi schema, dan pengujian ada di
[rancangan detail](./gatra-project-detail.md).
Catatan teknis repository tersedia di
[inventaris implementasi](./gatra-project-implementation-status.md). Urutan
pekerjaan, status, dan dependensi dikelola hanya di
[backlog implementasi](./gatra-project-implementation-tasks.md).

## Arah utama

Perluas modul `internal/modules/tasks/` yang sudah ada menjadi manajemen kerja
berbasis task/issue ala Jira. **Jangan membuat module baru.** Pertahankan Kanban
Board, Archive, task groups, SPA, routes, menu, dan bundle yang sudah ada.

## Keputusan arsitektur

- **Tenant = user.** Setiap user memiliki satu database SQLite; workspace
  bukan tenant atau database terpisah.
- **Data workspace kanonis tetap per-tenant.** Workspace, membership,
  undangan, dan task berada di database tenant pemilik workspace; tidak ada
  direktori workspace kanonis di control database.
- `workspace_id` memuat owner user ID dan komponen ID unik workspace. Server
  memakai owner ID hanya sebagai locator, lalu memeriksa workspace dan
  membership kanonis di database owner sebelum memberi akses.
- User yang menjadi member dapat menyimpan `workspace_refs` di database
  tenantnya untuk menemukan workspace bersama. Referensi ini hanya proyeksi
  navigasi, bukan sumber otorisasi atau membership.
- Semua record bisnis di database user wajib memiliki `workspace_id`; query dan
  unique index selalu dibatasi dengan ID tersebut.
- Persistence Tasks memakai `collectionstore`. Karena aplikasi masih dalam
  development, data lama tidak dipertahankan; development dapat memakai database
  bersih dan menginisialisasi schema target tanpa importer SQL.
- Task menjadi issue-like work item. Tidak ada collection `issues` terpisah.
- Topologi ini konsisten dengan database per tenant pada proposal
  collection-storage, karena satu user adalah satu tenant.

## Sasaran produk

Perluas task menjadi issue dengan type (`task`, `story`, `bug`, `epic`), key
workspace seperti `GAT-123`, priority, labels, dan filter/pencarian. Tambahkan
Backlog serta sprint dasar, lalu activity/changelog dan notifikasi. Pertahankan
Board, List, Archive, workspace, task groups, assignment, jadwal, subtasks,
dan komentar yang sudah menjadi fondasi modul.

Kapabilitas lanjutan yang dapat dipertimbangkan setelah MVP: relasi antar-issue,
dashboard/laporan sprint, roadmap, lampiran, watchers, bulk edit, impor/ekspor,
template issue, automation, integrasi Git/CI, dan query bahasa khusus seperti
JQL. Filter terstruktur dan pencarian teks menjadi langkah awal yang lebih
sederhana.

Rincian fitur dan status tiap pekerjaan hanya dikelola pada
[checklist backlog](./gatra-project-implementation-tasks.md); daftar di proposal
ini menjelaskan sasaran produk, bukan checklist kedua.

## Data dan akses

Data utama tetap di database user pemilik:

- `tasks` — task/issue dan metadata pencarian;
- `task_groups` — status workflow yang sudah ada;
- `task_settings` — pengaturan workspace;
- `task_sprints`, `task_comments`, `task_activity`, `task_labels` — fitur baru.

Workspace, membership, dan undangan dikelola module `workspaces` di database
tenant owner. Setiap request memverifikasi user dari session, membaca owner ID
dari format `workspace_id` yang tervalidasi, lalu memeriksa workspace dan
membership kanonis di database owner. ID tersebut hanya locator, bukan bukti
otorisasi atau path file. Pencabutan membership harus langsung memblokir
request berikutnya. Database member boleh menyimpan referensi workspace
non-kanonis untuk daftar/navigation.

## Halaman dan API

- Semua halaman setelah login memakai prefix `/{username}`.
- Semua API memakai prefix `/{username}/api/...`; username path harus cocok
  dengan session dan bukan sumber autentikasi.
- Perluas halaman yang ada: `/{username}/tasks`.
- Simpan workspace aktif di URL, misalnya
  `/{username}/tasks?workspace={id}&view=board`. API tetap memakai
  `workspace_id` sebagai scope request.
- Pertahankan API `/{username}/api/tasks` yang ada; tambah `workspace_id`
  sebagai scope wajib untuk operasi workspace. Sprint, komentar, dan activity
  juga berada di bawah `/{username}/api/tasks/...`.
- Lifecycle workspace dan membership tetap memakai module `workspaces`.

## Urutan implementasi

Urutan, dependensi, kriteria penerimaan, dan status kemajuan dikelola pada
[checklist backlog](./gatra-project-implementation-tasks.md). Jangan membuat
checklist implementasi terpisah di dokumen proposal ini.

## Batas keamanan dan validasi

- Semua operasi task memeriksa membership/role dan memfilter `workspace_id`.
- Format `workspace_id` divalidasi sebelum membuka tenant; isinya tidak pernah
  dianggap sebagai otorisasi.
- Assignment hanya ke member aktif workspace.
- Counter issue dan perubahan task/activity harus atomik dalam database user.
- Notifikasi lintas control/user database dikirim secara idempotent melalui
  job/outbox.
- Uji isolasi workspace, role, idempotensi inisialisasi schema collection, dan
  username-prefixed routes. Pertahankan tes regresi Board/Archive, subtasks,
  komentar, serta task groups; tambahkan tes untuk metadata issue, filter,
  sprint, activity, dan notifikasi sesuai tahap implementasinya.
- Jalankan `make lint`, `make test`, serta test frontend modul `tasks`.
