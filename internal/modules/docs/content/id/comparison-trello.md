---
title: Perbandingan dengan Trello
description: Perbandingan singkat Gatra Framework dengan Trello, termasuk model harga per pengguna dan isu penetapan harga.
section: Perbandingan
order: 6
---

## Ruang lingkup

Halaman ini membandingkan Gatra Framework (khususnya modul Tasks di repo ini)
dengan [Trello](https://trello.com) (Atlassian) berdasarkan informasi publik
yang tersedia per Desember 2026. Trello adalah aplikasi papan Kanban yang
di-host vendor, populer untuk tim kecil. Gatra Framework menyediakan modul Tasks
bawaan (papan Kanban, daftar, arsip, grup status, assignment) yang berjalan
pada instance yang Anda host sendiri.

Perbandingan ini bukan klaim kesetaraan fitur penuh; untuk detail Trello selalu
rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repo ini) | Trello |
|---|---|---|
| Bentuk produk | Framework modular monolith Go yang Anda host sendiri; modul Tasks bawaan. | Layanan SaaS yang di-host vendor (Trello/Atlassian). |
| Model harga | AGPLv3 gratis; lisensi komersial opsional (usulan). Tidak ada biaya per pengguna. | Per pengguna per bulan dengan tingkatan (Free/Standard/Premium/Enterprise). |
| Batas pengguna gratis | Tidak ada batas seat dari Gatra; batas infrastruktur Anda sendiri. | Free hingga 10 kolaborator per Workspace. |
| Hosting | Self-hosted pada VM Anda (satu binary Go + SQLite). | Cloud vendor; tidak ada opsi self-host. |
| Fitur papan | Kanban, daftar, arsip, backlog, grup status kustom (maks 12), assignment, komentar, lampiran. | Papan Kanban, kartu, checklist, label, power-up, tampilan kalender/timeline/tabel (Premium). |
| Otomasi | Pekerjaan latar belakang (arsip) via job scheduler. | Workspace command runs (250 Free / 1.000 Standard / tanpa batas Premium). |
| Integrasi | Tidak ada integrasi bawaan; API JSON. | Power-up dan integrasi pihak ketiga. |
| Data | SQLite per tenant; data tetap di infrastruktur Anda. | Data di cloud vendor; ekspor tersedia (Premium). |
| AI | Tidak ada AI bawaan. | Fitur AI pada Standard ke atas. |

## Masalah pricing (Trello)

Trello memakai model harga per pengguna dengan tingkatan. Biaya tumbuh seiring
jumlah pengguna dan fitur yang dibutuhkan. Beberapa isu yang perlu
diperhatikan:

- **Penagihan per pengguna:** setiap anggota Workspace dan tamu multi-papan
  dikenakan biaya. Tim yang tumbuh cepat akan melihat tagihan naik seiring
  jumlah anggota.
- **Tamu multi-papan dikenakan biaya:** tamu pada satu papan gratis pada paket
  berbayar, tetapi orang yang sama pada dua papan atau lebih di Workspace yang
  sama dihitung sebagai tamu multi-papan dan dikenakan biaya penuh seperti
  anggota.
- **Tagihan ganda antar-Workspace:** jika Anda meningkatkan beberapa Workspace
  yang berbagi anggota yang sama, Anda membayar beberapa kali untuk orang yang
  sama. Konsolidasikan papan ke satu Workspace sebelum meningkatkan paket.
- **Gating fitur:** tampilan Calendar, Timeline, Table, Dashboard, dan Map
  hanya pada Premium ($10/kursi/bulan tahunan). Ekspor data dan kontrol admin
  juga Premium.
- **Batas Free:** Free hanya 10 kolaborator per Workspace, 10 papan per
  Workspace, file 10 MB, dan 250 automation runs per bulan.
- **Kenaikan harga Feb 2027:** mulai perpanjangan pada atau setelah
  1 Februari 2027, Standard naik dari $5 menjadi $6 dan Premium dari $10
  menjadi $12 per pengguna per bulan (ditagih tahunan). Enterprise tidak
  berubah "saat ini".
- **Enterprise dengan minimum:** Enterprise mulai $17,50/kursi/bulan tahunan
  untuk 50–250 pengguna, dengan minimum 50 kursi dan pengeluaran minimum
  $10.000; harga per kursi turun di atas 250 pengguna.

### Perkiraan biaya tahunan (ilustrasi)

| Ukuran tim | Trello Standard (tahunan, per pengguna) | Trello Premium (tahunan, per pengguna) | Gatra (self-hosted) |
|---|---:|---:|---:|
| 5 pengguna | ~$300/tahun ($5×5×12) | ~$600/tahun | Rp0 lisensi (AGPLv3) + biaya infrastruktur |
| 10 pengguna | ~$600/tahun | ~$1.200/tahun | Rp0 lisensi + biaya infrastruktur |
| 25 pengguna | ~$1.500/tahun | ~$3.000/tahun | Rp0 lisensi + biaya infrastruktur |

Catatan: angka Trello adalah tarif tahunan per pengguna per Desember 2026 sebelum
kenaikan Feb 2027. Gatra tidak membebankan biaya per pengguna; biaya yang
timbul adalah infrastruktur (VM, backup) dan, bila memilih lisensi komersial,
biaya lisensi tahunan (usulan, lihat halaman
[Lisensi dan penggunaan komersial](licensing-commercial-use)).

## Kapan memilih yang mana

- **Pilih Gatra Framework** bila Anda ingin alat pelacakan tugas yang
  self-hosted, tanpa biaya per pengguna, dengan data tetap di infrastruktur
  sendiri, dan tim yang nyaman mengelola VM. Cocok untuk tim kecil/menengah yang
  hanya butuh Kanban, daftar, arsip, dan assignment tanpa ekosistem besar.
- **Pilih Trello** bila Anda membutuhkan papan Kanban yang ringan dan murah
  dengan power-up dan integrasi, dukungan vendor, dan bersedia membayar per
  pengguna. Cocok untuk tim kecil yang bekerja dengan papan dan kartu.

## Catatan akurasi

Fakta Trello di halaman ini diringkas dari halaman harga Trello yang diakses
Desember 2026. Harga, paket, dan aturan tamu dapat berubah; selalu rujuk
[halaman harga Trello](https://trello.com/pricing) untuk informasi terbaru.
Lihat juga [Perbandingan dengan Asana](comparison-asana),
[Perbandingan dengan Jira](comparison-jira), dan
[Lisensi dan penggunaan komersial](licensing-commercial-use).
