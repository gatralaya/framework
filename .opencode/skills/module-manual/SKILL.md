---
name: module-manual
description: Menulis dan menyinkronkan manual bilingual setiap modul Gatra saat modul atau alur penggunanya ditambah maupun diubah.
---

# Manual Modul Bilingual

Gunakan skill ini setiap kali membuat modul atau mengubah kemampuan, perilaku,
navigasi, kontrol, konfigurasi, atau alur pengguna pada modul yang sudah ada.
Manual adalah panduan penggunaan/operasional untuk modul, bukan dokumentasi
implementasi internal.

## Aturan wajib

- Setiap modul memiliki pasangan manual:
  - `internal/modules/<nama>/manual/id/manual.md`
  - `internal/modules/<nama>/manual/en/manual.md`
- Untuk modul baru, buat kedua file. Untuk modul yang diubah, baca manual
  pasangannya dan perbarui keduanya bila perubahan memengaruhi pengguna atau
  operator.
- Kedua bahasa harus memiliki cakupan dan struktur setara. Lokalkan judul,
  heading, dan prosa; pertahankan nama kontrol, identifier, route, perintah,
  key konfigurasi, dan sintaks yang harus dicocokkan pengguna.
- Manual modul ber-UI menjelaskan tujuan halaman dan cara menjalankan tugas
  utamanya. Modul tanpa UI menjelaskan fungsi, konfigurasi, atau langkah
  operasional yang relevan.
- Jangan mendokumentasikan detail implementasi yang tidak membantu penggunaan.
  Jangan menyatakan perilaku, akses, atau konfigurasi yang belum diterapkan.
- Perubahan internal murni yang tidak mengubah kemampuan atau tindakan
  pengguna/operator tidak memerlukan perubahan prosa manual; tetap periksa
  apakah perubahan tersebut mengungkap ketidaksesuaian manual yang sudah ada.

## Alur kerja

1. Identifikasi modul yang berubah dan semua perubahan yang terlihat oleh
   pengguna/operator: fitur, aksi, state, navigasi, permission, konfigurasi,
   atau perilaku.
2. Baca manual Indonesia dan Inggris yang ada. Jika salah satu belum ada,
   buat pasangan lengkap sebelum menyelesaikan perubahan modul.
3. Perbarui kedua manual dalam perubahan yang sama. Pertahankan topik dan urutan
   heading setara; terjemahkan prosa dengan alami, bukan sekadar menyalin teks.
4. Jika modul menampilkan manual dalam UI, pastikan kedua file dipilih sesuai
   locale aktif dan ditampilkan melalui komponen manual modul. Ikuti pola
   terdekat, seperti `TaskManual`, `WorkspaceManual`, atau `DashboardManual`.
5. Pastikan tautan, nama kontrol, langkah, dan konfigurasi pada kedua manual
   cocok dengan implementasi setelah perubahan.
6. Jalankan tes modul dan tes komponen manual bila ada. Untuk perubahan
   `.ts/.tsx`, jalankan juga `bun run tsc --noEmit`. Jika bundle modul
   mengimpor Markdown mentah, jalankan build modul dan pastikan loader Markdown
   dikonfigurasi.

## Batas perubahan

Jangan mengubah fitur atau perilaku produk hanya untuk mencocokkan manual.
Jika implementasi dan manual berbeda, pastikan kebutuhan pengguna terlebih
dahulu melalui perubahan kode atau klarifikasi, lalu sinkronkan kedua bahasa.
