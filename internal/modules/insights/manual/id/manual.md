# Panduan Ringkasan

Ringkasan Workspace menampilkan kondisi task yang aktif dalam workspace yang
sedang dipilih. Semua angka snapshot dan metrik tim hanya berasal dari workspace
tersebut dan dapat dilihat oleh anggota aktif serta owner.

## Memilih workspace dan periode

- Gunakan pemilih workspace di bagian atas halaman untuk berpindah proyek.
- Pilihan **7 hari**, **14 hari**, dan **30 hari** dihitung mundur dari waktu
  permintaan dalam UTC.
- Pilih **Kustom**, lalu isi tanggal mulai dan tanggal akhir untuk rentang
  khusus. Tanggal akhir tidak boleh mendahului tanggal mulai.

## Membaca snapshot

- **Task aktif** menghitung seluruh task belum diarsipkan.
- **Belum ditugaskan** menghitung task aktif yang tidak memiliki penanggung
  jawab.
- **Terlambat** menghitung task aktif yang belum selesai dan tenggatnya telah
  lewat.
- Daftar menurut status menampilkan jumlah task aktif pada setiap status
  workflow workspace.

Task yang diarsipkan tidak dihitung pada snapshot. Angka ini tidak membuat
peringkat atau penilaian performa individu.

## Membaca metrik historis

- **Throughput** menghitung task yang pertama kali berpindah dari status belum
  selesai ke status selesai dalam periode. Membuka kembali lalu menyelesaikan
  lagi sebuah task tidak dihitung dua kali.
- **Waktu siklus median** dihitung dari perubahan pertama dari Todo ke status
  aktif, lalu perubahan penyelesaian pertama yang terjadi dalam periode.
  Subtask dihitung sebagai task tersendiri.
- Jika riwayat belum tersedia atau tidak ada task yang memenuhi syarat,
  halaman menampilkan keadaan belum tersedia atau kosong, bukan nol yang
  menyiratkan performa terukur.
- Waktu **Proyeksi terakhir diperbarui** menunjukkan kapan pemrosesan latar
  belakang berhasil memperbarui metrik. Jika pembaruan tertinggal, halaman
  menandainya sebagai data belum mutakhir.
