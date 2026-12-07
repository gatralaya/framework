# Proposal: Workspace dan Assignment Tugas

**Status:** Proposal — menunggu persetujuan
**Cakupan:** workspace, anggota/undangan, akses Tasks, penanggung jawab task, API, dan avatar di kartu task
**Keputusan pengguna:** assignment ke kolaborator, serta menyimpan dan menampilkan `assigned_by`

## 1. Ringkasan

Tasks mendapatkan konsep workspace sebagai batas bersama untuk task, grup status, dan anggota. Setiap akun memiliki workspace pribadi untuk data yang sudah ada, dan pengguna dapat membuat workspace tambahan serta mengundang anggota. Setiap task dapat memiliki satu assignee dari anggota workspace tersebut.

Kartu task menampilkan avatar assignee; detail task menjelaskan siapa yang menugaskan dan kapan assignment dibuat. Penerima undangan harus menerima undangan sebelum dapat melihat data workspace. API mengambil identitas pemberi assignment dari sesi, bukan dari body request.

## 2. Kondisi sistem saat ini

- Tasks bersifat privat per akun dan difilter memakai `tasks.owner_id`.
- Grup/status tugas juga dimiliki per akun.
- Belum ada konsep workspace, tim, anggota, atau kolaborator.
- Akun pengguna memiliki ID dan email. Tidak ada endpoint direktori anggota.

Karena itu, menambahkan `assignee_id` saja belum cukup: penerima assignment tidak dapat melihat task, dan grup/status kustom milik pembuat belum tentu tersedia bagi penerima. Workspace menjadi batas akses dan ruang lingkup grup bersama. Mencari semua akun terdaftar untuk dropdown juga tidak tepat karena membuka direktori global tanpa batas akses yang ada.

Proposal ini memperluas asumsi di [speks grup kustom](../tasks-custom-groups/custom-groups.md): grup yang sekarang berscope per pengguna akan menjadi berscope workspace, dengan migrasi seluruh grup lama ke personal workspace pemiliknya.

## 3. Model workspace

### Siklus hidup

- Setiap akun memiliki satu workspace pribadi yang dibuat otomatis. Workspace ini menjadi tujuan migrasi task lama, hanya dapat diakses pemilik, tidak dapat diundang anggotanya, dan tidak dapat dihapus.
- Pengguna dapat membuat workspace bersama tambahan dengan nama wajib 1–80 karakter setelah trim; nama boleh sama di workspace berbeda. Pengguna menjadi owner workspace tersebut dan mendapat grup serta pengaturan arsip default.
- Semua task dalam satu workspace terlihat oleh seluruh anggota aktif workspace. Mengundang anggota ke workspace yang sudah berisi task berarti membagikan task dan grup di dalamnya; UI harus meminta konfirmasi sebelum mengirim undangan pertama.
- Workspace bersama dapat dihapus oleh owner setelah konfirmasi. Penghapusan menghapus task, grup, pengaturan, undangan, dan keanggotaan workspace tersebut; tidak menghapus akun anggota, workspace pribadi, atau workspace lain.
- Untuk memindahkan task antar-workspace, MVP tidak menyediakan pemindahan massal. Pengguna dapat membuat task baru di workspace tujuan; pemindahan terkontrol dapat menjadi fitur terpisah.

### Model data

| Tabel | Kolom utama | Fungsi |
|---|---|---|
| `workspaces` | `id`, `name`, `type`, `created_by_id`, `created_at`, `updated_at` | Batas data Tasks; `type` bernilai `personal` atau `shared` |
| `workspace_members` | `workspace_id`, `user_id`, `role`, `joined_at` | Keanggotaan; primary key gabungan workspace/user |
| `workspace_invitations` | `id`, `workspace_id`, `email`, `invited_by_id`, `token_hash`, `status`, `expires_at`, `created_at` | Undangan pending dan penerima yang dituju |

`role` MVP hanya memiliki `owner` dan `member`. Setiap workspace memiliki tepat satu owner. Owner adalah anggota; perubahan owner shared workspace hanya melalui aksi transfer ownership. Setiap akun memiliki tepat satu workspace `personal`; hanya workspace `shared` yang menerima anggota tambahan.

Pengguna dapat menjadi anggota beberapa workspace. Email undangan dinormalisasi untuk perbandingan case-insensitive. Simpan hash token undangan, bukan token mentah. Undangan berlaku 7 hari, sekali pakai, dan memiliki status `pending`, `accepted`, `revoked`, atau `expired`.

### Peran dan izin

- **Owner:** membaca dan mengelola seluruh task; mengelola anggota, undangan, grup status, pengaturan arsip, nama workspace, dan transfer ownership; menghapus task siapa pun.
- **Member:** membaca task dan anggota workspace; membuat task; memperbarui detail, status, posisi, serta assignment task; mengarsipkan/memulihkan task; menghapus task yang dibuatnya sendiri.
- Kedua role dapat menjadi assignee.
- Hanya owner dapat mengeluarkan anggota. Member dapat keluar dari workspace bersama; owner tidak dapat keluar atau dihapus sebelum ownership dipindahkan.
- Pengguna yang dikeluarkan langsung kehilangan akses, termasuk bila sebelumnya assignee. Task tetap ada dan assignment kepada anggota yang dikeluarkan dibersihkan.
- Workspace personal hanya memiliki owner tunggal dan seluruh aksi membership/invitation dinonaktifkan.

### Undangan anggota

- Owner mengirim undangan ke alamat email, tanpa endpoint untuk mencari atau menelusuri akun.
- Undangan dapat dikirim walau penerima belum punya akun. Tautan mengarahkan penerima untuk login/daftar melalui autentikasi email yang ada, lalu menerima undangan dengan sesi yang email terverifikasinya cocok.
- Tautan email membawa ID undangan dan token rahasia; endpoint penerimaan menerima token di body dan memverifikasi hash-nya bersama kecocokan email sesi.
- Undangan belum memberi akses apa pun sebelum diterima. Halaman penerimaan menampilkan nama workspace dan inviter sebelum meminta konfirmasi.
- Owner dapat melihat undangan pending, mengirim ulang (menerbitkan token baru), atau membatalkannya.
- Menolak undangan eksplisit tidak wajib untuk MVP; penerima dapat membiarkannya kedaluwarsa.
- Undangan duplikat yang masih pending ke alamat yang sama dalam workspace yang sama ditolak atau menggantikan undangan lama dengan token baru.

## 4. Data Tasks dalam workspace

- `tasks` menjadi milik workspace melalui `workspace_id`; tambahkan `created_by_id` untuk mempertahankan identitas pembuat task.
- `owner_id` tidak lagi menjadi batas otorisasi task setelah migrasi. Jika dipertahankan sementara untuk kompatibilitas migrasi, semua query baru tetap harus memakai workspace membership.
- `task_groups` menjadi milik workspace, sehingga Board, List, dan status kustom sama untuk semua anggota workspace.
- `task_settings` menjadi milik workspace agar kebijakan arsip konsisten bagi task bersama.
- ID grup/status dan seluruh hubungan task ke grup tetap stabil saat migrasi.
- Seluruh task dalam workspace dapat ditugaskan ke anggota workspace yang sama; task pribadi tidak dapat ditugaskan ke akun di luar workspace.

## 5. Terminologi dan data assignment

- **Assignee** (`assignee`): akun anggota workspace yang bertanggung jawab; nullable, maksimal satu untuk MVP.
- **Assigned by** (`assigned_by`): akun yang terakhir menetapkan atau mengganti assignee.
- **Assigned at** (`assigned_at`): waktu assignment terakhir dibuat.
- **Task creator** (`created_by_id`): akun yang membuat task. Tidak berubah saat assignment berubah.
- **Workspace owner**: role pada keanggotaan workspace, bukan assignee dan bukan otomatis pembuat semua task.

Usulan kolom assignment pada `tasks`:

| Kolom | Tipe | Fungsi |
|---|---|---|
| `assignee_id` | TEXT NULL | Akun anggota workspace yang bertanggung jawab |
| `assigned_by_id` | TEXT NULL | Akun sesi yang menetapkan assignee terakhir |
| `assigned_at` | TEXT NULL | Waktu perubahan assignment terakhir |

`assigned_by_id` dan `assigned_at` diperbarui setiap kali task ditugaskan atau dialihkan. Saat task di-unassign atau anggota assignee dikeluarkan, ketiganya dikosongkan. MVP menyimpan assignment terkini, bukan riwayat audit semua perubahan.

Identitas pengguna pada response hanya boleh disertakan bagi pemanggil yang sudah lolos otorisasi task/workspace.

## 6. Perilaku UI

### Pemilih workspace

- Tampilkan pemilih workspace pada halaman Tasks dan gunakan pilihan terakhir sebagai default.
- Simpan workspace aktif pada URL (misalnya `?workspace=<id>&view=board`) agar direct load, refresh, dan navigasi Back/Forward konsisten.
- Semua tampilan Board, List, Archive, grup, dan pengaturan arsip mengikuti workspace aktif.
- Jika workspace dari URL tidak dapat diakses, tampilkan error akses dan arahkan pengguna ke workspace yang tersedia; jangan jatuh diam-diam ke workspace lain.
- Sediakan aksi buat workspace dan halaman/modal pengaturan anggota hanya bagi owner.
- Saat mengundang ke workspace yang telah memiliki task, konfirmasi bahwa semua task dan grup workspace akan dapat dilihat anggota yang menerima undangan.

### Pengelolaan anggota

- Owner dapat mengundang lewat email, melihat status undangan, membatalkan undangan, mengeluarkan member, dan mentransfer ownership.
- Anggota dapat melihat daftar anggota, tetapi tidak dapat mengelola keanggotaan.
- Penerima membuka tautan undangan, masuk dengan email yang sama, lalu melihat workspace setelah penerimaan berhasil.

### Kartu Board dan List

- Tampilkan avatar assignee bila ada; task tanpa assignee tidak menampilkan avatar placeholder.
- Avatar memiliki label aksesibel yang mengidentifikasi assignee. Bila email digunakan sebagai identitas yang tersedia, gunakan email pada label/tooltip; jangan mengandalkan inisial saja.
- Avatar tersedia pada kartu Board dan baris List.
- Avatar bukan satu-satunya cara mengelola assignment; aksi assign/unassign juga tersedia dari kontrol aksesibel di detail task.

### Detail task

- Tampilkan assignee saat ini dan kontrol untuk memilih anggota workspace, mengganti assignee, atau menghapus assignment.
- Tampilkan “Assigned by …” dan waktu penugasan untuk assignment aktif.
- Tampilkan loading, error, empty, dan busy state saat workspace, daftar anggota, undangan, atau perubahan assignment dimuat.
- Assignment hanya dianggap sukses setelah API mengonfirmasi; kegagalan harus terlihat dan tidak meninggalkan state UI yang salah.

## 7. Kontrak API

### Workspace

Semua endpoint privat dan memverifikasi keanggotaan/role pada server.

| Method | Path | Fungsi |
|---|---|---|
| `GET` | `/api/workspaces` | Daftar workspace yang diikuti pemanggil beserta role |
| `POST` | `/api/workspaces` | Membuat workspace bertipe `shared`; pemanggil menjadi owner |
| `GET` | `/api/workspaces/{id}` | Detail workspace yang dapat diakses |
| `PATCH` | `/api/workspaces/{id}` | Owner mengganti nama |
| `DELETE` | `/api/workspaces/{id}` | Owner menghapus workspace setelah konfirmasi |
| `GET` | `/api/workspaces/{id}/members` | Daftar anggota workspace untuk UI dan assignment |
| `POST` | `/api/workspaces/{id}/invitations` | Owner mengundang email |
| `GET` | `/api/workspaces/{id}/invitations` | Owner melihat undangan pending |
| `DELETE` | `/api/workspaces/{id}/invitations/{invitation_id}` | Owner membatalkan undangan |
| `POST` | `/api/workspace-invitations/{id}/accept` | Penerima menerima undangan dengan `{ "token": "..." }`; email sesi harus cocok |
| `POST` | `/api/workspaces/{id}/members/{user_id}/remove` | Owner mengeluarkan anggota |
| `DELETE` | `/api/workspaces/{id}/members/me` | Member keluar dari workspace bersama |
| `POST` | `/api/workspaces/{id}/transfer-ownership` | Owner mentransfer role owner ke anggota |

Invite response tidak mengungkap apakah email terdaftar. Endpoint anggota hanya dapat diakses anggota aktif workspace; data minimum yang dikembalikan adalah `id`, `email`, dan `role`.

### Tasks dan groups

Klien baru mengirim `workspace_id` untuk list (query), create (body), groups, dan archive settings. Untuk update/delete/archive task yang memakai ID task, server menemukan workspace task lalu memeriksa membership dan role; bila body juga mengirim `workspace_id`, nilainya harus cocok.

- `GET /api/tasks?workspace_id=...` hanya mengembalikan task workspace tersebut.
- `POST /api/tasks` menerima `workspace_id` dan `assignee_id` opsional.
- `workspace_id` wajib merujuk workspace yang dapat diakses pemanggil; task baru menyimpan ID user sesi sebagai `created_by_id`.
- Owner tetap dapat membuat/mengelola task, group, dan settings di workspace personal; operasi membership dan invitation pada workspace personal selalu ditolak.
- `PATCH /api/tasks/{id}` memvalidasi workspace dan izin pada task yang ditemukan dari ID.
- API groups, archive, dan archive settings yang ada menerima `workspace_id` dan mengikuti role workspace.
- Request lama tanpa `workspace_id` hanya dapat dipetakan ke personal workspace pemanggil selama masa transisi; tidak pernah memilih workspace bersama secara implisit.

### Assignment

Daftar anggota pada `GET /api/workspaces/{id}/members` menjadi sumber pilihan assignee, sehingga tidak ada endpoint direktori global.

- `POST /api/tasks` menerima `assignee_id` opsional.
- `PATCH /api/tasks/{id}` menerima `{ "assignee_id": "user-id" }`.
- Unassign memakai `{ "assignee_id": null }`.
- ID assignee harus anggota aktif dalam workspace task.
- `assigned_by_id` dan `assigned_at` tidak diterima dari klien; server mengisinya dari sesi dan waktu server.

### Membaca task dan workspace

Response list memuat metadata workspace dan groups; response task membawa identitas assignment:

```json
{
  "workspace_id": "workspace-id",
  "created_by": { "id": "creator-id", "email": "creator@example.com" },
  "assignee": { "id": "user-id", "email": "member@example.com" },
  "assigned_by": { "id": "actor-id", "email": "owner@example.com" },
  "assigned_at": "2026-12-07T03:00:00Z"
}
```

Assignment bernilai `null` bila task tidak sedang ditugaskan. Response list menggabungkan identitas assignee dan pemberi assignment secara batch, bukan membuat satu query/API request per kartu. Daftar anggota tetap diambil melalui endpoint anggota. Informasi task, workspace, dan anggota hanya dikembalikan setelah otorisasi berhasil.

## 8. Validasi dan keamanan

- Semua endpoint tetap privat dan mengautentikasi sesi.
- Semua akses data dibatasi oleh keanggotaan aktif workspace, bukan ID yang dikirim klien saja.
- Role owner/member divalidasi pada setiap operasi administratif.
- Assignee harus anggota aktif workspace task ketika perubahan dilakukan. Di personal workspace, assignee hanya boleh pemilik personal workspace.
- Pengguna tidak dapat mengubah assignment task yang tidak dapat diaksesnya.
- Server mengisi `assigned_by_id` dan `created_by_id` dengan user ID sesi; attribution tidak dapat dipalsukan dari body.
- Jangan mengembalikan email assignee/assigner kepada pengguna yang tidak berhak membaca task.
- Undangan menggunakan token acak dengan entropi memadai, menyimpan hash saja, memiliki masa berlaku, dan hanya dapat dipakai sekali oleh sesi dengan email yang cocok.
- Rate limit dan cooldown berlaku untuk pengiriman undangan; error tidak membocorkan keberadaan akun.
- Saat member dihapus, akses dicabut segera dan assignment aktifnya dibersihkan dalam transaksi; task dan komentar/data lain tetap dipertahankan.
- Operasi update assignment dan attribution dilakukan atomik.
- Setiap query join/list task wajib membatasi workspace terlebih dahulu agar tidak terjadi kebocoran lintas workspace.

## 9. Migrasi dan kompatibilitas

Migrasi dilakukan bertahap dan idempoten:

1. Buat tabel workspace, membership, dan invitation.
2. Buat satu personal workspace bertipe `personal` dan membership `owner` untuk setiap akun yang sudah ada; pembuatan akun baru melakukan hal yang sama dalam transaksi onboarding.
3. Tambahkan `workspace_id` dan `created_by_id` ke task; backfill dari `owner_id` lama tanpa mengubah isi task.
4. Migrasikan grup dari scope `owner_id` ke workspace terkait, mempertahankan ID, nama, flag, urutan, dan waktu.
5. Migrasikan archive settings ke personal workspace pemilik.
6. Tambahkan kolom assignment nullable; semua task lama dimulai tanpa assignee.
7. Validasi jumlah task/grup/pengaturan sebelum menghapus kolom atau indeks legacy. Penghapusan kolom legacy hanya dilakukan pada migrasi terpisah setelah seluruh pemanggil API memakai workspace.

Tabel baru tidak boleh mengasumsikan urutan inisialisasi modul auth; referensi user tetap diverifikasi melalui repository dan transaksi aplikasi. Response menambah field workspace/assignment tanpa menghapus field lama selama masa transisi.

## 10. Pengujian

### Backend

- Setiap akun lama mendapat satu personal workspace dan owner membership; task, grup, dan pengaturan lama tetap utuh.
- Migrasi dapat dijalankan berulang tanpa membuat workspace duplikat.
- Create/list/update/delete workspace dan pembatasan role owner/member.
- Undangan email, penerimaan oleh email yang cocok, penolakan email yang tidak cocok, kedaluwarsa, pembatalan, penggunaan ulang token, dan undangan duplikat.
- Pengguna non-anggota tidak dapat membaca workspace, task, grup, anggota, atau undangan.
- Task lama terbaca dengan assignment `null`.
- Assign, reassign, dan unassign menyimpan state serta attribution server yang benar.
- Menolak assignee yang bukan anggota workspace dan membersihkan assignment saat anggota dikeluarkan.
- List mengembalikan identitas assignee dan pemberi assignment tanpa query per task.
- Semua endpoint Tasks/groups/archive/settings hanya mengembalikan data workspace yang diminta dan diotorisasi.

### Frontend

- Pemilih workspace, direct load/refresh, Back/Forward, dan workspace URL yang tak dapat diakses.
- Workspace baru dan empty state; undangan terkirim/pending/diterima/kedaluwarsa.
- Kontrol anggota hanya tersedia untuk owner; member tidak melihat aksi administratif.
- Avatar assignee tampil pada Board dan List, dan tidak tampil saat task belum ditugaskan.
- Kontrol aksesibel dapat memilih, mengganti, dan menghapus assignee.
- Detail menunjukkan pemberi dan waktu assignment.
- Error API tidak membuat assignment palsu di UI.
- Tes mencakup task tanpa assignee dan response dengan identitas pengguna.

### Integrasi

Karena perubahan memengaruhi autentikasi, membership, migrasi, dan akses data, wajib ada tes integrasi untuk lifecycle workspace serta anggota workspace membaca task yang ditugaskan dan ditolak saat bukan anggota. E2E mencakup pembuatan workspace, undangan dan penerimaan, assignment, tampilan avatar, dan pencabutan akses.

## 11. Keputusan sebelum implementasi

1. **Workspace pribadi:** rekomendasi satu workspace pribadi otomatis per akun lama/baru, privat permanen; workspace bersama dibuat eksplisit.
2. **Role member:** rekomendasi member dapat membaca/membuat/mengubah/assign/mengarsipkan task, tetapi hanya menghapus task yang dibuatnya sendiri.
3. **Undangan:** rekomendasi boleh ditujukan ke email yang belum terdaftar; penerima login/daftar dengan email tersebut sebelum menerima.
4. **Konfirmasi berbagi:** rekomendasi konfirmasi eksplisit kepada owner sebelum undangan pertama pada workspace berisi data dikirim, dan menampilkan nama workspace serta inviter kepada penerima sebelum menerima.
5. **Tampilan assigned by:** rekomendasi tampil di detail task, sementara kartu hanya menampilkan avatar assignee agar tetap ringkas.
6. **Riwayat assignment:** rekomendasi MVP hanya menyimpan pemberi dan waktu assignment terkini; audit history penuh di luar cakupan.

## 12. Kriteria penerimaan

- Setiap pengguna memiliki workspace pribadi privat; workspace bersama dapat dibuat dan anggota dapat bergabung melalui undangan yang diterima.
- Task, grup, dan pengaturan memiliki scope workspace yang sama dan hanya dapat diakses anggota.
- Owner dan member memiliki izin sesuai matriks role pada proposal.
- Task dapat ditugaskan hanya kepada anggota aktif yang memang berhak mengaksesnya.
- Kartu Board dan List menampilkan avatar assignee yang benar.
- Detail menampilkan assignee, siapa yang terakhir menugaskan, dan kapan.
- Pengguna dapat mengganti atau menghapus assignment; server menetapkan attribution.
- Task lama tetap valid dan tidak memiliki assignee secara default.
- Tidak ada endpoint yang mengekspos direktori semua akun; undangan tidak membuka akses sebelum diterima.
- Operasi task, grup, dan workspace tetap menghormati batas akses di server.
- `make lint` dan `make test` lulus setelah implementasi.
