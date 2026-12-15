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
