# Rancangan Detail: Gatra Project

**Status:** Rancangan untuk ditinjau; skema di bawah ini usulan implementasi.

Dokumen ini merinci [ringkasan proposal](./gatra-project-proposal.md), terutama
struktur koleksi, indeks, routing, dan migrasi. Implementasi tetap memperluas
`internal/modules/tasks/`; dokumen ini tidak mengusulkan module task/issue baru.
Untuk membandingkan rancangan dengan kode yang sudah ada, lihat
[inventaris implementasi](./gatra-project-implementation-status.md).
Urutan pengerjaan dan prasyarat tugas tercantum di
[backlog implementasi](./gatra-project-implementation-tasks.md).

## 1. Keputusan dan batas rancangan

- Tenant adalah user. Satu user memiliki satu database SQLite.
- Satu workspace dimiliki satu user dan dapat memiliki banyak anggota.
- Workspace, membership, undangan, dan task kanonis berada di database tenant
  pemilik workspace. Tidak ada workspace directory kanonis di control database.
- `workspace_id` memakai format berversi yang memuat owner user ID dan ID acak
  workspace. Owner ID adalah locator untuk menemukan tenant, bukan bukti akses.
- Tenant member boleh menyimpan `workspace_refs` untuk menemukan workspace
  bersama. Referensi itu hanya proyeksi navigasi; membership kanonis tetap
  diperiksa di database tenant owner.
- Seluruh koleksi bisnis di database owner memakai `workspace_id`. Tidak ada
  database per workspace.
- Server mem-parse dan memvalidasi format `workspace_id`, memverifikasi owner
  ID terhadap koleksi users di control DB, lalu membuka tenant melalui resolver.
  Jangan membentuk path file dari input request.
- Koleksi Tasks dan workspace pada rancangan ini diimplementasikan menggunakan
  framework `collectionstore`. Tabel SQL Tasks/Workspaces yang ada adalah
  sumber migrasi; jangan menambah jalur persistence SQL baru untuk fitur ini.
- Perubahan skema dan nama field di bawah harus diverifikasi terhadap koleksi
  `collectionstore` yang tersedia sebelum implementasi.

## 2. Aturan umum collection store

- Koleksi dibuat idempoten saat inisialisasi database melalui `EnsureCollection`.
  Ketidakcocokan skema harus menjadi error yang terlihat; jangan mengubah skema
  diam-diam.
- Gunakan metadata untuk field yang perlu difilter, diurutkan, divalidasi tipe,
  atau diberi indeks. Simpan teks panjang dan struktur fleksibel di payload
  JSON.
- Tipe metadata yang dipakai: `text`, `integer`, `number`, `boolean`, dan
  `datetime`. `datetime` diserialisasi sebagai waktu UTC.
- Record standar menyediakan `id`, `created_at`, dan `updated_at`; jangan
  menduplikasi timestamp tersebut di metadata kecuali ada kebutuhan filter yang
  spesifik.
- Terapkan indeks gabungan untuk constraint per workspace, misalnya
  `(workspace_id, name_norm)`. ID dokumen bukan pengganti filter workspace.
- Nilai opsional kosong dinormalisasi sebagai tidak ada/`NULL`, bukan string
  kosong, terutama untuk field pada unique index.
- Index hanya boleh merujuk metadata field koleksi, bukan kolom sistem seperti
  `created_at`. Bila urutan waktu perlu dicari/diindeks, simpan metadata waktu
  domain tersendiri, misalnya `commented_at` atau `occurred_at`.
- Batas saat ini: payload maksimum 1 MiB, 100 field metadata per koleksi,
  maksimum 20 filter per pencarian, hasil pencarian maksimum 100 record.
  Pencarian teks penuh tidak termasuk MVP.
- Gunakan `WithTransaction` untuk perubahan kanonis dalam satu database owner.
  Control DB hanya menyimpan data global user/auth; perubahan referensi di
  tenant member tidak berbagi transaksi SQLite dengan tenant owner.

## 3. Koleksi workspace kanonis di tenant owner

Koleksi ini berada di database tenant pemilik workspace, bersama koleksi
Tasks-nya. Control DB tetap digunakan untuk users/auth dan koleksi global
framework, bukan untuk menyimpan directory atau membership workspace.

### `workspaces`

Satu record untuk setiap workspace yang dimiliki tenant tersebut. `id` koleksi
adalah `workspace_id` berversi, dengan bentuk konseptual
`w1.<base64url(owner_user_id)>.<base64url(local_ulid)>`. Komponen harus
di-parse unambiguously; owner ID di dalamnya hanya locator tenant, bukan rahasia
dan tidak memberi akses.

| Metadata | Tipe | Wajib | Aturan |
|---|---|---:|---|
| `owner_user_id` | text | Ya | Harus sama dengan owner yang dikodekan pada ID |
| `key` | text | Ya | Prefix issue, unik dalam tenant owner tanpa membedakan kapital |
| `name` | text | Ya | Nama tampilan |
| `type` | text | Ya | `personal` atau `shared` |
| `state` | text | Ya | `provisioning`, `active`, `deleting`, `failed` |

Indeks: unique `(key)` dalam tenant owner; `(state)` untuk lifecycle. Owner
database menjadi batas keunikan key, sehingga key yang sama boleh ada di tenant
berbeda. Key workspace immutable setelah issue dibuat. `state != active`
menolak akses normal.

### `workspace_members`

Satu record per pasangan workspace/user. `id` stabil, misalnya encoding
workspace ID dan user ID; constraint database tetap menjadi penjaga keunikan.

| Metadata | Tipe | Wajib | Aturan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Workspace yang diikuti |
| `user_id` | text | Ya | User anggota |
| `role` | text | Ya | `owner` atau `member` |
| `status` | text | Ya | `active` atau `removed` |

Indeks: unique `(workspace_id, user_id)`; `(user_id, status)` untuk menemukan
membership di tenant owner. Workspace harus memiliki tepat satu owner aktif.
Aturan role mengikuti module `workspaces` yang ada; jangan menambah role baru
dalam MVP.

### `workspace_invitations`

Migrasi undangan yang ada mempertahankan status dan expiry saat ini.

| Metadata | Tipe | Wajib | Aturan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Workspace tujuan |
| `email_norm` | text | Ya | Email lowercase dan trim |
| `invited_by_id` | text | Ya | Pengundang |
| `token_hash` | text | Ya | Hash token, tidak pernah token mentah |
| `status` | text | Ya | `pending`, `accepted`, `revoked`, `expired` |
| `expires_at` | datetime | Ya | Batas penerimaan |

Indeks: unique `(token_hash)`; `(workspace_id, status, email_norm)`. Invitation
selalu memuat `workspace_id` agar server dapat menemukan tenant owner sebelum
membaca token hash.
Hanya pengundang yang berwenang boleh membuat/mencabut undangan. Token mentah
hanya dikirim ke penerima dan tidak disimpan.

## 4. Referensi workspace non-kanonis di tenant member

`workspace_refs` membantu user menemukan workspace bersama tanpa memindai
seluruh tenant. Satu record per workspace luar yang diikuti; `id` record sama
dengan `workspace_id`.

| Metadata | Tipe | Wajib | Tujuan |
|---|---|---:|---|
| `workspace_id` | text | Ya | ID yang juga memuat owner ID |
| `owner_user_id` | text | Ya | Locator/cache; harus cocok dengan owner dalam ID |
| `workspace_name` | text | Ya | Nama tampilan cache, bukan sumber kebenaran |
| `sync_state` | text | Ya | `active` atau `removed` |
| `synced_at` | datetime | Tidak | Waktu sinkronisasi terakhir |

Indeks unique `(workspace_id)`; `(sync_state)` untuk daftar aktif. Workspace
milik sendiri ditemukan dari koleksi `workspaces`; referensi ini terutama
untuk workspace milik user lain.

Referensi ini bukan membership dan tidak boleh dipakai untuk mengizinkan request.
Sebelum membuka data, server tetap membaca workspace dan membership dari tenant
owner. Referensi stale dapat membuat daftar sementara tidak mutakhir, tetapi
tidak boleh memberi akses setelah membership dicabut. Saat invitation diterima,
buat membership kanonis dahulu, lalu upsert reference secara idempoten; kegagalan
sinkronisasi dicoba ulang dan direkonsiliasi.

## 5. Koleksi domain Tasks di tenant owner

Semua koleksi berikut menyimpan `workspace_id` sebagai metadata wajib. Record
tidak boleh dibaca atau diubah hanya berdasarkan `id`: repository selalu
memasukkan filter `workspace_id` dari workspace yang sudah diautorisasi.

### `tasks`

Perluas task yang sudah ada; jangan membuat koleksi `issues`.

| Metadata | Tipe | Wajib | Tujuan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Scope dan isolasi workspace |
| `issue_key` | text | Ya | Key tampilan, contoh `GAT-123` |
| `issue_number` | integer | Ya | Nomor monoton dalam workspace |
| `title` | text | Ya | Tampilan, sorting dan pencarian prefix |
| `status` | text | Ya | ID task group/status yang ada |
| `issue_type` | text | Ya | `task`, `story`, `bug`, `epic` |
| `priority` | text | Ya | `lowest`, `low`, `medium`, `high`, `highest` |
| `created_by_id` | text | Ya | User pembuat |
| `assignee_id` | text | Tidak | Member aktif atau kosong |
| `sprint_id` | text | Tidak | Sprint dalam workspace yang sama |
| `due_at` | datetime | Tidak | Tenggat |
| `completed_at` | datetime | Tidak | Waktu selesai |
| `archived_at` | datetime | Tidak | Null berarti belum diarsipkan |

Payload JSON menyimpan `details` dan atribut presentasi yang belum perlu
difilter. Jangan menaruh teks rahasia atau kredensial di payload.

Indeks: unique `(workspace_id, issue_number)` dan `(workspace_id, issue_key)`;
`(workspace_id, status, archived_at)` untuk Board/Archive; indeks tunggal
`workspace_id`, `title`, `assignee_id`, `sprint_id`, `priority`, dan
`issue_type` sesuai dukungan collection store. Query Board mengecualikan task
terarsip; Archive hanya mengambil task dengan `archived_at` terisi.

`issue_key` dibentuk dari key workspace ditambah `issue_number`. Nomor
dialokasikan dengan update counter dan insert task dalam satu transaksi di
database owner. Task update dan catatan activity terkait juga ditulis atomik
di database itu. Jika `owner_id` masih ada pada skema SQL lama, pertahankan
hanya sebagai field legacy saat migrasi; jangan gunakan sebagai pengganti
`workspace_id` atau membership.

### `task_groups`

Menggunakan kembali task group sebagai workflow status yang telah ditampilkan
oleh Board.

| Metadata | Tipe | Wajib | Tujuan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Scope |
| `name` | text | Ya | Label tampilan |
| `name_norm` | text | Ya | Nama trim/lowercase untuk keunikan |
| `position` | integer | Ya | Urutan kolom |
| `is_done` | boolean | Ya | Status terminal |
| `is_default` | boolean | Ya | Status tujuan task baru |

Indeks: unique `(workspace_id, name_norm)`; `(workspace_id, position)`.
ID group tetap menjadi nilai `tasks.status` agar perubahan status kompatibel
dengan task yang ada. Hapus group hanya jika tidak ada task yang menggunakannya
atau task telah dipindahkan secara eksplisit.

### `task_settings`

Satu dokumen per workspace; ID deterministik dari `workspace_id`.

| Metadata | Tipe | Wajib | Tujuan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Scope, unique |
| `archive_after_days` | integer | Ya | Kebijakan arsip yang ada |

Indeks unique `(workspace_id)`. Tambahkan pengaturan baru hanya jika dibutuhkan
dan memiliki validasi rentang di service.

### `task_counters`

Satu dokumen per workspace untuk alokasi issue number.

| Metadata | Tipe | Wajib | Tujuan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Scope, unique |
| `counter_name` | text | Ya | Tetap `issue` untuk MVP |
| `next_number` | integer | Ya | Nomor berikutnya yang belum digunakan |

Indeks unique `(workspace_id, counter_name)`. Kenaikan counter dan insert task
wajib satu transaksi; jangan mengambil nomor dari client atau dari jumlah
record yang ada.

### `task_sprints`

| Metadata | Tipe | Wajib | Tujuan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Scope |
| `name` | text | Ya | Nama tampilan |
| `name_norm` | text | Ya | Nama trim/lowercase |
| `state` | text | Ya | `planned`, `active`, `closed` |
| `position` | integer | Ya | Urutan backlog |
| `starts_at` | datetime | Tidak | Awal sprint |
| `ends_at` | datetime | Tidak | Akhir sprint |

Indeks unique `(workspace_id, name_norm)`; `(workspace_id, state, position)`.
Validasi `ends_at >= starts_at` bila keduanya diberikan. MVP mengizinkan paling
banyak satu sprint `active` per workspace; penetapan ini diperiksa dalam
transaksi database owner.

### `task_comments`

| Metadata | Tipe | Wajib | Tujuan |
|---|---|---:|---|
| `workspace_id` | text | Ya | Scope |
| `task_id` | text | Ya | Task induk |
| `author_id` | text | Ya | Penulis |
| `commented_at` | datetime | Ya | Waktu komentar untuk urutan/filter |
| `edited_at` | datetime | Tidak | Waktu edit terakhir |

Payload JSON menyimpan `body` teks biasa. Indeks `(workspace_id, task_id,
commented_at)` dan `(workspace_id, author_id, commented_at)`. `commented_at`
adalah waktu kanonis komentar dan tidak berubah saat body diedit. Comment hanya dapat
dibuat/diedit/dihapus oleh member aktif sesuai kebijakan role; penciptaan,
pengeditan, dan penghapusan menghasilkan activity record.

### `task_activity`

Append-only untuk jejak perubahan. Metadata minimum: `workspace_id`,
`task_id`, `actor_id`, `action`, dan `occurred_at` (waktu domain kanonis untuk
urutan/filter). Payload menyimpan perubahan ringkas, misalnya field, nilai
sebelum/sesudah, atau referensi comment. Jangan simpan keseluruhan payload task
berulang kali.

Indeks `(workspace_id, task_id, occurred_at)` dan
`(workspace_id, actor_id, occurred_at)`. Activity dibuat dalam transaksi yang
sama dengan perubahan task/comment; kegagalan menulis activity membatalkan
perubahan tersebut.

### `task_labels` dan `task_label_links`

`task_labels` berisi metadata `workspace_id`, `name`, dan `name_norm`.
Unique `(workspace_id, name_norm)`.

`task_label_links` menghubungkan task dengan label, dengan metadata
`workspace_id`, `task_id`, dan `label_id`. Unique
`(workspace_id, task_id, label_id)`; indeks `(workspace_id, label_id, task_id)`.
Penghapusan label menghapus link dalam transaksi yang sama. Nama label dinormalisasi
di server; label tidak boleh menjadi jalur untuk mengakses task lintas workspace.

## 6. Routing dan otorisasi

Semua halaman setelah login dan endpoint API tetap memakai prefix username.
Username path harus sama dengan identitas session terautentikasi; username tidak
pernah menjadi kredensial.

| Kegunaan | Route |
|---|---|
| Tasks SPA | `/{username}/tasks` |
| List/filter tasks | `/{username}/api/tasks?workspace_id={id}` |
| Archive | `/{username}/api/tasks/archived?workspace_id={id}` |
| Groups/settings | `/{username}/api/tasks/groups?workspace_id={id}` |
| Sprint | `/{username}/api/tasks/sprints?workspace_id={id}` |
| Komentar/activity | `/{username}/api/tasks/{task_id}/comments?workspace_id={id}` |
| Operasi task berdasarkan ID | `/{username}/api/tasks/{task_id}?workspace_id={id}` |
| Workspace dan membership | `/{username}/api/workspaces/...` |
| Preview/accept invitation | `/{username}/api/workspace-invitations/{workspace_id}/{invitation_id}` |

Pertahankan route Tasks yang ada. Tambahkan `workspace_id` wajib sebagai query
parameter pada operasi berbasis ID dan sebagai field body pada operasi create.
List, archive, group, settings, sprint, comment, activity, restore, update,
delete, dan archive harus menerima scope yang sama. Request tanpa scope ditolak
dengan error validasi, bukan fallback ke workspace pertama.

Daftar workspace menggabungkan workspace milik sendiri dari koleksi `workspaces`
dan pointer `workspace_refs` untuk workspace yang diikuti. Detail workspace,
membership, role, dan invitation selalu dibaca dari database owner.

Urutan akses setiap request:

1. Validasi session dan kecocokan username path.
2. Validasi format workspace ID berversi dan ekstrak owner user ID.
3. Verifikasi owner ID ada pada koleksi users di control DB, lalu buka tenant
   melalui `TenantDatabaseResolver`; jangan pernah memperlakukan ID sebagai
   path file atau bukti otorisasi.
4. Di tenant owner, ambil workspace dengan ID lengkap dan cocokkan
   `owner_user_id`; pastikan state `active` dan user memiliki membership
   kanonis `active`.
5. Jalankan query yang selalu memfilter `workspace_id`; validasi task,
   assignee, sprint, label, dan group tetap berada dalam workspace itu.
6. Untuk operasi tulis, cek role dan aturan domain sebelum commit.

Pencabutan membership harus menolak request berikutnya tanpa bergantung pada
cache atau `workspace_refs` yang belum diperbarui. Assignment hanya ke anggota
aktif. Username, workspace ID, task ID, dan role dari body tidak menggantikan
pemeriksaan membership kanonis di tenant owner.

## 7. Konsistensi lintas database dan lifecycle

- Transaksi task, counter, status group, sprint, comment, label link, dan
  activity mencakup database tenant owner.
- Pembuatan workspace menulis record workspace `provisioning`, koleksi dan
  default groups/settings, serta owner membership di tenant owner; baru setelah
  itu state menjadi `active`.
- Penerimaan invitation membuat membership kanonis di tenant owner dan
  memperbarui `workspace_refs` di tenant member. Karena tidak ada transaksi
  lintas tenant, gunakan langkah idempoten/outbox dan rekonsiliasi; request
  tetap memeriksa membership kanonis sebelum akses.
- Pencabutan membership terlebih dahulu mengubah membership kanonis di tenant
  owner agar request berikutnya ditolak; penghapusan/update reference di tenant
  member boleh direkonsiliasi setelahnya.
- Penghapusan workspace: ubah state owner record menjadi `deleting` agar
  request baru ditolak; bersihkan data bisnis, membership, dan undangan dalam
  tenant owner; tandai/hapus `workspace_refs` melalui proses idempoten.
- Pengiriman notifikasi lintas database memakai outbox/job idempotent. Hindari
  mengklaim perubahan domain sukses bila perubahan utamanya gagal.
- Jika akses owner database gagal, kembalikan error eksplisit dan catat konteks
  request tanpa membocorkan isi task atau token undangan.

## 8. Migrasi dan rollout

1. Buat collection definitions dan repository adapter; jangan menghapus tabel
   atau mengubah storage Tasks sebelum jalur baca/tulis baru siap.
2. Untuk setiap tenant, migrasikan tabel SQL `workspaces`,
   `workspace_members`, dan `workspace_invitations` ke koleksi owner-tenant.
   Tentukan owner dari data lama; konflik, owner ambigu, atau workspace duplikat
   lintas tenant harus dilaporkan untuk resolusi, bukan digabung diam-diam.
3. Bentuk ID workspace baru yang memuat owner user ID. Buat mapping
   `old_workspace_id -> new_workspace_id`, lalu perbarui semua referensi pada
   tasks, groups, settings, invitations, dan data terkait secara atomik dalam
   tenant yang bersangkutan.
4. Buat `workspace_refs` untuk member aktif di tenant masing-masing secara
   idempoten. Referensi ini dapat dibangun ulang dari membership kanonis owner.
5. Untuk setiap tenant owner, buat koleksi task dan default yang diperlukan.
   Migrasikan task lama memakai mapping ID workspace; task tanpa workspace
   dipetakan ke personal workspace yang benar atau dihentikan dengan laporan
   data invalid—jangan dibuang diam-diam.
6. Tetapkan `issue_number` dan `issue_key` secara deterministik per workspace,
   lalu isi counter di atas nomor terbesar. Pertahankan ID task lama agar link
   yang tersimpan tetap berlaku.
7. Verifikasi jumlah record, relasi ID lama/baru, group/status, arsip,
   assignment, invitations, membership, dan `workspace_refs`. Jalankan
   pemeriksaan ulang idempoten sebelum mengaktifkan traffic baca/tulis baru.
8. Rollout dengan log metrik/error dan prosedur rollback yang mempertahankan
   tabel lama sampai hasil migrasi tervalidasi. Hapus skema lama hanya melalui
   migrasi terpisah setelah masa verifikasi.

Migrasi harus aman dijalankan ulang, melaporkan record yang tidak dapat
dipetakan, dan tidak pernah menampilkan token/rahasia pada log.

## 9. Pengujian penerimaan

- Isolasi: query, update, archive, restore, komentar, dan label tidak dapat
  membaca atau mengubah record workspace lain meskipun ID record diketahui.
- Routing: halaman dan seluruh API berada di bawah `/{username}`; username
  berbeda dari session ditolak; scope kosong/tidak valid ditolak.
- Keanggotaan: non-member dan member yang dicabut ditolak; akses member aktif
  memakai database owner yang benar; workspace ID palsu/tidak valid tidak
  membuka tenant; stale `workspace_refs` tidak memberi akses; hanya role yang
  berwenang dapat mengubah membership atau pengaturan sensitif.
- Tasks: Board, task groups, Archive, restore, dan search/filter lama tetap
  bekerja setelah migrasi.
- Issue key: dua create bersamaan menghasilkan nomor unik berurutan tanpa
  duplikasi; counter tidak berubah jika insert task gagal.
- Relasi: assignee, sprint, comment, label, dan task harus berada dalam
  workspace yang sama; assignment kepada non-member ditolak.
- Konsistensi: kegagalan penulisan activity membatalkan perubahan utama;
  notifikasi/outbox dapat diproses ulang tanpa duplikasi efek.
- Migrasi: idempotent, mempertahankan ID/relasi/arsip, dan melaporkan data
  orphan atau invalid tanpa menghapusnya.
- Jalankan test modul terkait, `make lint`, `make test`, dan test frontend
  `tasks` yang tersedia sebelum rollout.
