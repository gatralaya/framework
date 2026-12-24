---
title: Perbandingan dengan Wrike
description: Perbandingan singkat Gatra Framework dengan Wrike, mencakup harga dan ruang lingkup fitur.
section: Perbandingan
order: 12
---

## Cakupan

Halaman ini membandingkan Gatra Framework (khususnya modul Tasks dan
Workspaces di repositori ini) dengan [Wrike](https://www.wrike.com)
berdasarkan informasi publik per Desember 2026. Wrike adalah platform
manajemen kerja dengan task, project, dashboard, dan perencanaan sumber daya.
Gatra Framework menyediakan modul Tasks bawaan (papan Kanban, daftar, arsip,
grup status, penugasan) yang berjalan pada instance yang Anda host sendiri.

Perbandingan ini bukan klaim kesetaraan fitur lengkap; untuk detail Wrike,
selalu rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repositori ini) | Wrike |
|---|---|---|
| Bentuk produk | Framework modular monolith Go self-hosted; modul Tasks bawaan. | Platform manajemen kerja vendor. |
| Model harga | AGPLv3 gratis; lisensi komersial opsional (usulan). Tanpa biaya per pengguna. | Tingkat gratis; paket berbayar per pengguna per bulan. |
| Batas pengguna gratis | Tanpa batas kursi dari Gatra; dibatasi infrastruktur Anda. | Tingkat gratis untuk tim kecil; paket berbayar untuk tim lebih besar. |
| Hosting | Self-hosted di VM Anda (satu biner Go + SQLite). | Cloud vendor; tanpa opsi self-host. |
| Fitur papan | Kanban, daftar, arsip, backlog, grup status kustom (maks 12), penugasan, komentar, lampiran. | Task, project, tampilan Kanban/Gantt, alur kerja kustom, komentar, lampiran. |
| Perencanaan | Grup status per workspace; aturan izin owner/member. | Project, folder, Gantt, perencanaan sumber daya, beban kerja. |
| Integrasi | Tanpa integrasi bawaan; JSON API. | Integrasi dengan alat bisnis umum. |
| Otomasi | Pekerjaan latar belakang (arsip) via penjadwal job. | Aturan otomasi dan formulir permintaan. |
| Data | SQLite per tenant; data tetap di infrastruktur Anda. | Data di cloud vendor; ekspor tersedia. |
| AI | Tanpa AI bawaan. | Fitur AI dapat tersedia tergantung paket. |

## Masalah harga (Wrike)

Wrike menggunakan model harga per pengguna dengan tingkat gratis. Biaya
bertambah dengan jumlah pengguna dan fitur yang dibutuhkan. Poin yang perlu
dipertimbangkan:

- **Penagihan per pengguna:** paket berbayar menagih per pengguna per bulan.
- **Pembatasan fitur:** fitur lanjutan (Gantt, perencanaan sumber daya,
  analitik, SSO, dan lainnya) dapat dibatasi pada paket lebih tinggi.
- **Batas tingkat gratis:** paket gratis mencakup jumlah pengguna kecil dan
  dapat membatasi fitur.

### Estimasi biaya tahunan (ilustrasi)

| Ukuran tim | Wrike (berbayar, tahunan, per pengguna) | Gatra (self-hosted) |
|---|---:|---:|
| 5 pengguna | Paket berbayar per pengguna x 5 x 12 | $0 lisensi (AGPLv3) + biaya infrastruktur |
| 10 pengguna | Paket berbayar per pengguna x 10 x 12 | $0 lisensi + biaya infrastruktur |
| 30 pengguna | Paket berbayar per pengguna x 30 x 12 | $0 lisensi + biaya infrastruktur |

Catatan: Angka Wrike tergantung paket yang dipilih dan tarif tahunan per
Desember 2026. Gatra tidak menagih per pengguna; biayanya adalah infrastruktur
(VM, backup) dan, jika Anda memilih lisensi komersial, biaya lisensi tahunan
(usulan; lihat halaman [Lisensi dan penggunaan komersial](licensing-commercial-use)).

## Kapan memilih masing-masing

- **Pilih Gatra Framework** jika Anda menginginkan pelacak tugas self-hosted
  tanpa biaya per kursi, data tetap di infrastruktur sendiri, dan tim nyaman
  mengelola VM. Cocok untuk tim kecil/menengah yang hanya butuh Kanban,
  daftar, arsip, dan penugasan tanpa ekosistem besar.
- **Pilih Wrike** jika Anda membutuhkan platform manajemen kerja yang lebih
  luas (project, Gantt, perencanaan sumber daya, dashboard) dan bersedia
  membayar per pengguna untuk dukungan vendor dan integrasi. Cocok untuk tim
  yang mengelola banyak project dan kapasitas.

## Catatan akurasi

Fakta Wrike pada halaman ini diringkas dari halaman harga Wrike yang diakses
pada Desember 2026. Harga, paket, dan fitur dapat berubah; selalu rujuk
[halaman harga Wrike](https://www.wrike.com/price/) untuk informasi terbaru.
Lihat juga [Perbandingan dengan Jira](comparison-jira) dan
[Lisensi dan penggunaan komersial](licensing-commercial-use).
