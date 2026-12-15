# Panduan Wawasan

Wawasan menampilkan task dan metrik untuk workspace yang dipilih. Data hanya
mencakup workspace tersebut.

## Pilih workspace dan periode

- Gunakan pemilih workspace untuk memilih workspace.
- Pilih periode 7, 14, atau 30 hari. Periode dihitung mundur dalam UTC.
- Untuk rentang lain, pilih **Kustom**. Rentang maksimal dua tahun.

## Snapshot

- **Task aktif** adalah task yang belum diarsipkan.
- **Belum ditugaskan** adalah task aktif tanpa penanggung jawab.
- **Terlambat** adalah task aktif yang belum selesai dan sudah melewati tenggat.
- Daftar status menunjukkan jumlah task aktif di setiap status.

Task yang diarsipkan tidak masuk snapshot.

## Metrik

- **Jumlah task selesai** menghitung task yang pertama kali berpindah dari
  status belum selesai ke status selesai selama periode. Task yang dibuka
  kembali tidak dihitung dua kali.
- **Lama pengerjaan (nilai tengah)** dihitung dari pertama kali task keluar
  dari Todo hingga pertama kali selesai dalam periode. Nilai ini adalah median,
  bukan rata-rata. Subtask dihitung sendiri.
- Grafik menunjukkan jumlah task yang pertama kali selesai per hari. Hari
  tanpa penyelesaian bernilai nol.
- Kartu di bawah grafik menampilkan jumlah task selesai dan lama pengerjaan.
- Akun baru mendapat riwayat task starter sebagai data contoh. Metrik
  menghitung data ini dan menampilkan pemberitahuan saat periode mencakupnya.
  Akun lama tidak mendapat riwayat contoh secara surut.

Jika riwayat status belum tersedia, halaman menyatakannya; kondisi ini berbeda
dari periode dengan nol task selesai. **Proyeksi terakhir diperbarui**
menunjukkan tanggal pemrosesan metrik terakhir.
