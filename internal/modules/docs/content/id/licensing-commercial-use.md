---
title: Lisensi dan penggunaan komersial
description: Memahami pilihan AGPLv3 dan lisensi komersial Gatra Framework melalui contoh penggunaan.
section: Panduan
order: 11
---

> **Status harga: draf untuk ditinjau pemilik proyek.** Angka pada halaman ini
> adalah usulan awal, bukan harga resmi atau penawaran lisensi yang mengikat.
> Hak dan harga komersial harus dikonfirmasi melalui perjanjian tertulis.

## Pilihan lisensi

Kode Gatra Framework tersedia di bawah GNU Affero General Public License v3
(AGPLv3) atau lisensi komersial terpisah. Gunakan AGPLv3 jika Anda dapat
memenuhi ketentuannya. Hubungi pemilik hak cipta untuk membahas lisensi
komersial jika Anda memerlukan hak yang tidak diberikan AGPLv3, seperti
distribusi tertutup, white-label, atau OEM.

Ringkasan ini membantu memahami skenario umum; teks
[LICENSE](https://github.com/gatralaya/framework/blob/main/LICENSE) dan
perjanjian [COMMERCIAL-LICENSE.md](https://github.com/gatralaya/framework/blob/main/COMMERCIAL-LICENSE.md)
tetap menjadi acuan. [CLA.md](https://github.com/gatralaya/framework/blob/main/CLA.md)
mengatur kontribusi ke repositori, bukan lisensi penggunaan untuk cloner. Ini
bukan nasihat hukum.

## Contoh penggunaan di bawah AGPLv3

| Skenario | Ringkasan |
| --- | --- |
| Menjalankan sendiri secara lokal | Menjalankan Gatra untuk kebutuhan pribadi, tanpa mendistribusikan salinan atau menyediakan versi modifikasi melalui jaringan, tidak dengan sendirinya mengharuskan source dipublikasikan. |
| Memodifikasi dan menggunakannya lewat jaringan | Jika Anda memodifikasi Gatra dan pengguna berinteraksi dengan versi itu melalui jaringan, §13 meminta versi tersebut menawarkan Corresponding Source kepada semua pengguna yang berinteraksi dengannya, tanpa biaya. Source tidak otomatis harus diumumkan kepada seluruh publik. |
| Menjual salinan aplikasi modifikasi | AGPLv3 mengizinkan penjualan. Saat mendistribusikan versi modifikasi, Anda harus memenuhi ketentuan AGPLv3, termasuk lisensi, pemberitahuan perubahan, dan penyediaan Corresponding Source dengan cara yang diizinkan lisensi. Penerima memperoleh hak AGPLv3 untuk menggunakan, memodifikasi, dan membagikan kembali bagian yang tercakup. |

Contoh: A memodifikasi Gatra lalu menjual binary aplikasi kepada B di bawah
AGPLv3. A boleh mengenakan biaya, tetapi harus menyediakan Corresponding Source
untuk versi yang diserahkan kepada B. A tidak harus mengunggahnya ke internet
agar bisa diakses semua orang; namun B memperoleh hak AGPLv3 untuk
membagikannya lagi.

## Kapan membahas lisensi komersial?

Lisensi komersial dapat dibahas jika Anda ingin mendistribusikan versi tertutup,
menjalankan SaaS tertutup, atau menjual aplikasi sebagai white-label/OEM tanpa
mengikuti kewajiban AGPLv3 yang terkait dengan penggunaan tersebut. Perjanjian
harus secara jelas memberikan hak yang diperlukan, misalnya hak distribusi,
rebranding, dan pemberian lisensi kepada pelanggan.

Contoh: A ingin menjual versi modifikasi kepada B tanpa memberikan source kepada
B. Jalur AGPLv3 tidak memberikan hak untuk merahasiakan Corresponding Source
dari penerima salinan tersebut. A perlu mendapatkan lisensi komersial tertulis
yang mengizinkan distribusi tertutup dan cakupan penjualan yang direncanakan.

Untuk layanan yang di-host, lisensi komersial perlu mencakup hak menjalankan
Gatra sebagai SaaS tertutup. Tanpa lisensi tersebut, jika versi modifikasi
ditawarkan lewat jaringan di bawah AGPLv3, §13 meminta Corresponding Source
ditawarkan kepada pengguna yang berinteraksi dengan layanan.

## Menjalankan layanan cloud dengan modifikasi

Anda boleh mengenakan biaya langganan untuk layanan cloud yang memakai Gatra.
AGPLv3 tidak mewajibkan layanan atau hosting diberikan gratis. Jika versi
Gatra yang dimodifikasi digunakan lewat jaringan, §13 meminta Corresponding
Source ditawarkan tanpa biaya kepada pengguna yang berinteraksi dengan layanan.
Source dapat ditawarkan kepada pengguna layanan tanpa harus diumumkan kepada
seluruh publik; pengguna tetap mendapat hak AGPLv3 untuk membagikannya lagi.

Jika Anda meng-clone Gatra lalu mengintegrasikan modul tambahan dari repo
privat ke binary yang sama, repositori terpisah tidak otomatis memisahkan
lisensinya. Gatra adalah modular monolith: modul digabung ke satu proses dan
satu binary ([arsitektur Gatra](introduction)). Jika kode tambahan merupakan
bagian dari karya yang tercakup AGPLv3, Corresponding Source yang ditawarkan
dapat mencakup kode tersebut. Batas hukumnya bergantung pada bagaimana kode
dibuat dan digabungkan; tinjau kasus spesifik sebelum mengandalkan kerahasiaan
repo.

Sebaliknya, layanan tambahan yang benar-benar independen, berjalan dalam
proses terpisah, tidak menggunakan atau menggabungkan kode Gatra, dan
berkomunikasi melalui API umumnya tidak otomatis tercakup oleh AGPLv3 Gatra.
Pemisahan repo saja tidak cukup jika kode tersebut tetap dimasukkan atau
ditautkan ke binary Gatra.

Jika Anda ingin source modifikasi Gatra atau kode tambahan yang digabungkan
tetap tertutup, bahas lisensi komersial sebelum meluncurkan layanan. Pastikan
perjanjiannya mencakup SaaS tertutup dan hak modifikasi yang diperlukan.
Tinjau arsitektur dan kode sebenarnya; pemisahan proses dapat memengaruhi
analisis, tetapi bukan jaminan hukum.

## Batas Community dan Commercial Internal

**Bisnis tidak otomatis harus membayar Rp18 juta karena memakai Gatra.**
Community (AGPLv3) boleh dipakai gratis oleh individu maupun bisnis, termasuk
untuk layanan berbayar, selama kewajiban AGPLv3 dipenuhi. Biaya Rp18 juta hanya
usulan untuk organisasi yang memilih lisensi komersial agar satu produk
internalnya dapat tetap tertutup sesuai perjanjian.

### Kenapa memilih lisensi berbayar?

Anda **tidak perlu membayar** jika bersedia memakai Gatra di bawah AGPLv3.
Lisensi Commercial Internal adalah pilihan opsional untuk organisasi yang
ingin source Gatra yang tercakup tetap tertutup dan tidak menawarkan source
versi modifikasi kepada pengguna jaringan, atau tidak memberikan hak AGPLv3
kepada penerima salinan. Nilai yang dibeli adalah izin lisensi tersebut,
bukan akses ke fitur tambahan.

Harga Rp18 juta/tahun masih usulan. Dalam usulan saat ini, harga itu **tidak
termasuk dukungan, SLA, implementasi, atau fitur tambahan**. Semua itu harus
ditawarkan dan dihargai terpisah jika memang tersedia. Jika kewajiban AGPLv3
dapat diterima, Community tetap tersedia tanpa biaya lisensi.

| | Community (AGPLv3) | Commercial Internal (usulan) |
| --- | --- | --- |
| Biaya lisensi Gatra | Rp0; layanan hosting, dukungan, atau jasa tetap dapat berbayar. | Rp18 juta/tahun hanya jika organisasi memilih dan menandatangani lisensi komersial ini; bukan biaya otomatis saat Gatra digunakan. Harga belum resmi. |
| Siapa yang boleh memakai | Tidak dibatasi ke satu organisasi atau penggunaan internal; boleh dipakai untuk produk/layanan pelanggan jika ketentuan AGPLv3 dipenuhi. | Satu badan hukum, satu produk, untuk pegawai/anggota organisasi itu sendiri. Tidak mencakup akses pelanggan luar atau penjualan ulang. |
| Source | Untuk versi modifikasi yang diakses lewat jaringan, tawarkan Corresponding Source kepada pengguna yang berinteraksi dengannya; jika salinan didistribusikan, penuhi ketentuan distribusi AGPLv3. Source tidak harus diumumkan ke seluruh publik, tetapi penerima mendapat hak AGPLv3. | Hak yang diusulkan: source Gatra yang tercakup dapat tetap tertutup sesuai kontrak komersial. Kontrak harus menyatakan hak ini secara eksplisit. |
| Batas pengguna | Tidak ada batas seat atau organisasi dari skema harga ini. | Pengguna internal tidak dihitung per seat; batasnya satu organisasi dan satu produk. |

Jadi, organisasi yang bersedia memenuhi AGPLv3 dapat memakai Community tanpa
membayar biaya lisensi Gatra. Rp18 juta bukan tagihan per penggunaan atau per
pegawai; itu harga usulan bagi organisasi yang secara sukarela memilih jalur
komersial agar source yang tercakup tetap tertutup. Tidak ada fitur tambahan
yang dijanjikan dalam usulan ini. Akses kepada pelanggan luar tidak termasuk
dalam Commercial Internal.

## Usulan struktur harga

Harga berikut merupakan **usulan awal untuk ditinjau**, bukan daftar harga
resmi. Ini usulan untuk lisensi komersial Gatra; lisensi tidak otomatis
mencakup komponen pihak ketiga atau kode yang tidak dimiliki pemberi lisensi.

| Paket | Cocok untuk | Batas cakupan usulan | Yang membayar | Harga usulan |
| --- | --- | --- | --- | ---: |
| Community (AGPLv3) | Cloner yang menerima kewajiban AGPLv3. | Tidak ada batas jumlah organisasi atau pengguna dari usulan harga ini. Hak dan kewajiban tetap mengikuti AGPLv3. | Tidak ada biaya lisensi kepada pemegang hak Gatra. | Gratis |
| Commercial Internal (opsional) | Satu organisasi yang ingin satu aplikasi internalnya tetap tertutup. | Satu badan hukum dan satu produk untuk pegawai/anggota; tidak mencakup pelanggan luar atau penjualan ulang. | Hanya dibayar jika organisasi memilih dan menandatangani lisensi komersial; bukan biaya otomatis untuk memakai Gatra. | Rp18 juta/tahun |
| Commercial Resale/OEM | Vendor yang menyerahkan salinan aplikasi tertutup untuk dipasang pelanggan. | Satu produk bermerek dan maksimal lima badan hukum pelanggan; pengguna akhir tidak dihitung per seat. Hak distribusi, white-label, dan pemberian hak kepada pelanggan harus tertulis di kontrak. | Vendor/penerima lisensi membayar; kontrak menentukan hak pelanggan. | Mulai Rp36 juta/tahun |
| Commercial SaaS | Vendor yang meng-host aplikasi tertutup dan menjual akses lewat web, tanpa menyerahkan binary ke pelanggan. | Satu produk yang di-host dan maksimal 25 organisasi pelanggan/tenant; pengguna akhir tidak dihitung per seat. Tidak mencakup instalasi on-premise atau hak resale binary. | Penyedia layanan membayar lisensi tahunan. | Mulai Rp60 juta/tahun |
| Enterprise | Organisasi yang memerlukan lebih dari satu produk, lebih dari 25 organisasi pelanggan, distribusi on-premise khusus, atau persyaratan kontrak/dukungan khusus. | Cakupan, batas, hak distribusi, dan dukungan ditentukan satu per satu dalam kontrak. | Organisasi/vendor yang disebut sebagai licensee di kontrak. | Mulai Rp120 juta/tahun; penawaran khusus |

Dalam usulan ini, **produk** berarti satu aplikasi/layanan bermerek yang dibangun
dari satu codebase Gatra. Lingkungan staging dan production untuk produk yang
sama tidak dihitung sebagai produk terpisah. **Organisasi pelanggan** berarti
satu badan hukum pelanggan; jumlah pegawai atau akun di dalamnya bukan jumlah
organisasi.

Ringkasnya: pilih Community jika bersedia mengikuti AGPLv3; Commercial Internal
jika aplikasi tertutup hanya untuk organisasi sendiri; Resale/OEM jika mengirim
aplikasi tertutup untuk dipasang pelanggan; dan Commercial SaaS jika pelanggan
mengakses aplikasi tertutup yang Anda host. Biaya komersial dibayar oleh
organisasi/vendor yang menjadi licensee, bukan per pengguna aplikasi.

Harga dan batas di atas belum resmi. Masa lisensi, pembaruan, dukungan, batas
deployment, kelebihan batas pelanggan, serta hak setelah kontrak berakhir harus
disepakati sebelum diterbitkan sebagai penawaran.

## Meminta lisensi komersial

Untuk membahas lisensi komersial, dukungan, atau integrasi khusus, hubungi
[commercial@gatralaya.com](mailto:commercial@gatralaya.com). Jelaskan apakah Anda ingin
menggunakan Gatra secara internal, mendistribusikan aplikasi kepada pelanggan,
atau mengoperasikan layanan SaaS, serta apakah source akan tetap tertutup.
