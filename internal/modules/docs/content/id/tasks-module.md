---
title: Modul Tasks
description: Papan Kanban, daftar, arsip, grup status, assignment, dan retensi arsip per workspace.
section: Fitur
order: 1
---

## Ringkasan

`tasks` adalah modul bawaan di `internal/modules/tasks/` yang menyediakan
pengelolaan tugas. Modul ini memiliki halaman privat di `/{username}/tasks`, menu **Tugas**
di `/app` dengan submenu Kanban, Daftar, dan Arsip, serta API JSON di
`/{username}/api/tasks`.

Setiap tugas berada dalam satu workspace. Modul tasks bergantung pada
[modul Workspaces](workspaces-module) untuk batas data, peran, dan daftar anggota
yang dapat ditugaskan.

## Tampilan

Halaman `/tasks` adalah SPA yang memilih tampilan lewat query string `view`:

- **Kanban** (`view=board`, bawaan): setiap grup status menjadi kolom. Tugas dapat
  dibuat di kolom tertentu, dipindahkan antar-grup, dan diurutkan ulang.
- **Daftar** (`view=list`): tugas dikelompokkan menurut grup status dengan aksi
  yang sama seperti papan.
- **Arsip** (`view=archive`): tugas selesai yang sudah diarsipkan. Di sini tugas
  dapat dipulihkan atau dihapus permanen.
- **Backlog** (`view=backlog`): tugas aktif yang belum masuk sprint. Tugas
  berpindah kembali ke backlog menjadi `Belum dikerjakan` dan statusnya tidak
  dapat diubah sampai dimasukkan ke sprint.

Tab tampilan mendukung navigasi panah kiri/kanan serta atribut `role="tab"` dan
`aria-selected`. Pada tampilan arsip, kontrol retensi ditampilkan sebaris dengan
tab di ujung kanan.

## Workspace aktif

- Halaman membaca workspace aktif dari `?workspace=<id>`.
- Bila parameter tidak ada, halaman memakai workspace terakhir yang dipilih
  (disimpan di `localStorage`) atau workspace personal.
- Bila workspace yang diminta tidak dapat diakses, halaman menampilkan
  peringatan lalu beralih ke workspace personal.
- Pil workspace di header aplikasi menampilkan semua workspace yang dapat
  diakses dan memindahkan workspace aktif langsung dari header.
- Pembuatan dan pengelolaan workspace tetap berada di `/workspaces`, bukan di
  halaman tugas.

## Data tugas

| Field | Keterangan |
| --- | --- |
| `title` | Wajib; di-trim sebelum disimpan. |
| `details` | Opsional. |
| `status` | ID grup status pada workspace tersebut. |
| `position` | Urutan tugas di dalam grup. |
| `assignee` | Maksimal satu anggota workspace; nullable. |
| `assigned_by` | Anggota yang terakhir menetapkan assignee; diambil dari sesi. |
| `assigned_at` | Waktu assignment terakhir. |
| `created_by` | Pembuat tugas; tidak berubah saat assignment berubah. |
| `completed_at` | Diisi saat tugas masuk grup `done` dan dikosongkan saat keluar. |
| `archived_at` | Diisi saat tugas diarsipkan; `NULL` untuk tugas aktif. |

`owner_id` lama dipertahankan untuk kompatibilitas migrasi, tetapi otorisasi
selalu memakai keanggotaan workspace.

## Grup status

- Setiap workspace memiliki grup bawaan `todo`, `in_progress`, dan `done`.
- Grup `done` menandai tugas selesai dan menjadi syarat arsip manual.
- Grup kustom dapat dibuat, diganti nama, diurutkan ulang, dan dihapus.
- Nama grup wajib, maksimal 40 karakter, dan tidak boleh duplikat tanpa peduli
  huruf besar/kecil.
- Satu workspace maksimal memiliki 12 grup.
- Grup bawaan tidak dapat dihapus, dan grup hanya dapat dihapus bila kosong.
- Hanya owner workspace yang dapat mengelola grup.

## Assignment

- Assignee harus anggota aktif workspace yang sama.
- Mengosongkan `assignee_id` juga mengosongkan `assigned_by_id` dan
  `assigned_at`.
- Menetapkan assignee baru selalu mencatat pemberi dari sesi, bukan dari body
  request.
- Anggota yang dikeluarkan dari workspace otomatis dilepas dari assignment.

## Arsip

- Arsip manual hanya berlaku untuk tugas pada grup `done`.
- Retensi arsip disimpan per workspace pada `task_settings.archive_after_days`,
  dengan nilai bawaan 7 hari dan minimal 1 hari.
- Hanya owner workspace yang dapat mengubah retensi.
- Tugas `done` yang melewati retensi diarsipkan otomatis oleh pekerjaan latar
  belakang.
- Memulihkan tugas menghapus `archived_at`. Menghapus tugas dari arsip
  menghapusnya permanen.

## Izin

- **Owner** dapat mengelola grup, mengubah retensi arsip, dan menghapus tugas
  siapa pun.
- **Member** dapat membaca semua tugas workspace, membuat tugas, memperbarui
  judul/detail/status/posisi/assignment, mengarsipkan atau memulihkan tugas, dan
  menghapus tugas yang ia buat sendiri.
- Pengguna tanpa keanggotaan workspace tidak dapat melihat atau mengubah tugas
  di dalamnya.

## API

| Method | Path | Fungsi |
| --- | --- | --- |
| `GET` | `/{username}/api/tasks` | Daftar tugas pada workspace aktif. |
| `POST` | `/{username}/api/tasks` | Membuat tugas. |
| `PATCH` | `/{username}/api/tasks/{id}` | Memperbarui tugas. |
| `DELETE` | `/{username}/api/tasks/{id}` | Menghapus tugas. |
| `POST` | `/{username}/api/tasks/{id}/archive` | Mengarsipkan tugas `done`. |
| `POST` | `/{username}/api/tasks/{id}/restore` | Memulihkan tugas terarsip. |
| `GET` | `/{username}/api/tasks/archived` | Daftar tugas terarsip. |
| `GET` | `/{username}/api/tasks/settings` | Membaca retensi arsip workspace. |
| `PATCH` | `/{username}/api/tasks/settings` | Mengubah retensi arsip (owner). |
| `GET` | `/{username}/api/tasks/groups` | Daftar grup status. |
| `POST` | `/{username}/api/tasks/groups` | Membuat grup status (owner). |
| `PATCH` | `/{username}/api/tasks/groups/{id}` | Mengganti nama atau urutan grup (owner). |
| `DELETE` | `/{username}/api/tasks/groups/{id}` | Menghapus grup kosong (owner). |
| `GET/POST/PATCH/DELETE` | `/{username}/api/tasks/{task_id}/comments` | Membaca atau mengelola komentar dan utas balasan. |
| `POST/GET` | `/{username}/api/tasks/attachments/{workspace_id}/{attachment_id}/{filename}` | Mengunggah atau mengunduh lampiran workspace. |

Rute halaman `/tasks` memakai `AccessPublic` agar pengunjung tanpa sesi dapat
dialihkan ke `/login`; seluruh endpoint API memerlukan sesi.

## Data

| Koleksi | Field utama | Fungsi |
| --- | --- | --- |
| `task_items` | `workspace_id`, `owner_id`, `created_by_id`, `title`, `details`, `status`, `position`, `assignee_id`, `assigned_by_id`, `assigned_at`, `started_at`, `due_date`, `completed_at`, `archived_at`, `is_archived`, `created_at`, `updated_at` | Tugas per workspace. |
| `task_groups_v2` | `workspace_id`, `owner_id`, `name`, `position`, `is_done`, `is_default`, `created_at`, `updated_at` | Grup status milik workspace. |
| `task_settings_v2` | `workspace_id`, `archive_after_days`, `updated_at` | Retensi arsip per workspace. |

Pada jalur request normal, handler menentukan pemilik workspace lalu membuka
database tenant milik pemilik itu untuk menyimpan dan membaca koleksi Tasks di
atas. Karena itu, anggota workspace bersama mengakses data Tasks di database
tenant pemilik workspace, bukan database tenant masing-masing anggota.
`tasks.Register` juga memberikan database utama kepada handler untuk lookup
akun; antrean job Tasks juga menggunakan database utama. Service awal yang
dibuat dengan database utama menjadi fallback bila handler dibuat tanpa
`TenantDatabaseResolver`.

## Pekerjaan latar belakang

Pekerjaan rumah tangga arsip berjalan lewat job `tasks.maintenance`, yang
dijadwalkan setiap 24 jam sebagai `tasks.daily_maintenance`. Job ini mengarsipkan
tugas `done` yang melewati retensi workspace dan membersihkan antrean job lama.
Pola registrasinya sama dengan yang dijelaskan di
[Contoh penggunaan di modul](module-usage).

## Terkait

- [Modul Workspaces](workspaces-module) — batas data dan anggota workspace.
- [Modul](modules) — struktur, registrasi, dan konvensi modul.
