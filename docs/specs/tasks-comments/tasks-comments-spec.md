# Spesifikasi: Komentar Nested pada Tasks

**Status:** Draft — menunggu review/persetujuan  
**Cakupan:** komentar pada task (termasuk subtask), thread/balasan nested, API,
penyimpanan, UI detail task, i18n, dan pengujian  
**Terkait:** [gatra-project-detail.md](../gatra-project/gatra-project-detail.md)
(mendefinisikan `task_comments` secara garis besar), [subtasks.md](../tasks-subtasks/subtasks.md)

## 1. Ringkasan

Setiap task dapat memiliki komentar. Ini berlaku untuk **semua task**, termasuk
task yang merupakan subtask (`parent_task_id` terisi), karena subtask adalah
record Tasks biasa dengan `task_id` sendiri. Komentar mendukung balasan bersarang
(nested) dengan model thread seperti YouTube: komentar tingkat atas membentuk
thread, dan balasan ditampilkan di bawah komentar tingkat atas tersebut.

Tujuan MVP adalah diskusi kontekstual yang sederhana, aman terhadap batas
workspace, dan konsisten dengan pola Tasks yang sudah ada.

## 2. Kondisi sistem saat ini

- Tasks/subtasks disimpan sebagai record di collection `task_items`; subtask
  dibedakan oleh `parent_task_id` tetapi tetap task biasa.
- Detail task dibuka dari modal kartu/baris (`TaskCard` / detail panel). Belum
  ada UI komentar.
- Belum ada collection, endpoint, atau tipe frontend untuk komentar task.
- Rancangan Gatra Project sudah mengusulkan `task_comments` (body teks, author,
  `commented_at`, `edited_at`, activity) tetapi belum mendefinisikan nesting.
- Akses task dibatasi oleh session username path + membership workspace aktif;
  workspace/task di-resolve dari record kanonis.

## 3. Tujuan

- Anggota workspace aktif dapat membaca dan menulis komentar pada task apa pun
  yang dapat mereka akses, termasuk subtask.
- Komentar mendukung balasan nested seperti YouTube (thread komentar + balasan).
- Urutan, jumlah balasan, dan relasi thread konsisten setelah refresh.
- Edit/hapus komentar memiliki aturan izin yang jelas dan aman.
- Semua operasi tervalidasi server-side dan dibatasi workspace/task membership.
- Wording UI/error tersedia dalam Bahasa Indonesia dan Inggris.

## 4. Bukan tujuan MVP

- Mention `@user`, notifikasi real-time/push, email notifikasi komentar.
- Rich text/Markdown penuh, upload lampiran/gambar/video, emoji reaction.
- Moderasi lanjutan, report/flag, spam filter, pin komentar.
- Edit history penuh/audit diff body (hanya `edited_at` ringkas).
- Komentar pada entity selain task (workspace, sprint, dokumen, dsb.).
- Pencarian full-text komentar.
- Soft-delete dengan placeholder "komentar dihapus" (keputusan di §8).

## 5. Perilaku yang diusulkan

### 5.1 Target komentar

- Komentar terikat ke `task_id` dari task target.
- Task target boleh berupa task biasa maupun subtask.
- Komentar tidak terikat ke `parent_task_id`; relasi parent/subtask task tidak
  memengaruhi struktur komentar selain fakta bahwa subtask punya `task_id` sendiri.
- Task yang tidak dapat diakses (bukan anggota workspace, workspace/task tidak
  ada, lintas workspace) tidak boleh menampilkan atau menerima komentar.

### 5.2 Model nested (gaya YouTube)

Rekomendasi MVP: **2 tingkat** seperti YouTube.

- **Komentar root**: `parent_comment_id` kosong/null. Ditampilkan sebagai item
  utama di daftar komentar task.
- **Balasan**: `parent_comment_id` menunjuk ke komentar root pada task yang sama.
  Ditampilkan nested/ter-indent di bawah root.
- Membalas sebuah balasan tetap membuat balasan di bawah **root thread yang sama**
  (bukan nesting level ke-3). Jika UI menyediakan aksi "Balas" pada balasan,
  server menerima `parent_comment_id` root thread; client boleh mengirim
  `reply_to_comment_id` opsional untuk konteks "membalas @siapa" (metadata UI),
  tetapi struktur thread tetap 2 tingkat.
- Kedalaman maksimum yang disimpan sebagai tree adalah 2 level: root dan child.
  Server menolak parent yang bukan root (lihat §7).

Alasan: mencegah nesting dalam tak terbatas yang buruk pada layar kecil,
menjaga query/render sederhana, dan sesuai ekspektasi "seperti YouTube".

### 5.3 Urutan dan tampilan

- Root comment diurutkan `commented_at ASC` (kronologis, mudah mengikuti diskusi
  task) secara default.
- Balasan di dalam thread diurutkan `commented_at ASC`.
- UI menampilkan jumlah balasan per root comment.
- Balasan dapat disembunyikan/ditampilkan (collapse/expand) per thread; default
  MVP: thread root terlihat, balasan dapat di-expand/collapse bila jumlah besar
  (keputusan UI detail saat implementasi, namun perilaku harus aksesibel).
- Daftar komentar mendukung pagination/cursor untuk root comment; balasan dapat
  dimuat bersama root (MVP) atau lazy-load per thread (opsional). Batas awal
  disarankan: 20 root comment per halaman, balasan per thread dibatasi wajar
  (mis. 50) dengan indikator "muat lebih banyak".

### 5.4 Membuat, mengedit, menghapus

- **Buat**: anggota workspace aktif dapat membuat root comment atau balasan pada
  task yang dapat diakses.
- **Edit**: hanya author komentar yang dapat mengedit body komentar miliknya.
  Edit memperbarui `edited_at`; `commented_at` tetap.
- **Hapus**: rekomendasi MVP — author dapat menghapus komentar miliknya; owner
  workspace juga dapat menghapus komentar (moderasi ringan). Keputusan final di §8.
- Penghapusan komentar root yang memiliki balasan: rekomendasi MVP ditolak sampai
  balasan dihapus, atau diputuskan soft-delete; lihat §8 (harus dikunci sebelum
  implementasi).
- Body komentar: teks biasa (plain text), trim, non-kosong, batas panjang
  (rekomendasi 2000 karakter). Newline dipertahankan saat render aman.

### 5.5 Task lifecycle

- Komentar tetap melekat ke `task_id`. Arsip/restore task tidak menghapus komentar.
- Task yang diarsipkan: komentar tetap dapat dibaca; apakah boleh menambah
  komentar baru pada task terarsip perlu keputusan (§8). Rekomendasi: read-only
  saat task diarsipkan untuk mencegah diskusi pada item non-aktif.
- Penghapusan task: karena task dihapus dari storage aktif, komentar task tersebut
  ikut tidak dapat diakses. Implementasi harus membersihkan komentar secara
  atomik/konsisten saat task dihapus (hard delete task => hard delete comments
  pada task itu) agar tidak ada data yatim. Ini berlaku juga saat penghapusan
  subtask.

## 6. Data dan penyimpanan

### 6.1 Collection

Tambahkan collection `task_comments` (selaras dengan rancangan Gatra Project)
di database tenant owner yang sama dengan task.

Field metadata yang diusulkan:

| Field | Tipe | Wajib | Keterangan |
|---|---|---:|---|
| `workspace_id` | text, indexed | Ya | Scope workspace task |
| `task_id` | text, indexed | Ya | Task/subtask target |
| `author_id` | text, indexed | Ya | User ID pembuat |
| `parent_comment_id` | text, indexed | Tidak | Kosong/null untuk root; berisi comment ID root untuk balasan |
| `reply_to_comment_id` | text | Tidak | Opsional: comment ID yang dibalas langsung (untuk konteks UI), harus dalam thread yang sama |
| `commented_at` | text/datetime, indexed | Ya | Waktu pembuatan kanonis |
| `edited_at` | text/datetime | Tidak | Waktu edit terakhir |
| `body` | text | Ya | Isi komentar plain text |

Payload JSON menyimpan body dan metadata tampilan yang tidak perlu diindeks
secara terpisah (mis. snapshot ringan tidak diperlukan; author dirich dari
`users` saat enrich).

Indeks yang diusulkan:
- `(workspace_id, task_id, commented_at)` — list komentar task.
- `(workspace_id, task_id, parent_comment_id, commented_at)` — list balasan per thread.
- `(workspace_id, author_id, commented_at)` — audit/query by author (opsional).

Aturan:
- `parent_comment_id` kosong berarti root.
- `parent_comment_id` jika terisi harus menunjuk komentar yang ada, pada
  `workspace_id` dan `task_id` yang sama, dan **harus root** (`parent_comment_id`
  parent kosong). Ini menegakkan max depth 2.
- `reply_to_comment_id` jika terisi harus menunjuk komentar pada task/thread
  yang sama; tidak boleh menunjuk diri sendiri.
- Komentar tidak dapat dipindah ke task/workspace/parent lain.

### 6.2 Model/DTO

Respons komentar (contoh):

```json
{
  "comment": {
    "id": "comment-id",
    "workspace_id": "workspace-id",
    "task_id": "task-id",
    "parent_comment_id": null,
    "reply_to_comment_id": null,
    "body": "Tolong cek bagian ini.",
    "commented_at": "2026-12-11T10:00:00Z",
    "edited_at": null,
    "author": { "id": "user-id", "email": "user@example.com" },
    "reply_count": 2
  }
}
```

Untuk list thread:

```json
{
  "comments": [
    {
      "id": "root-id",
      "parent_comment_id": null,
      "body": "Komentar utama",
      "author": { "id": "u1", "email": "a@example.com" },
      "reply_count": 2,
      "replies": [
        {
          "id": "reply-id",
          "parent_comment_id": "root-id",
          "reply_to_comment_id": "root-id",
          "body": "Balasan",
          "author": { "id": "u2", "email": "b@example.com" }
        }
      ]
    }
  ],
  "next_cursor": null
}
```

Catatan:
- `author` hanya diisi untuk pemanggil yang sudah lolos otorisasi workspace/task.
- `reply_count` dihitung dari balasan aktual (bukan field denormalized yang bisa
  drift) kecuali ada kebutuhan performa; jika denormalized, harus diperbarui
  atomik dalam transaksi.
- `next_cursor` opsional; MVP boleh tanpa cursor jika volume kecil, tetapi API
  shape harus mudah dievolusi.

## 7. Kontrak API yang diusulkan

Semua endpoint berada di bawah namespace task yang sudah ada dan memakai scope
workspace yang sama dengan endpoint task lain. Username path harus cocok dengan
sesi aktif.

| Method | Path | Fungsi |
|---|---|---|
| `GET` | `/{username}/api/tasks/{task_id}/comments?workspace_id={id}` | List root comment + balasan (paged) |
| `POST` | `/{username}/api/tasks/{task_id}/comments` | Buat root comment / balasan |
| `PATCH` | `/{username}/api/tasks/{task_id}/comments/{comment_id}` | Edit body oleh author |
| `DELETE` | `/{username}/api/tasks/{task_id}/comments/{comment_id}?workspace_id={id}` | Hapus komentar sesuai aturan izin |

### 7.1 Create

Body:

```json
{
  "workspace_id": "workspace-id",
  "body": "Isi komentar",
  "parent_comment_id": "root-comment-id",
  "reply_to_comment_id": "comment-id-optional"
}
```

Aturan:
- `workspace_id` wajib dan harus cocok dengan workspace task.
- `body` wajib, plain text, trim, panjang 1..2000.
- Tanpa `parent_comment_id` => root comment.
- Dengan `parent_comment_id` => balasan ke root comment tersebut.
- Parent harus ada, milik task/workspace yang sama, dan merupakan root comment.
- Jika `reply_to_comment_id` diisi, target harus ada dalam task yang sama dan
  berada dalam thread root yang sama (boleh root atau reply di thread itu).
- Task target harus ada, tidak lintas workspace, dan dapat diakses pemanggil.
- Jika task diarsipkan dan kebijakan read-only arsip dipilih, create ditolak.

### 7.2 List

Query:
- `workspace_id` wajib.
- `cursor` opsional.
- `limit` opsional (default kecil, max dibatasi, mis. 50).

Response memuat root comments terurut dan balasan tiap root. Server tidak boleh
mengembalikan komentar dari task/workspace lain.

### 7.3 Update

Body:

```json
{
  "workspace_id": "workspace-id",
  "body": "Isi baru"
}
```

Hanya author. Tidak mengubah task_id, workspace_id, parent, author, commented_at.

### 7.4 Delete

Menghapus satu komentar. Aturan parent/child mengikuti keputusan §8.

## 8. Keputusan final

Keputusan berikut telah disepakati dan menjadi kriteria implementasi MVP:

| Topik | Keputusan |
|---|---|
| Kedalaman nesting | Maksimal 2 level (root + balasan). Membalas balasan tetap membuat balasan pada thread root yang sama. |
| Hapus root yang punya balasan | Tolak penghapusan root selama masih ada balasan. Hapus balasan terlebih dahulu. |
| Siapa boleh hapus | Author boleh menghapus komentarnya sendiri; owner workspace boleh menghapus komentar apa pun di workspace. Member non-author selain owner tidak boleh menghapus komentar orang lain. |
| Komentar pada task terarsip | Komentar tetap dapat dibaca, tetapi komentar baru ditolak sampai task dipulihkan. |
| Urutan root | `commented_at ASC` (kronologis); balasan juga `commented_at ASC`. |
| Edit komentar | Author boleh mengedit komentarnya; pembaruan mengisi `edited_at` tanpa mengubah `commented_at`. |
| Panjang/body | Plain text, di-trim, wajib 1–2000 karakter; newline dipertahankan saat render aman. Markdown tidak didukung. |
| `reply_to_comment_id` | Simpan sebagai field opsional untuk konteks balasan; target harus berada dalam task dan thread root yang sama. |

## 9. Batas keamanan dan validasi

- Semua endpoint privat; session wajib; username path harus cocok sesi.
- `workspace_id`, `task_id`, dan `comment_id` divalidasi sebagai ID valid;
  record harus cocok lintas workspace/task (anti-IDOR).
- Membership workspace aktif wajib untuk read/write.
- Author-only untuk edit; aturan delete mengikuti keputusan.
- Body divalidasi setelah trim; kosong/terlalu panjang ditolak dengan error i18n.
- Parent comment harus root, task sama, workspace sama; cegah nesting > 2 level.
- Jangan bocorkan keberadaan task/comment workspace lain lewat pesan error;
  gunakan not-found/forbidden yang konsisten dengan pola modul.
- Rate limit/cooldown untuk create comment sebaiknya dipertimbangkan (minimal
  guard di level aplikasi bila sudah ada pola); bukan blocker MVP tapi dicatat.
- Render body sebagai teks aman (escaped), jangan raw HTML.

## 10. Dampak UI (rencana implementasi)

- Tambah section **Komentar** pada detail task/subtask (modal detail yang ada).
- Komposer root comment (textarea + submit), state loading/disabled/error.
- Daftar root comment dengan avatar/author, waktu relatif, body, aksi balas,
  aksi edit/hapus sesuai izin.
- Balasan tampil nested/indent di bawah root; komposer balasan inline.
- Saat membalas balasan, tampilkan konteks "membalas <author>" (bila
  `reply_to_comment_id` dipakai).
- Empty state, error state, pagination/load more.
- Semua label lewat i18n `id`/`en`.

## 11. Breakdown implementasi

| ID | Task | Dependensi | Selesai bila |
|---|---|---|---|
| COM-01 | Kunci keputusan §8 | - | Aturan depth, delete, arsip, urutan, edit, body disepakati. |
| COM-02 | Model + collection + repository komentar | COM-01 | Collection `task_comments` ada, indeks sesuai, CRUD repo + tes relasi/workspace. |
| COM-03 | Service + handler + routes komentar | COM-02 | Endpoint list/create/update/delete tervalidasi; auth/workspace/task/parent rules dites. |
| COM-04 | UI komentar nested di detail task/subtask | COM-03 | Root/reply tampil dan bisa dibuat; subtask juga mendukung; state UI lengkap. |
| COM-05 | Edit/hapus + lifecycle arsip/delete task | COM-03 | Izin edit/hapus sesuai keputusan; arsip/delete task tidak meninggalkan orphan/inconsistency. |
| COM-06 | i18n + manual id/en | COM-04 | Semua string komentar ada di id/en; manual Tasks diperbarui. |
| COM-07 | Tes regresi + quality gate | COM-02..COM-06 | Tes backend/frontend relevan lulus; `make lint` dan `make test` hijau. |

## 12. Kriteria penerimaan

- Komentar dapat dibuat dan dibaca pada task biasa.
- Komentar dapat dibuat dan dibaca pada subtask (task dengan `parent_task_id`).
- Balasan nested tampil di bawah komentar root yang benar; nesting mengikuti
  batas yang disepakati (rekomendasi max 2 level).
- Membalas balasan tidak membuat level ke-3; thread tetap konsisten.
- Komentar dari workspace/task lain tidak dapat dibaca/ditulis (IDOR tertutup).
- User non-anggota workspace ditolak.
- Edit/hapus mengikuti aturan izin yang disepakati.
- Hapus/arsip task tidak menyebabkan komentar yatim atau error UI yang membocorkan data.
- Body kosong/terlalu panjang/parent tidak valid ditolak dengan pesan i18n.
- UI menampilkan loading, empty, error, dan state submit dengan aksesibel.
- Semua wording tersedia di `id` dan `en`.
- `make lint` dan `make test` lulus.

## 13. Di luar cakupan

- Notifikasi push/email untuk komentar baru.
- Mention/autocomplete anggota, reaction, lampiran.
- Moderasi lanjutan, report, audit trail lengkap.
- Real-time websocket update (MVP memakai refresh/load normal).
- Migrasi data komentar lama (belum ada fitur komentar sebelumnya).
