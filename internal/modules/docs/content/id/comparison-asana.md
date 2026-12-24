---
title: Perbandingan dengan Asana
description: Perbandingan singkat Gatra Framework dengan Asana, termasuk model harga per kursi dan isu penetapan harga.
section: Perbandingan
order: 5
---

## Ruang lingkup

Halaman ini membandingkan Gatra Framework (khususnya modul Tasks dan Workspaces
di repo ini) dengan [Asana](https://asana.com) berdasarkan informasi publik
yang tersedia per Desember 2026. Asana adalah layanan manajemen kerja yang
di-host vendor dengan tampilan daftar, papan, kalender, timeline/Gantt, dan
fitur perencanaan tim. Gatra Framework menyediakan modul Tasks bawaan (papan
Kanban, daftar, arsip, grup status, assignment) yang berjalan pada instance
yang Anda host sendiri.

Perbandingan ini bukan klaim kesetaraan fitur penuh; untuk detail Asana selalu
rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repo ini) | Asana |
|---|---|---|
| Bentuk produk | Framework modular monolith Go yang Anda host sendiri; modul Tasks bawaan. | Layanan SaaS yang di-host vendor (Asana Cloud). |
| Model harga | AGPLv3 gratis; lisensi komersial opsional (usulan). Tidak ada biaya per pengguna. | Per kursi per bulan dengan tingkatan (Personal/Starter/Advanced/Enterprise). |
| Batas pengguna gratis | Tidak ada batas seat dari Gatra; batas infrastruktur Anda sendiri. | Personal hingga 2 pengguna. |
| Hosting | Self-hosted pada VM Anda (satu binary Go + SQLite). | Cloud vendor; tidak ada opsi self-host. |
| Fitur papan | Kanban, daftar, arsip, backlog, grup status kustom (maks 12), assignment, komentar, lampiran. | Daftar, papan, kalender, timeline/Gantt, dependensi tugas, milestone. |
| Perencanaan | Grup status per workspace; aturan izin owner/member. | Portofolio, tujuan (goals), manajemen sumber daya, pelacakan waktu (Advanced). |
| Integrasi | Tidak ada integrasi bawaan; API JSON. | 100+ integrasi gratis; form, dashboard, otomasi. |
| Otomasi | Pekerjaan latar belakang (arsip) via job scheduler. | Aturan otomasi tanpa kode (Starter ke atas). |
| Data | SQLite per tenant; data tetap di infrastruktur Anda. | Data di cloud vendor; ekspor tersedia. |
| AI | Tidak ada AI bawaan. | AI Studio dengan kredit bulanan per akun (Starter ke atas). |

## Masalah pricing (Asana)

Asana memakai model harga per kursi dengan tingkatan. Biaya tumbuh seiring
jumlah pengguna dan fitur yang dibutuhkan. Beberapa isu yang perlu
diperhatikan:

- **Penagihan per kursi:** setiap pengguna aktif dikenakan biaya. Tim yang
  tumbuh cepat akan melihat tagihan naik seiring jumlah anggota.
- **Penjualan kursi dalam "bucket":** kursi tidak selalu dijual satu per satu.
  Untuk 2–5 pengguna: satu per satu; lalu kelipatan 5 hingga 30, kelipatan
  10 hingga 100, kelipatan 25 hingga 500, dan kelipatan 50 di atasnya. Tim
  6 orang membayar 10 kursi; tim 7 orang juga membayar 10 kursi.
- **Gating fitur:** fitur perencanaan (timeline/Gantt, dependensi, milestone,
  form, dashboard, otomasi) mulai pada Starter ($10,99/kursi/bulan tahunan);
  portofolio, tujuan, manajemen sumber daya, persetujuan, dan pelacakan waktu
  hanya pada Advanced ($24,99/kursi/bulan tahunan). SAML/SCIM hanya pada
  Enterprise (harga dengan penawaran).
- **AI dengan batas kredit:** AI Studio memberi kredit bulanan per akun (50K
  Starter, 75K Advanced, 200K Enterprise). Penggunaan di luar jatah dapat
  memerlukan biaya tambahan.
- **Aturan tamu:** tamu pada domain email berbeda gratis pada paket berbayar,
  tetapi siapa pun pada domain perusahaan Anda memakai kursi berbayar.
- **Skala kecil:** Personal hanya 2 pengguna; tim 3 orang harus naik ke paket
  berbayar. Untuk tim kecil yang hanya butuh papan Kanban, ini bisa berlebihan.

### Perkiraan biaya tahunan (ilustrasi)

| Ukuran tim | Asana Starter (tahunan, per kursi) | Asana Advanced (tahunan, per kursi) | Gatra (self-hosted) |
|---|---:|---:|---:|
| 2 pengguna | Gratis (Personal) | Gratis (Personal) | Rp0 lisensi (AGPLv3) + biaya infrastruktur |
| 5 pengguna | ~$659,40/tahun ($10,99×5×12) | ~$1.499,40/tahun | Rp0 lisensi + biaya infrastruktur |
| 10 pengguna | ~$1.318,80/tahun (10 kursi) | ~$2.998,80/tahun (10 kursi) | Rp0 lisensi + biaya infrastruktur |
| 30 pengguna | ~$3.956,40/tahun (30 kursi) | ~$8.996,40/tahun (30 kursi) | Rp0 lisensi + biaya infrastruktur |

Catatan: angka Asana adalah tarif tahunan per kursi per Desember 2026; kursi
dijual dalam bucket sehingga tim kecil mungkin membayar lebih dari jumlah
anggotanya. Gatra tidak membebankan biaya per pengguna; biaya yang timbul
adalah infrastruktur (VM, backup) dan, bila memilih lisensi komersial, biaya
lisensi tahunan (usulan, lihat halaman
[Lisensi dan penggunaan komersial](licensing-commercial-use)).

## Kapan memilih yang mana

- **Pilih Gatra Framework** bila Anda ingin alat pelacakan tugas yang
  self-hosted, tanpa biaya per kursi, dengan data tetap di infrastruktur
  sendiri, dan tim yang nyaman mengelola VM. Cocok untuk tim kecil/menengah yang
  hanya butuh Kanban, daftar, arsip, dan assignment tanpa ekosistem besar.
- **Pilih Asana** bila Anda membutuhkan manajemen kerja yang lengkap (timeline,
  portofolio, tujuan, otomasi, integrasi), dukungan vendor, dan bersedia membayar
  per kursi. Cocok untuk tim yang mengelola banyak proyek dan kapasitas.

## Catatan akurasi

Fakta Asana di halaman ini diringkas dari halaman harga Asana yang diakses
Desember 2026. Harga, paket, dan aturan kursi dapat berubah; selalu rujuk
[halaman harga Asana](https://asana.com/pricing) untuk informasi terbaru. Lihat
juga [Perbandingan dengan Jira](comparison-jira) dan
[Lisensi dan penggunaan komersial](licensing-commercial-use).
