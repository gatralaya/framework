# Panduan Tasks

Kelola pekerjaan dari workspace yang sedang dipilih. Tugas dan anggota yang
terlihat mengikuti workspace tersebut.

## Memilih tampilan

- **Board** menampilkan tugas dalam kolom status. Seret kartu untuk mengubah
  status atau urutannya.
- **List** menampilkan tugas berdasarkan status. Gunakan panah pada kartu untuk
  mengubah urutan.
- **Backlog** adalah tampilan khusus untuk tugas aktif berstatus **Belum
  dikerjakan** yang belum masuk sprint. Gunakan tampilan ini untuk membuat dan
  mengelola task yang belum dijadwalkan ke sprint.
- **Archive** berisi tugas yang telah diarsipkan. Pulihkan tugas untuk
  mengaktifkannya kembali, atau hapus jika sudah tidak diperlukan.

## Mencari tugas

Gunakan kotak **Cari tugas** pada toolbar untuk mencari bagian dari judul atau
detail. Pencarian tidak membedakan huruf besar dan kecil, dan hasil diperbarui
segera saat Anda mengetik. Board dan List hanya mencari tugas aktif, sedangkan
Archive hanya mencari tugas terarsip di workspace yang dipilih. Pilih
**Hapus pencarian** untuk menampilkan kembali semua tugas pada tampilan tersebut.

Query pencarian tersimpan di URL sehingga dapat dibagikan dan dipulihkan saat
halaman dimuat ulang. Back dan Forward memulihkan query bersama tampilan dan
workspace pada entri navigasi terkait.

## Memfilter tugas aktif berdasarkan sprint

Pada tampilan **Kanban** dan **Daftar**, gunakan pilihan **Sprint** pada toolbar
untuk memilih **Semua**, **Backlog**, atau salah satu sprint workspace yang
dipilih. **Semua** menampilkan seluruh tugas aktif seperti sebelumnya;
**Backlog** hanya menampilkan tugas aktif berstatus **Belum dikerjakan** yang
belum ditempatkan dalam sprint;
pilihan sprint hanya menampilkan tugas aktif yang memiliki asosiasi sprint
tersebut. Berpindah workspace memperbarui pilihan sprint dan hasilnya.
Filter ini tidak mengubah data atau status tugas dan tidak ditampilkan pada
tampilan **Arsip**. Arsip tetap menampilkan perilaku yang sama.

## Mengelola tugas

- Pilih **+ Buat tugas** pada kolom atau grup untuk membuat tugas berstatus
  **Belum dikerjakan**. Tugas tanpa sprint berada di Backlog dan statusnya
  tidak dapat diubah sampai tugas ditambahkan ke sprint.
- Waktu mulai dan tenggat dapat dibiarkan kosong atau diatur saat
  membuat maupun mengedit tugas. Waktu mulai yang kosong tidak ditampilkan.
  Tenggat tidak mengubah status tugas; status **Selesai** tetap dikelola
  terpisah.
- Pilih judul kartu untuk membuka detail. Mode **Lihat** menampilkan data yang
  tersedia—judul, jadwal, detail Markdown, dan subtask—tanpa form; bagian tanpa
  data tidak ditampilkan. Gunakan tombol di samping judul untuk beralih ke mode
  **Edit** atau kembali ke **Lihat**. Jika belum ada perubahan, tombol
  **Simpan detail** dinonaktifkan dan modal menjelaskan bahwa belum ada
  perubahan untuk disimpan.
- Gunakan dropdown status untuk memindahkan tugas yang sudah berada dalam
  sprint ke status lain. Tugas Backlog tetap berstatus **Belum dikerjakan**
  sampai ditambahkan ke sprint.
- Pilih avatar di samping status untuk menetapkan tugas kepada anggota workspace.
  Pilih **Unassigned** untuk menghapus penetapan.
- Gunakan panah atas dan bawah untuk mengurutkan tugas. Pada Board, kartu juga
  dapat dipindahkan dengan menyeretnya.
- Tombol **×** menghapus tugas. Tugas induk tidak dapat dihapus selama masih
  memiliki subtask, aktif maupun terarsip; hapus subtask satu per satu terlebih
  dahulu. Subtask tidak ikut terhapus otomatis.
- Tugas berstatus selesai dapat dipindahkan ke Arsip. Gunakan pengaturan
  **Pindahkan tugas selesai ke Arsip setelah** untuk menentukan waktu
  perpindahan otomatis dalam hitungan hari.
  Arsip dan pemulihan berlaku
  mandiri untuk setiap tugas; tugas lain tidak ikut diarsipkan atau dipulihkan.

## Subtask

- Buat subtask dari bagian **Subtasks** pada detail tugas. Bagian dan aksi
  tambah subtask tidak tersedia pada tugas yang sudah menjadi subtask.
- Subtask adalah tugas mandiri dengan judul, detail Markdown, status, jadwal
  mulai/tenggat, dan penanggung jawab sendiri. Status awalnya selalu **Belum
  dikerjakan**; penanggung jawab kosong sampai dipilih saat pembuatan atau
  setelahnya. Subtask tidak mewarisi status maupun penanggung jawab tugas induk.
- Subtask tampil sebagai kartu atau baris biasa di Board dan List pada statusnya
  sendiri, dengan penanda judul tugas induk. Status, urutan, penetapan
  penanggung jawab, penghapusan, dan pengarsipan subtask dikelola seperti tugas
  lain. Mengubah subtask tidak mengubah status tugas induk.
- Kartu tugas induk menampilkan jumlah subtask aktif di samping judul.
- Detail tugas induk menampilkan daftar subtask aktif dan progres
  **selesai/total** dari subtask yang berstatus selesai. Tugas tanpa subtask
  tidak menampilkan progres. Subtask yang diarsipkan tetap ada di Archive dan
  hubungannya dengan induk tetap tersimpan.
- Pilih judul subtask pada daftar untuk membuka modal detail. Di mode **Lihat**,
  status, penanggung jawab, dan waktu dibuat ditampilkan. Informasi siapa dan
  kapan menugaskan ditampilkan jika tersedia. Status dan penanggung jawab dapat
  diubah langsung; gunakan tombol di samping judul untuk beralih ke **Edit** dan
  kembali ke **Lihat**. Tombol pensil membuka modal langsung dalam mode
  **Edit**.
- Mengarsipkan tugas induk tidak mengarsipkan subtask, dan mengarsipkan subtask
  tidak mengarsipkan induknya. Arsip dan pemulihan berlaku mandiri untuk tiap
  tugas; pengarsipan otomatis oleh retensi tidak mengubah aturan ini.
- Subtask mengikuti aturan akses workspace dan peran Tasks yang berlaku.
  Penanggung jawab subtask harus anggota workspace yang sama. Subtask tanpa
  sprint juga tetap berstatus **Belum dikerjakan** sampai ditambahkan ke sprint.

## Komentar

- Buka detail task atau subtask untuk membaca diskusi dan menambahkan komentar.
  Komentar utama dan balasannya diurutkan dari yang paling lama.
- Pilih **Balas** untuk menanggapi komentar. Balasan ke sebuah balasan tetap
  berada di thread komentar utama yang sama.
- Komentar berupa teks biasa dengan batas 2.000 karakter. Baris baru tetap
  ditampilkan; Markdown tidak dirender.
- Author dapat mengubah atau menghapus komentarnya. Owner workspace juga dapat
  menghapus komentar anggota lain. Komentar utama tidak dapat dihapus selama
  masih memiliki balasan; hapus balasannya terlebih dahulu.
- Pada task terarsip, komentar lama tetap dapat dibaca tetapi komentar baru
  tidak dapat ditambahkan sampai task dipulihkan. Menghapus task atau subtask
  juga menghapus semua komentarnya.
- Jika sebuah thread memiliki lebih dari 50 balasan, hanya 50 balasan pertama
  yang ditampilkan.

## Mengelola grup status

- Pilih tombol **+ Tambah grup** untuk membuat status baru.
- Di tampilan List, grup tertutup secara default. Pilih chevron untuk
  menampilkan tugas di dalam grup.
- Seret handle titik-titik pada judul grup, atau gunakan kontrol panah, untuk
  mengubah urutan grup.
- Grup khusus dapat diganti namanya atau dihapus dari kontrol grup.

## Berpindah workspace

Gunakan pemilih workspace di navigasi kiri untuk melihat tugas workspace lain.
Pada workspace bersama, avatar penanggung jawab menunjukkan anggota yang
ditugaskan pada setiap tugas.
