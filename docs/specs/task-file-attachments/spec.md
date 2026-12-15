# Task File Attachments — Specification

**Status:** Approved  
**Approved:** 2026-12-15  
**Owner/approver:** Human approver  
**Updated:** 2026-12-15  
**Related:** Markdown composer dan komponen create/edit task/subtask

## 1. Masalah dan tujuan

Editor Markdown task/subtask belum mendukung file attachment. Pengguna harus
bisa drag-and-drop file ke editor, melihat preview lokal sebelum save, dan
menyimpan task dengan link file yang telah di-upload ke workspace aktif.

## 2. Scope

- Create task, edit task, dan edit subtask.
- Drag-and-drop satu atau beberapa file ke editor.
- File picker untuk memilih satu atau beberapa file.
- Paste image dari clipboard ke editor.
- File sementara di browser; belum di-upload saat drop.
- Preview lokal untuk tipe yang didukung browser.
- Link Markdown otomatis ke target file owner workspace aktif.
- Upload saat Save, dengan batas **10 MB per file** dan semua tipe file.
- Remove attachment pending sebelum Save.
- Viewer modal untuk gambar attachment setelah task/subtask tersimpan.
- Error, aksesibilitas, dan i18n Indonesia/Inggris.

Tidak termasuk: manajemen attachment setelah task tersimpan, kompresi,
scanning malware, atau attachment pada komentar.

## 3. Keputusan dan batas

- Folder fisik memakai struktur
  **data/users/{ownerID}/workspaces/{workspaceID}/{attachmentID}**.
- URL tetap memakai username pemilik workspace aktif, bukan username pengguna
  yang sedang login.
- Folder workspace harus unik dan konsisten untuk workspace tersebut; target
  attachment tidak boleh berpindah antar workspace.
- Setiap file mendapat attachment ID stabil agar link tidak berubah saat
  upload.
- Nama file harus URL-encoded; server wajib memvalidasi workspace, membership,
  owner namespace, attachment ID, dan ukuran.
- Jika upload gagal, Save dibatalkan dan task/subtask tetap tidak berubah.
- Cancel/close membuang file pending dan preview lokal.

## 4. Requirements

### FR-01 [Must] Drop dan link otomatis

File yang didrop atau dipilih lewat file picker masuk sebagai attachment
pending tanpa request upload. Editor menyisipkan link Markdown berlabel nama
file pada posisi caret, atau di akhir konten bila caret tidak ada. Link
mengarahkan ke endpoint username owner workspace aktif. Server menyimpan file
di `data/users/{ownerID}/workspaces/{workspaceID}/{attachmentID}`.

Image yang dipaste dari clipboard juga masuk sebagai attachment pending dan
disisipkan sebagai Markdown image pada posisi caret.

### FR-02 [Must] Preview lokal

File pending dapat dipreview oleh browser tanpa upload. Tipe yang tidak
didukung menampilkan nama, tipe, dan ukuran sebagai pengganti.

### FR-03 [Must] Remove pending

Pengguna dapat menghapus attachment pending sebelum Save. Preview dan seluruh
link Markdown terkait juga dihapus.

### FR-04 [Must] Upload saat Save

Save meng-upload seluruh attachment pending ke workspace aktif. Task/subtask
hanya dianggap berhasil tersimpan setelah seluruh upload selesai dan link
menunjuk ke file yang valid.

### FR-05 [Must] Validasi dan kegagalan

File lebih dari 10 MB ditolak dan tidak disisipkan. Jika satu upload gagal,
modal tetap terbuka, task/subtask tidak tersimpan, dan error ditampilkan.

### NFR-01 [Must] Security dan aksesibilitas

File tidak dapat diakses lintas workspace. Nama file/path aman dari
path traversal. Drop, status, remove, dan error memiliki nama aksesibel serta
wording lokalized.

## 5. Acceptance criteria

- **AC-01:** Drop file memasukkannya ke pending list tanpa upload; link Markdown
  tersisip otomatis dengan target owner workspace aktif.
- **AC-01B:** File tersimpan di
  `data/users/{ownerID}/workspaces/{workspaceID}/{attachmentID}` dan tidak
  berada di folder attachment global.
- **AC-01A:** File picker dan paste image memasukkan file ke pending list tanpa
  upload; paste image disisipkan sebagai Markdown image.
- **AC-02:** Preview lokal tampil untuk tipe yang didukung; tipe lain tampil
  sebagai metadata file.
- **AC-03:** Remove pending menghapus preview dan semua link terkait.
- **AC-04:** Save sukses hanya jika seluruh file berhasil di-upload; task/subtask
  tersimpan dengan link valid.
- **AC-05:** File >10 MB ditolak, tidak ada link, dan pesan error tampil.
- **AC-06:** Upload gagal membatalkan Save, mempertahankan modal, dan tidak
  menyimpan task/subtask.
- **AC-07:** Cancel/close membuang file pending dan tidak mengubah task/subtask.
- **AC-08:** User lintas workspace tidak dapat upload/akses file; keyboard dan
  screen reader dapat memakai kontrol attachment.
- **AC-09:** Klik gambar attachment pada detail task/subtask membuka viewer
  modal; file non-gambar tetap link biasa dan error gambar ditampilkan bila
  file tidak dapat dibuka.

## 6. Task backlog

| ID | Deliverable | Validation |
|---|---|---|
| T1 | Integrasi drop, file picker, paste image, pending state, preview, remove, link Markdown, dan validasi 10 MB. | AC-01–AC-03, AC-05, AC-07–AC-08 |
| T2 | Endpoint upload/download attachment dengan authorization, owner namespace, dan path safety. | AC-04, AC-06, AC-08 |
| T3 | Hubungkan Save task/subtask dengan upload dan rollback kegagalan. | AC-04, AC-06, AC-07 |
| T4 | i18n, manual, dan tests component/API/integration. | AC-01–AC-08 |

## 7. Validation

- Tests drop, file picker, paste image, caret/end insertion, preview, remove,
  reject >10 MB, cancel, dan error upload.
- Tests authorization workspace, owner namespace, path safety, upload sukses,
  dan upload gagal.
- Jalankan test terkait, `bun run tsc --noEmit`, `make lint`, dan `make test`.
