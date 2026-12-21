# Pesan

Modul Pesan memungkinkan pengguna mengirim pesan teks ke pengguna lain.

## Mengirim pesan

1. Buka endpoint pengiriman pesan.
2. Cari penerima berdasarkan email, lalu pilih dari daftar yang muncul.
3. Masukkan isi pesan.
4. Kirim pesan.

Pesan disimpan di database pengirim dengan status awal `pending`. Setelah proses latar belakang selesai, status berubah menjadi `delivered`.

## Membaca pesan

1. Buka daftar pesan diterima.
2. Pilih pesan yang belum dibaca.
3. Tandai sebagai dibaca.

Pengirim akan melihat status baca setelah proses latar belakang selesai.

## Status pengiriman

- `pending`: pesan sedang diproses.
- `delivered`: pesan telah sampai ke penerima.
- `failed`: pengiriman gagal dan dapat dicoba ulang.