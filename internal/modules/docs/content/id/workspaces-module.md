---
title: Modul Workspaces
description: Workspace pribadi dan bersama, anggota, peran, serta undangan kolaborasi.
section: Fitur
order: 2
---

## Ringkasan

`workspaces` adalah modul bawaan di `internal/modules/workspaces/` yang menjadi
batas data kolaboratif bagi fitur lain. Modul Tasks memakai workspace untuk
membatasi tugas, grup status, pengaturan arsip, dan anggota yang dapat ditugaskan.

- Halaman mandiri: `/workspaces` (SPA) dengan menu **Workspace** di `/app`.
- API JSON: `/{username}/api/workspaces` dan
  `/{username}/api/workspace-invitations`.
- Registrasi: `framework.RegisterModuleNamed("workspaces", Register)`, diikuti
  blank import di `internal/framework/builtins/modules.go`.

## Arah dependensi

Tasks bergantung pada workspaces; workspaces tidak mengimpor tasks. Saat sebuah
workspace dihapus, modul workspaces membersihkan baris `tasks`, `task_groups`,
dan `task_settings` lewat SQL dengan pengecekan keberadaan tabel. Dengan begitu
workspaces tetap dapat dipakai tanpa modul tasks.

## Jenis workspace

| Jenis | Pembuatan | Aturan |
| --- | --- | --- |
| `personal` | Otomatis saat akun membutuhkan workspace pertama | Satu owner; tidak dapat diundang, dibagikan, ditinggalkan, atau dihapus. |
| `shared` | Dibuat pengguna dari `/workspaces` | Nama wajib setelah trim dan maksimal 80 karakter; owner dapat mengganti nama, menghapus, dan mengundang anggota. |

Daftar workspace selalu memastikan workspace personal sudah ada, sehingga klien
tidak perlu membuatnya sendiri. Nama workspace bersama boleh sama antar
workspace karena batas datanya tetap ID.

## Peran dan izin

- **Owner** dapat mengganti nama dan menghapus workspace bersama, mengelola
  undangan, mengeluarkan anggota, memindahkan kepemilikan, serta mengubah
  pengaturan arsip Tasks.
- **Member** dapat membaca tugas dan anggota, membuat serta memperbarui tugas,
  mengubah status/posisi/assignment, mengarsipkan atau memulihkan tugas, dan
  menghapus tugas yang ia buat sendiri.
- Hanya owner yang dapat mengelola keanggotaan dan undangan. Owner tidak dapat
  keluar atau dikeluarkan sebelum kepemilikannya dipindahkan.

## Anggota

- `GET /{username}/api/workspaces/{id}/members` mengembalikan anggota aktif; owner berada
  di urutan pertama.
- `POST /{username}/api/workspaces/{id}/members/{user_id}/remove` mengeluarkan anggota
  (khusus owner).
- `DELETE /{username}/api/workspaces/{id}/members/me` membuat member keluar dari workspace
  bersama.
- Anggota yang dikeluarkan langsung kehilangan akses. Assignment tugas kepada
  anggota tersebut dibersihkan secara atomik, sedangkan tugasnya tetap ada.
- Workspace personal tidak memiliki aksi keanggotaan; seluruh endpoint
  membership dan undangan ditolak untuk workspace ini.

## Undangan

- Owner mengundang lewat alamat email; tidak ada endpoint untuk menelusuri
  direktori akun.
- Email dinormalisasi agar pencocokan tidak peka huruf besar/kecil.
- Token undangan dibuat acak, disimpan sebagai hash, dan hanya dikembalikan
  sekali saat undangan dibuat atau dikirim ulang.
- Undangan berlaku 7 hari, sekali pakai, dan berstatus `pending`, `accepted`,
  `revoked`, atau `expired`.
- Undangan pending ke alamat yang sama diganti dengan token baru. Pengiriman
  ulang tunduk pada jeda satu menit agar token tidak terus berputar.
- Penerima harus login dengan email yang cocok. Pratinjau undangan memakai token
  pada query string, sedangkan penerimaan mengirim token pada body JSON.
- Undangan tidak memberi akses apa pun sebelum diterima.

## Transfer kepemilikan

`POST /{username}/api/workspaces/{id}/transfer-ownership` memindahkan peran owner ke anggota
lain dari workspace bersama. Setelah transfer, owner lama menjadi member. Aksi
ini diperlukan sebelum owner dapat keluar dari workspace.

## API

| Method | Path | Fungsi |
| --- | --- | --- |
| `GET` | `/{username}/api/workspaces` | Daftar workspace yang dapat diakses. |
| `POST` | `/{username}/api/workspaces` | Membuat workspace bersama. |
| `GET` | `/{username}/api/workspaces/{id}` | Detail workspace. |
| `PATCH` | `/{username}/api/workspaces/{id}` | Mengganti nama workspace (owner). |
| `DELETE` | `/{username}/api/workspaces/{id}` | Menghapus workspace bersama beserta datanya (owner). |
| `GET` | `/{username}/api/workspaces/{id}/members` | Daftar anggota workspace. |
| `POST` | `/{username}/api/workspaces/{id}/members/{user_id}/remove` | Mengeluarkan anggota (owner). |
| `DELETE` | `/{username}/api/workspaces/{id}/members/me` | Keluar dari workspace bersama (member). |
| `GET` | `/{username}/api/workspaces/{id}/invitations` | Daftar undangan pending (owner). |
| `POST` | `/{username}/api/workspaces/{id}/invitations` | Mengirim undangan baru (owner). |
| `POST` | `/{username}/api/workspaces/{id}/invitations/{invitation_id}/resend` | Mengirim ulang undangan dengan token baru (owner). |
| `DELETE` | `/{username}/api/workspaces/{id}/invitations/{invitation_id}` | Membatalkan undangan pending (owner). |
| `POST` | `/{username}/api/workspaces/{id}/transfer-ownership` | Memindahkan kepemilikan (owner). |
| `GET` | `/{username}/api/workspace-invitations/{id}?token=...` | Pratinjau undangan untuk penerima. |
| `POST` | `/{username}/api/workspace-invitations/{id}/accept` | Menerima undangan dengan token di body. |

Semua endpoint API memerlukan sesi. Route halaman sengaja `AccessPublic` agar
`/workspaces` dapat mengalihkan pengunjung tanpa sesi ke `/login`.

## Data

| Tabel | Kolom utama | Fungsi |
| --- | --- | --- |
| `workspaces` | `id`, `name`, `type`, `created_by_id`, `created_at`, `updated_at` | Batas data kolaboratif. |
| `workspace_members` | `workspace_id`, `user_id`, `role`, `joined_at` | Keanggotaan dan peran. |
| `workspace_invitations` | `id`, `workspace_id`, `email`, `invited_by_id`, `token_hash`, `status`, `expires_at`, `created_at` | Undangan pending dan riwayatnya. |

Tabel task tidak dikelola modul ini; modul workspaces hanya membersihkannya saat
workspace dihapus.

## Antarmuka

Halaman `/workspaces` menampilkan daftar workspace yang ringkas. Pengguna dapat
membuat workspace bersama dalam satu baris, membuka pengelolaan anggota untuk
workspace bersama, atau membuka Tasks pada workspace tersebut. Workspace personal
ditandai terkunci.

Modul ini juga menyediakan `WorkspacePills` untuk header aplikasi. Pil tersebut
menampilkan seluruh workspace yang dapat diakses—workspace personal memakai label
terjemahan, workspace bersama memakai namanya—dan memindahkan workspace aktif
langsung dari header.

## Terkait

- [Modul Tasks](tasks-module) — pemakai utama workspace.
- [Modul](modules) — struktur, registrasi, dan konvensi modul.
