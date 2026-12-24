---
title: Perbandingan dengan Jira
description: Perbandingan singkat Gatra Framework dengan Jira, termasuk model harga per pengguna dan isu penetapan harga.
section: Perbandingan
order: 4
---

## Ruang lingkup

Halaman ini membandingkan Gatra Framework (khususnya modul Tasks dan Workspaces
di repo ini) dengan [Jira](https://www.atlassian.com/software/jira) (Atlassian)
berdasarkan informasi publik yang tersedia per Desember 2026. Jira adalah layanan
pelacakan pekerjaan (issue tracker) yang di-host Atlassian dengan papan
Scrum/Kanban, alur kerja yang dapat dikonfigurasi, dan ekosistem Marketplace.
Gatra Framework menyediakan modul Tasks bawaan (papan Kanban, daftar, arsip,
grup status, assignment) yang berjalan pada instance yang Anda host sendiri.

Perbandingan ini bukan klaim kesetaraan fitur penuh; untuk detail Jira selalu
rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repo ini) | Jira (Atlassian) |
|---|---|---|
| Bentuk produk | Framework modular monolith Go yang Anda host sendiri; modul Tasks bawaan. | Layanan SaaS yang di-host Atlassian (Jira Cloud); Data Center self-managed (EOL 28 Maret 2029). |
| Model harga | AGPLv3 gratis; lisensi komersial opsional (usulan). Tidak ada biaya per pengguna. | Per pengguna per bulan dengan tingkatan volume (Free/Standard/Premium/Enterprise). |
| Batas pengguna gratis | Tidak ada batas seat dari Gatra; batas infrastruktur Anda sendiri. | Free hingga 10 pengguna. |
| Hosting | Self-hosted pada VM Anda (satu binary Go + SQLite). | Cloud Atlassian; Data Center self-hosted (penjualan baru ditutup 30 Maret 2026). |
| Fitur papan | Kanban, daftar, arsip, backlog, grup status kustom (maks 12), assignment, komentar, lampiran. | Scrum/Kanban board, backlog, sprint, epic, JQL, automation, Marketplace apps. |
| Alur kerja | Grup status per workspace; aturan izin owner/member. | Alur kerja yang dapat dikonfigurasi per proyek; skema izin. |
| Integrasi dev | Tidak ada integrasi Git bawaan; API JSON. | Integrasi GitHub/GitLab/Bitbucket bawaan, CI/CD. |
| Pencarian | Pencarian dokumen (Search API). | JQL (Jira Query Language). |
| Data | SQLite per tenant; data tetap di infrastruktur Anda. | Data di cloud Atlassian; ekspor tersedia. |
| AI | Tidak ada AI bawaan. | Rovo (AI) pada Standard/Premium/Enterprise dengan kredit. |

## Masalah pricing (Jira)

Jira memakai model harga per pengguna dengan tingkatan volume. Biaya tumbuh
seiring jumlah pengguna dan fitur yang dibutuhkan. Beberapa isu yang perlu
diperhatikan:

- **Penagihan per pengguna:** setiap pengguna aktif dikenakan biaya. Tim yang
  tumbuh cepat akan melihat tagihan naik seiring jumlah anggota.
- **Gating fitur:** fitur yang membedakan Jira (dependensi lintas proyek,
  persetujuan, sandbox, SLA uptime 99,9%) mulai pada paket Premium
  (~$19,60/pengguna/bulan untuk ≤100 pengguna), sekitar dua kali harga
  Standard.
- **AI (Rovo) berbayar:** kredit Rovo hanya tersedia mulai Standard
  (25 kredit/pengguna/bulan) dan lebih banyak pada Premium (70) dan Enterprise
  (150). Penggunaan di luar jatah dikenakan biaya tambahan (usage-based billing
  mulai 3 Desember 2026).
- **Data Center ditutup untuk pelanggan baru:** sejak 30 Maret 2026 pelanggan
  baru tidak dapat membeli Jira Data Center; EOL 28 Maret 2029. Tim yang wajib
  self-host harus bermigrasi ke Cloud atau ganti alat.
- **Biaya tersembunyi:** storage (250 GB Standard), automation
  (400 langkah/pengguna/bulan Standard), dan aplikasi Marketplace sering
  memerlukan biaya tambahan.
- **Skala kecil:** Free hanya 10 pengguna; di atas itu biaya mulai berlaku.
  Untuk tim kecil yang hanya butuh papan Kanban, ini bisa berlebihan.

### Perkiraan biaya tahunan (ilustrasi)

| Ukuran tim | Jira Standard (bulanan, ≤100 pengguna) | Jira Premium (bulanan, ≤100 pengguna) | Gatra (self-hosted) |
|---|---:|---:|---:|
| 10 pengguna | ~$1.164/tahun ($9,70×10×12) | ~$2.352/tahun | Rp0 lisensi (AGPLv3) + biaya infrastruktur |
| 50 pengguna | ~$5.820/tahun | ~$11.760/tahun | Rp0 lisensi + biaya infrastruktur |
| 100 pengguna | ~$11.640/tahun | ~$23.520/tahun | Rp0 lisensi + biaya infrastruktur |

Catatan: angka Jira adalah tarif bulanan untuk band 1–100 pengguna per Desember
2026; tarif turun pada band yang lebih tinggi. Gatra tidak membebankan biaya
per pengguna; biaya yang timbul adalah infrastruktur (VM, backup) dan, bila
memilih lisensi komersial, biaya lisensi tahunan (usulan, lihat halaman
[Lisensi dan penggunaan komersial](licensing-commercial-use)).

## Kapan memilih yang mana

- **Pilih Gatra Framework** bila Anda ingin alat pelacakan tugas yang
  self-hosted, tanpa biaya per pengguna, dengan data tetap di infrastruktur
  sendiri, dan tim yang nyaman mengelola VM. Cocok untuk tim kecil/menengah yang
  hanya butuh Kanban, daftar, arsip, dan assignment tanpa ekosistem besar.
- **Pilih Jira** bila Anda membutuhkan ekosistem lengkap (Scrum, sprint, epic,
  JQL, automation, integrasi Git/CI, Marketplace), dukungan vendor, dan bersedia
  membayar per pengguna. Cocok untuk organisasi besar dengan banyak tim dan
  kebutuhan alur kerja kompleks.

## Catatan akurasi

Fakta Jira di halaman ini diringkas dari halaman harga dan lisensi Atlassian
yang diakses Desember 2026. Harga, paket, dan tanggal EOL dapat berubah; selalu
rujuk [halaman harga Jira](https://www.atlassian.com/software/jira/pricing) dan
[halaman EOL Data Center](https://www.atlassian.com/licensing/data-center-end-of-life)
untuk informasi terbaru. Lihat juga
[Perbandingan dengan Laravel Go](comparison-laravel-go) dan
[Lisensi dan penggunaan komersial](licensing-commercial-use).
