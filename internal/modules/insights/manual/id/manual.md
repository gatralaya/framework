# Panduan Wawasan

Wawasan merangkum task dan metrik pada workspace yang dipilih.

## Workspace dan periode

Pilih periode **7**, **14**, atau **30 hari**, atau gunakan **Kustom** untuk
memilih rentang hingga dua tahun. Periode dihitung dalam UTC.

## Snapshot

- **Task aktif:** task yang belum diarsipkan.
- **Belum ditugaskan:** task aktif tanpa penanggung jawab.
- **Terlambat:** task aktif yang belum selesai dan melewati tenggat.
- Daftar status menunjukkan jumlah task aktif per status.

## Metrik

- **Throughput** menghitung task yang pertama kali selesai dalam periode.
  Task yang dibuka kembali tidak dihitung dua kali.
- **Median waktu siklus** mengukur waktu dari pertama kali task keluar dari
  Todo hingga pertama kali selesai dalam periode. Subtask dihitung tersendiri.
- Grafik menampilkan jumlah task yang selesai setiap hari.

Akun baru memiliki riwayat task contoh; pemberitahuan muncul jika periode
mencakup data tersebut. Akun lama tidak mendapat data contoh secara surut.

Jika riwayat status tidak tersedia, halaman menyatakannya. Ini berbeda dari
throughput nol, yang berarti riwayat tersedia tetapi tidak ada task yang selesai.
**Proyeksi terakhir diperbarui** menunjukkan waktu pembaruan metrik.

## Burndown dan Burnup Sprint

Buka **Tugas > Wawasan > Ringkasan** untuk melihat ringkasan workspace yang
sudah ada. Untuk melihat chart sprint, buka **Tugas > Wawasan > Burnup &
Burndown**. Halaman terbuka dengan tab **Burndown** terpilih. Gunakan tab
**Burndown** dan **Burnup** untuk berpindah grafik, lalu pilih workspace dan
sprint yang ingin dibaca. Daftar sprint hanya berasal dari workspace yang
dipilih.

- **Burndown** menampilkan sisa task yang belum selesai pada akhir setiap hari
  UTC.
- **Burnup** menampilkan task yang sudah selesai dan total scope sprint pada
  akhir setiap hari UTC.
- Jumlah nol yang benar tetap ditampilkan sebagai angka 0.
- Jika riwayat proyeksi belum mencakup awal periode, hari sebelum batas
  riwayat ditandai “Tidak tersedia” dan tidak dianggap bernilai nol.
- Tabel data harian menampilkan nilai setiap tanggal beserta nilai yang tidak
  tersedia.
- Jika riwayat belum tersedia atau pemuatan chart gagal, halaman menampilkan
  status yang jelas dan tidak menggambar hasil nol palsu.
- Pemberitahuan menandai task awal sintetis jika chart sprint terpilih
  menyertakannya; pemberitahuan tidak muncul jika periode yang ditampilkan
  tidak mencakupnya.

## Velocity

Buka **Tugas > Wawasan > Velocity**, lalu pilih workspace. Halaman
menampilkan tren untuk semua sprint dalam workspace terpilih, dalam urutan
kronologis. Velocity adalah jumlah record task yang selesai, termasuk subtask
yang dihitung sebagai item tersendiri; velocity bukan story point.

Tanggal acuan adalah tanggal akhir sprint jika tersedia. Jika sprint belum
memiliki tanggal akhir, tanggal acuan menggunakan tanggal UTC saat laporan
dimuat, sehingga nilainya dapat berubah. Grafik batang menunjukkan jumlah task
selesai pada tanggal acuan. Tabel merinci nama dan periode sprint, tanggal
acuan, velocity, serta status riwayat untuk setiap sprint.

- Angka **0** berarti riwayat tersedia dan tidak ada task yang selesai pada
  tanggal acuan.
- **Tanggal acuan belum tiba** berarti tanggal akhir sprint masih di masa
  depan; velocity belum tersedia.
- **Riwayat belum tersedia** berarti tanggal acuan sudah tiba, tetapi proyeksi
  belum memiliki data untuk tanggal tersebut. Nilai ini bukan nol.
- **Proyeksi terakhir diperbarui** menunjukkan tanggal pembaruan data bila
  tersedia. Pesan **Data mungkin tertunda** menandakan pembaruan proyeksi
  mungkin belum selesai.
- Pemberitahuan menandai task contoh sintetis jika task tersebut berkontribusi
  pada velocity yang ditampilkan.

Data bersumber dari proyeksi chart sprint yang tersedia. Tidak ada backfill
otomatis untuk riwayat sebelum proyeksi mulai tersedia, sehingga nilai sprint
lama dapat tetap ditandai **Riwayat belum tersedia**.
