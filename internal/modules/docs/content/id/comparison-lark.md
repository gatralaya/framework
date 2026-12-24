---
title: Perbandingan dengan Lark
description: Perbandingan singkat Gatra Framework dengan Lark Suite, termasuk model harga per pengguna dan isu penetapan harga.
section: Perbandingan
order: 8
---

## Ruang lingkup

Halaman ini membandingkan Gatra Framework (khususnya modul Tasks di repo ini)
dengan [Lark Suite](https://www.larksuite.com) (ByteDance) berdasarkan informasi
publik yang tersedia per Desember 2026. Lark adalah suite kolaborasi all-in-one
yang di-host vendor (chat, dokumen, Base, email, kalender, rapat, OKR, persetujuan).
Gatra Framework menyediakan modul Tasks bawaan (papan Kanban, daftar, arsip,
grup status, assignment) yang berjalan pada instance yang Anda host sendiri.

Perbandingan ini bukan klaim kesetaraan fitur penuh; untuk detail Lark selalu
rujuk dokumentasi resminya.

## Ringkasan perbedaan

| Aspek | Gatra Framework (repo ini) | Lark Suite |
|---|---|---|
| Bentuk produk | Framework modular monolith Go yang Anda host sendiri; modul Tasks bawaan. | Suite kolaborasi all-in-one yang di-host vendor. |
| Model harga | AGPLv3 gratis; lisensi komersial opsional (usulan). Tidak ada biaya per pengguna. | Per pengguna per bulan dengan tingkatan (Starter/Basic/Pro/Enterprise). |
| Batas pengguna gratis | Tidak ada batas seat dari Gatra; batas infrastruktur Anda sendiri. | Starter gratis hingga 20 pengguna. |
| Hosting | Self-hosted pada VM Anda (satu binary Go + SQLite). | Cloud vendor; tidak ada opsi self-host. |
| Fitur papan | Kanban, daftar, arsip, backlog, grup status kustom (maks 12), assignment, komentar, lampiran. | Base (tabel), tugas, dokumen, wiki, kalender, rapat, OKR, persetujuan. |
| Komunikasi | Tidak ada chat/rapat bawaan. | Chat, email, rapat video (hingga 500 peserta pada Pro). |
| Otomasi | Pekerjaan latar belakang (arsip) via job scheduler. | 1.000/1.000/50.000/500.000 aksi otomasi per bulan sesuai paket. |
| Integrasi | Tidak ada integrasi bawaan; API JSON. | AnyCross, Lark Developer, integrasi pihak ketiga. |
| Data | SQLite per tenant; data tetap di infrastruktur Anda. | Data di cloud vendor; ekspor tersedia. |
| AI | Tidak ada AI bawaan. | Base AI (trial terbatas pada Starter, diperluas pada Basic/Pro). |

## Masalah pricing (Lark)

Lark memakai model harga per pengguna dengan tingkatan. Biaya tumbuh seiring
jumlah pengguna dan fitur yang dibutuhkan. Beberapa isu yang perlu
diperhatikan:

- **Penagihan per pengguna:** setiap anggota dikenakan biaya pada paket
  berbayar. Tim yang tumbuh cepat akan melihat tagihan naik seiring jumlah
  anggota.
- **Gating rapat video:** rapat video group (hingga 500 peserta) hanya pada
  Pro. Starter dan Basic hanya rapat 1-on-1.
- **Gating Base AI:** Base AI hanya trial terbatas pada Starter dan trial
  diperluas pada Basic; fitur penuh memerlukan Pro atau Enterprise.
- **Batas baris Base:** 2.000 baris per tabel pada Starter/Basic, 20.000 pada
  Pro, 50.000 pada Enterprise.
- **Batas otomasi:** 1.000 aksi per bulan pada Starter/Basic, 50.000 pada
  Pro, 500.000 pada Enterprise.
- **Batas pengguna:** maksimal 20 pengguna pada Starter, 500 pada Basic/Pro;
  Enterprise tanpa batas.
- **SSO hanya Enterprise:** single sign-on (SSO) hanya pada Enterprise (harga
  dengan penawaran).

### Perkiraan biaya tahunan (ilustrasi)

| Ukuran tim | Lark Basic (tahunan, per pengguna) | Lark Pro (tahunan, per pengguna) | Gatra (self-hosted) |
|---|---:|---:|---:|
| 5 pengguna | ~$360/tahun ($6×5×12) | ~$720/tahun | Rp0 lisensi (AGPLv3) + biaya infrastruktur |
| 10 pengguna | ~$720/tahun | ~$1.440/tahun | Rp0 lisensi + biaya infrastruktur |
| 20 pengguna | ~$1.440/tahun | ~$2.880/tahun | Rp0 lisensi + biaya infrastruktur |

Catatan: angka Lark adalah tarif tahunan per pengguna per Desember 2026. Gatra
tidak membebankan biaya per pengguna; biaya yang timbul adalah infrastruktur
(VM, backup) dan, bila memilih lisensi komersial, biaya lisensi tahunan
(usulan, lihat halaman
[Lisensi dan penggunaan komersial](licensing-commercial-use)).

## Kapan memilih yang mana

- **Pilih Gatra Framework** bila Anda ingin alat pelacakan tugas yang
  self-hosted, tanpa biaya per pengguna, dengan data tetap di infrastruktur
  sendiri, dan tim yang nyaman mengelola VM. Cocok untuk tim kecil/menengah yang
  hanya butuh Kanban, daftar, arsip, dan assignment tanpa ekosistem besar.
- **Pilih Lark** bila Anda membutuhkan suite kolaborasi all-in-one (chat,
  dokumen, Base, rapat, OKR), dukungan vendor, dan bersedia membayar per
  pengguna. Cocok untuk tim yang ingin satu alat untuk komunikasi dan kerja.

## Catatan akurasi

Fakta Lark di halaman ini diringkas dari halaman harga Lark yang diakses
Desember 2026. Harga, paket, dan batas fitur dapat berubah; selalu rujuk
[halaman harga Lark](https://www.larksuite.com/en_us/plans) untuk informasi
terbaru. Lihat juga [Perbandingan dengan ClickUp](comparison-clickup),
[Perbandingan dengan Asana](comparison-asana),
[Perbandingan dengan Jira](comparison-jira), dan
[Lisensi dan penggunaan komersial](licensing-commercial-use).
