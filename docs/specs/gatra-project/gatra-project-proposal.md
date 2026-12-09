# Ringkasan Proposal: Gatra Project

**Status:** Proposal — menunggu persetujuan implementasi

Rincian struktur koleksi, routing, migrasi, dan pengujian ada di
[rancangan detail](./gatra-project-detail.md).
Status implementasi saat ini dibanding rancangan dirangkum di
[inventaris implementasi](./gatra-project-implementation-status.md).
Urutan pekerjaan dan dependensi ada di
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
- Persistence Tasks memakai `collectionstore`; tabel SQL Tasks yang ada menjadi
  sumber migrasi, bukan storage target.
- Task menjadi issue-like work item. Tidak ada collection `issues` terpisah.
- Topologi ini konsisten dengan database per tenant pada proposal
  collection-storage, karena satu user adalah satu tenant.

## Fitur MVP

- Memperluas task yang ada dengan issue type (`task`, `story`, `bug`, `epic`),
  key workspace seperti `GAT-123`, prioritas, assignee, due date, dan labels.
- Memakai task groups yang ada sebagai workflow status.
- Mempertahankan Board, List, Archive, dan perilaku arsip yang ada.
- Menambahkan Backlog dan sprint dasar: buat, mulai, tutup, dan kelola task.
- Menambahkan komentar, activity log, serta notifikasi dasar.
- Mendukung filter terstruktur; full-text search, automation, roadmap, dan
  integrasi Git ditunda.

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
  `/{username}/tasks?workspace_id={id}&view=board`.
- Pertahankan API `/{username}/api/tasks` yang ada; tambah `workspace_id`
  sebagai scope wajib untuk operasi workspace. Sprint, komentar, dan activity
  juga berada di bawah `/{username}/api/tasks/...`.
- Lifecycle workspace dan membership tetap memakai module `workspaces`.

## Urutan implementasi

1. Pastikan `workspace_id` dapat me-resolve tenant owner dan authorization
   memeriksa membership kanonis di database owner.
2. Selesaikan collection store serta migrasi data Tasks dalam database per-user.
3. Tambahkan workspace scoping dan metadata issue pada `tasks`; pertahankan
   Board, Archive, dan task groups.
4. Tambahkan sprint, komentar, activity, lalu notifikasi.
5. Migrasikan dan verifikasi data; jangan membuat database per workspace.

## Batas keamanan dan validasi

- Semua operasi task memeriksa membership/role dan memfilter `workspace_id`.
- Format `workspace_id` divalidasi sebelum membuka tenant; isinya tidak pernah
  dianggap sebagai otorisasi.
- Assignment hanya ke member aktif workspace.
- Counter issue dan perubahan task/activity harus atomik dalam database user.
- Notifikasi lintas control/user database dikirim secara idempotent melalui
  job/outbox.
- Uji isolasi workspace, role, migration idempotency, Board/Archive, sprint,
  dan username-prefixed routes. Jalankan `make lint`, `make test`, serta test
  frontend modul `tasks`.
