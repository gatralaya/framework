---
title: Perbandingan dengan Linear
description: Perbandingan singkat Gatra Framework dengan Linear, mencakup harga dan ruang lingkup fitur.
section: Perbandingan
order: 11
---

## Cakupan

Halaman ini membandingkan Gatra Framework (khususnya modul Tasks dan
Workspaces di repositori ini) dengan [Linear](https://linear.app) berdasarkan
informasi publik per Desember 2026. Linear adalah alat manajemen proyek untuk
tim perangkat lunak dengan issue, cycle, project, dan roadmap. Gatra Framework
menyediakan modul Tasks bawaan (papan Kanban, daftar, arsip, grup status,
penugasan) yang berjalan pada instance yang Anda host sendiri.

Perbandingan ini bukan klaim kesetaraan fitur lengkap; untuk detail Linear,
selalu rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repositori ini) | Linear |
|---|---|---|
| Bentuk produk | Framework modular monolith Go self-hosted; modul Tasks bawaan. | SaaS vendor untuk tim perangkat lunak. |
| Model harga | AGPLv3 gratis; lisensi komersial opsional (usulan). Tanpa biaya per pengguna. | Tingkat gratis; paket berbayar per pengguna per bulan. |
| Batas pengguna gratis | Tanpa batas kursi dari Gatra; dibatasi infrastruktur Anda. | Tingkat gratis untuk tim kecil; paket berbayar untuk tim lebih besar. |
| Hosting | Self-hosted di VM Anda (satu biner Go + SQLite). | Cloud vendor; tanpa opsi self-host. |
| Fitur papan | Kanban, daftar, arsip, backlog, grup status kustom (maks 12), penugasan, komentar, lampiran. | Issue, papan, daftar, cycle, project, label, prioritas, komentar, lampiran. |
| Perencanaan | Grup status per workspace; aturan izin owner/member. | Cycle, project, roadmap, milestone. |
| Integrasi | Tanpa integrasi bawaan; JSON API. | Integrasi dengan GitHub, GitLab, Slack, dan lainnya. |
| Otomasi | Pekerjaan latar belakang (arsip) via penjadwal job. | Otomasi alur kerja dan templat. |
| Data | SQLite per tenant; data tetap di infrastruktur Anda. | Data di cloud vendor; ekspor tersedia. |
| AI | Tanpa AI bawaan. | Fitur AI dapat tersedia tergantung paket. |

## Masalah harga (Linear)

Linear menggunakan model harga per pengguna dengan tingkat gratis untuk tim
kecil. Biaya bertambah dengan jumlah pengguna dan fitur yang dibutuhkan. Poin
yang perlu dipertimbangkan:

- **Penagihan per pengguna:** paket berbayar menagih per pengguna aktif per
  bulan.
- **Pembatasan fitur:** fitur lanjutan (roadmap, analitik, SSO, dan lainnya)
  dapat dibatasi pada paket lebih tinggi.
- **Batas tingkat gratis:** paket gratis mencakup jumlah pengguna kecil dan
  dapat membatasi riwayat atau fitur.

### Estimasi biaya tahunan (ilustrasi)

| Ukuran tim | Linear (berbayar, tahunan, per pengguna) | Gatra (self-hosted) |
|---|---:|---:|
| 5 pengguna | Paket berbayar per pengguna x 5 x 12 | $0 lisensi (AGPLv3) + biaya infrastruktur |
| 10 pengguna | Paket berbayar per pengguna x 10 x 12 | $0 lisensi + biaya infrastruktur |
| 30 pengguna | Paket berbayar per pengguna x 30 x 12 | $0 lisensi + biaya infrastruktur |

Catatan: Angka Linear tergantung paket yang dipilih dan tarif tahunan per
Desember 2026. Gatra tidak menagih per pengguna; biayanya adalah infrastruktur
(VM, backup) dan, jika Anda memilih lisensi komersial, biaya lisensi tahunan
(usulan; lihat halaman [Lisensi dan penggunaan komersial](licensing-commercial-use)).

## Kapan memilih masing-masing

- **Pilih Gatra Framework** jika Anda menginginkan pelacak tugas self-hosted
  tanpa biaya per kursi, data tetap di infrastruktur sendiri, dan tim nyaman
  mengelola VM. Cocok untuk tim kecil/menengah yang hanya butuh Kanban,
  daftar, arsip, dan penugasan tanpa ekosistem besar.
- **Pilih Linear** jika Anda membutuhkan alat yang rapi untuk pengiriman
  perangkat lunak (issue, cycle, project, roadmap) dan bersedia membayar per
  pengguna untuk dukungan vendor dan integrasi. Cocok untuk tim produk dan
  engineering.

## Catatan akurasi

Fakta Linear pada halaman ini diringkas dari halaman harga Linear yang diakses
pada Desember 2026. Harga, paket, dan fitur dapat berubah; selalu rujuk
[halaman harga Linear](https://linear.app/pricing) untuk informasi terbaru.
Lihat juga [Perbandingan dengan Jira](comparison-jira) dan
[Lisensi dan penggunaan komersial](licensing-commercial-use).
