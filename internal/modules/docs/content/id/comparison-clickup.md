---
title: Perbandingan dengan ClickUp
description: Perbandingan singkat Gatra Framework dengan ClickUp, termasuk model harga per pengguna dan isu penetapan harga.
section: Perbandingan
order: 7
---

## Ruang lingkup

Halaman ini membandingkan Gatra Framework (khususnya modul Tasks di repo ini)
dengan [ClickUp](https://clickup.com) berdasarkan informasi publik yang tersedia
per Desember 2026. ClickUp adalah platform kerja yang di-host vendor dengan
tugas, dokumen, chat, tujuan, dan AI dalam satu workspace. Gatra Framework
menyediakan modul Tasks bawaan (papan Kanban, daftar, arsip, grup status,
assignment) yang berjalan pada instance yang Anda host sendiri.

Perbandingan ini bukan klaim kesetaraan fitur penuh; untuk detail ClickUp
selalu rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repo ini) | ClickUp |
|---|---|---|
| Bentuk produk | Framework modular monolith Go yang Anda host sendiri; modul Tasks bawaan. | Platform kerja yang di-host vendor (ClickUp Cloud). |
| Model harga | AGPLv3 gratis; lisensi komersial opsional (usulan). Tidak ada biaya per pengguna. | Per pengguna per bulan dengan tingkatan (Free Forever/Core/Business/Enterprise/Max). |
| Batas pengguna gratis | Tidak ada batas seat dari Gatra; batas infrastruktur Anda sendiri. | Free Forever tanpa batas anggota, tetapi storage 60 MB dan 5 Space. |
| Hosting | Self-hosted pada VM Anda (satu binary Go + SQLite). | Cloud vendor; tidak ada opsi self-host. |
| Fitur papan | Kanban, daftar, arsip, backlog, grup status kustom (maks 12), assignment, komentar, lampiran. | Daftar, papan, Gantt, kalender, timeline, workload, dokumen, chat, tujuan. |
| Otomasi | Pekerjaan latar belakang (arsip) via job scheduler. | 100/1.000/10.000/1.000.000 aksi otomasi per bulan sesuai paket. |
| Integrasi | Tidak ada integrasi bawaan; API JSON. | Integrasi Google Drive/Dropbox/OneDrive, MCP, dan lainnya. |
| Data | SQLite per tenant; data tetap di infrastruktur Anda. | Data di cloud vendor; ekspor tersedia. |
| AI | Tidak ada AI bawaan. | ClickUp Brain dengan kredit AI per pengguna per bulan (paket berbayar). |

## Masalah pricing (ClickUp)

ClickUp memakai model harga per pengguna dengan tingkatan. Biaya tumbuh seiring
jumlah pengguna dan fitur yang dibutuhkan. Beberapa isu yang perlu
diperhatikan:

- **Penagihan per pengguna:** setiap anggota Workspace dikenakan biaya pada paket
  berbayar. Tim yang tumbuh cepat akan melihat tagihan naik seiring jumlah
  anggota.
- **Fitur "trial" pada Core:** pada paket Core, dashboard, timeline, workload,
  mind map, sprint points, dan Brain hanya tersedia sebagai trial yang tidak
  reset. Fitur-fitur ini baru sepenuhnya tersedia pada Business.
- **Gating fitur:** dashboard, timeline, workload, timesheet, dan Google SSO
  hanya pada Business ($17/kursi/bulan tahunan). SAML, SCIM, audit log, dan
  residensi data hanya pada Enterprise (harga dengan penawaran).
- **Kredit AI dengan batas:** AI credits per pengguna per bulan (1.000 Core,
  1.500 Business, 3.000 Enterprise, 10.000 Max), dipool per Workspace. Kredit
  tambahan berbiaya $10 per 10.000.
- **Batas Free:** Free Forever hanya 60 MB storage, 5 Space, 100 aksi
  otomasi per bulan, 100 MCP calls per hari, 3 whiteboard, dan riwayat chat
  90 hari. Custom field, Gantt, dan pelacakan waktu hanya trial.
- **Paket Max mahal:** Max $100/kursi/bulan tahunan untuk fitur AI lanjutan,
  jauh lebih mahal dari paket lain.

### Perkiraan biaya tahunan (ilustrasi)

| Ukuran tim | ClickUp Core (tahunan, per pengguna) | ClickUp Business (tahunan, per pengguna) | Gatra (self-hosted) |
|---|---:|---:|---:|
| 5 pengguna | ~$540/tahun ($9×5×12) | ~$1.020/tahun | Rp0 lisensi (AGPLv3) + biaya infrastruktur |
| 10 pengguna | ~$1.080/tahun | ~$2.040/tahun | Rp0 lisensi + biaya infrastruktur |
| 25 pengguna | ~$2.700/tahun | ~$5.100/tahun | Rp0 lisensi + biaya infrastruktur |

Catatan: angka ClickUp adalah tarif tahunan per pengguna per Desember 2026.
Gatra tidak membebankan biaya per pengguna; biaya yang timbul adalah
infrastruktur (VM, backup) dan, bila memilih lisensi komersial, biaya lisensi
tahunan (usulan, lihat halaman
[Lisensi dan penggunaan komersial](licensing-commercial-use)).

## Kapan memilih yang mana

- **Pilih Gatra Framework** bila Anda ingin alat pelacakan tugas yang
  self-hosted, tanpa biaya per pengguna, dengan data tetap di infrastruktur
  sendiri, dan tim yang nyaman mengelola VM. Cocok untuk tim kecil/menengah yang
  hanya butuh Kanban, daftar, arsip, dan assignment tanpa ekosistem besar.
- **Pilih ClickUp** bila Anda membutuhkan platform kerja yang lengkap (dokumen,
  chat, tujuan, AI, otomasi), dukungan vendor, dan bersedia membayar per
  pengguna. Cocok untuk tim yang ingin satu alat untuk banyak kebutuhan.

## Catatan akurasi

Fakta ClickUp di halaman ini diringkas dari halaman harga ClickUp yang diakses
Desember 2026. Harga, paket, dan batas fitur dapat berubah; selalu rujuk
[halaman harga ClickUp](https://clickup.com/pricing) untuk informasi terbaru.
Lihat juga [Perbandingan dengan Trello](comparison-trello),
[Perbandingan dengan Asana](comparison-asana),
[Perbandingan dengan Jira](comparison-jira), dan
[Lisensi dan penggunaan komersial](licensing-commercial-use).
