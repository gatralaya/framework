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
