# Panduan Tasks

Tasks mengelola pekerjaan pada workspace yang dipilih.

## Memilih tampilan

- **Board** menampilkan task dalam kolom status. Seret kartu untuk mengubah
  status atau urutan.
- **List** menampilkan task per status. Gunakan panah untuk mengubah urutan.
- **Backlog** menampilkan task aktif berstatus **Belum dikerjakan** yang belum
  masuk sprint. Task harus dimasukkan ke sprint sebelum statusnya dapat diubah.
- **Archive** menampilkan task arsip. Pulihkan task untuk mengaktifkannya lagi.

## Mencari tugas

Gunakan **Cari tugas** untuk mencari judul atau detail. Filter **Sprint**
tersedia di Board dan List.

## Mengelola task

Buat task dari kolom atau grup. Pilih judul untuk melihat atau mengedit detail;
atur tanggal dan penanggung jawab sesuai kebutuhan. Gunakan dropdown status
untuk mengubah status task yang sudah berada di sprint.

Pada editor detail saat membuat task, mengedit task, atau mengedit subtask,
seret satu atau beberapa file ke area editor, pilih file dari perangkat, atau
tempel gambar dari clipboard. File tetap tersimpan sementara di browser dan
ditambahkan sebagai tautan Markdown; gambar yang ditempel ditambahkan sebagai
gambar Markdown. Pratinjau lokal ditampilkan untuk jenis yang didukung; jenis
lain menampilkan nama, tipe, dan ukuran. File lebih besar dari 10 MB ditolak.
Hapus lampiran dari daftar untuk menghapus pratinjau dan semua tautannya.

Saat **Simpan** dipilih, semua lampiran yang masih menunggu diunggah ke folder
workspace aktif di namespace pemilik workspace. Task atau subtask hanya berubah
setelah seluruh unggahan berhasil. Jika unggahan gagal, dialog tetap terbuka,
perubahan tidak disimpan, dan lampiran tetap dapat dicoba lagi atau dihapus.
Membatalkan atau menutup editor membuang lampiran sementara. Lampiran hanya
dapat diakses oleh anggota workspace yang memiliki lampiran tersebut.
Setelah tersimpan, klik gambar lampiran pada detail task atau subtask untuk
membukanya dalam viewer modal. File selain gambar tetap dibuka sebagai tautan
biasa.

Task yang selesai dapat dipindahkan ke Archive. Pengaturan retensi menentukan
kapan task selesai diarsipkan otomatis. Pengarsipan berlaku per task. Task
induk tidak dapat dihapus selama masih memiliki subtask.

## Subtask dan komentar

Buat subtask dari detail task induk. Subtask memiliki status, tanggal, dan
penanggung jawab sendiri; perubahan atau pengarsipannya tidak mengubah task
induk.

Buka detail task untuk membaca atau menambahkan komentar. Komentar berupa teks
biasa hingga 2.000 karakter. Penulis dapat mengubah atau menghapus komentarnya;
owner workspace juga dapat menghapus komentar anggota.

## Grup dan workspace

Tambahkan, urutkan, ganti nama, atau hapus grup status melalui kontrol grup.
Gunakan pemilih workspace di navigasi kiri untuk berpindah workspace.
